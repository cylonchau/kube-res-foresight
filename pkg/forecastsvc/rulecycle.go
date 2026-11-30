package forecastsvc

import (
	"context"
	"fmt"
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

// periodLabel is how a statistics window is named ("7d").
func periodLabel(minutes int) string {
	if w, ok := overprovision.WindowByMinutes(minutes); ok {
		return w.Label
	}
	return fmt.Sprintf("%dm", minutes)
}

// resultsOf are the rows of one cycle of a module: the calculation at every basis out of the same analysis, the one at the basis of the module marked as adopted. It is pure.
func resultsOf(m *model.ForecastModule, d *DetailOverprovision, at time.Time, minutes int, class string) []*model.RecommendationResult {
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
		r.ResourceClass = class
		out = append(out, r)
	}
	return out
}

// storeCycle keeps the results of a cycle of a module of the recommendation mode and the record of how it went. decisionID is the calculation the adopted row stands for.
func (s *Service) storeCycle(ctx context.Context, m *model.ForecastModule, d *DetailOverprovision, row *model.RuleDecision, minutes int, started time.Time) error {
	if s.Results == nil || !m.FollowsRule() {
		return nil
	}
	// the class of the cycle is the evaluation the module has with this calculation
	results := resultsOf(m, d, row.CheckedAt, minutes, classOf(m, row, s.memoryHeavyFrom(ctx)).Class)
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

// pruneResults deletes what has aged out of the recommendation mode.
func (s *Service) pruneResults(ctx context.Context) error {
	if s.Results == nil {
		return nil
	}
	return s.Results.Prune(ctx, s.now().Add(-time.Duration(s.Count(ctx, timing.RecHistoryDays))*24*time.Hour), 20000)
}
