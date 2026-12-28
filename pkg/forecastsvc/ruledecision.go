package forecastsvc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/decision"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
)

// The fixed formula is the second source of a decision (the first is the forecasts of the algorithms). It is the analysis of the resource dashboard: from the P90, P95 and P99 of the
// real use over the period of the recommendation it works out the replicas the module needs and the CPU and memory a Pod should request. Nothing is forecast. A calculation is stored
// (model.RuleDecision); a module that follows the rule takes the newest certain one as its replicas and Pod spec, and then everything else works as it does for the forecasts: the bounds,
// the periods, the triggers, the pace of the operator, and what the mode of the module allows.

// NoModeReason is why nothing acts on the recommendation of a module with no way of deciding on.
const NoModeReason = "no decision mode is on: the forecast, the recommendation mode and the strategies are all off"

const (
	// RuleMaxAge is how old the calculation a module follows may be: older, the module does not follow it (the figures may not be the use of now).
	RuleMaxAge = 30 * time.Minute
	// ruleReferenceEvery is how often the calculation is made for a module that does not follow it (to show next to the forecasts, not to decide with).
	ruleReferenceEvery = 6 * time.Hour
	// ruleRetention is how long the calculations are kept.
	ruleRetention = 14 * 24 * time.Hour
	ruleParallel  = 4
)

// ruleRowOf is the calculation of a module out of its analysis, as the dashboard shows it. It is pure.
func ruleRowOf(m *model.ForecastModule, d *DetailOverprovision, at time.Time) *model.RuleDecision {
	row := &model.RuleDecision{CreatedAt: at, CheckedAt: at, ModuleID: m.ID, Mode: m.Mode}
	if d == nil || d.ModuleOverprovision == nil {
		row.Caution = "no analysis"
		return row
	}
	advice := adviceOf(d)
	rec := d.Recommend
	if rec == nil && len(d.Windows) > 0 {
		rec = d.Windows[0]
	}
	if rec == nil {
		row.Caution = "no analysis"
		return row
	}
	row.Period, row.Partial, row.Caliber = rec.Label, d.Partial, m.RecCaliber
	var formulas []string
	steps := map[string][]overprovision.Candidate{}
	certain, read, used := true, false, false
	// provisional: a resource whose figure rests on less of the window than the platform asks for, only because the module asked for less (see overprovision.Result.Provisional)
	provisional, share, accepted := false, 0.0, 0.0
	resource := func(r *overprovision.Result, a *AdviceResource) (set bool, current, recommended, limit int64, p90, p95, p99 float64, status string) {
		if r == nil || a == nil {
			return
		}
		read = true
		used = used || r.Usage.Points > 0
		// A calculation can be acted on when the use gave a figure at the basis of the module. A resource whose Requests are not known has no verdict (over or under), and its
		// figure is worked out of the use all the same; a window shorter than the platform's is the module's own choice.
		suggested, suggestedLimit, formula := atCaliber(r, m.RecCaliber)
		for _, candidate := range r.Candidates {
			if m.RecCaliber == "" || candidate.Name == m.RecCaliber {
				steps[r.Resource] = append(steps[r.Resource], candidate)
			}
		}
		if suggested > 0 && r.Provisional {
			// too little of the window to lower anything on: the figure may be raised, never lowered below what runs now
			provisional, share, accepted = true, r.Coverage, r.CoverageNeeded
			suggested = math.Max(suggested, r.Request)
			if suggestedLimit > 0 {
				suggestedLimit = math.Max(suggestedLimit, r.Limit)
			}
			formula += " (provisional: held at or above what runs now)"
		}
		if formula != "" {
			formulas = append(formulas, r.Resource+": "+formula)
		}
		if suggested <= 0 {
			certain = false
			if row.Caution == "" {
				switch {
				case r.Usage.Points == 0:
					row.Caution = r.Resource + ": no usage data over the window"
				case r.Suggested <= 0:
					row.Caution = fmt.Sprintf("%s: not enough data over the window yet (%.0f%% of it has data, %.0f%% is needed)", r.Resource, r.Coverage*100, r.CoverageNeeded*100)
				default:
					row.Caution = r.Resource + ": there is no figure for " + m.RecCaliber + " (its share of the Requests is not set)"
				}
			}
		}
		scale := 1000.0
		if r.Resource == overprovision.Memory {
			scale = 1
		}
		// the percentiles kept are the ones the formula is worked out of: of the use held for the sustain window when one is set, so the figures and the formulas agree
		held := r.Usage
		if r.Sustained != nil {
			held = *r.Sustained
		}
		figure, limitFigure := int64(math.Round(suggested*scale)), int64(math.Round(suggestedLimit*scale))
		if figure > 0 {
			// the figure is held to the effective floor and the cap of the module, as a recommendation of the forecast mode is: what the dashboard works out from the use is not below
			// what the Pod needs to start with, and what is given to the Pods is what is recorded here
			bounded, note := boundedFigure(m, r.Resource, figure)
			if note != "" {
				formulas = append(formulas, r.Resource+": "+note)
			}
			figure = bounded
			if limitFigure > 0 && limitFigure < figure {
				limitFigure = figure // a Limits below the Requests is not a Pod spec
			}
		}
		return suggested > 0, int64(math.Round(r.Request * scale)), figure, limitFigure,
			held.P90, held.P95, held.P99, string(r.Status)
	}
	row.CPUSet, row.CPUCurrentMilli, row.CPURecommendedMilli, row.CPULimitMilli, row.CPUP90, row.CPUP95, row.CPUP99, row.CPUStatus = resource(rec.CPU, advice.CPU)
	row.MemorySet, row.MemoryCurrentBytes, row.MemoryRecommendedBytes, row.MemoryLimitBytes, row.MemoryP90, row.MemoryP95, row.MemoryP99, row.MemoryStatus = resource(rec.Memory, advice.Memory)
	if rec.GPU != nil {
		row.GPUP90, row.GPUP95, row.GPUP99 = rec.GPU.P90, rec.GPU.P95, rec.GPU.P99
	}
	if rec.CPU != nil {
		row.Confidence = string(rec.CPU.Confidence)
	} else if rec.Memory != nil {
		row.Confidence = string(rec.Memory.Confidence)
	}
	var reasons []string
	for _, r := range []*overprovision.Result{rec.CPU, rec.Memory} {
		if r != nil {
			reasons = append(reasons, r.Reasons...)
		}
	}
	plan := rec.ReplicaPlan
	if plan != nil && m.RecCaliber != "" {
		plan = plan.ByCaliber[m.RecCaliber]
	}
	if plan != nil && plan.Needed > 0 {
		row.ReplicasSet = true
		row.CurrentReplicas, row.RecommendedReplicas, row.ReplicasDelta = plan.Current, plan.Needed, plan.Needed-plan.Current
		if plan.Current == 0 {
			row.ReplicasDelta = 0 // the workload's replicas are not known: there is no difference to speak of
		}
		row.Direction, row.Binding, row.ThisRound = plan.Direction, plan.Binding, plan.ThisRound
		if provisional && plan.Current > 0 && plan.Needed < plan.Current {
			// the same hold for the replicas: a count made of too little history is not fewer than the one that runs
			row.RecommendedReplicas, row.ReplicasDelta, row.Direction, row.ThisRound = plan.Current, 0, overprovision.ScaleSame, plan.Current
		}
		row.ReplicasFormula = clip(plan.Formula, 600)
		row.ReplicasPlan = replicaCalcOf(m, d.Params, plan, provisional)
		reasons = append(reasons, plan.Reasons...)
	}
	if !read {
		certain = false
		if row.Caution == "" {
			row.Caution = "no analysis"
		}
	}
	row.NoData = !used
	if provisional && certain && row.Caution == "" {
		row.Caution = fmt.Sprintf("provisional: %.0f%% of the window has data, %.0f%% accepted here, more is asked: raised, never lowered", share*100, accepted*100)
	}
	// a metric the formula is made of that was not answered in time leaves the figures short; one that only shows something else does not
	if late := unanswered(d); len(late) > 0 {
		certain = false
		row.Caution = "partial: not answered in time: " + strings.Join(late, ", ")
	}
	row.Certain = certain
	row.Reasons = clip(overprovision.JoinReasons(reasons), 400)
	if len(steps) > 0 {
		if data, err := json.Marshal(steps); err == nil {
			row.ResourceSteps = string(data)
		}
	}
	row.Formula = clip(strings.Join(formulas, "\n"), 1200)
	return row
}

// ReplicaCalc is the calculation of the replicas of a result of the fixed formula as the explanation of a decision shows it: the plan of the percentile the module is set to (the three together
// for MAX), and what else held the count (the tolerance of a scale-in, the cooldowns of the module). Nothing in it is decided here; it is what was used.
type ReplicaCalc struct {
	SustainMinutes int                        `json:"sustain_minutes,omitempty"`
	Plan           *overprovision.ReplicaPlan `json:"plan"`
	// Caliber is the percentile the count rests on: P90, P95, P99, or MAX (the largest of the three).
	Caliber             string  `json:"caliber"`
	Tolerance           float64 `json:"tolerance"`
	CooldownUpSeconds   int     `json:"cooldown_up_seconds"`
	CooldownDownSeconds int     `json:"cooldown_down_seconds"`
	// Provisional says the count was held at the one that runs because the history is shorter than the platform asks for.
	Provisional bool `json:"provisional,omitempty"`
}

// replicaCalcOf is the JSON of the calculation of the replicas (see ReplicaCalc).
func replicaCalcOf(m *model.ForecastModule, p overprovision.Params, plan *overprovision.ReplicaPlan, provisional bool) string {
	own := *plan
	own.ByCaliber = nil
	if provisional && plan.Needed < plan.Current {
		holdReplicaPlan(&own)
	}
	out, err := json.Marshal(ReplicaCalc{SustainMinutes: p.SustainMinutes, Plan: &own, Caliber: basisName(m.RecCaliber), Tolerance: p.ScaleInTolerance,
		CooldownUpSeconds: m.ScaleUpCooldownSeconds, CooldownDownSeconds: m.ScaleDownCooldownSeconds, Provisional: provisional && plan.Needed < plan.Current})
	if err != nil {
		return ""
	}
	return string(out)
}

// boundedFigure holds a recommended Requests (millicores of CPU, bytes of memory) to the effective floor and the cap of the module (see model.ForecastModule.BoundCPUMilli) and says what
// it did in words, nothing when the figure stands as it was.
func boundedFigure(m *model.ForecastModule, resource string, figure int64) (int64, string) {
	var bound, floor, cap int64
	var set, floorSet int64
	var factor float64
	var text func(int64) string
	if resource == overprovision.Memory {
		bound, floor, cap, set, factor = m.BoundMemoryBytes(figure), m.FloorMemoryBytes(), m.MaxMemoryBytes, m.MinMemoryBytes, m.FloorMemoryFactor
		text = decision.MemoryText
	} else {
		bound, floor, cap, set, factor = m.BoundCPUMilli(figure), m.FloorCPUMilli(), m.MaxCPUMilli, m.MinCPUMilli, m.FloorCPUFactor
		text = func(v int64) string { return fmt.Sprintf("%dm", v) }
	}
	floorSet = set
	switch {
	case bound == figure:
		return figure, ""
	case bound > figure:
		if factor > 0 && factor != 1 {
			return bound, fmt.Sprintf("recommended %s, raised to the effective floor %s (the floor set %s x coefficient %g)", text(figure), text(floor), text(floorSet), factor)
		}
		return bound, fmt.Sprintf("recommended %s, raised to the floor %s", text(figure), text(floor))
	default:
		return bound, fmt.Sprintf("recommended %s, cut to the cap %s", text(figure), text(cap))
	}
}

// atCaliber is the Requests and the Limits of a resource at the basis of the module, with the formula that gave them: MAX ("") is the recommendation of the analysis itself, which takes the
// largest need of P90, P95 and P99 and then holds it to the Requests that run (never raised for an over-provisioned resource, never lowered for one that is short); a percentile alone is what
// that percentile asks for, held to the floors of an OOM kill and of throttling only.
func atCaliber(r *overprovision.Result, caliber string) (suggested, limit float64, formula string) {
	if caliber == "" {
		if r.Formula == "" {
			return r.Suggested, r.SuggestedLimit, ""
		}
		return r.Suggested, r.SuggestedLimit, "MAX: " + r.Formula
	}
	for _, c := range r.Candidates {
		if c.Name != caliber || r.Suggested <= 0 {
			continue
		}
		value := func(v float64) string {
			if r.Resource == overprovision.Memory {
				return fmt.Sprintf("%.0f MiB", v/(1<<20))
			}
			return fmt.Sprintf("%.3f cores", v)
		}
		formula = fmt.Sprintf("%s: use %s / target %.0f%% = need %s; Requests %s, Limits %s", c.Name, value(c.Use), c.Target*100, value(c.Needed), value(c.Suggested), value(c.SuggestedLimit))
		return c.Suggested, c.SuggestedLimit, formula
	}
	return 0, 0, ""
}

// Why a module of the recommendation mode has no figures it may act on. Stale, unreadable and no data are faults, and degrade the module; pending and uncertain are the ordinary
// course of the mode (a first calculation on its way, a history still too short) and do not.
const (
	RulePending    = model.AdvisoryPending
	RuleUncertain  = model.AdvisoryUncertain
	RuleNoData     = "no_data"
	RuleStale      = "stale"
	RuleUnreadable = "unreadable"
)

// RuleStatus is where the calculation of a module of the recommendation mode stands: the calculation that may be shown (nil when there is none that is recent), the kind
// ("" when it may be acted on) and the sentence.
type RuleStatus struct {
	Row  *model.RuleDecision
	Kind string
	Why  string
}

// Fault says the mode is not working as it should: the figures that ought to be there are not.
func (r RuleStatus) Fault() bool {
	return r.Kind == RuleNoData || r.Kind == RuleStale || r.Kind == RuleUnreadable
}

// RuleStatusOf is where the calculation of a module stands. A module that was changed (switched to the mode, given another basis or window) less than RuleMaxAge ago waits for its
// next calculation; one that has waited longer is not being calculated, and that is a fault.
func (s *Service) RuleStatusOf(ctx context.Context, m *model.ForecastModule) RuleStatus {
	if !m.FollowsRule() {
		return RuleStatus{}
	}
	last, err := s.Rules.Latest(ctx, m.ID)
	if err != nil {
		return RuleStatus{Kind: RuleUnreadable, Why: "the calculation could not be read: " + err.Error()}
	}
	now := s.now()
	changed := !m.UpdatedAt.IsZero() && now.Sub(m.UpdatedAt) < RuleMaxAge
	waiting := func(why string) RuleStatus {
		if changed {
			return RuleStatus{Kind: RulePending, Why: why}
		}
		return RuleStatus{Kind: RuleStale, Why: why + s.lastFailure(ctx, m.ID)}
	}
	switch {
	case last == nil:
		return waiting("no calculation of the fixed formula has been made for the module yet")
	case last.Caliber != m.RecCaliber:
		return waiting("the basis of the module changed after the newest calculation: the next calculation uses the new one")
	case last.Period != periodLabel(s.recMinutes(ctx, m)):
		return waiting("the statistics window of the module changed after the newest calculation: the next calculation uses the new one")
	case now.Sub(last.CheckedAt) > RuleMaxAge:
		return RuleStatus{Kind: RuleStale, Why: fmt.Sprintf("the newest calculation of the fixed formula is %s old, older than %s", now.Sub(last.CheckedAt).Round(time.Minute), RuleMaxAge) +
			s.lastFailure(ctx, m.ID)}
	case !last.Certain && last.NoData:
		return RuleStatus{Row: last, Kind: RuleNoData, Why: "the metrics gave no use of the CPU or the memory to calculate from: " + last.Caution}
	case !last.Certain:
		return RuleStatus{Row: last, Kind: RuleUncertain, Why: "the newest calculation of the fixed formula is not certain: " + last.Caution}
	}
	return RuleStatus{Row: last}
}

// lastFailure is the tail of a reason about a calculation that is not being made: what the newest cycle said when it failed ("" when it did not).
func (s *Service) lastFailure(ctx context.Context, moduleID uint) string {
	if s.Results == nil {
		return ""
	}
	runs, err := s.Results.LatestRuns(ctx, []uint{moduleID})
	if err != nil || runs[moduleID] == nil || runs[moduleID].Status != model.RunFailed {
		return ""
	}
	return "; the last cycle failed: " + clip(runs[moduleID].Message, 220)
}

// RuleCurrent is the newest calculation of a module that is recent enough to be shown as what the recommendation mode says, certain or not, and why nothing may act on it ("" when it
// may). nil when there is none that is recent; why then says so.
func (s *Service) RuleCurrent(ctx context.Context, m *model.ForecastModule) (*model.RuleDecision, string) {
	status := s.RuleStatusOf(ctx, m)
	return status.Row, status.Why
}

// unread is why the data source did not answer the use of a module at all ("" when it answered something, or the module asks nothing): every usage query of the CPU and the
// memory failed or was not answered in time.
func unread(d *DetailOverprovision) string {
	if d == nil || d.ModuleOverprovision == nil {
		return ""
	}
	var said []string
	for _, q := range d.Queries {
		if q.Kind != "cpu" && q.Kind != "memory" {
			continue
		}
		if !q.Failed && !q.Skipped {
			return ""
		}
		said = append(said, q.Kind+": "+q.Error)
	}
	if len(said) == 0 {
		return ""
	}
	return clip("the data source did not answer the usage metrics: "+strings.Join(said, "; "), 380)
}

// unanswered are the metrics of the formula that were not answered in time.
func unanswered(d *DetailOverprovision) []string {
	var out []string
	for _, q := range d.Queries {
		if q.Skipped && recommendKinds[q.Kind] && q.Kind != "jvm_heap_used" && q.Kind != "gpu" {
			out = append(out, q.Kind)
		}
	}
	return out
}

// refreshRule makes the calculation of a module of the recommendation mode when the newest one is missing, old or of another basis, so that the decision made right after has figures to take.
// A failure is returned for the log; the decision then says there is no calculation.
func (s *Service) refreshRule(ctx context.Context, m *model.ForecastModule) error {
	if !m.FollowsRule() || s.Rules == nil {
		return nil
	}
	last, err := s.Rules.Latest(ctx, m.ID)
	if err != nil {
		return err
	}
	if last != nil && last.Caliber == m.RecCaliber && last.Period == periodLabel(s.recMinutes(ctx, m)) && s.now().Sub(last.CheckedAt) < RuleMaxAge/2 {
		return nil
	}
	readCtx, cancel := context.WithTimeout(ctx, adviceModuleTimeout)
	defer cancel()
	_, err = s.calculateRule(readCtx, m.ID)
	return err
}

// RefreshRule is refreshRule for a module named by its id (nothing is done for a module of another mode).
func (s *Service) RefreshRule(ctx context.Context, moduleID uint) error {
	m, err := s.Modules.Get(ctx, moduleID)
	if err != nil || m.Mode == model.ModeObserve {
		return err
	}
	return s.refreshRule(ctx, m)
}

// sameRule says a calculation came out as the one before it: nothing a decision is made of changed.
func sameRule(a, b *model.RuleDecision) bool {
	return a.ThisRound == b.ThisRound && a.Binding == b.Binding && a.Direction == b.Direction && a.Reasons == b.Reasons && a.Partial == b.Partial &&
		a.CPUStatus == b.CPUStatus && a.MemoryStatus == b.MemoryStatus &&
		a.CPULimitMilli == b.CPULimitMilli && a.MemoryLimitBytes == b.MemoryLimitBytes && a.ReplicasSet == b.ReplicasSet && a.CurrentReplicas == b.CurrentReplicas && a.RecommendedReplicas == b.RecommendedReplicas &&
		a.CPUSet == b.CPUSet && a.CPURecommendedMilli == b.CPURecommendedMilli && a.CPUCurrentMilli == b.CPUCurrentMilli &&
		a.MemorySet == b.MemorySet && a.MemoryRecommendedBytes == b.MemoryRecommendedBytes && a.MemoryCurrentBytes == b.MemoryCurrentBytes &&
		a.Certain == b.Certain && a.NoData == b.NoData && a.Mode == b.Mode && a.Caliber == b.Caliber && a.Period == b.Period
}

// RuleDecide makes the calculation of the fixed formula for a module now, from Prometheus (the same reading as the dashboard) and the Pod spec from Kubernetes, and stores it. A calculation
// that came out as the newest stored one is not stored again: the newest one is marked as checked now. For a module of the recommendation mode every call is also a cycle of its history:
// the results at every basis and the record of how it went are kept (see storeCycle).
func (s *Service) RuleDecide(ctx context.Context, moduleID uint) (*model.RuleDecision, error) {
	row, err := s.calculateRule(ctx, moduleID)
	if err != nil || row == nil || !row.Certain {
		return row, err
	}
	m, err := s.Modules.Get(ctx, moduleID)
	if err != nil {
		return row, err
	}
	if eligibleGuard(m) && m.Mode != model.ModeObserve {
		c, err := s.guardConfig(ctx, m)
		if err != nil {
			return row, err
		}
		if c["mode"] == 2 {
			_, _, err = s.Recommend(ctx, moduleID)
			return row, err
		}
	}
	return row, nil
}

func (s *Service) calculateRule(ctx context.Context, moduleID uint) (*model.RuleDecision, error) {
	m, err := s.Modules.Get(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	started, minutes := s.now(), s.recMinutes(ctx, m)
	d, err := s.analysisFor(ctx, m, 0, time.Time{}, time.Time{})
	if err != nil {
		s.failedCycle(ctx, m, minutes, started, err)
		return nil, err
	}
	// a data source that answers nothing of the use gives no calculation: the one before stands until it is too old, and the cycle says why
	if why := unread(d); why != "" && m.FollowsRule() {
		cause := errors.New(why)
		s.failedCycle(ctx, m, minutes, started, cause)
		return nil, cause
	}
	row := ruleRowOf(m, d, s.now())
	last, err := s.Rules.Latest(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	if last != nil && sameRule(last, row) {
		// the use may have moved without moving a figure the decision is made of: the percentiles kept are the ones of now
		last.ResourceSteps, last.ReplicasPlan, last.Formula, last.ReplicasFormula = row.ResourceSteps, row.ReplicasPlan, row.Formula, row.ReplicasFormula
		last.CheckedAt, last.Caution = row.CheckedAt, row.Caution
		last.CPUP90, last.CPUP95, last.CPUP99, last.MemoryP90, last.MemoryP95, last.MemoryP99 = row.CPUP90, row.CPUP95, row.CPUP99, row.MemoryP90, row.MemoryP95, row.MemoryP99
		last.GPUP90, last.GPUP95, last.GPUP99 = row.GPUP90, row.GPUP95, row.GPUP99
		if err := s.Rules.Recheck(ctx, last); err != nil {
			return nil, err
		}
		if err := s.storeCycle(ctx, m, d, last, minutes, started); err != nil {
			return nil, err
		}
		return last, nil
	}
	if err := s.Rules.Create(ctx, row); err != nil {
		return nil, err
	}
	if err := s.storeCycle(ctx, m, d, row, minutes, started); err != nil {
		return nil, err
	}
	return row, nil
}

// RuleDecideAll makes the calculation for every enabled module that follows the rule, and for the others when their newest one is old (they show it next to the forecasts). A module that
// fails does not stop the others. It returns how many were made.
func (s *Service) RuleDecideAll(ctx context.Context) (int, error) {
	modules, err := s.Modules.ListEnabled(ctx)
	if err != nil {
		return 0, err
	}
	latest, err := s.Rules.LatestOfAll(ctx)
	if err != nil {
		return 0, err
	}
	now := s.now()
	var due []*model.ForecastModule
	for _, m := range modules {
		last := latest[m.ID]
		if m.FollowsRule() || last == nil || now.Sub(last.CheckedAt) >= ruleReferenceEvery {
			due = append(due, m)
		}
	}
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		done   int
		failed []string
	)
	slots := make(chan struct{}, ruleParallel)
	for _, m := range due {
		slots <- struct{}{}
		wg.Add(1)
		go func(m *model.ForecastModule) {
			defer wg.Done()
			defer func() { <-slots }()
			readCtx, cancel := context.WithTimeout(ctx, adviceModuleTimeout)
			defer cancel()
			_, err := s.RuleDecide(readCtx, m.ID)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed = append(failed, fmt.Sprintf("%s: %v", m.Name, err))
				return
			}
			done++
		}(m)
	}
	wg.Wait()
	if _, err := s.Rules.Prune(ctx, now.Add(-ruleRetention), 5000); err != nil {
		failed = append(failed, "pruning: "+err.Error())
	}
	if err := s.pruneResults(ctx); err != nil {
		failed = append(failed, "pruning the results: "+err.Error())
	}
	if len(failed) > 0 {
		return done, errors.New(strings.Join(failed, "; "))
	}
	return done, nil
}

// RuleFollowed is the calculation a module that follows the rule takes its decision from: the newest one, when it is certain, was checked within RuleMaxAge and says something. When
// there is none, why not (for the detail of the recommendation).
func (s *Service) RuleFollowed(ctx context.Context, m *model.ForecastModule) (*model.RuleDecision, string) {
	if !m.FollowsRule() {
		return nil, ""
	}
	last, err := s.Rules.Latest(ctx, m.ID)
	switch {
	case err != nil:
		return nil, "the calculation could not be read: " + err.Error()
	case last == nil:
		return nil, "no calculation of the fixed formula has been made for the module yet"
	case s.now().Sub(last.CheckedAt) > RuleMaxAge:
		return nil, fmt.Sprintf("the newest calculation of the fixed formula is %s old, older than %s", s.now().Sub(last.CheckedAt).Round(time.Minute), RuleMaxAge)
	case !last.Certain:
		return nil, "the newest calculation of the fixed formula is not certain: " + last.Caution
	}
	return last, ""
}

// applyRuleFigures projects the job's four results onto a fresh dashboard response.
// Compute all rows before replacing any raw candidate. Never feed display values
// back into a decision or mutate a cached response.
func applyRuleFigures(m *model.ForecastModule, d *DetailOverprovision) {
	r := d.Recommend
	if r == nil {
		return
	}
	rows := map[string]*model.RuleDecision{}
	for _, name := range model.ResultCalibers {
		basis := *m
		basis.RecCaliber = name
		if name == model.CaliberMax {
			basis.RecCaliber = ""
		}
		rows[basis.RecCaliber] = ruleRowOf(&basis, d, d.At)
	}
	for _, resource := range []*overprovision.Result{r.CPU, r.Memory} {
		if resource == nil {
			continue
		}
		figure := func(row *model.RuleDecision) (float64, float64) {
			if resource.Resource == overprovision.CPU {
				return float64(row.CPURecommendedMilli) / 1000, float64(row.CPULimitMilli) / 1000
			}
			return float64(row.MemoryRecommendedBytes), float64(row.MemoryLimitBytes)
		}
		resource.Suggested, resource.SuggestedLimit = figure(rows[""])
		for i := range resource.Candidates {
			c := &resource.Candidates[i]
			if row := rows[c.Name]; row != nil {
				c.Suggested, c.SuggestedLimit = figure(row)
			}
		}
		for _, chart := range d.Charts {
			if row := rows[m.RecCaliber]; chart.Resource == resource.Resource && row != nil {
				chart.Suggest, _ = figure(row)
			}
		}
	}
	if r.ReplicaPlan == nil {
		return
	}
	for name, row := range rows {
		plan := r.ReplicaPlan
		if name != "" {
			plan = plan.ByCaliber[name]
		}
		if plan != nil && row.ReplicasSet && row.RecommendedReplicas == plan.Current && plan.Needed < plan.Current {
			holdReplicaPlan(plan)
		}
	}
}

func holdReplicaPlan(plan *overprovision.ReplicaPlan) {
	plan.Needed, plan.ThisRound = plan.Current, plan.Current
	plan.Direction, plan.Delta, plan.Share = overprovision.ScaleSame, 0, 0
	plan.Primary = overprovision.PrimaryNone
	reasons := make([]string, 0, len(plan.Reasons))
	for _, reason := range plan.Reasons {
		if reason != overprovision.ReasonReplicasStep {
			reasons = append(reasons, reason)
		}
	}
	plan.Reasons = reasons
}
