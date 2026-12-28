package forecastsvc

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/operator/controller"
	"github.com/stretchr/testify/require"
)

func TestDashboardMatchesJobSnapshotAndController(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	inner := f.querier.value
	f.querier.value = func(query string, ts time.Time) float64 {
		if strings.Contains(query, "kube_deployment") {
			return 8
		}
		return inner(query, ts)
	}
	f.setModule(t, func(m *model.ForecastModule) {
		m.DecisionSource = model.DecisionRule
		m.Mode = model.ModeRecommend
		m.MinReplicas, m.MaxReplicas = 5, 100
		m.ScaleDownMaxStep = 1
		m.RecCaliber = "P95"
		m.LimitCPURatio = 1.5
		m.LimitMemoryRatio = 1.25
	})
	id := f.module.ID
	end := f.clock.Add(-time.Hour)
	d, err := f.svc.OverprovisionDetail(ctx, id, 0, end.Add(-12*time.Hour), end)
	require.NoError(t, err)
	row, err := f.svc.RuleDecide(ctx, id)
	require.NoError(t, err)
	p := d.Recommend.ReplicaPlan.ByCaliber["P95"]
	require.NotNil(t, p)
	require.Equal(t, 8, p.Current)
	require.Equal(t, 5, p.Needed)
	require.Equal(t, 7, p.ThisRound)
	require.Equal(t, row.CurrentReplicas, p.Current)
	require.Equal(t, row.RecommendedReplicas, p.Needed)
	require.Equal(t, row.ThisRound, p.ThisRound)
	rec, _, err := f.svc.Recommend(ctx, id)
	require.NoError(t, err)
	require.Equal(t, p.Needed, rec.Replicas)
	view, err := f.svc.ReplicaAnalysis(ctx, id, false)
	require.NoError(t, err)
	require.Equal(t, rec.Replicas, view.Guard.Published)
	require.Equal(t, SnapshotSpec(f.module, rec), *view.PublishedSpec)
	input := controller.PlanInput{Spec: controller.Spec{MinReplicas: 5, MaxReplicas: 100, Behavior: controller.Behavior{ScaleDown: controller.ScaleRule{MaxStep: 1}}}, Decision: &controller.Decision{Replicas: int32(rec.Replicas), ValidUntil: &rec.ValidUntil, Version: 3, Source: "platform"}, Current: 8, Ready: 8, Now: *f.clock}
	require.EqualValues(t, p.ThisRound, controller.MakePlan(input).Desired)
	f.setModule(t, func(m *model.ForecastModule) { m.ScaleDownMaxStep = 2 })
	updated, err := f.svc.RuleDecide(ctx, id)
	require.NoError(t, err)
	require.Equal(t, 6, updated.ThisRound)
	require.NotEqual(t, row.ID, updated.ID)
}

func TestProvisionalDashboardMatchesJobAcrossCalibers(t *testing.T) {
	f := ruleFixture(t)
	f.setModule(t, func(m *model.ForecastModule) {
		m.DecisionSource = model.DecisionRule
		m.MinReplicas, m.MaxReplicas = 1, 100
		m.MinCPUMilli = 5500
		m.MaxCPUMilli = 0
	})
	d, err := f.svc.analysisFor(context.Background(), f.module, 0, time.Time{}, time.Time{})
	require.NoError(t, err)
	d.Recommend.CPU.Provisional = true
	rows := map[string]*model.RuleDecision{}
	for _, key := range []string{"", "P90", "P95", "P99"} {
		m := *f.module
		m.RecCaliber = key
		rows[key] = ruleRowOf(&m, d, d.At)
	}
	applyRuleFigures(f.module, d)
	for key, row := range rows {
		cpu, cl, _ := atCaliber(d.Recommend.CPU, key)
		mem, ml, _ := atCaliber(d.Recommend.Memory, key)
		require.Equal(t, float64(row.CPURecommendedMilli)/1000, cpu)
		require.Equal(t, float64(row.CPULimitMilli)/1000, cl)
		require.Equal(t, float64(row.MemoryRecommendedBytes), mem)
		require.Equal(t, float64(row.MemoryLimitBytes), ml)
		plan := d.Recommend.ReplicaPlan
		if key != "" {
			plan = plan.ByCaliber[key]
		}
		require.Equal(t, plan.Current, plan.Needed)
		require.Equal(t, row.RecommendedReplicas, plan.Needed)
		require.Equal(t, row.ThisRound, plan.ThisRound)
	}
}
