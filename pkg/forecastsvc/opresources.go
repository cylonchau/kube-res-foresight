package forecastsvc

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// The CPU and memory requests and limits of one Pod of each module for the table of the resource dashboard, taken the way the analysis of a module takes them, so the two pages
// agree: the Pod template Kubernetes has, as the operator last reported it, and where there is no recent report the Prometheus data source of the module's metrics (the kinds
// k8s_cpu_requests, k8s_cpu_limits, k8s_mem_requests and k8s_mem_limits) over the last hour. Nothing is taken from the module's own settings.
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
	// Sources says where each figure came from: "kubernetes" (the Pod template) or "prometheus".
	Sources map[string]string `json:"sources"`
	// Class is the resource class of the module ("cpu" or "memory", "" when nothing says), and ClassFrom what says it: "module" (set on the module), "recommendation" (the newest
	// result of the recommendation mode) or "requests" (the memory per core of the Requests of a Pod).
	Class     string `json:"resource_class"`
	ClassFrom string `json:"resource_class_from,omitempty"`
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
	// the classes follow the modules and their newest results as they are now, not as they were when a module was read
	var following []uint
	for _, m := range modules {
		if m.ResourceClass == "" && m.FollowsRule() {
			following = append(following, m.ID)
		}
	}
	latest := map[uint][]*model.RecommendationResult{}
	if s.Results != nil && len(following) > 0 {
		if latest, err = s.Results.LatestCycles(ctx, following); err != nil {
			return nil, err
		}
	}
	heavy := s.memoryHeavyFrom(ctx)
	defer func() {
		for i, m := range modules {
			classOfRow(out.Rows[i], m, latest[m.ID], heavy)
		}
	}()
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
		out.Rows[i] = &ModuleResources{ModuleID: m.ID, Errors: map[string]string{}, Sources: map[string]string{}, Pending: true}
		out.Pending++
	}
	return out, nil
}

// classOfRow fills the resource class of a row: the one set on the module, else that of the adopted result of the newest cycle, else the one the Requests of a Pod have.
func classOfRow(row *ModuleResources, m *model.ForecastModule, cycle []*model.RecommendationResult, memoryHeavy float64) {
	if row == nil {
		return
	}
	if m.ResourceClass != "" {
		row.Class, row.ClassFrom = m.ResourceClass, "module"
		return
	}
	for _, r := range cycle {
		if r.Adopted && r.ResourceClass != "" {
			row.Class, row.ClassFrom = r.ResourceClass, "recommendation"
			return
		}
	}
	if row.CPURequest != nil && row.MemoryRequest != nil {
		if class := resourceClass(m, int64(*row.CPURequest*1000), int64(*row.MemoryRequest), memoryHeavy); class != "" {
			row.Class, row.ClassFrom = class, "requests"
		}
	}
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
	row := &ModuleResources{ModuleID: m.ID, Errors: map[string]string{}, Sources: map[string]string{}}
	s.moduleResources(readCtx, m, at, row)
	reads.mu.Lock()
	defer reads.mu.Unlock()
	if e.reading == done {
		e.row, e.at, e.stamp, e.reading = row, s.now(), stamp, nil
	}
}

// resourceWindow is the stretch of Prometheus the figures of a module are read over: the newest point of it is the figure now. An instant query would find nothing for a metric
// that is sampled rarely (a recording rule, a scrape that is minutes apart).
const resourceWindow = time.Hour

// moduleResources fills the four figures of a module: from the Pod template of the operator's report, else from Prometheus (see the comment at the top).
func (s *Service) moduleResources(ctx context.Context, m *model.ForecastModule, at time.Time, row *ModuleResources) {
	w := s.workloadReplicas(ctx, m, at)
	set := func(field string, value float64, from string) {
		v := value
		switch field {
		case "cpu_request":
			row.CPURequest = &v
		case "cpu_limit":
			row.CPULimit = &v
		case "memory_request":
			row.MemoryRequest = &v
		case "memory_limit":
			row.MemoryLimit = &v
		}
		row.Sources[field] = from
	}
	if w.OK && w.Spec != nil {
		for field, value := range map[string]float64{"cpu_request": w.Spec.CPURequest, "cpu_limit": w.Spec.CPULimit, "memory_request": w.Spec.MemoryRequest, "memory_limit": w.Spec.MemoryLimit} {
			if value > 0 {
				set(field, value, "kubernetes")
			} else {
				row.Errors[field] = notInPodSpec
			}
		}
		return
	}
	l := s.newLiveLoader(ctx, m, at.Add(-resourceWindow), at)
	l.only = map[string]bool{"replicas": true}
	for _, f := range resourceKinds {
		l.only[f.kind] = true
	}
	if w.OK {
		l.podsHint, l.desired = w.PodsCounted(), w.Desired
	}
	l.readLive()
	for _, f := range resourceKinds {
		if series := l.get(f.kind); series != nil {
			if v := lastValue(series.pod); v > 0 {
				set(f.field, v, "prometheus")
				continue
			}
		}
		row.Errors[f.field] = l.whyNoFigure(f.kind)
	}
}

// notInPodSpec is the note of a figure the Pod template does not set.
const notInPodSpec = "the Pod template sets none for it"

// whyNoFigure says why a kind of Requests or Limits gave nothing in a reading: the module has no such metric, its query failed or answered nothing, or a total cannot be divided
// because the replicas are not known.
func (l *opLoader) whyNoFigure(kind string) string {
	src := l.run.FirstOfKind(kind)
	if src == nil {
		return fmt.Sprintf("the module has no %s metric and the operator reports no Pod template: add the metric to the display metrics of the module (metric template kind %s)", kind, kind)
	}
	for _, q := range l.live.queries {
		if q.Key != src.Key {
			continue
		}
		switch {
		case q.Error != "":
			return q.Error
		case q.Per == model.PerTotal:
			return "the metric is of the whole workload: the module needs a replicas metric to give one Pod's figure"
		}
	}
	return "Prometheus has no data for it in the last hour"
}
