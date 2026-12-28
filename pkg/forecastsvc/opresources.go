package forecastsvc

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/logger"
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
	ReplicaProfile *ReplicaProfile   `json:"replica_profile,omitempty"`
	ModuleID       uint              `json:"module_id"`
	CPURequest     *float64          `json:"cpu_request"`
	CPULimit       *float64          `json:"cpu_limit"`
	MemoryRequest  *float64          `json:"memory_request"`
	MemoryLimit    *float64          `json:"memory_limit"`
	Errors         map[string]string `json:"errors"`
	// Sources says where each figure came from: "kubernetes" (the Pod template of a recent report of the operator), "kubernetes_stale" (the last report of the operator, which is old) or "prometheus".
	Sources map[string]string `json:"sources"`
	// Class is the resource class of the module at its own basis with what it comes from (see ModuleClass), and Classes the same at each of the four bases.
	Class   ModuleClass            `json:"class"`
	Classes map[string]ModuleClass `json:"classes"`
	// Pending is true while the module is still being read and nothing of it is known yet; ReadAt is when the figures were read.
	Pending bool       `json:"pending,omitempty"`
	ReadAt  *time.Time `json:"read_at,omitempty"`
	// OperatorAt is when the report of the operator was made that a figure marked "kubernetes_stale" was taken from.
	OperatorAt *time.Time `json:"operator_at,omitempty"`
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
	// the classes are the one evaluation of each module, read as it is now, not as it was when the module was read
	profiles := s.resourceProfiles(ctx, modules)
	classes, err := s.ClassTables(ctx, modules)
	if err != nil {
		// the figures are shown all the same; the classes are left unsaid
		logger.Warn("the resource classes of the modules could not be read", logger.String("reason", err.Error()))
	}
	defer func() {
		for i, m := range modules {
			if row := out.Rows[i]; row != nil {
				row.ReplicaProfile = profiles[m.ID]
				row.Classes, row.Class = classes[m.ID], classes[m.ID][model.CaliberName(m.RecCaliber)]
			}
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

// The two sources of the figures. The operator reports the Pod template Kubernetes has; the Prometheus data source answers the metric templates of the kinds k8s_cpu_requests, k8s_cpu_limits,
// k8s_mem_requests and k8s_mem_limits that the module has bound. Which is asked first is the system parameter KeyResourceSources.
const (
	SourceOperator   = "operator"
	SourcePrometheus = "prometheus"
	// KeyResourceSources is the system parameter with the order the sources are asked in: "operator,prometheus" (the default) or "prometheus,operator".
	KeyResourceSources = "analysis.resource_source_order"
	// sourceStale marks a figure taken from a report of the operator that is older than k8sReportMaxAge: nothing else gave the figure, and the report is what the Pod template was when it was
	// last seen.
	sourceStale = "kubernetes_stale"
)

// ResourceDefaultConfigs are the system parameters of the reading of the figures, for the seed.
func ResourceDefaultConfigs() []model.SysConfig {
	return []model.SysConfig{{ConfigKey: KeyResourceSources, ConfigValue: "operator,prometheus", ConfigName: "Resource Figures Source Order",
		Remark: "Where the Requests and Limits of the resource dashboard come from, in the order they are asked: operator (the Pod template the operator reported, what Kubernetes has) and prometheus (the metric templates the module has bound). Either order is valid: operator,prometheus (the default) or prometheus,operator. A source that gives nothing is followed by the other; when neither does, the last report of the operator is used even if it is old, and a figure that nothing gives is said as missing, never as 0."}}
}

// resourceSourceOrder is the order the sources are asked in: the system parameter, with a source it does not name put after the ones it does and a value it does not make sense of
// ignored.
func (s *Service) resourceSourceOrder(ctx context.Context) []string {
	order := []string{SourceOperator, SourcePrometheus}
	if s.Config == nil {
		return order
	}
	raw, err := s.Config.GetValueOrDefault(ctx, KeyResourceSources, "")
	if err != nil || strings.TrimSpace(raw) == "" {
		return order
	}
	var named []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.ToLower(strings.TrimSpace(part))
		if (part == SourceOperator || part == SourcePrometheus) && !hasSource(named, part) {
			named = append(named, part)
		}
	}
	if len(named) == 0 {
		return order
	}
	for _, source := range order {
		if !hasSource(named, source) {
			named = append(named, source)
		}
	}
	return named
}

func hasSource(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}

// podTemplate is what the operator last reported of the Pod template of a module: the template (nil when there is none), when it was read and whether that is recent, and, when there
// is no template, why.
type podTemplate struct {
	spec  *PodSpec
	at    time.Time
	fresh bool
	why   string
}

// operatorTemplate reads the report of the operator. A workload scaled to zero still has its template, and a template that sets no Requests at all is a template: both are read as they are.
func (s *Service) operatorTemplate(ctx context.Context, m *model.ForecastModule, now time.Time) podTemplate {
	const none = "the operator has not reported this workload"
	if s.Inventory == nil {
		return podTemplate{why: none}
	}
	row, err := s.Inventory.GetWorkload(ctx, m.ID)
	switch {
	case err != nil || row == nil:
		return podTemplate{why: none}
	case row.Missing:
		return podTemplate{at: row.ObservedAt, why: "the operator did not find the workload in the cluster"}
	case row.Error != "":
		return podTemplate{at: row.ObservedAt, why: "the operator could not read the workload: " + row.Error}
	}
	spec, ok := podTemplateOf(row.Containers)
	if !ok {
		return podTemplate{at: row.ObservedAt, why: "the report of the operator has no Pod template for this workload (an older operator does not send it)"}
	}
	return podTemplate{spec: spec, at: row.ObservedAt, fresh: now.Sub(row.ObservedAt) <= k8sReportMaxAge}
}

// valueOf is the figure of one field of the table in the units of the table (cores, bytes).
func (p *PodSpec) valueOf(field string) float64 {
	switch field {
	case "cpu_request":
		return p.CPURequest
	case "cpu_limit":
		return p.CPULimit
	case "memory_request":
		return p.MemoryRequest
	}
	return p.MemoryLimit
}

// moduleResources fills the four figures of a module from the two sources (see the comment at the top), in the order of the system parameter, a figure at a time:
//   - the operator's report that is recent is the Pod template as Kubernetes has it: a figure it sets is taken, and one it does not set is said not to be set (it is not asked of Prometheus);
//   - Prometheus answers for the figures that are still missing;
//   - when neither gave a figure, the last report of the operator is used even if it is old (marked as such);
//   - a figure that nothing gave is missing and says why, once for each source: it is never filled in with a number of the platform's own, and never 0.
func (s *Service) moduleResources(ctx context.Context, m *model.ForecastModule, at time.Time, row *ModuleResources) {
	fields := make([]string, 0, len(resourceKinds))
	for _, f := range resourceKinds {
		fields = append(fields, f.field)
	}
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
	done := map[string]bool{}
	whys := map[string][]string{}
	missing := func() []string {
		var out []string
		for _, f := range fields {
			if !done[f] {
				out = append(out, f)
			}
		}
		return out
	}
	var tpl *podTemplate
	template := func() podTemplate {
		if tpl == nil {
			t := s.operatorTemplate(ctx, m, at)
			tpl = &t
		}
		return *tpl
	}
	for _, source := range s.resourceSourceOrder(ctx) {
		if len(missing()) == 0 {
			break
		}
		switch source {
		case SourceOperator:
			t := template()
			switch {
			case t.spec == nil:
				for _, f := range missing() {
					whys[f] = append(whys[f], t.why)
				}
			case !t.fresh:
				for _, f := range missing() {
					whys[f] = append(whys[f], fmt.Sprintf("the last report of the operator is %s old, older than %s", at.Sub(t.at).Round(time.Minute), k8sReportMaxAge))
				}
			default:
				for _, f := range missing() {
					if v := t.spec.valueOf(f); v > 0 {
						set(f, v, "kubernetes")
					} else {
						row.Errors[f] = notInPodSpec
					}
					done[f] = true
				}
			}
		case SourcePrometheus:
			want := missing()
			w := s.workloadReplicas(ctx, m, at)
			l := s.newLiveLoader(ctx, m, at.Add(-resourceWindow), at)
			l.only = map[string]bool{"replicas": true}
			for _, f := range resourceKinds {
				if hasSource(want, f.field) {
					l.only[f.kind] = true
				}
			}
			if w.OK {
				l.podsHint, l.desired = w.PodsCounted(), w.Desired
			}
			l.readLive()
			for _, f := range resourceKinds {
				if !hasSource(want, f.field) {
					continue
				}
				if series := l.get(f.kind); series != nil {
					if v := lastValue(series.pod); v > 0 {
						set(f.field, v, SourcePrometheus)
						done[f.field] = true
						continue
					}
				}
				whys[f.field] = append(whys[f.field], l.whyNoFigure(f.kind))
			}
		}
	}
	// neither source gave these: the report of the operator, however old, is what the template was when it was last seen
	if t := template(); t.spec != nil && !t.fresh {
		for _, f := range missing() {
			if v := t.spec.valueOf(f); v > 0 {
				set(f, v, sourceStale)
				done[f] = true
				observed := t.at
				row.OperatorAt = &observed
			}
		}
	}
	for _, f := range missing() {
		row.Errors[f] = strings.Join(whys[f], " | ")
		if row.Errors[f] == "" {
			row.Errors[f] = "no source gave this figure"
		}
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

// ReplicaProfile is resolved outside the cached resource measurements. Reading
// this list never runs a short calculation or loads per-module history.
type ReplicaProfile struct {
	Profile   int    `json:"profile"`
	Mode      int    `json:"mode"`
	Caliber   string `json:"caliber"`
	Windows   []int  `json:"windows"`
	Emergency bool   `json:"emergency"`
	Issue     string `json:"issue,omitempty"`
}

func (s *Service) resourceProfiles(ctx context.Context, modules []*model.ForecastModule) map[uint]*ReplicaProfile {
	out := make(map[uint]*ReplicaProfile, len(modules))
	defaults, err := s.Config.GuardSettings(ctx)
	if err != nil {
		return out
	}
	for _, m := range modules {
		c, err := moduleGuardSettings(defaults, m)
		if err != nil {
			continue
		}
		out[m.ID] = &ReplicaProfile{Profile: c["profile"], Mode: c["mode"], Caliber: model.CaliberName(m.RecCaliber), Windows: []int{c["fast"], c["medium"], c["slow"]}, Emergency: c["cpu_alarm"] > 0 || c["memory"] == 1 && c["memory_alarm"] > 0, Issue: guardEligibilityIssue(m)}
	}
	return out
}
