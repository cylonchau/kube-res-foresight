package forecastsvc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

func TestResourceImpactSummarisesHostsPodsAndEstimatedNodes(t *testing.T) {
	f := newFixture(t)
	require.NoError(t, f.db.AutoMigrate(&model.ClusterNodeSnapshot{}, &model.WorkloadConfig{}))
	ctx := context.Background()
	now := f.svc.now()
	f.setModule(t, func(m *model.ForecastModule) {
		m.PodCPURequestMilli = 2000
		m.PodMemoryRequestBytes = 4 << 30 // 4 GiB
	})

	// Two cluster node snapshots: 5 nodes 3 days ago, 4 nodes now (each 8 cores / 32 GiB allocatable).
	require.NoError(t, f.svc.Inventory.AddNodes(ctx, []model.ClusterNodeSnapshot{
		{ObservedAt: now.Add(-72 * time.Hour), Node: "n1", Ready: true, AllocCPUMilli: 8000, AllocMemoryBytes: 32 << 30},
		{ObservedAt: now.Add(-72 * time.Hour), Node: "n2", Ready: true, AllocCPUMilli: 8000, AllocMemoryBytes: 32 << 30},
		{ObservedAt: now.Add(-72 * time.Hour), Node: "n3", Ready: true, AllocCPUMilli: 8000, AllocMemoryBytes: 32 << 30},
		{ObservedAt: now.Add(-72 * time.Hour), Node: "n4", Ready: true, AllocCPUMilli: 8000, AllocMemoryBytes: 32 << 30},
		{ObservedAt: now.Add(-72 * time.Hour), Node: "n5", Ready: true, AllocCPUMilli: 8000, AllocMemoryBytes: 32 << 30},
		{ObservedAt: now.Add(-5 * time.Minute), Node: "n1", Ready: true, AllocCPUMilli: 8000, AllocMemoryBytes: 32 << 30},
		{ObservedAt: now.Add(-5 * time.Minute), Node: "n2", Ready: true, AllocCPUMilli: 8000, AllocMemoryBytes: 32 << 30},
		{ObservedAt: now.Add(-5 * time.Minute), Node: "n3", Ready: true, AllocCPUMilli: 8000, AllocMemoryBytes: 32 << 30},
		{ObservedAt: now.Add(-5 * time.Minute), Node: "n4", Ready: true, AllocCPUMilli: 8000, AllocMemoryBytes: 32 << 30},
	}))

	// Operator applied scaling executions: -6 pods, +2 pods => net -4 pods (8 cores / 16 GiB => 1.00 node by CPU).
	for _, ex := range []*model.ScalingExecution{
		{ModuleID: f.module.ID, Namespace: "prod", Scaler: "op", TargetKind: "Deployment", TargetName: "web", Current: 10, Desired: 4, Action: "ScaleDown", Result: model.ExecApplied, Source: model.ScalingSourceOperator, CreatedAt: now.Add(-48 * time.Hour)},
		{ModuleID: f.module.ID, Namespace: "prod", Scaler: "op", TargetKind: "Deployment", TargetName: "web", Current: 4, Desired: 6, Action: "ScaleUp", Result: model.ExecApplied, Source: model.ScalingSourceOperator, CreatedAt: now.Add(-24 * time.Hour)},
		// An HPA record and an older execution outside 7d should not be counted.
		{ModuleID: f.module.ID, Namespace: "prod", Scaler: "hpa", TargetKind: "Deployment", TargetName: "web", Current: 6, Desired: 2, Action: "ScaleDown", Result: model.ExecApplied, Source: model.ScalingSourceHPA, CreatedAt: now.Add(-12 * time.Hour)},
		{ModuleID: f.module.ID, Namespace: "prod", Scaler: "op", TargetKind: "Deployment", TargetName: "web", Current: 12, Desired: 10, Action: "ScaleDown", Result: model.ExecApplied, Source: model.ScalingSourceOperator, CreatedAt: now.Add(-10 * 24 * time.Hour)},
	} {
		require.NoError(t, f.db.Create(ex).Error)
	}

	got, err := f.svc.ResourceImpact(ctx, 7, "")
	require.NoError(t, err)
	assert.Equal(t, 4, got.Nodes.Total)
	assert.Equal(t, 4, got.Nodes.Ready)
	assert.True(t, got.Nodes.HasTrend)
	assert.Equal(t, 5, got.Nodes.StartTotal)
	assert.Equal(t, 1, got.Nodes.ObservedDelta)
	assert.EqualValues(t, 8000, got.Nodes.AvgAllocCPUMilli)

	assert.Equal(t, 1, got.Totals.ActiveModules)
	assert.Equal(t, 1, got.Totals.ScaleUpCount)
	assert.Equal(t, 1, got.Totals.ScaleDownCount)
	assert.Equal(t, 2, got.Totals.PodsAdded)
	assert.Equal(t, 6, got.Totals.PodsReduced)
	assert.Equal(t, 4, got.Totals.NetPodsReduced)
	assert.EqualValues(t, 8000, got.Totals.SavedCPUMilli)
	assert.InDelta(t, 1.0, got.Totals.EstimatedNodesReduced, 1e-6)

	require.Len(t, got.Modules, 1)
	assert.Equal(t, 0.25, got.Modules[0].NodeSharePerPod)
	summary, err := f.svc.ClusterImpact(ctx, 7, "")
	require.NoError(t, err)
	assert.Empty(t, summary.Modules)
	assert.Equal(t, 1, summary.Totals.ScaleUpCount)
	assert.Equal(t, 1, summary.Totals.ScaleDownCount)
	assert.Equal(t, 4, summary.Nodes.Total)
	assert.Equal(t, 4, got.Modules[0].NetPodsReduced)
	assert.InDelta(t, 1.0, got.Modules[0].EstimatedNodesReduced, 1e-6)
}

func TestImpactUsesEachClustersNewestNodeCapacity(t *testing.T) {
	f := newFixture(t)
	require.NoError(t, f.db.AutoMigrate(&model.ClusterNodeSnapshot{}, &model.WorkloadConfig{}))
	ctx := context.Background()
	now := f.svc.now()
	f.setModule(t, func(m *model.ForecastModule) { m.Cluster = "west"; m.PodCPURequestMilli = 1000 })
	require.NoError(t, f.svc.Inventory.AddNodes(ctx, []model.ClusterNodeSnapshot{
		{Cluster: "west", Node: "one", ObservedAt: now.Add(-time.Hour), AllocCPUMilli: 2000},
		{Cluster: "west", Node: "one", ObservedAt: now.Add(-time.Minute), AllocCPUMilli: 4000},
		{Cluster: "east", Node: "two", ObservedAt: now, AllocCPUMilli: 16000},
	}))
	data, err := f.svc.ResourceImpact(ctx, 1, "")
	require.NoError(t, err)
	assert.Equal(t, 2, data.Nodes.Total)
	require.Len(t, data.Modules, 1)
	assert.Equal(t, 0.25, data.Modules[0].NodeSharePerPod)
	east, err := f.svc.ClusterImpact(ctx, 1, "east")
	require.NoError(t, err)
	assert.Equal(t, 1, east.Nodes.Total)
	assert.Zero(t, east.Totals.Modules)
}
