package rdb

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// RecommendationResultDAO stores what the recommendation mode keeps of its own: the results of every cycle and the records of the cycles.
type RecommendationResultDAO struct{ db *gorm.DB }

func NewRecommendationResultDAO(db *gorm.DB) *RecommendationResultDAO {
	return &RecommendationResultDAO{db: db}
}

// SaveCycle stores the results of one cycle of a module (one per basis) and the record of the cycle together.
func (dao *RecommendationResultDAO) SaveCycle(ctx context.Context, results []*model.RecommendationResult, run *model.RecommendationRun) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(results) > 0 {
			if err := tx.Create(&results).Error; err != nil {
				return err
			}
		}
		if run != nil {
			return tx.Create(run).Error
		}
		return nil
	})
}

// LatestCycles returns the rows of the newest cycle of each of the modules, by module id.
func (dao *RecommendationResultDAO) LatestCycles(ctx context.Context, moduleIDs []uint) (map[uint][]*model.RecommendationResult, error) {
	out := map[uint][]*model.RecommendationResult{}
	for _, id := range moduleIDs {
		var newest []*model.RecommendationResult
		if err := dao.db.WithContext(ctx).Where("module_id = ?", id).Order("computed_at DESC").Order("id DESC").Limit(1).Find(&newest).Error; err != nil {
			return nil, err
		}
		if len(newest) == 0 {
			continue
		}
		var rows []*model.RecommendationResult
		if err := dao.db.WithContext(ctx).Where("module_id = ? AND computed_at = ?", id, newest[0].ComputedAt).Order("id ASC").Find(&rows).Error; err != nil {
			return nil, err
		}
		out[id] = rows
	}
	return out, nil
}

// RunFilter narrows the records of the cycles.
type RunFilter struct {
	ModuleID uint
	Status   string
	Since    *time.Time
	Until    *time.Time
}

func (f RunFilter) apply(q *gorm.DB) *gorm.DB {
	if f.ModuleID != 0 {
		q = q.Where("module_id = ?", f.ModuleID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Since != nil {
		q = q.Where("started_at >= ?", f.Since.UTC())
	}
	if f.Until != nil {
		q = q.Where("started_at <= ?", f.Until.UTC())
	}
	return q
}

// Runs lists the records of the cycles, newest first, and how many there are of each status within the same filter but the status.
func (dao *RecommendationResultDAO) Runs(ctx context.Context, f RunFilter, page, pageSize int) ([]*model.RecommendationRun, int64, map[string]int64, error) {
	q := f.apply(dao.db.WithContext(ctx).Model(&model.RecommendationRun{}))
	var total int64
	if err := countBounded(q, &total); err != nil {
		return nil, 0, nil, err
	}
	page, pageSize = normalizePage(page, pageSize)
	var list []*model.RecommendationRun
	if err := q.Order("started_at DESC").Order("id DESC").Offset(pageOffset(page, pageSize)).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, nil, err
	}
	all := f
	all.Status = ""
	var counts []struct {
		Status string
		N      int64
	}
	if err := all.apply(dao.db.WithContext(ctx).Model(&model.RecommendationRun{})).Select("status, COUNT(*) AS n").Group("status").Scan(&counts).Error; err != nil {
		return nil, 0, nil, err
	}
	by := map[string]int64{model.RunComputed: 0, model.RunUncertain: 0, model.RunFailed: 0}
	for _, c := range counts {
		by[c.Status] = c.N
	}
	return list, total, by, nil
}

// LatestRuns returns the record of the newest cycle of each of the modules that have one, by module id.
func (dao *RecommendationResultDAO) LatestRuns(ctx context.Context, moduleIDs []uint) (map[uint]*model.RecommendationRun, error) {
	out := map[uint]*model.RecommendationRun{}
	for _, id := range moduleIDs {
		var newest []*model.RecommendationRun
		if err := dao.db.WithContext(ctx).Where("module_id = ?", id).Order("started_at DESC").Order("id DESC").Limit(1).Find(&newest).Error; err != nil {
			return nil, err
		}
		if len(newest) > 0 {
			out[id] = newest[0]
		}
	}
	return out, nil
}

// Prune deletes the results and the cycle records older than before, at most limit rows of each table at a time.
func (dao *RecommendationResultDAO) Prune(ctx context.Context, before time.Time, limit int) error {
	for _, t := range []struct {
		row    any
		column string
	}{
		{&model.RecommendationResult{}, "computed_at"},
		{&model.RecommendationRun{}, "started_at"},
	} {
		var ids []uint
		if err := dao.db.WithContext(ctx).Model(t.row).Where(t.column+" < ?", before.UTC()).Order("id ASC").Limit(limit).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			continue
		}
		if err := dao.db.WithContext(ctx).Where("id IN ?", ids).Delete(t.row).Error; err != nil {
			return err
		}
	}
	return nil
}
