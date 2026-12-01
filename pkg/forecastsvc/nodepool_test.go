package forecastsvc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/nodepool"
)

func gibOf(n int64) int64 { return n << 30 }

// A module that uses node pools gets a pool of the type of its resource class with the recommendation, and the answer says why; a module that does not gets none.
func TestTheRecommendationNamesANodePoolOfTheModulesClass(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.NodePool{}, &model.RuleDecision{}))
	require.NoError(t, f.db.Create(&model.NodePool{Name: "compute", Kind: model.ResourceClassCPU, Enabled: true, NodeSelector: map[string]string{"pool": "compute"}}).Error)
	require.NoError(t, f.db.Create(&model.NodePool{Name: "highmem", Kind: model.ResourceClassMemory, Enabled: true, NodeSelector: map[string]string{"pool": "highmem"}}).Error)
	f.dynamic(t, func(m *model.ForecastModule) {
		m.PredictEnabled, m.NodePoolEnabled = false, false
		m.FallbackCPUMilli, m.FallbackMemoryBytes = 200, gibOf(4)
	})

	rec, detail, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Nil(t, detail.NodePool, "a module that does not use pools is told of none")
	assert.Zero(t, rec.NodePoolID)

	// a module with no class yet is given no pool, and told why
	f.dynamic(t, func(m *model.ForecastModule) { m.NodePoolEnabled = true })
	rec, detail, err = f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	require.NotNil(t, detail.NodePool)
	assert.Nil(t, detail.NodePool.Pool)
	assert.Equal(t, nodepool.CodeNoClass, detail.NodePool.Code)
	assert.Zero(t, rec.NodePoolID)

	f.dynamic(t, func(m *model.ForecastModule) { m.NodePoolEnabled, m.ResourceClass = true, model.ResourceClassMemory })
	rec, detail, err = f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	require.NotNil(t, detail.NodePool)
	require.NotNil(t, detail.NodePool.Pool, detail.NodePool.Reason)
	assert.Equal(t, "highmem", detail.NodePool.Pool.Name, detail.NodePool.Reason)
	assert.Equal(t, "highmem", rec.NodePool)
	assert.NotZero(t, rec.NodePoolID)
	assert.Equal(t, map[string]string{"pool": "highmem"}, detail.NodePool.Pool.NodeSelector)
}
