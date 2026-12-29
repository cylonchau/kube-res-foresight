package forecastsvc

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/collector"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
	"github.com/cylonchau/kube-res-foresight/pkg/resultcache"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
)

// The resource dashboard reads the use of a module from Prometheus itself, as it is now: one query_range of the PromQL the user wrote in the metric mapping of
// each source, over the window, and every figure, every chart and the verdict are made of those points. Nothing is read from the samples the platform stored
// for the module, and nothing is forecast. The queries that were sent are returned with the figures (LiveQuery), so each can be checked in Grafana.

// LiveQuery is the query sent to Prometheus for one metric of the module, and what came of it.
type LiveQuery struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Group string `json:"group"`
	Level string `json:"level"`
	Unit  string `json:"unit"`
	// Query is the PromQL as it was sent (the mapping rendered for the module), Step the step of the range query, Points how many points it answered: the
	// figures of the metric are made of that many samples.
	Query string `json:"query"`
	// Template is the metric template the source takes its query from; Display is true for a metric that is only shown (it has no weight and no algorithm).
	Template string `json:"template"`
	// Note is a warning about the query that ran all the same (it looks like the wrong one).
	Note    string `json:"note,omitempty"`
	Display bool   `json:"display"`
	// Per says what the query answers: one Pod ("pod") or all the replicas together ("total"), as the module's source says or as the level of the template does.
	Per    string `json:"per"`
	Step   string `json:"step"`
	Points int    `json:"points"`
	// Error says why there are no points; Skipped is true when the time limit of the request was over before the query was sent or answered, Failed when the data source
	// refused it or could not be reached (a query that was answered with no data is neither).
	Error   string `json:"error,omitempty"`
	Skipped bool   `json:"skipped,omitempty"`
	Failed  bool   `json:"failed,omitempty"`
}

// liveRead is what the loader keeps of reading Prometheus.
type liveRead struct {
	queries    []LiveQuery
	datasource CostSource
	repMaxAge  time.Duration
}

// livePriority are the kinds asked first: the ones the page needs at once.
var livePriority = []string{"cpu", "memory", "replicas", "k8s_cpu_requests", "k8s_mem_requests", "k8s_cpu_limits", "k8s_mem_limits"}

// newLiveLoader is a loader that reads Prometheus, for the window [from, to].
func (s *Service) newLiveLoader(ctx context.Context, m *model.ForecastModule, from, to time.Time) *opLoader {
	run := &model.AlgorithmRun{ID: m.ID, AllSources: true, Sources: s.withStandIns(ctx, m.Sources), Namespace: m.Namespace, Workload: m.Workload, Service: m.Service, Container: m.Container}
	return &opLoader{s: s, ctx: ctx, m: m, run: run, from: from, to: to, cache: map[string]*opSeries{}, byKey: map[string]*opSeries{}, live: &liveRead{repMaxAge: costReplicaMaxAge}}
}

// withStandIns lets a Requests or a Limits that was bound under the CPU or the memory usage be read as what its query asks for. A module with no metric of one of the four kinds
// that has a second CPU or memory metric whose query reads resource_requests (or resource_limits) is given that metric as the kind, in this reading only: nothing is changed in the
// module. The first metric of a usage kind is never taken, it is the usage.
func (s *Service) withStandIns(ctx context.Context, sources []*model.MetricSource) []*model.MetricSource {
	run := &model.AlgorithmRun{AllSources: true, Sources: sources}
	out := sources
	taken := map[string]bool{}
	for _, want := range []struct{ kind, usage, word string }{
		{"k8s_cpu_requests", "cpu", "resource_requests"}, {"k8s_cpu_limits", "cpu", "resource_limits"},
		{"k8s_mem_requests", "memory", "resource_requests"}, {"k8s_mem_limits", "memory", "resource_limits"},
	} {
		if run.FirstOfKind(want.kind) != nil {
			continue
		}
		first := run.FirstOfKind(want.usage)
		for _, src := range run.ActiveSources() {
			if src.Kind != want.usage || src == first || taken[src.Key] {
				continue
			}
			mapping, err := s.Mappings.GetByID(ctx, src.MappingID)
			if err != nil || !strings.Contains(strings.ToLower(mapping.Query), want.word) {
				continue
			}
			stand := *src
			stand.Kind, stand.Purpose = want.kind, model.PurposeDisplay
			if len(taken) == 0 {
				out = append([]*model.MetricSource(nil), sources...)
			}
			for i := range out {
				if out[i].Key == src.Key {
					out[i] = &stand
				}
			}
			taken[src.Key] = true
			break
		}
	}
	return out
}

// liveSources are the enabled sources of the module, every one of them (the display ones, the Requests and the Limits, too): the page is made of what the
// module's metric templates are, not of a fixed set. The ones the page needs at once come first, so that when the time limit of the request stops the reading
// it is the least needed that are left out.
func (l *opLoader) liveSources() []*model.MetricSource {
	var out []*model.MetricSource
	seen := map[string]bool{}
	add := func(src *model.MetricSource) {
		if src != nil && l.only != nil && !l.only[src.Kind] {
			return
		}
		if l.guardStep > 0 && src != nil && l.run.FirstOfKind(src.Kind) != src {
			return
		}
		if src != nil && !seen[src.Key] {
			seen[src.Key] = true
			out = append(out, src)
		}
	}
	for _, kind := range livePriority {
		add(l.run.FirstOfKind(kind))
	}
	for _, src := range l.run.ActiveSources() {
		add(src)
	}
	return out
}

// readLive asks Prometheus for every kind of the module, a few at a time and only as long as the time limit of the request allows. A kind that did not answer is
// listed with the reason (or as skipped) and the others are used: the answer is partial, never a 504.
func (l *opLoader) readLive() {
	sources := l.liveSources()
	l.live.queries = make([]LiveQuery, len(sources))
	window := l.to.Sub(l.from)
	budget := l.s.readBudget(l.ctx)
	askCtx, cancel := l.ctx, context.CancelFunc(func() {})
	if budget > 0 {
		reserve := promReserve
		if reserve > budget/4 {
			reserve = budget / 4
		}
		askCtx, cancel = context.WithTimeout(l.ctx, budget-reserve)
	}
	defer cancel()

	type job struct {
		index int
		src   *model.MetricSource
		expr  string
		step  time.Duration
		ds    *model.Datasource
		level string
	}
	raw := make([][]collector.Point, len(sources))
	podLimits := make([][]overprovision.Point, len(sources))
	directLimits := make([]bool, len(sources))
	var jobs []job
	var mu sync.Mutex
	for i, src := range sources {
		kind := src.Kind
		q := &l.live.queries[i]
		*q = LiveQuery{Key: src.Key, Name: src.Name, Kind: kind, Unit: model.MetricKinds[kind]}
		setup, err := l.s.setup(l.ctx, l.run, src.Key)
		if err != nil {
			q.Error = err.Error()
			continue
		}
		q.Template, q.Display = setup.mapping.Name, src.IsDisplay()
		q.Note = nameMismatchNote(setup.mapping.Name, setup.mapping.Query)
		q.Level, q.Unit, q.Group = setup.mapping.Level, setup.mapping.Unit, metricGroup(kind, setup.mapping.Level)
		q.Per = src.PerOf(setup.mapping.Level)
		for _, name := range model.TemplateVariables(setup.mapping.Query) {
			if name == "pod" {
				q.Error = fmt.Sprintf("mapping %q is pod level and cannot be read for a workload", setup.mapping.Name)
			}
		}
		if q.Error != "" {
			continue
		}
		mappingStep := time.Duration(setup.mapping.StepSeconds) * time.Second
		step := l.guardStep
		if step > 0 {
			if mappingStep <= 0 {
				mappingStep = time.Minute
			}
			step = max(mappingStep, step)
		} else {
			step = subqueryStep(mappingStep, window, l.s.targetPercent(l.ctx, timing.PrometheusSubqueryPoints))
		}
		// {{range}} is the step of this query, so each point looks back over the stretch up to the one before it and no stretch is counted twice
		expr, err := collectorRender(setup.mapping, target(l.run), step)
		if err != nil {
			q.Error = err.Error()
			continue
		}
		q.Query, q.Step = strings.TrimSpace(expr), promDuration(step)
		jobs = append(jobs, job{index: i, src: src, expr: q.Query, step: step, ds: setup.ds, level: setup.mapping.Level})
		l.live.datasource = CostSource{ID: setup.ds.ID, Name: setup.ds.Name}
	}

	var wg sync.WaitGroup
	slots := make(chan struct{}, promParallel)
	queriers := map[uint]collector.RangeQuerier{}
	// a read that goes on in the background tells how many of its queries are answered
	resultcache.Expect(l.ctx, progressMetrics, len(jobs))
	for _, j := range jobs {
		select {
		case slots <- struct{}{}:
		case <-askCtx.Done():
			l.live.queries[j.index].Skipped, l.live.queries[j.index].Error = true, promNotReached
			resultcache.Finished(l.ctx)
			continue
		}
		mu.Lock()
		querier := queriers[j.ds.ID]
		if querier == nil {
			var err error
			if querier, err = l.s.querierOf(l.ctx, j.ds); err != nil {
				mu.Unlock()
				<-slots
				l.live.queries[j.index].Error, l.live.queries[j.index].Failed = err.Error(), true
				resultcache.Finished(l.ctx)
				continue
			}
			queriers[j.ds.ID] = querier
		}
		mu.Unlock()
		wg.Add(1)
		go func(j job, querier collector.RangeQuerier) {
			defer wg.Done()
			defer func() { <-slots }()
			defer resultcache.Finished(l.ctx)
			q := &l.live.queries[j.index]
			// the first point is one step after the start: a window of a day at 5 minutes is 288 points, not 289
			points, err := collector.Fetch(askCtx, querier, j.expr, l.from.Add(j.step), l.to, j.step, collector.Options{Attempts: 1, Concurrency: 1})
			if err != nil {
				q.Error, q.Failed = err.Error()+seriesHint(err.Error()), true
				return
			}
			scale := j.src.Scale
			if scale <= 0 {
				scale = 1
			}
			kept := points[:0:0]
			for _, p := range points {
				if math.IsNaN(p.Value) || math.IsInf(p.Value, 0) {
					continue
				}
				kept = append(kept, collector.Point{Time: p.Time, Value: p.Value * scale})
			}
			q.Points = len(kept)
			if len(kept) == 0 {
				q.Error = "Prometheus has no data for it in the window" + grafanaHint(j.expr)
				return
			}
			raw[j.index] = kept
			// Only the dashboard requests short-window Limits. A workload sum
			// can include non-ready Pods, so the ready gauge is not its divisor.
			if l.guardStep > 0 && (j.src.Kind == "k8s_cpu_limits" || j.src.Kind == "k8s_mem_limits") {
				if expr := podLimitQuery(j.expr); expr != "" {
					q.Per = model.PerTotal
					directLimits[j.index] = true
					perPod, e := collector.Fetch(askCtx, querier, expr, l.from.Add(j.step), l.to, j.step, collector.Options{Attempts: 1, Concurrency: 1})
					if e == nil {
						for _, p := range perPod {
							v := p.Value * scale
							if v >= 0 && !math.IsInf(v, 0) {
								podLimits[j.index] = append(podLimits[j.index], overprovision.Point{TS: p.Time.Unix(), V: v})
							}
						}
					}
				}
			}
		}(j, querier)
	}
	wg.Wait()

	// a query the time limit stopped is told as such, not as a failure of its own
	timedOut := askCtx.Err() != nil
	for i := range l.live.queries {
		q := &l.live.queries[i]
		if timedOut && !q.Skipped && q.Points == 0 && q.Error != "" &&
			(strings.Contains(q.Error, "context deadline exceeded") || strings.Contains(q.Error, "context canceled")) {
			q.Skipped, q.Error = true, promNotReached
		}
	}

	// the replicas first: the series of the other metrics are divided or multiplied by them
	for i, src := range sources {
		if src.Kind != "replicas" || len(raw[i]) == 0 || l.run.FirstOfKind("replicas") != src {
			continue
		}
		for _, p := range raw[i] {
			l.reps = append(l.reps, model.MetricSample{TS: p.Time.Unix(), Value: p.Value})
		}
		if age := 2 * l.stepOf(i); age > l.live.repMaxAge {
			l.live.repMaxAge = age
		}
	}
	for i, src := range sources {
		if len(raw[i]) == 0 {
			continue
		}
		points := make([]overprovision.Point, len(raw[i]))
		for k, p := range raw[i] {
			points[k] = overprovision.Point{TS: p.Time.Unix(), V: p.Value}
		}
		step, _ := time.ParseDuration(l.live.queries[i].Step)
		// what the query answers decides how the series is turned into one Pod and into the total
		level := "container"
		if l.live.queries[i].Per == model.PerTotal {
			level = "workload"
		}
		series := l.build(points, level, int(step/time.Second))
		if directLimits[i] {
			// No fallback to the workload sum when the per-Pod read fails.
			series.pod = podLimits[i]
		}
		// Short-window means keep each timestamp's replica count, without the long-period spec estimate.
		if l.guardStep == 0 && (src.IsDisplay() || model.IsDisplayKind(src.Kind)) && l.live.queries[i].Per == model.PerTotal {
			// the Requests and the Limits of a Pod are the same on every Pod of the workload: the total is divided by the Pods it was summed over
			series = l.buildConfig(points, int(step/time.Second), l.live.queries[i].Unit)
		}
		l.byKey[src.Key] = series
		// the figures of a kind are the first source of that kind (the lowest priority number); the others are shown beside it
		if l.run.FirstOfKind(src.Kind) == src {
			l.cache[src.Kind] = series
		}
	}
}

// seriesHint is what is added to a query that answers a series for each Pod or container (95 of them): the platform needs one series, and which way to join
// them depends on what the query is for.
func seriesHint(msg string) string {
	if strings.Contains(msg, "more than one series") || strings.Contains(msg, "series: the mapping has to sum") {
		return " (the query answers a series for each Pod or container: wrap it in sum(...) for all the replicas together, or in avg(...) / max(...) for one Pod, and say in the module which of the two the query returns)"
	}
	return ""
}

// nameMismatchNote says when a template named for the Limits asks for the requests, or the other way round: a figure that is not the one its name says.
func nameMismatchNote(name, query string) string {
	n, q := strings.ToLower(name), strings.ToLower(query)
	switch {
	case strings.Contains(n, "limit") && strings.Contains(q, "resource_requests") && !strings.Contains(q, "resource_limits"):
		return "the template is named for the limits but its query reads resource_requests"
	case strings.Contains(n, "request") && strings.Contains(q, "resource_limits") && !strings.Contains(q, "resource_requests"):
		return "the template is named for the requests but its query reads resource_limits"
	}
	return ""
}

// grafanaVariable is a variable of a Grafana dashboard ($cluster, ${namespace}) that was pasted into a query: Prometheus does not know it, so what it is matched
// against is the text "$cluster" and nothing is found.
var grafanaVariable = regexp.MustCompile(`\$\{?[A-Za-z_][A-Za-z0-9_]*`)

// grafanaHint is what is added to "no data" when the query still has a Grafana variable.
func grafanaHint(expr string) string {
	if v := grafanaVariable.FindString(expr); v != "" {
		return fmt.Sprintf(" (the query still has the Grafana variable %s: Prometheus does not know it, so nothing matches; write the value or remove the matcher, and use {{namespace}} and {{workload}} for the module)", v)
	}
	return ""
}

func (l *opLoader) stepOf(index int) time.Duration {
	d, _ := time.ParseDuration(l.live.queries[index].Step)
	return d
}

// collectorRender renders the mapping of a metric for a target with the {{range}} of the step the query is asked at.
func collectorRender(m *model.MetricMapping, t collector.Target, step time.Duration) (string, error) {
	return collector.Render(m.Query, t.Variables(step))
}

// liveReplicas is the replicas the module has at the end of the window (the newest value of the replicas metric); 0 when Prometheus gave none.
func (l *opLoader) liveReplicas() int {
	if len(l.reps) == 0 {
		return 0
	}
	last := l.reps[len(l.reps)-1]
	if v := last.Value; v >= 1 && !math.IsNaN(v) && l.to.Unix()-last.TS <= int64(l.live.repMaxAge/time.Second) {
		return int(math.Round(v))
	}
	return 0
}

// liveSummary is what the answer says of how the reading went.
func (l *opLoader) liveSummary() (queries []LiveQuery, partial bool, skipped int) {
	queries = append([]LiveQuery{}, l.live.queries...)
	for _, q := range queries {
		if q.Skipped {
			skipped++
		}
	}
	return queries, skipped > 0, skipped
}

// Only rewrite the simple kube-state-metrics aggregate. Custom expressions
// keep their declared scope. Sum containers before averaging the matched Pods.
var summedPodLimits = regexp.MustCompile(`(?i)^sum\s*\(\s*(kube_pod_container_resource_limits\s*\{[^\n]*\})\s*\)$`)

func podLimitQuery(expr string) string {
	match := summedPodLimits.FindStringSubmatch(strings.TrimSpace(expr))
	if match == nil || strings.Count(match[1], "}") > 1 {
		return ""
	}
	return "avg(sum by (namespace,pod) (" + match[1] + "))"
}
