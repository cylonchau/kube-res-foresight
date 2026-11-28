package forecastsvc

import (
	"context"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/collector"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// The CPU and memory requests and limits of each module for the table of the resource dashboard: each is the answer of the Prometheus data source of the module's
// metric mapping (the kinds k8s_cpu_requests, k8s_cpu_limits, k8s_mem_requests and k8s_mem_limits) to an instant query now. Nothing is taken from the module's
// own settings or from what the platform stored: a module without such a metric has no figure, and the table says which metric is missing.
//
// The table is read module by module and answered as it comes: a request waits a short while and gives every module that has been read, with the others marked as being read;
// the page asks again until none is. What was read is kept for a few minutes, and a module that is slow to answer holds back its own row only, never the table.

// ModuleResources are the figures of one module, of one Pod (CPU in cores, memory in bytes). A figure that could not be asked for is nil, and Errors says why.
type ModuleResources struct {
	ModuleID      uint              `json:"module_id"`
	CPURequest    *float64          `json:"cpu_request"`
	CPULimit      *float64          `json:"cpu_limit"`
	MemoryRequest *float64          `json:"memory_request"`
	MemoryLimit   *float64          `json:"memory_limit"`
	Errors        map[string]string `json:"errors"`
	// Pending is true while the module is still being read and nothing of it is known yet; ReadAt is when the figures were read.
	Pending bool       `json:"pending,omitempty"`
	ReadAt  *time.Time `json:"read_at,omitempty"`
}

// ResourceList is the figures of every module.
type ResourceList struct {
	At   time.Time          `json:"at"`
	Rows []*ModuleResources `json:"rows"`
	// Pending counts the modules that are still being read: ask again for them.
	Pending int `json:"pending"`
}

var resourceKinds = []struct{ kind, field string }{
	{"k8s_cpu_requests", "cpu_request"}, {"k8s_cpu_limits", "cpu_limit"}, {"k8s_mem_requests", "memory_request"}, {"k8s_mem_limits", "memory_limit"},
}

// resourceKeptAtLeast is the least a reading of a module is shown again without being asked for anew, whatever the cache time says: the page that asks again for the modules
// still being read must not start over those that have answered. A reading that has an error in it is asked for again after resourceFailedKept.
const (
	resourceKeptAtLeast = 30 * time.Second
	resourceFailedKept  = time.Minute
)

// resourceEntry is what is known of the figures of one module: the last reading, and the one under way.
type resourceEntry struct {
	row   *ModuleResources
	at    time.Time
	stamp string
	// reading is closed when the read under way ends (nil when none is), readingStamp the configuration it reads
	reading      chan struct{}
	readingStamp string
}

// resourceReads holds the readings of the table; the zero value is ready to use.
type resourceReads struct {
	mu      sync.Mutex
	once    sync.Once
	slots   chan struct{}
	entries map[uint]*resourceEntry
}

// resourceStamp is the configuration a reading of a module was made of: a module or a metric of it that changed is asked for again at once.
func resourceStamp(m *model.ForecastModule) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d", m.UpdatedAt.UnixNano())
	for _, src := range m.Sources {
		fmt.Fprintf(&b, "|%d@%d:%d:%t:%s:%s", src.ID, src.UpdatedAt.UnixNano(), src.MappingID, src.Enabled, src.Per, src.Purpose)
	}
	return b.String()
}

// OverprovisionResources gives the requests and limits of every module of the module management (the dashboard lists them all), read from Prometheus a few modules at a time.
// It answers within the wait of a heavy read with what has been read; the rest is marked pending and is read on, so the next ask has it.
func (s *Service) OverprovisionResources(ctx context.Context) (*ResourceList, error) {
	modules, err := s.Modules.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	kept := max(min(s.cacheTTL(ctx), statsBucket), resourceKeptAtLeast)
	budget := s.backgroundBudget(ctx)
	wait := s.waitFor(ctx)
	now := s.now()
	reads := &s.resources
	reads.once.Do(func() { reads.slots = make(chan struct{}, promParallel) })

	var waiting []chan struct{}
	stamps := make(map[uint]string, len(modules))
	reads.mu.Lock()
	if reads.entries == nil {
		reads.entries = map[uint]*resourceEntry{}
	}
	for _, m := range modules {
		stamp := resourceStamp(m)
		stamps[m.ID] = stamp
		e := reads.entries[m.ID]
		if e == nil {
			e = &resourceEntry{}
			reads.entries[m.ID] = e
		}
		ttl := kept
		if e.row != nil && len(e.row.Errors) > 0 {
			ttl = min(kept, resourceFailedKept)
		}
		if e.row != nil && e.stamp == stamp && now.Sub(e.at) < ttl {
			continue
		}
		if e.reading == nil || e.readingStamp != stamp {
			done := make(chan struct{})
			e.reading, e.readingStamp = done, stamp
			go s.readModuleResources(context.WithoutCancel(ctx), m, e, stamp, done, budget)
		}
		waiting = append(waiting, e.reading)
	}
	// a module that is gone is forgotten
	for id := range reads.entries {
		if _, ok := stamps[id]; !ok {
			delete(reads.entries, id)
		}
	}
	reads.mu.Unlock()

	timer := time.NewTimer(wait)
	defer timer.Stop()
wait:
	for _, done := range waiting {
		select {
		case <-done:
		case <-timer.C:
			break wait
		case <-ctx.Done():
			break wait
		}
	}

	out := &ResourceList{At: s.now(), Rows: make([]*ModuleResources, len(modules))}
	reads.mu.Lock()
	defer reads.mu.Unlock()
	for i, m := range modules {
		e := reads.entries[m.ID]
		// the figures of the configuration as it is now: a reading of an older one is not shown
		if e != nil && e.row != nil && e.stamp == stamps[m.ID] {
			row := *e.row
			at := e.at
			row.ReadAt = &at
			out.Rows[i] = &row
			continue
		}
		out.Rows[i] = &ModuleResources{ModuleID: m.ID, Errors: map[string]string{}, Pending: true}
		out.Pending++
	}
	return out, nil
}

// readModuleResources reads one module on its own, a few at a time, and keeps what came. A read that was overtaken by one of a newer configuration is dropped.
func (s *Service) readModuleResources(ctx context.Context, m *model.ForecastModule, e *resourceEntry, stamp string, done chan struct{}, budget time.Duration) {
	defer close(done)
	reads := &s.resources
	reads.slots <- struct{}{}
	defer func() { <-reads.slots }()
	readCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	at := s.now()
	row := &ModuleResources{ModuleID: m.ID, Errors: map[string]string{}}
	s.moduleResources(readCtx, m, at, row)
	reads.mu.Lock()
	defer reads.mu.Unlock()
	if e.reading == done {
		e.row, e.at, e.stamp, e.reading = row, s.now(), stamp, nil
	}
}

// moduleResources fills the four figures of a module. A metric of the workload level is the sum over the Pods and is divided by the replicas (the module's
// replicas metric, asked the same way), one of the container level is already of one Pod.
func (s *Service) moduleResources(ctx context.Context, m *model.ForecastModule, at time.Time, row *ModuleResources) {
	run := &model.AlgorithmRun{ID: m.ID, AllSources: true, Sources: m.Sources, Namespace: m.Namespace, Workload: m.Workload, Service: m.Service, Container: m.Container}
	replicas := math.NaN()
	for _, f := range resourceKinds {
		value, level, err := s.instantOfKind(ctx, run, f.kind, at)
		if err != nil {
			row.Errors[f.field] = err.Error()
			continue
		}
		if level == model.PerTotal {
			if math.IsNaN(replicas) {
				r, _, rerr := s.instantOfKind(ctx, run, "replicas", at)
				if rerr != nil || !(r >= 1) {
					row.Errors[f.field] = "the metric is of the whole workload: the module needs a replicas metric to give one Pod's figure"
					replicas = 0
					continue
				}
				replicas = r
			}
			if replicas < 1 {
				row.Errors[f.field] = "the metric is of the whole workload: the module needs a replicas metric to give one Pod's figure"
				continue
			}
			// the Pods the sum was made over are not always the ready replicas (see podsOfTotal)
			unit := "cores"
			if f.field == "memory_request" || f.field == "memory_limit" {
				unit = "bytes"
			}
			value /= podsOfTotal(value, replicas, unit)
		}
		v := value
		switch f.field {
		case "cpu_request":
			row.CPURequest = &v
		case "cpu_limit":
			row.CPULimit = &v
		case "memory_request":
			row.MemoryRequest = &v
		case "memory_limit":
			row.MemoryLimit = &v
		}
	}
}

// instantOfKind asks the data source of the module's source of a kind for its value now; what the query answers (one Pod or all the replicas) comes with it.
func (s *Service) instantOfKind(ctx context.Context, run *model.AlgorithmRun, kind string, at time.Time) (float64, string, error) {
	src := run.FirstOfKind(kind)
	if src == nil {
		return 0, "", fmt.Errorf("the module has no %s metric: add it to the module (metric template kind %s)", kind, kind)
	}
	setup, err := s.setup(ctx, run, src.Key)
	if err != nil {
		return 0, "", err
	}
	q, err := s.vectorQuerierOf(ctx, setup.ds)
	if err != nil {
		return 0, "", err
	}
	expr, err := collector.RenderMapping(setup.mapping, target(run))
	if err != nil {
		return 0, "", err
	}
	value, err := scalarOf(ctx, q, strings.TrimSpace(expr), at)
	if err != nil {
		return 0, "", err
	}
	scale := src.Scale
	if scale <= 0 {
		scale = 1
	}
	return value * scale, src.PerOf(setup.mapping.Level), nil
}
