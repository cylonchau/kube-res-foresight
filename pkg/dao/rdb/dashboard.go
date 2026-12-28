package rdb

import (
	"context"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// AllModules returns every module, enabled or not, without its sources: the home page counts them and looks at their state.
func (dao *ModuleDAO) AllModules(ctx context.Context) ([]*model.ForecastModule, error) {
	var list []*model.ForecastModule
	err := dao.db.WithContext(ctx).Order("id ASC").Find(&list).Error
	return list, err
}

// AllRunStates returns the remembered state of every module that has one, by module id.
func (dao *RunStateDAO) AllRunStates(ctx context.Context) (map[uint]*model.ModuleRunState, error) {
	var list []*model.ModuleRunState
	if err := dao.db.WithContext(ctx).Find(&list).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]*model.ModuleRunState, len(list))
	for _, st := range list {
		out[st.ModuleID] = st
	}
	return out, nil
}

// LatestRecommendations returns the newest recommendation of every module that has one, by module id (one query, whatever the number
// of modules).
func (dao *PredictionDAO) LatestRecommendations(ctx context.Context) (map[uint]*model.Recommendation, error) {
	newest := dao.db.WithContext(ctx).Model(&model.Recommendation{}).Select("MAX(id)").Group("module_id")
	var list []*model.Recommendation
	if err := dao.db.WithContext(ctx).Where("id IN (?)", newest).Find(&list).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]*model.Recommendation, len(list))
	for _, r := range list {
		out[r.ModuleID] = r
	}
	return out, nil
}

// AppliedExecutionsInWindow are the replica changes the operator made, for every module, at or after a time, oldest first.
func (dao *PredictionDAO) AppliedExecutionsInWindow(ctx context.Context, since time.Time) ([]*model.ScalingExecution, error) {
	var list []*model.ScalingExecution
	err := dao.db.WithContext(ctx).Where("result = ? AND created_at >= ? AND source <> ?", model.ExecApplied, since, model.ScalingSourceHPA).Order("created_at ASC, id ASC").
		Limit(20000).Find(&list).Error
	return list, err
}

// CountFailedTrainings counts the forecast runs that failed at or after a time, for every module.
func (dao *PredictionDAO) CountFailedTrainings(ctx context.Context, since time.Time) (int64, error) {
	var n int64
	err := dao.db.WithContext(ctx).Model(&model.TrainingRun{}).Where("status = ? AND created_at >= ?", "failed", since).Count(&n).Error
	return n, err
}

// WalkScaling streams only the columns used for the dashboard and scrape. No per-module query or list page limit.
func (dao *PredictionDAO) WalkScaling(ctx context.Context, from, to time.Time, applied bool, visit func(*model.ScalingExecution)) error {
	q := dao.db.WithContext(ctx).Model(&model.ScalingExecution{}).
		Select("id", "module_id", "current", "desired", "created_at", "action", "result", "degrade_state").
		Where("created_at >= ? AND created_at <= ? AND source <> ?", from, to, model.ScalingSourceHPA)
	if applied {
		q = q.Where("result = ?", model.ExecApplied)
	}
	rows, err := q.Order("created_at ASC, id ASC").Rows()
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var e model.ScalingExecution
		if err := rows.Scan(&e.ID, &e.ModuleID, &e.Current, &e.Desired, &e.CreatedAt, &e.Action, &e.Result, &e.DegradeState); err != nil {
			return err
		}
		visit(&e)
	}
	return rows.Err()
}

// ImpactModules omits the training, prediction and policy fields from dashboard reads.
func (dao *ModuleDAO) ImpactModules(ctx context.Context, summary bool) ([]*model.ForecastModule, error) {
	columns := []string{"id"}
	if !summary {
		columns = append(columns, "cluster", "name", "namespace", "workload_kind", "workload", "pod_cpu_request_milli", "pod_memory_request_bytes")
	}
	var rows []*model.ForecastModule
	err := dao.db.WithContext(ctx).Select(columns).Find(&rows).Error
	return rows, err
}
