package forecastsvc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sync"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/decision"
	"github.com/cylonchau/kube-res-foresight/pkg/model"

	"github.com/cylonchau/kube-res-foresight/pkg/timing"
)

// ReplicaGuard is evidence for one closed sampling slot. CPU uses cores, memory bytes.
// No percentile, Pod request or limit is rewritten by this calculation.
type ReplicaGuard struct {
	Period        string               `json:"period"`
	Baseline      []GuardBasis         `json:"baseline,omitempty"`
	Published     int                  `json:"published,omitempty"`
	Version       int                  `json:"version,omitempty"`
	At            int64                `json:"at"`
	Until         int64                `json:"until"`
	ModuleVersion int64                `json:"module_version"`
	Settings      timing.GuardSettings `json:"settings"`
	Current       int                  `json:"current"`
	Ready         int                  `json:"ready"`
	Spec          *PodSpec             `json:"spec,omitempty"`
	Windows       []GuardWindow        `json:"windows"`
	Short         int                  `json:"short"`
	Emergency     int                  `json:"emergency"`
	Hold          bool                 `json:"hold"`
	Recovering    bool                 `json:"recovering"`
	StableSince   int64                `json:"stable_since,omitempty"`
	Issue         string               `json:"issue,omitempty"`
	Base          int                  `json:"base"`
	Target        int                  `json:"target"`
	Caliber       string               `json:"caliber"`
	RuleAt        int64                `json:"rule_at"`
}
type GuardBasis struct {
	Raw            float64 `json:"raw"`
	SustainMinutes int     `json:"sustain_minutes,omitempty"`
	Resource       string  `json:"resource"`
	Name           string  `json:"name"`
	Usage          float64 `json:"usage"`
	Request        float64 `json:"request"`
	Target         float64 `json:"target"`
	Need           int     `json:"need"`
}
type GuardWindow struct {
	Resource  string  `json:"resource"`
	Minutes   int     `json:"minutes"` // zero means consecutive points
	Step      int     `json:"step"`
	Points    int     `json:"points"`
	Last      int64   `json:"last"`
	Usage     float64 `json:"usage"`
	Request   float64 `json:"request"`
	Target    int     `json:"target"`
	Threshold float64 `json:"threshold,omitempty"`
	Need      int     `json:"need"`
	Confirmed int     `json:"confirmed"`
	Recent    []int   `json:"recent,omitempty"`
	Issue     string  `json:"issue,omitempty"`
}

func (g *ReplicaGuard) bind(m *model.ForecastModule, rule *model.RuleDecision) {
	g.Caliber = model.CaliberName(m.RecCaliber)
	g.Base, g.Target, g.RuleAt = 0, 0, 0
	g.Baseline = nil
	g.Period = ""
	if rule == nil || !rule.Certain || !rule.ReplicasSet || rule.RecommendedReplicas <= 0 {
		return
	}
	g.Period = rule.Period
	var calc ReplicaCalc
	if json.Unmarshal([]byte(rule.ReplicasPlan), &calc) == nil && calc.Plan != nil {
		for _, resource := range calc.Plan.Resources {
			for _, part := range resource.Parts {
				if part.Counted {
					g.Baseline = append(g.Baseline, GuardBasis{Resource: resource.Resource, Name: part.Name, Raw: part.Raw, SustainMinutes: calc.SustainMinutes, Usage: part.Total, Request: resource.Request, Target: part.Target * 100, Need: guardNeed(part.Total, resource.Request*part.Target)})
				}
			}
		}
	}
	g.RuleAt = rule.CheckedAt.Unix()
	g.Base = rule.RecommendedReplicas
	g.Target = g.Demand()
	if g.Hold {
		g.Target = max(g.Target, g.Current)
	}
	if m.MaxReplicas > 0 {
		g.Target = min(g.Target, m.MaxReplicas)
	}
	g.Target = max(g.Target, m.MinReplicas)
}

// Demand excludes the sampled scale-in floor. The operator enforces the
// module bounds and the hold against the live desired count.
func (g *ReplicaGuard) Demand() int {
	return max(g.Base, g.Short, g.Emergency)
}

func guardNeed(value, capacity float64) int {
	n := math.Ceil(value/capacity - 1e-9)
	if capacity <= 0 || math.IsNaN(n) || math.IsInf(n, 0) || n > math.MaxInt32 || n < 0 {
		return 0
	}
	return max(1, int(n))
}

func (g *ReplicaGuard) measure(resource string, minutes int, series *opSeries, prev *ReplicaGuard) GuardWindow {
	c := g.Settings
	w := GuardWindow{Resource: resource, Minutes: minutes, Target: c[resource+"_target"]}
	req, limit := g.Spec.CPURequest, g.Spec.CPULimit
	if resource == "memory" {
		req, limit = g.Spec.MemoryRequest, g.Spec.MemoryLimit
	}
	w.Request = req
	if req <= 0 {
		w.Issue = "request"
		return w
	}
	if series == nil || len(series.total) == 0 {
		w.Issue = "missing"
		return w
	}
	w.Step = series.step
	if w.Step <= 0 || w.Step > c["step"] {
		w.Issue = "coarse"
		return w
	}
	size := minutes * 60 / w.Step
	if minutes == 0 {
		size = c["points"]
	}
	if size < 2 {
		w.Issue = "coarse"
		return w
	}
	// Count only distinct, aligned, finite observations in (start,end]. No filling.
	start := g.At - int64(size*w.Step)
	var lowest float64
	w.Usage, lowest, w.Points, w.Last = windowStats(series.total, start, g.At, w.Step)
	if w.Last != g.At || w.Points*100 < size*c["coverage"] || minutes == 0 && w.Points != size {
		w.Issue = "coverage"
		return w
	}
	if minutes == 0 {
		w.Usage = lowest
		basis := req
		if resource == "memory" {
			basis = limit
		}
		if basis <= 0 {
			w.Issue = "limit"
			return w
		}
		w.Threshold = float64(g.Current) * basis * float64(c[resource+"_alarm"]) / 100
		if lowest < w.Threshold {
			return w
		}
	}
	w.Need = guardNeed(w.Usage, req*float64(w.Target)/100)
	if w.Need == 0 {
		w.Issue = "invalid"
		return w
	}
	if minutes == 0 {
		if resource == "memory" {
			w.Need = max(w.Need, guardNeed(w.Usage, limit*float64(c["memory_alarm"])/100))
		}
		if w.Need > g.Current {
			w.Confirmed = w.Need
		}
		return w
	}
	if w.Need <= g.Current {
		// A valid window is an immediate scale-in floor. Only raising the
		// replica count needs consecutive observations.
		w.Confirmed = w.Need
		return w
	}
	if prev != nil {
		for _, last := range prev.Windows {
			if last.Resource == resource && last.Minutes == minutes && last.Last < w.Last && last.Step == w.Step {
				w.Recent = append(w.Recent, last.Recent...)
			}
		}
	}
	w.Recent = append(w.Recent, w.Need)
	if len(w.Recent) >= c["confirm"] {
		w.Recent = w.Recent[len(w.Recent)-c["confirm"]:]
		w.Confirmed = w.Need
		for _, n := range w.Recent {
			w.Confirmed = min(w.Confirmed, n)
		}
	}
	return w
}

func evaluateGuard(m *model.ForecastModule, c timing.GuardSettings, at int64, w WorkloadReplicas, series map[string]*opSeries, prev *ReplicaGuard) *ReplicaGuard {
	g := &ReplicaGuard{At: at, Until: at + 120, Settings: c, ModuleVersion: m.UpdatedAt.UnixNano(), Current: w.Desired, Ready: w.Ready, Spec: w.Spec}
	if prev != nil && (prev.ModuleVersion != g.ModuleVersion || !reflect.DeepEqual(prev.Settings, c)) {
		prev = nil
	}
	if prev != nil {
		g.Recovering = prev.Recovering
		if prev.At >= at || at-prev.At > 90 || prev.Current != w.Desired || !reflect.DeepEqual(prev.Spec, w.Spec) {
			prev = nil
		}
	}
	switch {
	case !c.ValidWindows():
		g.Issue = "config"
	case !w.OK || w.Spec == nil || w.Desired <= 0:
		g.Issue = "inventory"
	case w.Rolling || w.Ready != w.Desired || w.Abnormal > 0:
		g.Issue = "rolling"
	}
	if g.Issue != "" {
		g.Hold = true
		return g
	}
	for _, r := range []string{"cpu", "memory"} {
		if r == "memory" && c["memory"] == 0 {
			continue
		}
		var windows []int
		if c["short"] == 1 {
			windows = []int{c["fast"], c["medium"], c["slow"]}
		}
		if c[r+"_alarm"] > 0 {
			windows = append(windows, 0)
		}
		for _, minutes := range windows {
			row := g.measure(r, minutes, series[r], prev)
			g.Windows = append(g.Windows, row)
			if row.Issue != "" || row.Need >= g.Current || minutes == 0 && row.Need > 0 {
				g.Hold = true
			}
			if minutes == 0 {
				g.Emergency = max(g.Emergency, row.Confirmed)
			} else {
				g.Short = max(g.Short, row.Confirmed)
			}
		}
	}
	if len(g.Windows) == 0 {
		g.Issue = "config"
		g.Hold = true
	}
	if c["stable"] == 0 {
		g.Recovering = false
		return g
	}
	if max(g.Short, g.Emergency) > g.Current {
		g.Recovering = true
	}
	if g.Recovering && !g.Hold {
		g.StableSince = at
		if prev != nil && prev.StableSince > 0 {
			g.StableSince = prev.StableSince
		}
		if at-g.StableSince < int64(c["stable"]*60) {
			g.Hold = true
		} else {
			g.Recovering = false
			g.StableSince = 0
		}
	}
	return g
}

func eligibleGuard(m *model.ForecastModule) bool {
	return guardEligibilityIssue(m) == ""
}

func (s *Service) guardConfig(ctx context.Context, m *model.ForecastModule) (timing.GuardSettings, error) {
	if !eligibleGuard(m) {
		return nil, nil
	}
	c, err := s.Config.GuardSettings(ctx)
	if err != nil {
		return nil, err
	}
	return moduleGuardSettings(c, m)
}

func (s *Service) latestGuard(ctx context.Context, m *model.ForecastModule, c timing.GuardSettings) (*ReplicaGuard, error) {
	if c["mode"] == 0 {
		return nil, nil
	}
	raw, err := s.Rules.GuardLatest(ctx, m.ID)
	if err != nil || raw == "" {
		return nil, err
	}
	var g ReplicaGuard
	if err = json.Unmarshal([]byte(raw), &g); err != nil {
		return nil, err
	}
	if g.ModuleVersion != m.UpdatedAt.UnixNano() || !reflect.DeepEqual(c, g.Settings) {
		return nil, nil
	}
	return &g, nil
}

func (s *Service) sampleGuard(ctx context.Context, m *model.ForecastModule, c timing.GuardSettings) error {
	now := s.now().UTC()
	at := now.Truncate(time.Minute)
	prev, err := s.latestGuard(ctx, m, c)
	if err != nil {
		return err
	}
	if prev != nil && prev.At >= at.Unix() {
		return nil
	}
	g, err := s.readGuard(ctx, m, c, now, prev)
	if err != nil {
		return err
	}
	saved, err := s.Rules.GuardSave(ctx, &model.ReplicaGuardSample{ModuleID: m.ID, At: at, Evidence: marshal(g)})
	if err != nil || !saved || c["mode"] != 2 || m.Mode == model.ModeObserve || g.Base == 0 {
		return err
	}
	_, _, err = s.Recommend(ctx, m.ID)
	return err
}

// SampleReplicaGuards runs independently of the long-window job. An unavailable module never blocks the other workers.
func (s *Service) SampleReplicaGuards(ctx context.Context) error {
	defaults, err := s.Config.GuardSettings(ctx)
	if err != nil {
		return err
	}
	modules, err := s.Modules.ListEnabled(ctx)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failures []error
	slots := make(chan struct{}, ruleParallel)
	for _, m := range modules {
		if !eligibleGuard(m) {
			continue
		}
		c, err := moduleGuardSettings(defaults, m)
		if err != nil {
			mu.Lock()
			failures = append(failures, err)
			mu.Unlock()
			continue
		}
		if c["mode"] == 0 {
			continue
		}
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			wg.Wait()
			return ctx.Err()
		}
		wg.Add(1)
		go func(m *model.ForecastModule, c timing.GuardSettings) {
			defer wg.Done()
			defer func() { <-slots }()
			work, cancel := context.WithTimeout(ctx, adviceModuleTimeout)
			defer cancel()
			if err := s.sampleGuard(work, m, c); err != nil {
				mu.Lock()
				failures = append(failures, fmt.Errorf("module %d: %w", m.ID, err))
				mu.Unlock()
			}
		}(m, c)
	}
	wg.Wait()
	return errors.Join(append(failures, s.Rules.GuardPrune(ctx, s.now().Add(-time.Duration(s.targetPercent(ctx, timing.RecHistoryDays))*24*time.Hour)))...)
}

// guardView always describes the module period, independently of the dashboard range.
func (s *Service) guardView(ctx context.Context, m *model.ForecastModule) *ReplicaGuard {
	c, err := s.guardConfig(ctx, m)
	if err != nil || c["mode"] == 0 {
		return nil
	}
	g, _ := s.guardEvidence(ctx, m, c)
	return g
}

// GuardDeadline is shared with the operator API. A changed profile, an old
// module revision or an expired cycle must not appear as an actionable target.
func GuardDeadline(m *model.ForecastModule, c timing.GuardSettings, g *ReplicaGuard, now, until time.Time) (time.Time, string) {
	if c["mode"] != 2 && (g == nil || g.Settings["mode"] != 2) {
		return until, ""
	}
	if !m.FollowsRule() || g == nil || c["mode"] != 2 || !reflect.DeepEqual(g.Settings, c) || g.ModuleVersion != m.UpdatedAt.UnixNano() || g.Base < 1 || g.RuleAt <= 0 {
		return time.Time{}, "waiting for a recommendation under the current replica protection settings"
	}
	deadline := time.Unix(g.Until, 0).UTC()
	if end := time.Unix(g.RuleAt, 0).UTC().Add(RuleMaxAge); end.Before(deadline) {
		deadline = end
	}
	if !now.Before(deadline) || g.At > now.Unix() {
		return time.Time{}, "replica protection evidence expired"
	}
	if deadline.Before(until) {
		until = deadline
	}
	return until, ""
}

// PublishedSpec is what the platform snapshot permits the operator to request.
// An unset field means preserve the workload. It is not an execution receipt.
type PublishedSpec struct {
	CPU         int64 `json:"cpu_milli,omitempty"`
	Memory      int64 `json:"memory_bytes,omitempty"`
	CPULimit    int64 `json:"cpu_limit_milli,omitempty"`
	MemoryLimit int64 `json:"memory_limit_bytes,omitempty"`
}

// ManagedLimit computes only limits explicitly managed by module policy.
func ManagedLimit(request int64, ratio float64) int64 {
	if request <= 0 || ratio <= 0 {
		return 0
	}
	return int64(math.Ceil(float64(request) * ratio))
}

// SnapshotSpec projects only fields which satisfy the current module bounds.
func SnapshotSpec(m *model.ForecastModule, rec *model.Recommendation) PublishedSpec {
	var spec PublishedSpec
	if rec.CPUSet && rec.CPUMilli >= 1 && m.BoundCPUMilli(rec.CPUMilli) == rec.CPUMilli {
		spec.CPU = rec.CPUMilli
		spec.CPULimit = ManagedLimit(spec.CPU, m.LimitCPURatio)
	}
	if rec.MemorySet && rec.MemoryBytes >= 1 && m.BoundMemoryBytes(rec.MemoryBytes) == rec.MemoryBytes {
		spec.Memory = rec.MemoryBytes
		spec.MemoryLimit = ManagedLimit(spec.Memory, m.LimitMemoryRatio)
	}
	return spec
}

func (s *Service) guardEvidence(ctx context.Context, m *model.ForecastModule, c timing.GuardSettings) (*ReplicaGuard, *PublishedSpec) {
	now := s.now()
	g, _ := s.latestGuard(ctx, m, c)
	switch {
	case c["mode"] == 0:
		g = &ReplicaGuard{Settings: c, Issue: "offState"}
	case g == nil || g.At > now.Unix():
		g = &ReplicaGuard{Settings: c, Issue: "waiting"}
	case now.Unix() >= g.Until:
		g.Issue = "expired"
	}
	g.bind(m, s.RuleStatusOf(ctx, m).Row)
	if g.At == 0 || g.Issue == "expired" {
		g.Target = 0
	}
	last, err := s.Predictions.LatestRecommendation(ctx, m.ID)
	if err != nil || last == nil || last.Advisory || !last.ReplicasSet || last.Replicas < 1 || last.Replicas < m.MinReplicas || (m.MaxReplicas > 0 && last.Replicas > m.MaxReplicas) || !now.Before(last.ValidUntil) || last.DecisionMode != model.DecisionModeRule {
		return g, nil
	}
	var detail RecommendDetail
	if json.Unmarshal([]byte(last.Detail), &detail) != nil {
		return g, nil
	}
	if _, why := GuardDeadline(m, c, detail.Guard, now, last.ValidUntil); why != "" {
		return g, nil
	}
	if c["mode"] == 2 {
		g = detail.Guard
	}
	g.Published, g.Version = last.Replicas, last.Version
	spec := SnapshotSpec(m, last)
	return g, &spec
}

// mergeGuard runs before period bounds and oneWayAtATime. No new evidence can authorize an uncertain rule.
func (s *Service) mergeGuard(ctx context.Context, m *model.ForecastModule, rule *model.RuleDecision, field *decision.Field, now time.Time) (*ReplicaGuard, error) {
	if rule == nil || !rule.Certain || !field.Set || field.Source != decision.SourceRule || !eligibleGuard(m) {
		return nil, nil
	}
	c, err := s.guardConfig(ctx, m)
	if err != nil || c["mode"] == 0 {
		return nil, err
	}
	g, err := s.latestGuard(ctx, m, c)
	if err != nil {
		return nil, err
	}
	w := s.workloadReplicas(ctx, m, now)
	if g == nil || now.Unix() >= g.Until || g.At > now.Unix() || !w.OK || w.Desired != g.Current || w.Ready != g.Ready || w.Rolling || !reflect.DeepEqual(w.Spec, g.Spec) {
		g = &ReplicaGuard{Settings: c, ModuleVersion: m.UpdatedAt.UnixNano(), At: now.Unix(), Until: now.Unix() + 60, Current: w.Desired, Ready: w.Ready, Hold: true, Issue: "waiting"}
	}
	g.bind(m, rule)
	if c["mode"] == 2 {
		field.Value = int64(g.Target)
		field.Reason += fmt.Sprintf("; replica guard: baseline %d, short %d, emergency %d, target %d, hold scale-in %t", g.Base, g.Short, g.Emergency, g.Target, g.Hold)
	}
	return g, nil
}

// readGuard is shared by the scheduled sampler and the explicit read-only analysis.
// It never persists a slot or publishes a recommendation.
func (s *Service) readGuard(ctx context.Context, m *model.ForecastModule, c timing.GuardSettings, now time.Time, prev *ReplicaGuard) (*ReplicaGuard, error) {
	at := now.UTC().Truncate(time.Minute)
	w := s.workloadReplicas(ctx, m, now)
	var series map[string]*opSeries
	if c.ValidWindows() && w.OK && w.Spec != nil && !w.Rolling && w.Desired == w.Ready {
		l := s.newLiveLoader(ctx, m, at.Add(-time.Duration(c["slow"])*time.Minute), at)
		l.guardStep = time.Duration(c["step"]) * time.Second
		l.only = map[string]bool{"cpu": true, "memory": c["memory"] == 1, "replicas": true}
		l.readLive()
		series = l.cache
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	g := evaluateGuard(m, c, at.Unix(), w, series, prev)
	g.bind(m, s.RuleStatusOf(ctx, m).Row)

	return g, nil
}

type ReplicaAnalysis struct {
	PublishedSpec *PublishedSpec          `json:"published_spec,omitempty"`
	Guard         *ReplicaGuard           `json:"guard,omitempty"`
	Mode          int                     `json:"mode"`
	Issue         string                  `json:"issue,omitempty"`
	Preview       bool                    `json:"preview"`
	Execution     *model.ScalingExecution `json:"execution,omitempty"`
}

func (s *Service) ReplicaAnalysis(ctx context.Context, id uint, preview bool) (*ReplicaAnalysis, error) {
	m, err := s.Modules.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	defaults, err := s.Config.GuardSettings(ctx)
	if err != nil {
		return nil, err
	}
	c, err := moduleGuardSettings(defaults, m)
	if err != nil {
		return nil, err
	}
	out := &ReplicaAnalysis{Issue: guardEligibilityIssue(m)}
	if out.Issue != "" {
		out.Guard = &ReplicaGuard{Settings: c, Issue: out.Issue, Caliber: model.CaliberName(m.RecCaliber)}
		return out, nil
	}
	out.Mode = c["mode"]
	if preview && c["profile"] != timing.GuardHistory {
		// No confirmation history is advanced or borrowed by a manual preview.
		c["mode"] = 1
		work, cancel := context.WithTimeout(ctx, adviceModuleTimeout)
		defer cancel()
		out.Guard, err = s.readGuard(work, m, c, s.now(), nil)
		out.Preview = true
		return out, err
	}
	out.Guard, out.PublishedSpec = s.guardEvidence(ctx, m, c)
	g := out.Guard
	if g.Version > 0 {
		actions, err := s.Rules.ExecutionsFor(ctx, id, []int{g.Version}, 1)
		if err != nil {
			return nil, err
		}
		if len(actions) > 0 {
			out.Execution = actions[0]
		}
	}
	return out, nil
}

func guardEligibilityIssue(m *model.ForecastModule) string {
	switch {
	case !m.FollowsRule():
		return "otherStrategy"
	case !m.HasReplicas():
		return "noReplicas"
	case !m.Enabled:
		return "disabledModule"
	case m.Bypass:
		return "bypassModule"
	}
	return ""
}

func moduleGuardSettings(defaults timing.GuardSettings, m *model.ForecastModule) (timing.GuardSettings, error) {
	c := timing.GuardSettings{}
	for k, v := range defaults {
		c[k] = v
	}
	if err := c.Override(m.RecProtection); err != nil {
		return nil, err
	}
	return c.Effective(), nil
}

// HoldCause is retained with the execution so that later guard samples
// cannot change the explanation of an earlier hold.
func (g *ReplicaGuard) HoldCause() string {
	if !g.Hold {
		return ""
	}
	if g.Issue != "" {
		return g.Issue
	}
	var short, alarm bool
	issue := ""
	for _, w := range g.Windows {
		if w.Issue != "" {
			if issue == "" {
				issue = w.Issue
			}
			continue
		}
		if w.Minutes == 0 && w.Need > 0 {
			alarm = true
		}
		if w.Minutes > 0 && g.Current > 0 && w.Need >= g.Current {
			short = true
		}
	}
	switch {
	case alarm && short:
		return "both"
	case alarm:
		return "emergency"
	case short:
		return "short"
	case issue != "":
		return issue
	case g.StableSince > 0:
		return "stable"
	}
	return ""
}
