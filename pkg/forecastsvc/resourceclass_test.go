package forecastsvc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/nodepool"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
)

// testRules are the defaults: CPU-intensive below 2 GiB per core, memory-intensive from 6, GPU-intensive from half a card; P90, P95, P99 aim at 80, 85 and 110 percent.
func testRules() ClassRules { return classRules(2, 6, 0.5, overprovision.DefaultParams()) }

// used is a calculation of a Pod that uses the same at every percentile.
func used(cores, gib float64) *model.RuleDecision {
	return &model.RuleDecision{CPUP90: cores, CPUP95: cores, CPUP99: cores, MemoryP90: gib * (1 << 30), MemoryP95: gib * (1 << 30), MemoryP99: gib * (1 << 30), Period: "7d"}
}

// The class compares the memory and the CPU a Pod uses with each other: neither figure on its own says anything.
func TestTheClassIsTheMemoryOfAPodAgainstItsCPU(t *testing.T) {
	for _, c := range []struct {
		name       string
		cores, gib float64
		class      string
		perCore    float64
	}{
		{"a little CPU and much more memory", 0.5, 4, model.ResourceClassMemory, 8},
		{"much CPU and little memory", 4, 4, model.ResourceClassCPU, 1},
		// 2.9 cores and 6.18 GiB: both figures are large, and neither is far ahead of the other
		{"comparable needs", 2.9, 6.18, model.ResourceClassBalanced, 6.18 / 2.9},
		{"the same need in a Pod a tenth the size", 0.29, 0.618, model.ResourceClassBalanced, 6.18 / 2.9},
		{"at the lower threshold", 2, 4, model.ResourceClassBalanced, 2},
		{"at the upper threshold", 1, 6, model.ResourceClassMemory, 6},
	} {
		got := classAt(&model.ForecastModule{}, used(c.cores, c.gib), model.CaliberP95, testRules())
		assert.Equal(t, c.class, got.Class, c.name)
		assert.InDelta(t, c.perCore, got.GiBPerCore, 1e-9, c.name)
		assert.Equal(t, ClassFromUsage, got.From, c.name)
		assert.Equal(t, "7d", got.Period)
	}
	for name, last := range map[string]*model.RuleDecision{"no calculation": nil, "no CPU use": used(0, 4), "no memory use": used(1, 0)} {
		got := classAt(&model.ForecastModule{}, last, model.CaliberMax, testRules())
		assert.Empty(t, got.Class, name)
		assert.Empty(t, got.From, name)
	}
}

// Each basis reads its own percentile, and MAX the largest need of the three for each resource.
func TestTheClassFollowsTheBasis(t *testing.T) {
	// the memory is steady; the CPU has a long tail
	row := &model.RuleDecision{CPUP90: 0.5, CPUP95: 1, CPUP99: 4, MemoryP90: 4 << 30, MemoryP95: 4 << 30, MemoryP99: 4 << 30}
	m := &model.ForecastModule{}
	assert.Equal(t, model.ResourceClassMemory, classAt(m, row, model.CaliberP90, testRules()).Class, "8 GiB per core")
	assert.Equal(t, model.ResourceClassBalanced, classAt(m, row, model.CaliberP95, testRules()).Class, "4 GiB per core")
	assert.Equal(t, model.ResourceClassCPU, classAt(m, row, model.CaliberP99, testRules()).Class, "1 GiB per core")

	max := classAt(m, row, model.CaliberMax, testRules())
	assert.Equal(t, "P99", max.CPUAt, "4 / 110% is the largest need of CPU")
	assert.Equal(t, "P90", max.MemoryAt, "4 / 80% is the largest need of memory")
	assert.InDelta(t, 4/1.10, max.CPUCores, 1e-9)
	assert.InDelta(t, 4/0.80*(1<<30), max.MemoryBytes, 1)
	assert.Equal(t, model.ResourceClassCPU, max.Class)
}

func TestTheGPUClassAndWhatIsSetOnTheModule(t *testing.T) {
	row := used(1, 8)
	row.GPUP90, row.GPUP95, row.GPUP99 = 0.2, 0.4, 0.9
	m := &model.ForecastModule{}
	assert.Equal(t, model.ResourceClassMemory, classAt(m, row, model.CaliberP90, testRules()).Class, "a fifth of a card is below the threshold")
	got := classAt(m, row, model.CaliberP99, testRules())
	assert.Equal(t, model.ResourceClassGPU, got.Class)
	assert.InDelta(t, 0.9, got.GPUCards, 1e-9)
	assert.Equal(t, model.ResourceClassGPU, classAt(m, row, model.CaliberMax, testRules()).Class)

	asks := classAt(&model.ForecastModule{MinGPU: 1}, nil, model.CaliberP95, testRules())
	assert.Equal(t, model.ResourceClassGPU, asks.Class, "a Pod that asks for GPUs runs only where they are")
	assert.Equal(t, ClassFromGPU, asks.From)

	set := classAt(&model.ForecastModule{ResourceClass: model.ResourceClassBalanced}, used(0.5, 8), model.CaliberP95, testRules())
	assert.Equal(t, model.ResourceClassBalanced, set.Class, "what is set on the module wins")
	assert.Equal(t, ClassFromModule, set.From)
	assert.InDelta(t, 16, set.GiBPerCore, 1e-9, "the measured figures stay beside it")
}

// The table of the resource dashboard, the page of the module, the node pool of the recommendation and the stored results say the same class: the Requests a workload is set to
// do not change it (a Pod that requests a lot of memory for its CPU and uses little of it is not memory-intensive for that).
func TestEveryPageSaysTheSameResourceClass(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.NodePool{}, &model.WorkloadConfig{}, &model.ClusterNodeLabel{}))
	f.svc.Inventory, f.svc.NodePools = rdb.NewInventoryDAO(f.db), rdb.NewNodePoolDAO(f.db)
	for _, kind := range model.ResourceClasses {
		require.NoError(t, f.db.Create(&model.NodePool{Name: "pool-" + kind, Kind: kind, Enabled: true, NodeSelector: map[string]string{"pool": kind}}).Error)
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
	byCaliber, err := f.svc.ClassesByCaliber(ctx, m)
	require.NoError(t, err)
	for _, r := range f.results(t) {
		assert.Equal(t, byCaliber[r.Caliber].Class, r.ResourceClass, "the result at "+r.Caliber)
	}
	for caliber, class := range byCaliber {
		assert.Equal(t, class, list.Rows[0].Classes[caliber], "the table at "+caliber)
		assert.Equal(t, class, advice.ByCaliber[caliber].ModuleClass, "the page of the module at "+caliber)
		require.NotNil(t, advice.ByCaliber[caliber].Pools.Pool)
		assert.Equal(t, class.Class, advice.ByCaliber[caliber].Pools.Pool.Kind, "the pool at "+caliber)
	}
	rec, detail, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	require.NotNil(t, detail.NodePool)
	require.NotNil(t, detail.NodePool.Pool, detail.NodePool.Reason)
	assert.Equal(t, want.Class, detail.NodePool.Class)
	assert.Equal(t, detail.NodePool.Pool.Name, rec.NodePool)

	// a cluster that reports its node labels leaves out a pool it has no node of
	other := model.ResourceClassCPU
	if want.Class == model.ResourceClassCPU {
		other = model.ResourceClassMemory
	}
	require.NoError(t, f.db.Create(&model.ClusterNodeLabel{Cluster: "default", Node: "n1", Labels: map[string]string{"pool": other}, ObservedAt: f.svc.now()}).Error)
	advice = f.svc.nodeAdviceOf(ctx, m)
	assert.Nil(t, advice.Pools.Pool)
	assert.Equal(t, nodepool.CodeNoNode, advice.Pools.Code)
}
