package rdb

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// Two clusters may each have a module of the same name: a module is told apart by its cluster and its name together.
func TestTwoClustersCanHaveAModuleOfTheSameName(t *testing.T) {
	ctx := context.Background()
	dao := NewModuleDAO(moduleTestDB(t))
	mk := func(cluster, namespace string) error {
		m := &model.ForecastModule{PredictEnabled: true, Name: "h86-web", Cluster: cluster, Enabled: true, Namespace: namespace, Workload: "web"}
		require.NoError(t, m.Validate())
		return dao.Create(ctx, m)
	}
	require.NoError(t, mk("east", "prod"))
	require.NoError(t, mk("west", "prod"), "the same name and the same workload in another cluster is another module")
	assert.ErrorIs(t, mk("west", "prod2"), ErrNameTaken, "but the name is taken once in a cluster")

	east, total, err := dao.List(ctx, ModuleFilter{Cluster: "east"}, 1, 50)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, "east", east[0].Cluster)
	_, total, err = dao.List(ctx, ModuleFilter{Keyword: "h86"}, 1, 50)
	require.NoError(t, err)
	assert.EqualValues(t, 2, total, "without a cluster, both are listed")

	named, err := dao.NamedAs(ctx, "h86-web")
	require.NoError(t, err)
	assert.Len(t, named, 2)
	west, err := dao.ByNameIn(ctx, "h86-web", []string{"west"})
	require.NoError(t, err)
	assert.Equal(t, "west", west.Cluster, "the module of the name in the cluster asked")
}

// A list of what was filed under modules can be narrowed to the modules of one cluster, whatever they are named.
func TestRecordsCanBeNarrowedToTheModulesOfOneCluster(t *testing.T) {
	ctx := context.Background()
	db := moduleTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.ScalingExecution{}, &model.Cluster{}))
	dao := NewModuleDAO(db)
	predictions := NewPredictionDAO(db)
	mk := func(cluster string) *model.ForecastModule {
		m := &model.ForecastModule{PredictEnabled: true, Name: "h86-web", Cluster: cluster, Enabled: true, Namespace: "prod", Workload: "web"}
		require.NoError(t, m.Validate())
		require.NoError(t, dao.Create(ctx, m))
		return m
	}
	east, west := mk("east"), mk("west")
	for _, m := range []*model.ForecastModule{east, east, west} {
		require.NoError(t, db.Create(&model.ScalingExecution{ModuleID: m.ID, Namespace: "prod", Current: 1, Desired: 2, Action: "ScaleUp", Result: "applied", Source: model.ScalingSourceOperator}).Error)
	}
	rows, total, err := predictions.SearchExecutions(ctx, ExecutionFilter{Cluster: "east"}, 1, 50)
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)
	for _, row := range rows {
		assert.Equal(t, east.ID, row.ModuleID)
	}
	_, total, err = predictions.SearchExecutions(ctx, ExecutionFilter{Cluster: "west"}, 1, 50)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	_, total, err = predictions.SearchExecutions(ctx, ExecutionFilter{}, 1, 50)
	require.NoError(t, err)
	assert.EqualValues(t, 3, total, "without a cluster, all of them")
}

func TestExecutionChangesFilterPreservesHoldsBeforePaging(t *testing.T) {
	db := moduleTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.ScalingExecution{}))
	for _, result := range []string{model.ExecHeld, model.ExecError, model.ExecConflict, model.ExecApplied, model.ExecObserved} {
		require.NoError(t, db.Create(&model.ScalingExecution{Action: "None", Result: result, Current: 3, Desired: 3}).Error)
	}
	require.NoError(t, db.Create(&model.ScalingExecution{Action: "ScaleUp", Result: model.ExecApplied, Current: 3, Desired: 4}).Error)
	rows, total, err := NewPredictionDAO(db).SearchExecutions(context.Background(), ExecutionFilter{ChangesOnly: true}, 1, 4)
	require.NoError(t, err)
	require.EqualValues(t, 4, total)
	require.Len(t, rows, 4)
	for _, r := range rows {
		if r.Action == "None" {
			assert.Contains(t, []string{model.ExecHeld, model.ExecConflict, model.ExecError}, r.Result)
		}
	}
}

func TestSnapshotIncludesSpecOnlyChangesBeforePaging(t *testing.T) {
	db := moduleTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.ScalingExecution{}))
	for _, reason := range []string{"decision from platform:rule", "decision from platform:rule; Pod spec written (app: cpu limit 800m)"} {
		require.NoError(t, db.Create(&model.ScalingExecution{ModuleID: 5, DecisionVersion: 3, Action: "None", Current: 3, Desired: 3, Result: model.ExecApplied, Reason: reason}).Error)
	}
	rows, total, err := NewPredictionDAO(db).SearchExecutions(context.Background(), ExecutionFilter{ModuleID: 5, ChangesOnly: true, VersionFrom: 3, VersionUntil: 4}, 1, 8)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, rows, 1)
	assert.Contains(t, rows[0].Reason, "Pod spec written")
}
