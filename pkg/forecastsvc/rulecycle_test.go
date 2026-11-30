package forecastsvc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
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
