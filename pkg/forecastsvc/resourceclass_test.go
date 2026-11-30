package forecastsvc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/nodepool"
)

// The class of a module is the one set on it, else the memory per core of the use at P95 of its newest calculation; with neither it has none.
func TestTheResourceClassIsTheOneSetElseThatOfTheMeasuredUse(t *testing.T) {
	calc := func(cores, gib float64) *model.RuleDecision {
		return &model.RuleDecision{CPUP95: cores, MemoryP95: gib * (1 << 30), Period: "7d"}
	}
	got := classOf(&model.ForecastModule{}, calc(0.5, 4), 4)
	assert.Equal(t, model.ResourceClassMemory, got.Class, "8 GiB per core")
	assert.Equal(t, ClassFromUsage, got.From)
	assert.InDelta(t, 8, got.GiBPerCore, 1e-9)
	assert.Equal(t, "7d", got.Period)

	got = classOf(&model.ForecastModule{}, calc(2, 4), 4)
	assert.Equal(t, model.ResourceClassCPU, got.Class, "2 GiB per core")

	got = classOf(&model.ForecastModule{ResourceClass: model.ResourceClassMemory}, calc(2, 4), 4)
	assert.Equal(t, model.ResourceClassMemory, got.Class, "what is set on the module wins")
	assert.Equal(t, ClassFromModule, got.From)
	assert.InDelta(t, 2, got.GiBPerCore, 1e-9, "the measured figures stay beside it")

	for name, last := range map[string]*model.RuleDecision{"no calculation": nil, "no CPU use": calc(0, 4), "no memory use": calc(1, 0)} {
		got = classOf(&model.ForecastModule{}, last, 4)
		assert.Empty(t, got.Class, name)
		assert.Empty(t, got.From, name)
	}
}

// The table of the resource dashboard, the page of the module, the node pool of the recommendation and the stored results say the same class: the Requests a workload is set to
// do not change it (a Pod that requests a lot of memory for its CPU and uses little of it is not memory-intensive for that).
func TestEveryPageSaysTheSameResourceClass(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.NodePool{}, &model.WorkloadConfig{}, &model.ClusterNodeLabel{}))
	f.svc.Inventory, f.svc.NodePools = rdb.NewInventoryDAO(f.db), rdb.NewNodePoolDAO(f.db)
	for _, p := range []model.NodePool{{Name: "compute", Kind: model.NodePoolCPU, Enabled: true, NodeSelector: map[string]string{"pool": "compute"}},
		{Name: "highmem", Kind: model.NodePoolMemory, Enabled: true, NodeSelector: map[string]string{"pool": "highmem"}}} {
		pool := p
		require.NoError(t, f.db.Create(&pool).Error)
	}
	// the Pod template requests 16 GiB for a tenth of a core
	require.NoError(t, f.db.Create(&model.WorkloadConfig{ModuleID: f.module.ID, ObservedAt: f.svc.now(), Desired: 4, Ready: 4,
		Containers: `[{"name":"app","requests":{"cpu_milli":100,"memory_bytes":17179869184},"limits":{}}]`, Pods: "[]"}).Error)
	f.setModule(t, func(m *model.ForecastModule) {
		m.DecisionSource, m.PredictEnabled, m.NodePoolEnabled, m.Mode = model.DecisionRule, false, true, model.ModeRecommend
		m.MinReplicas, m.MaxReplicas = 1, 100
	})

	_, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)
	m, err := f.svc.Modules.Get(ctx, f.module.ID)
	require.NoError(t, err)
	want, err := f.svc.ClassOf(ctx, m)
	require.NoError(t, err)
	require.NotEmpty(t, want.Class)
	require.Equal(t, ClassFromUsage, want.From)

	list, err := f.svc.OverprovisionResources(ctx)
	require.NoError(t, err)
	assert.Equal(t, want, list.Rows[0].Class, "the table")
	advice := f.svc.nodeAdviceOf(ctx, m)
	require.NotNil(t, advice)
	assert.Equal(t, want.Class, advice.Class, "the page of the module")
	require.NotNil(t, advice.Pools)
	require.NotNil(t, advice.Pools.Pool, advice.Pools.Reason)
	assert.Equal(t, want.Class, advice.Pools.Pool.Kind)
	for _, r := range f.results(t) {
		assert.Equal(t, want.Class, r.ResourceClass, "the result at "+r.Caliber)
	}
	rec, detail, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	require.NotNil(t, detail.NodePool)
	require.NotNil(t, detail.NodePool.Pool, detail.NodePool.Reason)
	assert.Equal(t, want.Class, detail.NodePool.Class)
	assert.Equal(t, detail.NodePool.Pool.Name, rec.NodePool)

	// a cluster that reports its node labels leaves out a pool it has no node of
	other := "compute"
	if want.Class == model.ResourceClassCPU {
		other = "highmem"
	}
	require.NoError(t, f.db.Create(&model.ClusterNodeLabel{Cluster: "default", Node: "n1", Labels: map[string]string{"pool": other}, ObservedAt: f.svc.now()}).Error)
	advice = f.svc.nodeAdviceOf(ctx, m)
	assert.Nil(t, advice.Pools.Pool)
	assert.Equal(t, nodepool.CodeNoNode, advice.Pools.Code)
}
