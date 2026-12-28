package forecastsvc

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
)

// recMinutes is the statistics window of the recommendation of a module: its own when it states one, else the platform's period.
func (s *Service) recMinutes(ctx context.Context, m *model.ForecastModule) int {
	if m.RecWindowMinutes > 0 {
		return m.RecWindowMinutes
	}
	return s.OverprovisionBaseline(ctx)
}

// periodLabel is how a statistics window is named ("7d", "2h", "30m").
func periodLabel(minutes int) string {
	if w, ok := overprovision.WindowByMinutes(minutes); ok {
		return w.Label
	}
	if minutes > 0 && minutes%(24*60) == 0 {
		return fmt.Sprintf("%dd", minutes/(24*60))
	}
	if minutes > 0 && minutes%60 == 0 {
		return fmt.Sprintf("%dh", minutes/60)
	}
	return fmt.Sprintf("%dm", minutes)
}

// resultsOf are the rows of one cycle of a module: the calculation at every basis out of the same analysis, the one at the basis of the module marked as adopted. It is pure.
func resultsOf(m *model.ForecastModule, d *DetailOverprovision, at time.Time, minutes int, classOfBasis func(caliber string) string) []*model.RecommendationResult {
	out := make([]*model.RecommendationResult, 0, len(model.ResultCalibers))
	for _, name := range model.ResultCalibers {
		basis := *m
		basis.RecCaliber = name
		if name == model.CaliberMax {
			basis.RecCaliber = ""
		}
		row := ruleRowOf(&basis, d, at)
		r := &model.RecommendationResult{ComputedAt: at, ModuleID: m.ID, Caliber: name, Adopted: basis.RecCaliber == m.RecCaliber,
			Period: periodLabel(minutes), WindowFrom: at.Add(-time.Duration(minutes) * time.Minute), WindowTo: at,
			CPUSet: row.CPUSet, CPUCurrentMilli: row.CPUCurrentMilli, CPUMilli: row.CPURecommendedMilli, CPULimitMilli: row.CPULimitMilli,
			MemorySet: row.MemorySet, MemoryCurrentBytes: row.MemoryCurrentBytes, MemoryBytes: row.MemoryRecommendedBytes, MemoryLimitBytes: row.MemoryLimitBytes,
			ReplicasSet: row.ReplicasSet, CurrentReplicas: row.CurrentReplicas, Replicas: row.RecommendedReplicas,
			Certain: row.Certain, Caution: clip(row.Caution, 120), Formula: row.Formula}
		switch name {
		case model.CaliberP90:
			r.CPUUse, r.MemoryUse = row.CPUP90, row.MemoryP90
		case model.CaliberP95:
			r.CPUUse, r.MemoryUse = row.CPUP95, row.MemoryP95
		case model.CaliberP99:
			r.CPUUse, r.MemoryUse = row.CPUP99, row.MemoryP99
		}
		r.ResourceClass = classOfBasis(name)
		out = append(out, r)
	}
	return out
}

// storeCycle keeps the results of a cycle of a module of the recommendation mode and the record of how it went. decisionID is the calculation the adopted row stands for.
func (s *Service) storeCycle(ctx context.Context, m *model.ForecastModule, d *DetailOverprovision, row *model.RuleDecision, minutes int, started time.Time) error {
	if s.Results == nil || !m.FollowsRule() {
		return nil
	}
	// the class of a result is the evaluation of the module at the basis of the result, with this calculation
	rules := s.ClassRulesOf(ctx, m)
	results := resultsOf(m, d, row.CheckedAt, minutes, func(caliber string) string { return classAt(m, row, caliber, rules).Class })
	run := &model.RecommendationRun{StartedAt: started, ModuleID: m.ID, DurationMs: s.now().Sub(started).Milliseconds(), Status: model.RunComputed,
		Caliber: model.CaliberName(m.RecCaliber), Period: periodLabel(minutes)}
	if !row.Certain {
		run.Status, run.Message = model.RunUncertain, clip(row.Caution, 400)
	}
	for _, r := range results {
		if r.Adopted {
			r.RuleDecisionID = row.ID
		}
	}
	return s.Results.SaveCycle(ctx, results, run)
}

// failedCycle keeps the record of a cycle that gave nothing.
func (s *Service) failedCycle(ctx context.Context, m *model.ForecastModule, minutes int, started time.Time, cause error) {
	if s.Results == nil || !m.FollowsRule() {
		return
	}
	// the cause is often the deadline of the reading: the record is written all the same
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	_ = s.Results.SaveCycle(writeCtx, nil, &model.RecommendationRun{StartedAt: started, ModuleID: m.ID, DurationMs: s.now().Sub(started).Milliseconds(), Status: model.RunFailed,
		Caliber: model.CaliberName(m.RecCaliber), Period: periodLabel(minutes), Message: clip(cause.Error(), 400)})
}

// evaluationsKept is how long the actual evaluation records are kept.
const evaluationsKept = 180 * 24 * time.Hour

// evaluationCoverage is the share of a stretch that needs data before a result is held against it.
const evaluationCoverage = 0.5

// pruneResults deletes what has aged out of the recommendation mode.
func (s *Service) pruneResults(ctx context.Context) error {
	if s.Results == nil {
		return nil
	}
	now := s.now()
	return s.Results.Prune(ctx, now.Add(-time.Duration(s.Count(ctx, timing.RecHistoryDays))*24*time.Hour), now.Add(-evaluationsKept), 20000)
}

// evaluationsPerRun is how many stretches of one module a run holds against the use at most, and evaluationTries how many it reads for them (a stretch Prometheus has no data for
// gives no record and is read again at a later run).
const (
	evaluationsPerRun = 12
	evaluationTries   = 36
)

// EvaluateRecommendations holds results of the recommendation mode against the use that followed them, for every enabled module of the mode (see EvaluateModuleRecommendations). It
// returns how many records of a stretch were made.
func (s *Service) EvaluateRecommendations(ctx context.Context) (int, error) {
	if s.Results == nil {
		return 0, nil
	}
	modules, err := s.Modules.ListEnabled(ctx)
	if err != nil {
		return 0, err
	}
	done := 0
	var failed []error
	for _, m := range modules {
		if !m.FollowsRule() {
			continue
		}
		made, err := s.EvaluateModuleRecommendations(ctx, m)
		done += made
		if err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", m.Name, err))
		}
	}
	return done, errors.Join(failed...)
}

// EvaluateModuleRecommendations makes the actual evaluations of a module that are due: one cycle in every stretch of time (recommendation.evaluation_hours) whose stretch has
// passed, the newest first and then back through the ones that have none, at most evaluationsPerRun in a call. It returns how many stretches were evaluated.
func (s *Service) EvaluateModuleRecommendations(ctx context.Context, m *model.ForecastModule) (int, error) {
	if s.Results == nil {
		return 0, nil
	}
	stretch := time.Duration(s.Count(ctx, timing.RecEvaluationHours)) * time.Hour
	now := s.now()
	oldest := now.Add(-time.Duration(s.Count(ctx, timing.RecHistoryDays)) * 24 * time.Hour)
	cycles, err := s.Results.CycleTimes(ctx, m.ID, oldest, now.Add(-stretch))
	if err != nil || len(cycles) == 0 {
		return 0, err
	}
	evaluated, err := s.Results.EvaluatedCycles(ctx, m.ID, oldest.Add(-stretch))
	if err != nil {
		return 0, err
	}
	made, tried := 0, 0
	for _, at := range dueCycles(cycles, evaluated, stretch) {
		if made >= evaluationsPerRun || tried >= evaluationTries {
			break
		}
		if near(evaluated, at, stretch) {
			continue // a cycle of this stretch was evaluated earlier in this call
		}
		tried++
		ok, err := s.evaluateCycle(ctx, m, at, stretch)
		if err != nil {
			return made, err
		}
		if ok {
			made++
			evaluated = append(evaluated, at)
		}
	}
	return made, nil
}

// near says one of the times is less than a stretch away from at.
func near(times []time.Time, at time.Time, stretch time.Duration) bool {
	for _, t := range times {
		if d := at.Sub(t); d < stretch && d > -stretch {
			return true
		}
	}
	return false
}

// dueCycles are the cycles (newest first) that are a stretch or more away from every evaluated one. It is pure.
func dueCycles(cycles, evaluated []time.Time, stretch time.Duration) []time.Time {
	var out []time.Time
	for _, at := range cycles {
		if !near(evaluated, at, stretch) {
			out = append(out, at)
		}
	}
	return out
}

func (s *Service) evaluateCycle(ctx context.Context, m *model.ForecastModule, at time.Time, stretch time.Duration) (bool, error) {
	rows, err := s.Results.Cycle(ctx, m.ID, at)
	if err != nil || len(rows) == 0 {
		return false, err
	}
	from := rows[0].ComputedAt
	to := from.Add(stretch)
	readCtx, cancel := context.WithTimeout(ctx, adviceModuleTimeout)
	defer cancel()
	l := s.newLiveLoader(readCtx, m, from, to)
	l.only = recommendKinds
	l.readLive()
	minutes := int(stretch / time.Minute)
	use := l.analyzeWindow(periodLabel(minutes), minutes, moduleParams(s.OverprovisionParams(readCtx), m), l.liveReplicas())
	evaluations := evaluate(rows, use, l.liveReplicas(), from, to, s.now())
	if len(evaluations) == 0 {
		return false, nil // not enough data over the stretch (or Prometheus did not answer): it is read again at a later run
	}
	return true, s.Results.SaveEvaluations(ctx, evaluations)
}

// evaluate holds the rows of a cycle against the use of the stretch that followed. It is pure; nothing is returned when the stretch has too little data to judge by.
func evaluate(rows []*model.RecommendationResult, use *WindowOverprovision, replicas int, from, to, now time.Time) []*model.RecommendationEvaluation {
	if use == nil {
		return nil
	}
	read := func(r *overprovision.Result) bool {
		return r != nil && r.Usage.Points > 0 && r.Coverage >= evaluationCoverage
	}
	cpu, memory := read(use.CPU), read(use.Memory)
	var out []*model.RecommendationEvaluation
	for _, r := range rows {
		if !r.Certain {
			continue
		}
		e := &model.RecommendationEvaluation{EvaluatedAt: now, ModuleID: r.ModuleID, ComputedAt: r.ComputedAt, Caliber: r.Caliber, Adopted: r.Adopted, ResultID: r.ID, From: from, To: to,
			ActualReplicas: replicas}
		if r.CPUSet {
			e.CPUMilli = r.CPUMilli
		}
		if r.MemorySet {
			e.MemoryBytes, e.MemoryLimitBytes = r.MemoryBytes, r.MemoryLimitBytes
		}
		if r.ReplicasSet {
			e.Replicas = r.Replicas
		}
		if cpu {
			u := use.CPU.Usage
			e.CPUP90, e.CPUP95, e.CPUP99, e.CPUMax = u.P90, u.P95, u.P99, u.Max
			if use.CPU.Total != nil {
				e.CPUTotalP99 = use.CPU.Total.P99
			}
			if r.CPUSet && r.CPUMilli > 0 {
				// the question is whether the Pods that ran, each with the recommended Requests, would have carried the use of all of them together (one Pod's use when that is not
				// known). The recommended replicas are the other way to the same end, worked out with the Requests as they were: multiplying the two would count both.
				need, usual, offered := u.P99, u.P95, float64(r.CPUMilli)/1000
				if replicas > 0 && use.CPU.Total != nil {
					need, usual, offered = use.CPU.Total.P99, use.CPU.Total.P95, offered*float64(replicas)
				}
				e.CPUChecked, e.CPUUsed = true, need/offered
				e.CPUCovered = e.CPUUsed <= 1+1e-9
				e.CPUSpare = math.Max(0, 1-usual/offered)
			}
		}
		if memory {
			u := use.Memory.Usage
			e.MemoryP90, e.MemoryP95, e.MemoryP99, e.MemoryMax = u.P90, u.P95, u.P99, u.Max
			if r.MemorySet && r.MemoryBytes > 0 {
				// memory above the Limits is a kill: the most the Pod held must stay under them (under the Requests when there is no Limit)
				ceiling := r.MemoryLimitBytes
				if ceiling <= 0 {
					ceiling = r.MemoryBytes
				}
				e.MemoryChecked, e.MemoryUsed = true, u.Max/float64(ceiling)
				e.MemoryCovered = e.MemoryUsed <= 1+1e-9
				e.MemorySpare = math.Max(0, 1-u.P95/float64(r.MemoryBytes))
			}
		}
		if u := use.JVMHeapRaw; u != nil {
			e.JVMMeasured, e.JVMHeapP90, e.JVMHeapP95, e.JVMHeapP99, e.JVMHeapMax = true, u.P90, u.P95, u.P99, u.Max
		}
		if u := use.GPURaw; u != nil {
			e.GPUMeasured, e.GPUP90, e.GPUP95, e.GPUP99, e.GPUMax = true, u.P90, u.P95, u.P99, u.Max
		}
		if !e.CPUChecked && !e.MemoryChecked {
			continue
		}
		e.Covered = (!e.CPUChecked || e.CPUCovered) && (!e.MemoryChecked || e.MemoryCovered)
		out = append(out, e)
	}
	return out
}
