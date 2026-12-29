package forecastsvc

import (
	"context"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func guardSeries(at int64, v float64) *opSeries {
	s := &opSeries{step: 60}
	for i := 29; i >= 0; i-- {
		s.total = append(s.total, overprovision.Point{TS: at - int64(i*60), V: v})
	}
	return s
}

func TestGuardConfirmationCooldownAndMemory(t *testing.T) {
	m := &model.ForecastModule{MaxReplicas: 8}
	c := timing.GuardDefaults()
	c["mode"] = 2
	c["stable"] = 2
	w := WorkloadReplicas{OK: true, Desired: 4, Ready: 4, Spec: &PodSpec{CPURequest: 1, MemoryRequest: 100, MemoryLimit: 200}}
	at := int64(3600)
	run := func(value float64, prev *ReplicaGuard) *ReplicaGuard {
		return evaluateGuard(m, c, at, w, map[string]*opSeries{"cpu": guardSeries(at, value), "memory": guardSeries(at, 760)}, prev)
	}
	a := run(3.6, nil)
	assert.Zero(t, a.Short)
	assert.Zero(t, a.Emergency)
	assert.Zero(t, run(3.6, a).Short, "same observation must not count twice")
	at += 60
	b := run(3.6, a)
	assert.Equal(t, 5, b.Short)
	assert.True(t, b.Hold)
	assert.True(t, b.Recovering)
	assert.Equal(t, 6, run(4.4, nil).Emergency)
	rule := &model.RuleDecision{Certain: true, ReplicasSet: true, RecommendedReplicas: 4}
	b.bind(m, rule)
	assert.Equal(t, 5, b.Target)
	assert.Equal(t, 4, rule.RecommendedReplicas)
	w.Desired, w.Ready = 5, 5
	for i := 0; i < 3; i++ {
		at += 60
		b = run(1, b)
		b.bind(m, rule)
		assert.Equal(t, i < 2, b.Hold)
		if i < 2 {
			assert.Equal(t, 5, b.Target)
		} else {
			assert.Equal(t, 4, b.Target)
		}
	}
	c["memory"] = 1
	w.Desired, w.Ready = 4, 4
	b = run(1, nil)
	assert.Equal(t, 9, b.Emergency)
	b.bind(m, rule)
	assert.Equal(t, 8, b.Target)
	rule.Certain = false
	b.bind(m, rule)
	assert.Zero(t, b.Target)
}

func TestGuardNoSpikesMissingAndCoarse(t *testing.T) {
	c := timing.GuardDefaults()
	m := &model.ForecastModule{}
	w := WorkloadReplicas{OK: true, Desired: 4, Ready: 4, Spec: &PodSpec{CPURequest: 1}}
	s := guardSeries(3600, 1)
	run := func() *ReplicaGuard { return evaluateGuard(m, c, 3600, w, map[string]*opSeries{"cpu": s}, nil) }
	s.total[29].V = 8
	assert.Zero(t, run().Emergency)
	s.total = s.total[:29]
	assert.True(t, run().Hold)
	s.step = 300
	assert.Equal(t, "coarse", run().Windows[0].Issue)
	w.Rolling = true
	assert.Equal(t, "rolling", run().Issue)
}

func TestGuardJobShadowApplyAndRepeatedSlot(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.WorkloadConfig{}, &model.ReplicaGuardSample{}))
	f.setModule(t, func(m *model.ForecastModule) {
		m.Mode = model.ModeRecommend
		m.DecisionSource = model.DecisionRule
		m.PredictEnabled = false
		m.MinReplicas, m.MaxReplicas = 1, 20
		m.RecCaliber = "P95"
		m.RecProtection = `{"mode":1}`
	})
	require.NoError(t, f.svc.Inventory.SaveWorkload(ctx, &model.WorkloadConfig{ModuleID: f.module.ID, ObservedAt: *f.clock, Desired: 4, Ready: 4, Containers: `[{"requests":{"cpu_milli":1000}}]`}))
	rule := &model.RuleDecision{ModuleID: f.module.ID, CheckedAt: *f.clock, Period: periodLabel(f.svc.recMinutes(ctx, f.module)), Caliber: "P95", Certain: true, ReplicasSet: true, RecommendedReplicas: 4, CurrentReplicas: 4}
	require.NoError(t, f.svc.Rules.Create(ctx, rule))
	f.querier.value = func(string, time.Time) float64 { return 4.4 }
	f.withReplicas()
	before, err := f.svc.Predictions.LatestRecommendation(ctx, f.module.ID)
	require.NoError(t, err)
	f.setModule(t, func(m *model.ForecastModule) { m.RecProtection = `{"mode":0}` })
	info, err := f.svc.ReplicaAnalysis(ctx, f.module.ID, false)
	require.NoError(t, err)
	require.Equal(t, "offState", info.Guard.Issue)
	require.Equal(t, 4, info.Guard.Base)
	for i := 0; i < 2; i++ {
		preview, err := f.svc.ReplicaAnalysis(ctx, f.module.ID, true)
		require.NoError(t, err)
		require.True(t, preview.Preview)
		require.Equal(t, 0, preview.Guard.Short)
		require.Equal(t, 6, preview.Guard.Emergency)
		require.Equal(t, 6, preview.Guard.Target)
	}
	raw, err := f.svc.Rules.GuardLatest(ctx, f.module.ID)
	require.NoError(t, err)
	require.Empty(t, raw)
	f.setModule(t, func(m *model.ForecastModule) { m.RecProtection = `{"profile":1,"mode":2}` })
	f.querier.queries = nil
	require.NoError(t, f.svc.SampleReplicaGuards(ctx))
	only, err := f.svc.ReplicaAnalysis(ctx, f.module.ID, true)
	require.NoError(t, err)
	require.False(t, only.Preview)
	require.Zero(t, only.Mode)
	require.Empty(t, f.querier.queries)
	f.setModule(t, func(m *model.ForecastModule) { m.RecProtection = `{"profile":2,"mode":1}` })
	dual, err := f.svc.ReplicaAnalysis(ctx, f.module.ID, true)
	require.NoError(t, err)
	require.Zero(t, dual.Guard.Emergency)
	require.Len(t, dual.Guard.Windows, 3)
	require.Equal(t, 4, dual.Guard.Target)
	f.setModule(t, func(m *model.ForecastModule) { m.RecProtection = `{"profile":3,"mode":1}` })
	f.querier.queries = nil
	require.NoError(t, f.svc.SampleReplicaGuards(ctx))
	n := len(f.querier.queries)
	assert.LessOrEqual(t, n, 2)
	require.NoError(t, f.svc.SampleReplicaGuards(ctx))
	assert.Len(t, f.querier.queries, n)
	last, err := f.svc.Predictions.LatestRecommendation(ctx, f.module.ID)
	require.NoError(t, err)
	require.Equal(t, before, last, "shadow sampling must not publish a recommendation")
	m, err := f.svc.Modules.Get(ctx, f.module.ID)
	require.NoError(t, err)
	g := f.svc.guardView(ctx, m)
	require.NotNil(t, g)
	require.Equal(t, 6, g.Target, "%+v", g)
	rec, _, err := f.svc.Recommend(ctx, m.ID)
	require.NoError(t, err)
	assert.Equal(t, 4, rec.Replicas)
	f.setModule(t, func(m *model.ForecastModule) { m.RecProtection = `{"profile":3,"mode":2}` })
	*f.clock = f.clock.Add(time.Minute)
	require.NoError(t, f.svc.SampleReplicaGuards(ctx))
	last, err = f.svc.Predictions.LatestRecommendation(ctx, m.ID)
	require.NoError(t, err)
	require.Equal(t, 6, last.Replicas)
	view, err := f.svc.ReplicaAnalysis(ctx, m.ID, false)
	require.NoError(t, err)
	require.Equal(t, last.Replicas, view.Guard.Published)
	require.Equal(t, last.Replicas, view.Guard.Target)
	recent, err := f.svc.RecentUsage(ctx, m.ID)
	require.NoError(t, err)
	matched := 0
	for _, w := range view.Guard.Windows {
		for _, r := range recent.Windows {
			if r.Resource == "cpu" && r.Resource == w.Resource && r.Minutes == w.Minutes && w.Issue == "" {
				require.NotNil(t, r.Total)
				require.Equal(t, w.Usage, *r.Total)
				matched++
			}
		}
	}
	require.GreaterOrEqual(t, matched, 3)
	rec, detail, err := f.svc.Recommend(ctx, m.ID)
	require.NoError(t, err)
	assert.Equal(t, 6, rec.Replicas)
	require.NotNil(t, detail.Guard)
	assert.Equal(t, 4, detail.Guard.Base)
	*f.clock = f.clock.Add(3 * time.Minute)
	rec, detail, err = f.svc.Recommend(ctx, m.ID)
	require.NoError(t, err)
	assert.Equal(t, 4, rec.Replicas)
	assert.True(t, detail.Guard.Hold)
	f.setModule(t, func(m *model.ForecastModule) { m.RecProtection = `{"profile":2,"mode":2}` })
	for _, expected := range []int{4, 6} {
		*f.clock = f.clock.Add(time.Minute)
		require.NoError(t, f.svc.SampleReplicaGuards(ctx))
		rec, detail, err = f.svc.Recommend(ctx, m.ID)
		require.NoError(t, err)
		require.NotNil(t, detail.Guard)
		assert.Zero(t, detail.Guard.Emergency)
		assert.Equal(t, expected, rec.Replicas)
	}
}

func TestGuardIsRestrictedToEligibleRecommendationModules(t *testing.T) {
	m := &model.ForecastModule{Enabled: true, DecisionSource: model.DecisionRule, WorkloadKind: model.KindDeployment}
	assert.True(t, eligibleGuard(m))
	m.Bypass = true
	assert.False(t, eligibleGuard(m))
	m.Bypass = false
	m.WorkloadKind = "DaemonSet"
	assert.False(t, eligibleGuard(m))
	m.WorkloadKind = model.KindDeployment
	m.DecisionSource = model.DecisionAlgorithm
	assert.False(t, eligibleGuard(m))
}

func TestGuardPreservesSelectedLongPercentile(t *testing.T) {
	g := ReplicaGuard{Short: 6}
	r := &model.RuleDecision{Certain: true, ReplicasSet: true, RecommendedReplicas: 4, Period: "7d", ReplicasPlan: `{"sustain_minutes":30,"plan":{"resources":[{"resource":"cpu","request":1,"parts":[{"name":"P90","total":2.8,"target":0.8,"counted":false},{"name":"P95","raw":3.8,"total":3.2,"target":0.85,"counted":true}]}]}}`}
	g.bind(&model.ForecastModule{RecCaliber: "P95"}, r)
	require.Len(t, g.Baseline, 1)
	assert.Equal(t, "P95", g.Baseline[0].Name)
	assert.Equal(t, 3.2, g.Baseline[0].Usage)
	assert.Equal(t, 3.8, g.Baseline[0].Raw)
	assert.Equal(t, 30, g.Baseline[0].SustainMinutes)
	assert.Equal(t, 4, g.Baseline[0].Need)
	assert.Equal(t, 6, g.Target)
}

func TestDashboardAndAnalysisKeepConfiguredWindowsWithoutSamples(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	f.setModule(t, func(m *model.ForecastModule) {
		m.DecisionSource = model.DecisionRule
		m.RecCaliber = "P95"
		m.RecProtection = `{"profile":2,"mode":0,"fast":3,"medium":12,"slow":25}`
	})
	m, err := f.svc.Modules.Get(ctx, f.module.ID)
	require.NoError(t, err)
	detail, err := f.svc.ReplicaAnalysis(ctx, m.ID, false)
	require.NoError(t, err)
	require.NotNil(t, detail.Guard)
	assert.Equal(t, 2, detail.Guard.Settings["profile"])
	assert.Equal(t, 12, detail.Guard.Settings["medium"])
	f.setModule(t, func(m *model.ForecastModule) { m.Enabled = false })
	detail, err = f.svc.ReplicaAnalysis(ctx, m.ID, true)
	require.NoError(t, err)
	require.NotNil(t, detail.Guard)
	assert.Equal(t, "disabledModule", detail.Issue)
	assert.False(t, detail.Preview)
}

func TestRecentUsageIndependentOfGuardAndReports(t *testing.T) {
	f := opFixture(t)
	f.setModule(t, func(m *model.ForecastModule) {
		m.Enabled = false
		m.RecProtection = `{"profile":1,"mode":0,"memory":0}`
	})
	at := f.clock.UTC().Truncate(time.Minute)
	f.querier.queries = nil
	f.querier.value = func(q string, ts time.Time) float64 {
		if contains(q, "kube_deployment") {
			if ts.After(at.Add(-5 * time.Minute)) {
				return 2
			}
			return 4
		}
		if contains(q, "memory_series{") {
			return 0
		}
		if ts.After(at.Add(-5 * time.Minute)) {
			return 6
		}
		return 3
	}
	out, err := f.svc.RecentUsage(context.Background(), f.module.ID)
	require.NoError(t, err)
	require.Len(t, out.Windows, 6)
	require.Len(t, out.Samples, 2)
	require.NotNil(t, out.Samples[0].Total)
	require.Equal(t, 6.0, *out.Samples[0].Total)
	require.NotNil(t, out.Samples[1].Total)
	require.Zero(t, *out.Samples[1].Total)
	require.Len(t, f.querier.queries, 3)
	require.NotNil(t, out.Replicas)
	require.Equal(t, 2, *out.Replicas)
	require.Equal(t, at.Unix(), out.ReplicasAt)
	for i, want := range []float64{6, 4, 3.5} {
		cpu, mem := out.Windows[i*2], out.Windows[i*2+1]
		require.NotNil(t, cpu.Total)
		assert.InDelta(t, want, *cpu.Total, 1e-8)
		require.NotNil(t, cpu.Pod)
		assert.InDelta(t, []float64{3, 1.5, 1.125}[i], *cpu.Pod, 1e-8)
		require.NotNil(t, mem.Total)
		assert.Zero(t, *mem.Total)
	}
}

func TestRecentLimitsTrackPerSampleReplicas(t *testing.T) {
	f := opFixture(t)
	f.withRequests(t, 1.5)
	f.querier.queries = nil
	at := f.clock.UTC().Truncate(time.Minute)
	f.querier.value = func(query string, ts time.Time) float64 {
		if contains(query, "kube_deployment") {
			if ts.After(at.Add(-5 * time.Minute)) {
				return 2
			}
			return 4
		}
		if contains(query, "k8s_cpu_limits_series") {
			return 12
		}
		return 8
	}
	out, err := f.svc.RecentUsage(context.Background(), f.module.ID)
	require.NoError(t, err)
	require.Len(t, f.querier.queries, 5)
	for i, want := range []float64{6, 4, 3.5} {
		w := out.Windows[2*i]
		require.NotNil(t, w.LimitTotal)
		require.NotNil(t, w.LimitPod)
		require.Equal(t, float64(12), *w.LimitTotal)
		require.InDelta(t, want, *w.LimitPod, 1e-7)
	}
}

func TestCoarseMappingRemainsVisibleBetweenGuardTicks(t *testing.T) {
	mean, n := usageMean([]overprovision.Point{{TS: 120, V: 2}, {TS: 240, V: 4}, {TS: 240, V: 9}}, 0, 300, 120)
	require.Equal(t, 2, n)
	require.NotNil(t, mean)
	require.Equal(t, 3.0, *mean)
}

func TestSlidingWindowsSetScaleInFloorWithoutExtraDelay(t *testing.T) {
	c := timing.GuardDefaults()
	require.Zero(t, c["stable"])
	require.NoError(t, c.Override(`{"stable":240}`))
	require.Error(t, c.Override(`{"stable":241}`))
	require.Error(t, c.Override(`{"stable":-1}`))
	require.NoError(t, c.Override(`{"stable":0,"profile":2,"mode":2,"cpu_target":100}`))
	c = c.Effective()
	m := &model.ForecastModule{}
	rule := &model.RuleDecision{Certain: true, ReplicasSet: true, RecommendedReplicas: 4}
	w := WorkloadReplicas{OK: true, Desired: 8, Ready: 8, Spec: &PodSpec{CPURequest: 1, MemoryRequest: 100}}
	var prev *ReplicaGuard
	for _, tc := range []struct{ minutes, target int }{{0, 8}, {5, 8}, {10, 7}, {15, 6}, {20, 6}, {25, 5}, {30, 4}} {
		at := int64(3600 + tc.minutes*60)
		s := guardSeries(at, 8)
		for i := 30 - tc.minutes; i < 30; i++ {
			s.total[i].V = 4
		}
		g := evaluateGuard(m, c, at, w, map[string]*opSeries{"cpu": s}, prev)
		g.bind(m, rule)
		require.Equal(t, tc.target, g.Target, "minute %d", tc.minutes)
		require.Equal(t, tc.target, g.Short)
		require.Equal(t, tc.target == 8, g.Hold)
		require.False(t, g.Recovering)
		require.Zero(t, g.StableSince)
		prev = g
	}
	c["memory"] = 1
	g := evaluateGuard(m, c, 6000, w, map[string]*opSeries{"cpu": guardSeries(6000, 2), "memory": guardSeries(6000, 500)}, nil)
	g.bind(m, rule)
	require.Equal(t, 6, g.Target)
	require.False(t, g.Hold)
}

func TestScaleInFloorPublishedByJob(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.WorkloadConfig{}, &model.ReplicaGuardSample{}))
	f.setModule(t, func(m *model.ForecastModule) {
		m.Mode = model.ModeRecommend
		m.DecisionSource = model.DecisionRule
		m.PredictEnabled = false
		m.MinReplicas, m.MaxReplicas = 1, 20
		m.RecProtection = `{"profile":2,"mode":2,"stable":0}`
	})
	id := f.module.ID
	require.NoError(t, f.svc.Rules.Create(ctx, &model.RuleDecision{ModuleID: id, CheckedAt: *f.clock, Period: periodLabel(f.svc.recMinutes(ctx, f.module)), Certain: true, ReplicasSet: true, RecommendedReplicas: 4, CurrentReplicas: 8}))
	for _, tc := range []struct {
		current int
		usage   float64
		target  int
	}{{8, 5.6, 7}, {7, 3, 4}} {
		*f.clock = f.clock.Add(time.Minute)
		require.NoError(t, f.svc.Inventory.SaveWorkload(ctx, &model.WorkloadConfig{ModuleID: id, ObservedAt: *f.clock, Desired: tc.current, Ready: tc.current, Containers: `[{"requests":{"cpu_milli":1000}}]`}))
		f.querier.value = func(query string, _ time.Time) float64 {
			if contains(query, "kube_deployment") {
				return float64(tc.current)
			}
			return tc.usage
		}
		require.NoError(t, f.svc.SampleReplicaGuards(ctx))
		view, err := f.svc.ReplicaAnalysis(ctx, id, false)
		require.NoError(t, err)
		require.Equal(t, tc.target, view.Guard.Target)
		require.Equal(t, tc.target, view.Guard.Published)
		require.False(t, view.Guard.Hold)
	}
}

func TestConsecutiveLowNeedsAllAlignedSamples(t *testing.T) {
	points := []overprovision.Point{{TS: 60, V: 5}, {TS: 120, V: 2}, {TS: 180, V: 6}}
	low, n := consecutiveLow(points, 180, 60, 3)
	require.Equal(t, 3, n)
	require.Equal(t, 2.0, *low)
	points[1].TS = 61
	low, n = consecutiveLow(points, 180, 60, 3)
	require.Nil(t, low)
	require.Equal(t, 2, n)
}

func TestPodLimitQueryCountsPodsInsteadOfReadyReplicas(t *testing.T) {
	selector := `kube_pod_container_resource_limits{namespace="prod",pod=~"app-.*",resource="memory"}`
	assert.Equal(t, "avg(sum by (namespace,pod) ("+selector+"))", podLimitQuery("sum("+selector+")"))
	for _, expr := range []string{"avg(" + selector + ")", "sum(other)", "sum(" + selector + ") / 2", "sum(" + selector + ") + sum(" + selector + ")"} {
		assert.Empty(t, podLimitQuery(expr))
	}
}

func TestRecentLimitsUseMatchedPodsDuringRollout(t *testing.T) {
	f := opFixture(t)
	f.withRequests(t, 1.5)
	require.NoError(t, f.db.Model(&model.MetricMapping{}).Where("id = ?", f.maps["k8s_mem_limits"]).Update("query", `sum(kube_pod_container_resource_limits{resource="memory",namespace="{{namespace}}",pod=~"{{workload}}-.*"})`).Error)
	f.querier.value = func(query string, ts time.Time) float64 {
		if contains(query, "kube_deployment") {
			return 2
		}
		if contains(query, "avg(sum by (namespace,pod)") {
			return 3.02
		}
		return 9.06
	}
	out, err := f.svc.RecentUsage(context.Background(), f.module.ID)
	require.NoError(t, err)
	for _, w := range out.Windows {
		if w.Resource == "memory" {
			require.NotNil(t, w.LimitPod)
			require.NotNil(t, w.LimitTotal)
			assert.InDelta(t, 3.02, *w.LimitPod, 1e-6)
			assert.InDelta(t, 9.06, *w.LimitTotal, 1e-6)
		}
	}
}

func TestRecordedHoldCause(t *testing.T) {
	g := ReplicaGuard{Current: 3, Hold: true, Windows: []GuardWindow{{Minutes: 5, Need: 3}, {Need: 0}}}
	assert.Equal(t, "short", g.HoldCause())
	g.Windows[1].Need = 2
	assert.Equal(t, "both", g.HoldCause())
	g.Windows[0].Need = 1
	assert.Equal(t, "emergency", g.HoldCause())
	g.Windows[1].Issue = "coverage"
	assert.Equal(t, "coverage", g.HoldCause())
	g.Windows = nil
	g.StableSince = 1
	assert.Equal(t, "stable", g.HoldCause())
	g.Hold = false
	assert.Empty(t, g.HoldCause())
}
