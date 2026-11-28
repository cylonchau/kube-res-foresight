package forecastsvc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
)

// A Pod with a lot of memory for its CPU suits memory-intensive nodes, else CPU-intensive ones; with pools configured the best fitting pool is named, and the figures are those of the basis
// of the module.
func TestTheKindOfNodeARecommendedPodSuits(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.NodePool{}))
	result := func(suggested, p90 float64) *overprovision.Result {
		return &overprovision.Result{Suggested: suggested, Candidates: []overprovision.Candidate{{Name: "P90", Suggested: p90, Needed: p90}}}
	}
	window := &WindowOverprovision{CPU: result(0.2, 0.1), Memory: result(float64(4<<30), float64(1<<30))}

	got := f.svc.nodeAdviceOf(ctx, f.module, window)
	require.NotNil(t, got)
	assert.Equal(t, model.NodePoolMemory, got.Kind, "4 GiB for 0.2 cores is 20 GiB per core")
	assert.InDelta(t, 20, got.GiBPerCore, 0.01)
	assert.Nil(t, got.Pools, "no pool configured")

	busy := &WindowOverprovision{CPU: result(2, 2), Memory: result(float64(3<<30), float64(3<<30))}
	assert.Equal(t, model.NodePoolCPU, f.svc.nodeAdviceOf(ctx, f.module, busy).Kind)

	require.NoError(t, f.db.Create(&model.NodePool{Name: "mem", Kind: model.NodePoolMemory, Enabled: true, NodeCPUMilli: 4000, NodeMemoryBytes: 32 << 30, NodeSelector: map[string]string{"pool": "mem"}}).Error)
	got = f.svc.nodeAdviceOf(ctx, f.module, window)
	require.NotNil(t, got.Pools)
	require.NotNil(t, got.Pools.Pool)
	assert.Equal(t, "mem", got.Pools.Pool.Name)

	m := *f.module
	m.RecCaliber = model.CaliberP90
	got = f.svc.nodeAdviceOf(ctx, &m, window)
	assert.EqualValues(t, 100, got.CPUMilli, "the figures of the basis of the module")
	assert.EqualValues(t, 1<<30, got.MemoryBytes)

	assert.Nil(t, f.svc.nodeAdviceOf(ctx, f.module, &WindowOverprovision{CPU: result(0, 0), Memory: result(1, 1)}), "no recommendation, no advice")
}
