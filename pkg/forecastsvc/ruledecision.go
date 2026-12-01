package forecastsvc

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
)

// The fixed formula is the second source of a decision (the first is the forecasts of the algorithms). It is the analysis of the resource dashboard: from the P90, P95 and P99 of the
// real use over the period of the recommendation it works out the replicas the module needs and the CPU and memory a Pod should request. Nothing is forecast. A calculation is stored
// (model.RuleDecision); a module that follows the rule takes the newest certain one as its replicas and Pod spec, and then everything else works as it does for the forecasts: the bounds,
// the periods, the triggers, the pace of the operator, and what the mode of the module allows.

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
	certain, read := true, false
	resource := func(r *overprovision.Result, a *AdviceResource) (set bool, current, recommended, limit int64, p90, p95, p99 float64, status string) {
		if r == nil || a == nil {
			return
		}
		read = true
		if !a.Certain {
			certain = false
			if row.Caution == "" {
				row.Caution = r.Resource + ": " + a.Caution
			}
		}
		suggested, suggestedLimit, formula := atCaliber(r, m.RecCaliber)
		if formula != "" {
			formulas = append(formulas, r.Resource+": "+formula)
		}
		if suggested <= 0 && r.Suggested > 0 {
			certain = false
			if row.Caution == "" {
				row.Caution = r.Resource + ": there is no figure for " + m.RecCaliber + " (its share of the Requests is not set)"
			}
		}
		scale := 1000.0
		if r.Resource == overprovision.Memory {
			scale = 1
		}
		// the percentiles kept are the ones the formula is worked out of: of the use held for the sustain window when one is set, so the figures and the formulas agree
		used := r.Usage
		if r.Sustained != nil {
			used = *r.Sustained
		}
		return suggested > 0, int64(math.Round(r.Request * scale)), int64(math.Round(suggested * scale)), int64(math.Round(suggestedLimit * scale)),
			used.P90, used.P95, used.P99, string(r.Status)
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
		row.ReplicasFormula = clip(plan.Formula, 600)
		reasons = append(reasons, plan.Reasons...)
	}
	if !read {
		certain = false
		if row.Caution == "" {
			row.Caution = "no analysis"
		}
	}
	if d.Partial {
		certain = false
		if row.Caution == "" || !strings.HasPrefix(row.Caution, "partial") {
			row.Caution = "partial: some figures of the module could not be read"
		}
	}
	row.Certain = certain
	row.Reasons = clip(overprovision.JoinReasons(reasons), 400)
	row.Formula = clip(strings.Join(formulas, "\n"), 1200)
	return row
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

// RuleCurrent is the newest calculation of a module that is recent enough to be shown as what the recommendation mode says, certain or not, and why nothing may act on it ("" when it may). nil
// when there is none that is recent; why then says so.
func (s *Service) RuleCurrent(ctx context.Context, m *model.ForecastModule) (*model.RuleDecision, string) {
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
	case last.Caliber != m.RecCaliber:
		return nil, "the basis of the module changed after the newest calculation: the next calculation uses the new one"
	case last.Period != periodLabel(s.recMinutes(ctx, m)):
		return nil, "the statistics window of the module changed after the newest calculation: the next calculation uses the new one"
	case !last.Certain:
		return last, "the newest calculation of the fixed formula is not certain: " + last.Caution
	}
	return last, ""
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
	_, err = s.RuleDecide(readCtx, m.ID)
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
	return a.ReplicasSet == b.ReplicasSet && a.CurrentReplicas == b.CurrentReplicas && a.RecommendedReplicas == b.RecommendedReplicas &&
		a.CPUSet == b.CPUSet && a.CPURecommendedMilli == b.CPURecommendedMilli && a.CPUCurrentMilli == b.CPUCurrentMilli &&
		a.MemorySet == b.MemorySet && a.MemoryRecommendedBytes == b.MemoryRecommendedBytes && a.MemoryCurrentBytes == b.MemoryCurrentBytes &&
		a.Certain == b.Certain && a.Mode == b.Mode && a.Caliber == b.Caliber && a.Period == b.Period
}

// RuleDecide makes the calculation of the fixed formula for a module now, from Prometheus (the same reading as the dashboard) and the Pod spec from Kubernetes, and stores it. A calculation
// that came out as the newest stored one is not stored again: the newest one is marked as checked now. For a module of the recommendation mode every call is also a cycle of its history:
// the results at every basis and the record of how it went are kept (see storeCycle).
func (s *Service) RuleDecide(ctx context.Context, moduleID uint) (*model.RuleDecision, error) {
	m, err := s.Modules.Get(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	started, minutes := s.now(), s.recMinutes(ctx, m)
	d, err := s.OverprovisionDetail(ctx, moduleID, 0, time.Time{}, time.Time{})
	if err != nil {
		s.failedCycle(ctx, m, minutes, started, err)
		return nil, err
	}
	row := ruleRowOf(m, d, s.now())
	last, err := s.Rules.Latest(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	if last != nil && sameRule(last, row) {
		// the use may have moved without moving a figure the decision is made of: the percentiles kept are the ones of now
		last.CheckedAt = row.CheckedAt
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
