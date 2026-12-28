package forecastsvc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
)

func (f *fixture) results(t *testing.T) []*model.RecommendationResult {
	t.Helper()
	var rows []*model.RecommendationResult
	require.NoError(t, f.db.Where("module_id = ?", f.module.ID).Order("computed_at").Order("id").Find(&rows).Error)
	return rows
}

// Every cycle of a module of the recommendation mode keeps a result at each of the four bases with the stretch of time it was read over, the chosen basis marked as adopted, and the
// record of how it went; a module that does not follow the mode keeps nothing there.
func TestEveryCycleKeepsAResultAtEachBasisAndSaysWhichIsAdopted(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	_, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Empty(t, f.results(t), "a module of the forecast mode has no history in the recommendation mode")

	f.setModule(t, func(m *model.ForecastModule) {
		m.DecisionSource, m.PredictEnabled, m.RecCaliber, m.RecWindowMinutes = model.DecisionRule, false, model.CaliberP95, 1440
		m.MinReplicas, m.MaxReplicas = 1, 100
	})
	rule, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, "1d", rule.Period, "the statistics window of the module")
	rows := f.results(t)
	require.Len(t, rows, 4)
	byBasis := map[string]*model.RecommendationResult{}
	for _, r := range rows {
		byBasis[r.Caliber] = r
		assert.Equal(t, "1d", r.Period)
		assert.WithinDuration(t, r.ComputedAt.Add(-24*time.Hour), r.WindowFrom, time.Second)
		assert.Equal(t, r.Caliber == model.CaliberP95, r.Adopted, r.Caliber)
		assert.NotEmpty(t, r.ResourceClass)
	}
	adopted := byBasis[model.CaliberP95]
	assert.Equal(t, rule.ID, adopted.RuleDecisionID)
	assert.Equal(t, rule.CPURecommendedMilli, adopted.CPUMilli)
	assert.Equal(t, rule.MemoryRecommendedBytes, adopted.MemoryBytes)
	assert.Equal(t, rule.RecommendedReplicas, adopted.Replicas)
	assert.InDelta(t, rule.CPUP95, adopted.CPUUse, 1e-9)
	assert.Zero(t, byBasis[model.CaliberMax].CPUUse)
	assert.Greater(t, byBasis[model.CaliberMax].CPUMilli, int64(0))

	// the same figures again: the calculation is not stored again, the cycle is
	again, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, rule.ID, again.ID)
	assert.Len(t, f.results(t), 8)
	list, total, counts, err := f.svc.Results.Runs(ctx, rdb.RunFilter{ModuleID: f.module.ID}, 1, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)
	assert.Equal(t, "P95", list[0].Caliber)
	assert.EqualValues(t, 2, counts[model.RunComputed]+counts[model.RunUncertain])

	// a window that starts after a cycle still gets it while its result stands, so the lines of the history chart start at its left edge
	cycle := adopted.ComputedAt
	history, err := f.svc.RuleHistoryOf(ctx, f.module.ID, cycle.Add(time.Minute), cycle.Add(time.Hour))
	require.NoError(t, err)
	assert.NotEmpty(t, history.Series[model.CaliberP95])
	history, err = f.svc.RuleHistoryOf(ctx, f.module.ID, cycle.Add(RuleMaxAge+time.Minute), cycle.Add(2*time.Hour))
	require.NoError(t, err)
	assert.Empty(t, history.Series[model.CaliberP95], "a result older than it stands is no part of the window")

	// the recommendation says the basis and the cycle it took
	f.setModule(t, func(m *model.ForecastModule) { m.Mode = model.ModeRecommend })
	rec, _, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, "P95", rec.RuleCaliber)
	require.NotNil(t, rec.RuleCycleAt)

	// a changed window is not answered by the calculation of the old one
	f.setModule(t, func(m *model.ForecastModule) { m.RecWindowMinutes = 10080 })
	m, err := f.svc.Modules.Get(ctx, f.module.ID)
	require.NoError(t, err)
	_, why := f.svc.RuleCurrent(ctx, m)
	assert.Contains(t, why, "statistics window")
}

// A result is held against the use of the stretch that followed it: the CPU against the recommended Requests of the Pods that ran, the memory against the Limits.
func TestAResultIsHeldAgainstTheUseThatFollowedIt(t *testing.T) {
	at := time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)
	row := &model.RecommendationResult{ID: 1, ModuleID: 7, ComputedAt: at, Caliber: "P95", Adopted: true, Certain: true,
		CPUSet: true, CPUMilli: 1000, MemorySet: true, MemoryBytes: 1 << 30, MemoryLimitBytes: 2 << 30, ReplicasSet: true, Replicas: 4}
	uncertain := &model.RecommendationResult{ID: 2, ModuleID: 7, ComputedAt: at, Caliber: "P90"}
	use := &WindowOverprovision{
		CPU: &overprovision.Result{Coverage: 1, Usage: overprovision.Usage{Points: 100, P90: 0.7, P95: 0.8, P99: 0.9, Max: 1.4},
			Total: &overprovision.Usage{Points: 100, P95: 2, P99: 3}},
		Memory: &overprovision.Result{Coverage: 1, Usage: overprovision.Usage{Points: 100, P95: 0.5 * (1 << 30), P99: 0.8 * (1 << 30), Max: 1.5 * (1 << 30)}},
		// the JVM heap and the GPUs are recorded beside them, a statistic a field; they take no part in the verdict
		JVMHeapRaw: &overprovision.Usage{Points: 100, P90: 1, P95: 2, P99: 3, Max: 4},
		GPURaw:     &overprovision.Usage{Points: 100, P90: 0.1, P95: 0.2, P99: 0.3, Max: 0.4},
	}
	got := evaluate([]*model.RecommendationResult{row, uncertain}, use, 4, at, at.Add(24*time.Hour), at.Add(25*time.Hour))
	require.Len(t, got, 1, "an uncertain result is not judged")
	e := got[0]
	assert.True(t, e.CPUChecked && e.CPUCovered, "the four Pods that ran, with one core each, carry the 3 cores of the P99 of all of them")
	assert.True(t, e.JVMMeasured && e.GPUMeasured)
	assert.Equal(t, []float64{1, 2, 3, 4}, []float64{e.JVMHeapP90, e.JVMHeapP95, e.JVMHeapP99, e.JVMHeapMax})
	assert.Equal(t, []float64{0.1, 0.2, 0.3, 0.4}, []float64{e.GPUP90, e.GPUP95, e.GPUP99, e.GPUMax})
	assert.InDelta(t, 0.75, e.CPUUsed, 1e-9)
	assert.InDelta(t, 0.5, e.CPUSpare, 1e-9)
	assert.True(t, e.MemoryChecked && e.MemoryCovered, "the most a Pod held stays under the Limits")
	assert.InDelta(t, 0.75, e.MemoryUsed, 1e-9)
	assert.InDelta(t, 0.5, e.MemorySpare, 1e-9)
	assert.True(t, e.Covered)
	assert.Equal(t, 4, e.ActualReplicas)

	// two Pods would not have carried it, whatever number of replicas was recommended beside the Requests; without a Limit the Requests is the ceiling of the memory
	short := *row
	short.Replicas, short.MemoryLimitBytes = 9, 0
	e = evaluate([]*model.RecommendationResult{&short}, use, 2, at, at, at)[0]
	assert.False(t, e.CPUCovered)
	assert.False(t, e.MemoryCovered)
	assert.False(t, e.Covered)

	// when the replicas that ran are not known, one Pod's Requests is held against one Pod's use
	e = evaluate([]*model.RecommendationResult{row}, use, 0, at, at, at)[0]
	assert.InDelta(t, 0.9, e.CPUUsed, 1e-9)

	// too little data: nothing is judged
	use.CPU.Coverage, use.Memory.Coverage = 0.2, 0.2
	assert.Empty(t, evaluate([]*model.RecommendationResult{row}, use, 3, at, at, at))
}

// A cycle whose stretch has passed is evaluated, once a stretch; the bases are ranked by how often they fitted, then by what they left unused.
func TestTheDueCycleIsEvaluatedOnceAndTheBasesAreRanked(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	f.setModule(t, func(m *model.ForecastModule) {
		m.DecisionSource, m.PredictEnabled, m.MinReplicas, m.MaxReplicas = model.DecisionRule, false, 1, 100
	})
	_, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)

	made, err := f.svc.EvaluateRecommendations(ctx)
	require.NoError(t, err)
	assert.Zero(t, made, "the stretch after the cycle has not passed")

	// the cycle is moved a day and an hour back: its stretch lies in the history of the fixture
	require.NoError(t, f.db.Model(&model.RecommendationResult{}).Where("module_id = ?", f.module.ID).
		Updates(map[string]any{"computed_at": f.svc.now().Add(-25 * time.Hour).UTC(), "certain": true}).Error)
	made, err = f.svc.EvaluateRecommendations(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, made)
	list, total, err := f.svc.Results.Evaluations(ctx, rdb.RecEvaluationFilter{ModuleID: f.module.ID}, 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 4, total)
	assert.Greater(t, list[0].CPUP99, 0.0)
	made, err = f.svc.EvaluateRecommendations(ctx)
	require.NoError(t, err)
	assert.Zero(t, made, "once")

	effect, err := f.svc.RuleEffect(ctx, f.svc.now().Add(-30*24*time.Hour))
	require.NoError(t, err)
	require.Len(t, effect, 1)
	assert.Equal(t, model.CaliberMax, effect[0].Caliber)
	require.NotNil(t, effect[0].Latest)
	require.NotNil(t, effect[0].Actual)
	require.NotNil(t, effect[0].Best)

	ties := rankCalibers([]*rdb.CaliberScore{
		{Caliber: "P90", Evaluations: 10, Covered: 8, CPUChecked: 10, CPUSpare: 0.1},
		{Caliber: "P99", Evaluations: 10, Covered: 10, CPUChecked: 10, CPUSpare: 0.5},
		{Caliber: "P95", Evaluations: 10, Covered: 10, CPUChecked: 10, CPUSpare: 0.3},
	})
	assert.Equal(t, []string{"P95", "P99", "P90"}, []string{ties[0].Caliber, ties[1].Caliber, ties[2].Caliber})
}

// After an upgrade or an outage the stretches that have no record yet are filled, the newest first, one cycle a stretch.
func TestTheStretchesWithoutARecordAreFilledNewestFirst(t *testing.T) {
	at := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	cycles := []time.Time{at, at.Add(-10 * time.Minute), at.Add(-time.Hour), at.Add(-2 * time.Hour), at.Add(-3 * time.Hour)}
	assert.Equal(t, cycles, dueCycles(cycles, nil, time.Hour), "nothing evaluated yet: all of them are candidates")
	got := dueCycles(cycles, []time.Time{at.Add(-time.Hour)}, time.Hour)
	assert.Equal(t, []time.Time{at, at.Add(-2 * time.Hour), at.Add(-3 * time.Hour)}, got, "a cycle less than a stretch from an evaluated one has its record")
	assert.True(t, near(cycles, at.Add(-30*time.Minute), time.Hour))
	assert.False(t, near(cycles, at.Add(-5*time.Hour), time.Hour))
}

// A figure made on less of the window than the platform asks for (the module asked for less) may raise the Requests and the replicas, never lower them.
func TestAProvisionalResultIsHeldAtOrAboveWhatRuns(t *testing.T) {
	m := &model.ForecastModule{RecCaliber: ""}
	m.ID = 1
	cpu := &overprovision.Result{Resource: overprovision.CPU, Request: 2, Limit: 4, Suggested: 0.8, SuggestedLimit: 1.2, Coverage: 0.3, CoverageNeeded: 0.25, Provisional: true,
		Formula: "max(P90 0.5 / 80% = 0.6)", Usage: overprovision.Usage{Points: 30}}
	plan := &overprovision.ReplicaPlan{Current: 5, Needed: 3, Direction: overprovision.ScaleIn, ThisRound: 4}
	d := &DetailOverprovision{ModuleOverprovision: &ModuleOverprovision{ModuleID: 1, Recommend: &WindowOverprovision{Label: "7d", CPU: cpu, ReplicaPlan: plan}}}
	row := ruleRowOf(m, d, time.Now())
	assert.True(t, row.Certain)
	assert.EqualValues(t, 2000, row.CPURecommendedMilli, "not below the 2 cores that run")
	assert.EqualValues(t, 4000, row.CPULimitMilli, "nor the Limits")
	assert.Equal(t, 5, row.RecommendedReplicas)
	assert.Zero(t, row.ReplicasDelta)
	assert.Equal(t, overprovision.ScaleSame, row.Direction)
	assert.Contains(t, row.Caution, "provisional")

	// a figure that asks for more than runs is raised as it is
	cpu.Suggested, cpu.SuggestedLimit = 3, 4.5
	plan.Needed = 8
	row = ruleRowOf(m, d, time.Now())
	assert.EqualValues(t, 3000, row.CPURecommendedMilli)
	assert.Equal(t, 8, row.RecommendedReplicas)

	// the platform's share reached: a figure like any other, and it may be lowered
	cpu.Provisional, cpu.Suggested, cpu.SuggestedLimit, plan.Needed = false, 0.8, 1.2, 3
	row = ruleRowOf(m, d, time.Now())
	assert.EqualValues(t, 800, row.CPURecommendedMilli)
	assert.Equal(t, 3, row.RecommendedReplicas)
}

func TestPeriodLabelFormatsCustomDurations(t *testing.T) {
	assert.Equal(t, "15m", periodLabel(15))
	assert.Equal(t, "45m", periodLabel(45))
	assert.Equal(t, "1h", periodLabel(60))
	assert.Equal(t, "90m", periodLabel(90))
	assert.Equal(t, "2h", periodLabel(120))
	assert.Equal(t, "1d", periodLabel(1440))
	assert.Equal(t, "3d", periodLabel(4320))
	assert.Equal(t, "30d", periodLabel(43200))
}
