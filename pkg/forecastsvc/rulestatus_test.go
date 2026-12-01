package forecastsvc

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/collector"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/decision"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// The formula gives the replicas with the Requests the Pods have and the Requests with the replicas that run: a module the platform scales and sets the spec of takes one of
// the two, never both.
func TestAnAutoModuleChangesOneThingAtATime(t *testing.T) {
	rule := func(replicas int64, memoryFloored bool) *decision.Recommendation {
		return &decision.Recommendation{
			Replicas:    decision.Field{Set: true, Value: replicas, Source: decision.SourceRule},
			CPUMilli:    decision.Field{Set: true, Value: 1200, Source: decision.SourceRule},
			MemoryBytes: decision.Field{Set: true, Value: 1 << 30, Source: decision.SourceRule, Floored: memoryFloored},
		}
	}
	auto := &model.ForecastModule{Mode: model.ModeAuto, WorkloadKind: model.KindDeployment, DecisionSource: model.DecisionRule}

	rec, d := rule(3, false), &RuleDetail{}
	oneWayAtATime(auto, rec, 10, d)
	assert.True(t, rec.Replicas.Set, "the replicas change")
	assert.False(t, rec.CPUMilli.Set, "and the Requests stay: 3 Pods with the smaller Requests would carry a fraction of the use")
	assert.False(t, rec.MemoryBytes.Set)
	assert.Equal(t, decision.SourceOriginal, rec.CPUMilli.Source)
	assert.Contains(t, rec.CPUMilli.Reason, "from 10 to 3")
	assert.True(t, d.ReplicasFirst)

	rec, d = rule(10, false), &RuleDetail{}
	oneWayAtATime(auto, rec, 10, d)
	assert.True(t, rec.CPUMilli.Set && rec.MemoryBytes.Set, "the replicas stay: the Pod is what changes")
	assert.False(t, d.ReplicasFirst)

	rec = rule(12, true)
	oneWayAtATime(auto, rec, 10, &RuleDetail{})
	assert.True(t, rec.MemoryBytes.Set, "the memory an OOM kill asks for is raised whatever happens")
	assert.False(t, rec.CPUMilli.Set)

	for _, mode := range []string{model.ModeRecommend, model.ModeAdmission} {
		rec = rule(3, false)
		oneWayAtATime(&model.ForecastModule{Mode: mode, WorkloadKind: model.KindDeployment}, rec, 10, &RuleDetail{})
		assert.True(t, rec.CPUMilli.Set, "%s applies no replicas: both figures stand", mode)
	}
}

// A data source that answers nothing of the use gives no calculation: the one before stands, the cycle says why, and the module is degraded only once the one before is too old.
func TestADataSourceThatAnswersNothingKeepsTheCalculationBeforeIt(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	f.setModule(t, func(m *model.ForecastModule) {
		m.Mode, m.DecisionSource, m.PredictEnabled, m.MinReplicas, m.MaxReplicas = model.ModeRecommend, model.DecisionRule, false, 1, 100
	})
	first, err := f.svc.RuleDecide(ctx, f.module.ID)
	require.NoError(t, err)

	working := f.svc.NewQuerier
	f.svc.NewQuerier = func(*model.Datasource) (collector.RangeQuerier, error) {
		return nil, errors.New("dial tcp: connection refused")
	}
	_, err = f.svc.RuleDecide(ctx, f.module.ID)
	require.ErrorContains(t, err, "did not answer the usage metrics")
	last, err := f.svc.Rules.Latest(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, first.ID, last.ID, "no calculation without figures takes the place of one with them")
	m, err := f.svc.Modules.Get(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Empty(t, f.svc.RuleStatusOf(ctx, m).Kind, "the one before is recent enough")

	require.NoError(t, f.db.Model(&model.RuleDecision{}).Where("id = ?", first.ID).Update("checked_at", f.svc.now().Add(-RuleMaxAge-time.Minute)).Error)
	status := f.svc.RuleStatusOf(ctx, m)
	assert.Equal(t, RuleStale, status.Kind)
	assert.Contains(t, status.Why, "connection refused", "the reason says what the last cycle met")
	runs, _, _, err := f.svc.Results.Runs(ctx, rdb.RunFilter{ModuleID: f.module.ID}, 1, 5)
	require.NoError(t, err)
	assert.Equal(t, model.RunFailed, runs[0].Status)
	f.svc.NewQuerier = working
}

// A module in auto mode whose operator has not been heard from says so.
func TestAModuleWhoseOperatorIsAwaySaysSo(t *testing.T) {
	f := ruleFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.Cluster{}))
	dao := rdb.NewClusterDAO(f.db)
	cluster, err := dao.EnsureDefault(ctx, "main")
	require.NoError(t, err)
	f.svc.Clusters = dao
	m := &model.ForecastModule{ID: f.module.ID, Enabled: true, Mode: model.ModeAuto, WorkloadKind: model.KindDeployment}
	say := func() rdb.ModuleSummary {
		summaries := map[uint]rdb.ModuleSummary{m.ID: {State: model.StateNormal}}
		require.NoError(t, f.svc.WithOperators(ctx, []*model.ForecastModule{m}, summaries))
		return summaries[m.ID]
	}
	got := say()
	assert.Equal(t, model.StateOperatorOffline, got.State, "never heard from")
	require.NoError(t, dao.Touch(ctx, cluster.Name, "op-0", f.svc.now().Add(-time.Minute)))
	got = say()
	assert.Equal(t, model.StateNormal, got.State)
	assert.False(t, got.OperatorOffline)
	require.NoError(t, dao.Touch(ctx, cluster.Name, "op-0", f.svc.now().Add(-OperatorOfflineAfter-time.Minute)))
	assert.Equal(t, model.StateOperatorOffline, say().State)
	assert.Equal(t, model.StateDegraded, model.WithOperator(model.StateDegraded, m, true), "a degraded module keeps saying that")
	m.Mode = model.ModeAdmission
	assert.Equal(t, model.StateNormal, say().State, "nothing scales it: no operator is needed")
}
