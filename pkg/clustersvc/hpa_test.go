package clustersvc

import (
	"context"
	"testing"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/clusteragent"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// What an autoscaler decides for the workload of a module is a scaling record of that module, with the autoscaler as its source, kept once however often it is sent.
func TestAnAutoscalersDecisionIsAScalingRecordOfItsModule(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.ScalingExecution{}, &model.MetricSource{}))
	f.svc.Modules, f.svc.Executions = rdb.NewModuleDAO(f.db), rdb.NewPredictionDAO(f.db)
	module := &model.ForecastModule{Name: "shop-api", Namespace: "shop", Workload: "shop-api", WorkloadKind: model.KindDeployment}
	require.NoError(t, f.db.Create(module).Error)

	n := func(v int32) *int32 { return &v }
	at := t0.Add(-time.Hour)
	decided := change("h-1", clusteragent.KindHPA, "shop", "shop-api-hpa", "desired", "3", "5", at)
	decided.Reasons = []clusteragent.Reason{{Source: clusteragent.SourceHPACondition, Reason: "ValidMetricFound", Message: "cpu above target"}}
	decided.Snapshot = &clusteragent.Snapshot{Target: "Deployment/shop-api", Min: n(2), Max: n(10), Current: n(3), Desired: n(5), Metrics: []string{"cpu 92% / 70%"}}
	// the first decision of a new autoscaler starts from 0 desired: it is read against the replicas the workload had, and one that moves nothing is not a record
	first := change("h-2", clusteragent.KindHPA, "shop", "shop-api-hpa", "desired", "0", "5", at.Add(time.Minute))
	first.Snapshot = &clusteragent.Snapshot{Target: "Deployment/shop-api", Current: n(5)}
	other := change("h-3", clusteragent.KindHPA, "shop", "web-hpa", "desired", "1", "2", at)
	other.Snapshot = &clusteragent.Snapshot{Target: "Deployment/web", Current: n(1)}

	f.ingest(t, f.def, decided, first, other)
	f.ingest(t, f.def, decided)

	var rows []model.ScalingExecution
	require.NoError(t, f.db.Find(&rows).Error)
	require.Len(t, rows, 1, "one decision that moved the replicas of a module's workload")
	row := rows[0]
	assert.Equal(t, module.ID, row.ModuleID)
	assert.Equal(t, model.ScalingSourceHPA, row.Source)
	assert.Equal(t, []any{3, 5, "ScaleUp", model.ExecApplied}, []any{row.Current, row.Desired, row.Action, row.Result})
	assert.Equal(t, []any{"shop-api-hpa", 2, 10, 3}, []any{row.HPAName, row.HPAMin, row.HPAMax, row.HPAReplicas})
	assert.Equal(t, "cpu 92% / 70%", row.HPAMetrics)
	assert.Contains(t, row.Reason, "cpu above target")
	assert.Equal(t, at, row.CreatedAt.UTC(), "dated when the autoscaler acted")

	// the records of the platform's own actions are read apart
	list, total, err := rdb.NewPredictionDAO(f.db).SearchExecutions(ctx, rdb.ExecutionFilter{Source: model.ScalingSourceOperator}, 1, 10)
	require.NoError(t, err)
	assert.Zero(t, total)
	assert.Empty(t, list)
	reports, _, err := rdb.NewPredictionDAO(f.db).ExecutionsBetween(ctx, module.ID, at.Add(-time.Hour), t0)
	require.NoError(t, err)
	assert.Empty(t, reports, "it is no report of the operator")

	// the records stand in the order the changes were made, whenever they were stored
	earlier := &model.ScalingExecution{CreatedAt: at.Add(-time.Minute), ModuleID: module.ID, Namespace: "shop", Scaler: "shop-api", TargetKind: "Deployment", TargetName: "shop-api", Current: 2, Desired: 3,
		Action: "ScaleUp", Result: model.ExecApplied}
	require.NoError(t, f.db.Create(earlier).Error)
	list, _, err = rdb.NewPredictionDAO(f.db).SearchExecutions(ctx, rdb.ExecutionFilter{}, 1, 10)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, []string{model.ScalingSourceHPA, model.ScalingSourceOperator}, []string{list[0].Source, list[1].Source})
}
