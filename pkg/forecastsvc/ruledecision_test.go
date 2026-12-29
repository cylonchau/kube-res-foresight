package forecastsvc

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/decision"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
)

// ruleFixture is opFixture with the table of the calculations and a module the formula can read: 4 Pods, each asking 4 cores and 16 GiB.
func ruleFixture(t *testing.T) *fixture {
	t.Helper()
	f := opFixture(t)
	require.NoError(t, f.db.AutoMigrate(&model.RuleDecision{}, &model.RecommendationResult{}, &model.RecommendationRun{}, &model.RecommendationEvaluation{}))
	f.svc.Rules = rdb.NewRuleDecisionDAO(f.db)
	f.withRequests(t, 1.5)
	f.withReplicas()
	_, err := f.collect(context.Background())
	require.NoError(t, err)
	return f
}

// The calculation of the fixed formula carries the replicas now and needed, the Pod spec now and recommended and the percentiles it was made of; made again with the same result it is
// not stored again, it is checked again.
func TestTheFixedFormulaIsStoredOnceAndCheckedAgain(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	first, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	require.NotZero(t, first.ID)
	assert.Equal(t, f.module.ID, first.ModuleID)
	assert.True(t, first.ReplicasSet, "the formula gave a replica count")
	assert.Equal(t, 4, first.CurrentReplicas, "the replicas the cluster has")
	assert.Equal(t, first.RecommendedReplicas-first.CurrentReplicas, first.ReplicasDelta)
	assert.True(t, first.CPUSet)
	assert.Greater(t, first.CPURecommendedMilli, int64(0))
	assert.Equal(t, int64(4000), first.CPUCurrentMilli, "16 cores over 4 Pods")
	assert.Greater(t, first.CPUP95, 0.0)
	assert.Greater(t, first.CPUP99, first.CPUP90-1e-9)
	assert.NotEmpty(t, first.Formula, "the formulas are written out with their numbers")

	second, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID, "the same result is not stored again")
	list, total, err := f.svc.Rules.List(ctx, f.module.ID, 1, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Len(t, list, 1)
}

// A module that follows the fixed formula takes its replicas and Pod spec from it; the forecasts are still made and kept in the detail beside it.
func TestAModuleThatFollowsTheFixedFormulaTakesItsReplicasAndPodSpecFromIt(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	rule, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	require.True(t, rule.Certain, "the calculation is certain: %s", rule.Caution)
	require.True(t, rule.ReplicasSet)

	f.setModule(t, func(m *model.ForecastModule) {
		m.Mode = model.ModeRecommend
		m.DecisionSource = model.DecisionRule
		m.MinReplicas, m.MaxReplicas = 1, 100
	})
	rec, detail, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, string(decision.SourceRule), rec.ReplicasSource, "the replicas follow the formula")
	assert.Equal(t, rule.RecommendedReplicas, rec.Replicas)
	assert.Equal(t, rule.ID, rec.RuleDecisionID, "the way from the recommendation to the calculation")
	require.NotNil(t, detail.Rule)
	assert.Equal(t, model.DecisionRule, detail.Rule.Source)
	assert.True(t, detail.Rule.Replicas)
	assert.Empty(t, detail.Rule.Unavailable)
	if rule.CPUSet {
		assert.Equal(t, string(decision.SourceRule), rec.CPUSource)
	}

	shown, frozen, err := f.svc.DisplayNeed(ctx, f.module.ID)
	require.NoError(t, err)
	require.Positive(t, shown.Version)
	require.Equal(t, rec.Version, shown.Version)
	require.Equal(t, detail.Need.Replicas, frozen.Need.Replicas)
	report, err := f.svc.ReportOf(ctx, f.module.ID)
	require.NoError(t, err)
	require.Equal(t, report.Replicas.Value, frozen.Need.Replicas.Recommended)
	require.Equal(t, report.Replicas.Needed, frozen.Need.Replicas.Needed)
	// the module follows the forecasts again: nothing is taken from the formula
	f.setModule(t, func(m *model.ForecastModule) { m.DecisionSource = model.DecisionAlgorithm })
	preview, _, err := f.svc.DisplayNeed(ctx, f.module.ID)
	require.NoError(t, err)
	require.Zero(t, preview.Version)
	rec, detail, err = f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.NotEqual(t, string(decision.SourceRule), rec.ReplicasSource)
	assert.Zero(t, rec.RuleDecisionID)
	assert.Equal(t, model.DecisionAlgorithm, detail.Rule.Source)
}

// A calculation that is old gives nothing, and the module keeps what the workload has: no default stands where a result is expected, and the module is degraded: the figures that
// ought to be there are not. One that is not certain is shown as it came out and nothing acts on it (the operator and admission refuse it); the detail carries the calculation and
// says why, and the module is not degraded: too little history is the ordinary course of the mode. One whose metrics gave no use at all is a fault.
func TestACalculationThatIsOldOrNotCertainIsNotActedOn(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	rule, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	f.setModule(t, func(m *model.ForecastModule) {
		m.Mode = model.ModeRecommend
		m.DecisionSource = model.DecisionRule
		m.PredictEnabled = false
		m.MinReplicas, m.MaxReplicas = 1, 100
		m.FallbackCPUMilli, m.FallbackMemoryBytes, m.FallbackReplicas = 500, 1<<30, 3
	})

	require.NoError(t, f.db.Model(&model.RuleDecision{}).Where("id = ?", rule.ID).Update("checked_at", f.svc.now().Add(-RuleMaxAge-time.Minute)).Error)
	rec, detail, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.False(t, rec.ReplicasSet || rec.CPUSet || rec.MemorySet, "no default of the module stands where the calculation is expected")
	assert.Equal(t, string(decision.SourceOriginal), rec.CPUSource)
	assert.Contains(t, detail.Rule.Unavailable, "older than")
	assert.Nil(t, detail.Rule.Calculation)
	assert.Equal(t, DegradeRuleUnavailable, detail.Degraded["cpu"])
	assert.True(t, rec.Advisory, "nothing may act on it")
	assert.Equal(t, RuleStale, rec.AdvisoryKind)

	require.NoError(t, f.db.Model(&model.RuleDecision{}).Where("id = ?", rule.ID).Updates(map[string]any{"checked_at": f.svc.now(), "certain": false, "caution": "low confidence"}).Error)
	rec, detail, err = f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, string(decision.SourceRule), rec.ReplicasSource, "the figures of the calculation are shown")
	assert.True(t, rec.Advisory, "and marked as not to be acted on")
	assert.Contains(t, rec.AdvisoryReason, "not certain: low confidence")
	assert.Contains(t, detail.Rule.Unavailable, "not certain: low confidence")
	require.NotNil(t, detail.Rule.Calculation)
	assert.Equal(t, rule.ID, detail.Rule.Calculation.ID)
	assert.Empty(t, detail.Degraded, "a calculation that is only shown is not a degradation")
	assert.False(t, rec.Degraded)
	assert.Equal(t, RuleUncertain, rec.AdvisoryKind)
	current, err := f.svc.Modules.Get(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, model.StateUncertain, model.ModuleStateOf(current, rec, 0, f.svc.now()))
	assert.Equal(t, "recommend", rec.DecisionMode)
	require.NotNil(t, detail.Need)
	assert.Equal(t, "rule", detail.Need.Basis)
	assert.EqualValues(t, rule.RecommendedReplicas, detail.Need.Replicas.Needed)

	require.NoError(t, f.db.Model(&model.RuleDecision{}).Where("id = ?", rule.ID).Updates(map[string]any{"no_data": true, "caution": "cpu: no usage data over the window"}).Error)
	rec, detail, err = f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, DegradeRuleNoData, detail.Degraded["cpu"])
	assert.True(t, rec.Degraded)

	// a module switched to the mode a moment ago waits for its first calculation, which is not a fault; one that has waited past the age of a calculation is not being calculated
	require.NoError(t, f.db.Where("module_id = ?", f.module.ID).Delete(&model.RuleDecision{}).Error)
	current, err = f.svc.Modules.Get(ctx, f.module.ID)
	require.NoError(t, err)
	current.UpdatedAt = f.svc.now().Add(-time.Minute)
	status := f.svc.RuleStatusOf(ctx, current)
	assert.Equal(t, RulePending, status.Kind)
	assert.False(t, status.Fault())
	current.UpdatedAt = f.svc.now().Add(-RuleMaxAge - time.Minute)
	status = f.svc.RuleStatusOf(ctx, current)
	assert.Equal(t, RuleStale, status.Kind)
	assert.True(t, status.Fault())
}

// The basis of a module picks the percentile its calculation rests on: MAX takes the largest need of P90, P95 and P99, a percentile alone takes that one; the stored calculation says
// which, and a calculation of another basis is not taken.
func TestTheBasisOfTheModuleDecidesWhichPercentileTheCalculationRestsOn(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	f.setModule(t, func(m *model.ForecastModule) {
		m.Mode = model.ModeRecommend
		m.DecisionSource = model.DecisionRule
		m.PredictEnabled = false
		m.MinReplicas, m.MaxReplicas = 1, 100
	})
	top, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Empty(t, top.Caliber)
	assert.Contains(t, top.Formula, "MAX:")

	byBasis := map[string]*model.RuleDecision{}
	for _, basis := range []string{model.CaliberP90, model.CaliberP95, model.CaliberP99} {
		f.setModule(t, func(m *model.ForecastModule) { m.RecCaliber = basis })
		m, err := f.svc.Modules.Get(ctx, f.module.ID)
		require.NoError(t, err)
		_, why := f.svc.RuleCurrent(ctx, m)
		assert.NotEmpty(t, why, "a calculation of another basis is not taken")
		row, err := f.svc.RuleDecide(ctx, f.module.ID)
		require.NoError(t, err)
		assert.Equal(t, basis, row.Caliber)
		assert.Contains(t, row.Formula, basis+": use")
		var steps map[string][]overprovision.Candidate
		require.NoError(t, json.Unmarshal([]byte(row.ResourceSteps), &steps))
		for _, key := range []string{"cpu", "memory"} {
			require.Len(t, steps[key], 1)
			part := steps[key][0]
			assert.Equal(t, basis, part.Name)
			assert.InDelta(t, part.Use/part.Target, part.Needed, 1e-5)
		}
		byBasis[basis] = row
		// the replicas rest on that percentile alone, and the calculation kept for the explanation says so
		if row.ReplicasSet {
			assert.NotContains(t, strings.ReplaceAll(row.ReplicasFormula, basis, ""), "P9", "no other percentile is in the formula of the replicas of %s", basis)
			var calc ReplicaCalc
			require.NoError(t, json.Unmarshal([]byte(row.ReplicasPlan), &calc))
			assert.Equal(t, basis, calc.Caliber)
			assert.Equal(t, basis, calc.Plan.Caliber)
			for _, need := range calc.Plan.Resources {
				for _, part := range need.Parts {
					assert.Equal(t, part.Name == basis, part.Counted, "%s %s", need.Resource, part.Name)
				}
			}
		}
	}
	assert.LessOrEqual(t, byBasis[model.CaliberP90].CPURecommendedMilli, byBasis[model.CaliberP99].CPURecommendedMilli+byBasis[model.CaliberP99].CPURecommendedMilli, "a higher percentile asks no less than the figures allow")

	// the recommendation takes the figures of the basis
	rec, detail, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	require.NotNil(t, detail.Rule.Calculation)
	assert.Equal(t, model.CaliberP99, detail.Rule.Calculation.Caliber)
	assert.Equal(t, byBasis[model.CaliberP99].ID, rec.RuleDecisionID)
	assert.Equal(t, RoundCPUMilli(byBasis[model.CaliberP99].CPURecommendedMilli), rec.CPUMilli)
	// recommend only applies nothing: a change of the basis shows at once, no earlier figure is held
	f.setModule(t, func(m *model.ForecastModule) { m.RecCaliber = model.CaliberP90 })
	low, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	rec, _, err = f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, RoundCPUMilli(low.CPURecommendedMilli), rec.CPUMilli)
	assert.Equal(t, RoundMemoryBytes(low.MemoryRecommendedBytes), rec.MemoryBytes)
	assert.False(t, rec.ResourceHeld)

	bad := &model.ForecastModule{Name: "x", Namespace: "n", Workload: "w", Mode: model.ModeObserve, RecCaliber: "P50"}
	assert.ErrorContains(t, bad.Validate(), "rec_caliber")
}

// What outranks a computed value outranks the formula too: a bypass, a fixed period and a fixed count keep their replicas.
func TestTheFixedFormulaDoesNotTakeWhatAFixedValueOutranks(t *testing.T) {
	rd := &model.RuleDecision{ID: 7, ReplicasSet: true, RecommendedReplicas: 9, CurrentReplicas: 4, CPUSet: true, CPURecommendedMilli: 1500, MemorySet: true, MemoryRecommendedBytes: 2 << 30, Period: "7d"}
	for _, src := range []decision.Source{decision.SourceBypass, decision.SourceFixedPeriod, decision.SourceFixedCount} {
		rec := decision.Recommendation{Replicas: decision.Field{Set: true, Value: 3, Source: src}}
		d := &RuleDetail{}
		assert.False(t, takeRule(&rec, rd, d), string(src))
		assert.EqualValues(t, 3, rec.Replicas.Value)
	}
	rec := decision.Recommendation{
		Replicas:    decision.Field{Set: true, Value: 6, Source: decision.SourceAlgorithm},
		CPUMilli:    decision.Field{Set: true, Value: 1000, Source: decision.SourceAlgorithm},
		MemoryBytes: decision.Field{Set: true, Value: 1 << 30, Source: decision.SourceFixedPeriod},
	}
	d := &RuleDetail{}
	require.True(t, takeRule(&rec, rd, d))
	takeRuleResources(&rec, rd, d)
	assert.EqualValues(t, 9, rec.Replicas.Value)
	assert.Equal(t, decision.SourceRule, rec.Replicas.Source)
	assert.EqualValues(t, 6, d.AlgorithmReplicas, "what the forecasts said is kept beside it")
	assert.EqualValues(t, 1500, rec.CPUMilli.Value)
	assert.EqualValues(t, 1000, d.AlgorithmCPUMilli)
	assert.EqualValues(t, 1<<30, rec.MemoryBytes.Value, "a fixed period keeps its memory")
	assert.False(t, d.Memory)

	none := decision.Recommendation{Replicas: decision.Field{Set: true, Value: 6, Source: decision.SourceAlgorithm}}
	assert.False(t, takeRule(&none, nil, &RuleDetail{}), "no calculation: nothing is taken")
	assert.False(t, takeRule(&none, &model.RuleDecision{}, &RuleDetail{}), "a calculation with no replicas: nothing is taken")
}

// How far a decision has gone is told from the module, the calculation and the recommendation that took it.
func TestTheDispatchStateTellsHowFarADecisionHasGone(t *testing.T) {
	rule := &model.RuleDecision{ID: 5, Certain: true}
	took := &model.Recommendation{RuleDecisionID: 5}
	other := &model.Recommendation{RuleDecisionID: 4}
	module := func(source, mode string) *model.ForecastModule {
		return &model.ForecastModule{DecisionSource: source, Mode: mode}
	}
	for name, tc := range map[string]struct {
		m        *model.ForecastModule
		rule     *model.RuleDecision
		why      string
		rec      *model.Recommendation
		executed bool
		want     string
	}{
		"the forecasts are followed":     {module(model.DecisionAlgorithm, model.ModeAuto), rule, "", took, true, DispatchNotFollowed},
		"nothing set is the forecasts":   {module("", model.ModeAuto), rule, "", took, true, DispatchNotFollowed},
		"observe only records":           {module(model.DecisionRule, model.ModeObserve), rule, "", took, false, DispatchObserveOnly},
		"no calculation to take":         {module(model.DecisionRule, model.ModeAuto), nil, "none", nil, false, DispatchUnavailable},
		"a calculation that is not used": {module(model.DecisionRule, model.ModeAuto), rule, "not certain", took, false, DispatchUnavailable},
		"made and not taken yet":         {module(model.DecisionRule, model.ModeAuto), rule, "", other, false, DispatchPending},
		"no recommendation yet":          {module(model.DecisionRule, model.ModeRecommend), rule, "", nil, false, DispatchPending},
		"recommend mode shows it":        {module(model.DecisionRule, model.ModeRecommend), rule, "", took, false, DispatchRecommended},
		"admission mode writes the spec": {module(model.DecisionRule, model.ModeAdmission), rule, "", took, false, DispatchAdmission},
		"auto waits for the operator":    {module(model.DecisionRule, model.ModeAuto), rule, "", took, false, DispatchWaitingOperator},
		"auto and the operator acted":    {module(model.DecisionRule, model.ModeAuto), rule, "", took, true, DispatchExecuted},
	} {
		assert.Equal(t, tc.want, DispatchState(tc.m, tc.rule, tc.why, tc.rec, tc.executed), name)
	}
}

// The detail reads the execution records of the recommendations that took the calculation, and tells the forecasts' figures beside the formula's.
func TestTheDispatchDetailLinksTheCalculationToWhatTheOperatorDid(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	rule, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	f.setModule(t, func(m *model.ForecastModule) {
		m.Mode = model.ModeAuto
		m.DecisionSource = model.DecisionRule
		m.MinReplicas, m.MaxReplicas = 1, 100
	})
	rec, _, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	require.Equal(t, rule.ID, rec.RuleDecisionID)

	got, err := f.svc.Dispatch(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, DispatchWaitingOperator, got.State, "taken, and the operator has not acted yet")
	require.NotNil(t, got.Effective)
	assert.Equal(t, rec.Version, got.Effective.Version)
	assert.Equal(t, string(decision.SourceRule), got.Effective.ReplicasSource)
	require.NotNil(t, got.Rule)
	assert.Equal(t, rule.ID, got.Rule.ID)
	require.NotNil(t, got.Algorithm, "what the forecasts said is shown beside the formula")
	assert.Empty(t, got.Executions)

	// the operator reports an action on that recommendation
	require.NoError(t, f.db.Create(&model.ScalingExecution{ModuleID: f.module.ID, Namespace: "ns", Scaler: "operator", TargetKind: "Deployment", TargetName: "api",
		Current: 4, Ready: 4, Desired: rec.Replicas, Action: "scale_up", Result: "success", DecisionVersion: int64(rec.Version)}).Error)
	got, err = f.svc.Dispatch(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, DispatchExecuted, got.State)
	require.Len(t, got.Executions, 1)
	assert.EqualValues(t, rec.Version, got.Executions[0].DecisionVersion)

	rows, err := f.svc.RuleRows(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, DispatchExecuted, rows[0].State)
	assert.Equal(t, model.DecisionRule, rows[0].DecisionSource)
}

// A fixed replica count strategy that is on takes the decision from the recommendation mode: the replicas are the count and the formula is not followed.
func TestAFixedReplicaCountOutranksTheFormulaForTheReplicasOnly(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	rule, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	require.True(t, rule.CPUSet)
	f.setModule(t, func(m *model.ForecastModule) {
		m.Mode = model.ModeRecommend
		m.MinReplicas, m.MaxReplicas = 1, 100
		m.FixedReplicas, m.FixedReplicasEnabled, m.PredictEnabled = 5, true, false
	})
	rec, detail, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, string(decision.SourceFixedCount), rec.ReplicasSource)
	assert.Equal(t, 5, rec.Replicas)
	assert.False(t, detail.Rule.Replicas, "the replicas were not taken from the formula")
	assert.False(t, detail.Rule.CPU, "the fixed count strategy is on, so the recommendation mode takes no part")
	assert.NotEqual(t, string(decision.SourceRule), rec.CPUSource)
	assert.Zero(t, rec.RuleDecisionID, "the calculation was not followed")
	got, err := f.svc.Dispatch(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, DispatchNotFollowed, got.State, "the fixed count strategy is on: the recommendation mode is not followed")
}

// A trigger can read the Resource Assessment: the replicas it needs less the replicas that run, taken from the stored calculation.
func TestATriggerCanReadTheGapOfTheResourceAssessment(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	rule, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	require.True(t, rule.ReplicasSet)
	f.setModule(t, func(m *model.ForecastModule) {
		m.Mode = model.ModeRecommend
		m.MinReplicas, m.MaxReplicas = 1, 100
		m.TriggersEnabled, m.PredictEnabled, m.DecisionSource = true, false, model.DecisionAlgorithm
	})
	trigger := &model.ModuleTrigger{ModuleID: f.module.ID, Name: "assessment-short", Enabled: true, Metric: model.TriggerRuleGap, Stat: model.TriggerStatLast, WindowMinutes: 15,
		Operator: model.TriggerGT, Threshold: -1000, Action: model.TriggerScaleUp, Unit: model.TriggerUnitReplicas, Amount: 2}
	require.NoError(t, trigger.Validate())
	require.NoError(t, f.svc.Modules.SaveTrigger(ctx, trigger))

	_, detail, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	require.Len(t, detail.Triggers, 1)
	assert.True(t, detail.Triggers[0].Fired, detail.Triggers[0].Reason)
	assert.EqualValues(t, rule.RecommendedReplicas-rule.CurrentReplicas, detail.Triggers[0].Value, "the replicas the assessment needs less the replicas that run")

	// an old assessment is not read
	require.NoError(t, f.db.Model(&model.RuleDecision{}).Where("id = ?", rule.ID).Update("checked_at", f.svc.now().Add(-RuleMaxAge-time.Minute)).Error)
	_, detail, err = f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.False(t, detail.Triggers[0].Fired)
	assert.Contains(t, detail.Triggers[0].Reason, "older than")
}

// The recommendation of the fixed formula is held to the effective floor and the cap of the module, as the forecast mode holds its own: a figure the use gives that is below what the Pod needs
// to start with is raised to the floor set times its coefficient, and the calculation says so. The floor that was set is not touched, so the same calculation made again gives the same figure.
func TestTheFixedFormulaIsHeldToTheEffectiveFloorAndTheCap(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	plain, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	require.True(t, plain.CPUSet && plain.MemorySet)

	// a floor far above what the use asks for, brought down by its coefficient: 400 cores x 0.5 = 200 cores is still above the figure, so the figure is the floor
	f.setModule(t, func(m *model.ForecastModule) {
		m.MinCPUMilli, m.FloorCPUFactor = 400000, 0.5
		m.MinMemoryBytes, m.FloorMemoryFactor = 400<<30, 0.5
		m.MaxCPUMilli, m.MaxMemoryBytes = 0, 0
	})
	for round := 0; round < 3; round++ {
		held, err := f.svc.RuleDecide(ctx, f.module.ID)
		require.NoError(t, err)
		assert.EqualValues(t, 200000, held.CPURecommendedMilli, "round %d: the effective floor", round+1)
		assert.EqualValues(t, 200<<30, held.MemoryRecommendedBytes, "round %d", round+1)
		assert.Contains(t, held.Formula, "effective floor", "the calculation says what held the figure")
		assert.GreaterOrEqual(t, held.CPULimitMilli, held.CPURecommendedMilli, "the Limits are not under the Requests")
	}
	m, err := f.svc.Modules.Get(ctx, f.module.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 400000, m.MinCPUMilli, "the floor that was set is not changed")

	// the cap holds the other end
	f.setModule(t, func(m *model.ForecastModule) {
		m.MinCPUMilli, m.FloorCPUFactor, m.MinMemoryBytes, m.FloorMemoryFactor = 0, 0, 0, 0
		m.MaxCPUMilli, m.MaxMemoryBytes = 10, 1<<20
	})
	capped, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 10, capped.CPURecommendedMilli)
	assert.EqualValues(t, 1<<20, capped.MemoryRecommendedBytes)
	assert.Contains(t, capped.Formula, "cut to the cap")
}
