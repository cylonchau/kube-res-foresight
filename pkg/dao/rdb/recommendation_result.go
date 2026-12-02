package rdb

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// RecommendationResultDAO stores what the recommendation mode keeps of its own: the results of every cycle, the records of the cycles and the actual evaluations.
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

// ResultFilter narrows the results read.
type ResultFilter struct {
	ModuleID    uint
	Caliber     string
	AdoptedOnly bool
	Since       *time.Time
	Until       *time.Time
}

func (f ResultFilter) apply(q *gorm.DB) *gorm.DB {
	if f.ModuleID != 0 {
		q = q.Where("module_id = ?", f.ModuleID)
	}
	if f.Caliber != "" {
		q = q.Where("caliber = ?", f.Caliber)
	}
	if f.AdoptedOnly {
		q = q.Where("adopted = ?", true)
	}
	if f.Since != nil {
		q = q.Where("computed_at >= ?", f.Since.UTC())
	}
	if f.Until != nil {
		q = q.Where("computed_at <= ?", f.Until.UTC())
	}
	return q
}

// maxSeriesRows bounds the results read for one history chart: 90 days of ten-minute cycles at four bases.
const maxSeriesRows = 60000

// Series returns the results of a filter, oldest first, at most the newest maxSeriesRows.
func (dao *RecommendationResultDAO) Series(ctx context.Context, f ResultFilter) ([]*model.RecommendationResult, error) {
	var list []*model.RecommendationResult
	q := f.apply(dao.db.WithContext(ctx).Model(&model.RecommendationResult{})).Omit("formula")
	if err := q.Order("computed_at DESC").Order("id DESC").Limit(maxSeriesRows).Find(&list).Error; err != nil {
		return nil, err
	}
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list, nil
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

// CycleTimes are the times of the cycles of a module between two times that have a result a decision could be made of, newest first.
func (dao *RecommendationResultDAO) CycleTimes(ctx context.Context, moduleID uint, from, to time.Time) ([]time.Time, error) {
	var rows []*model.RecommendationResult
	err := dao.db.WithContext(ctx).Select("computed_at").Where("module_id = ? AND computed_at >= ? AND computed_at <= ? AND certain = ? AND adopted = ?", moduleID, from.UTC(), to.UTC(), true, true).
		Order("computed_at DESC").Limit(maxSeriesRows).Find(&rows).Error
	out := make([]time.Time, len(rows))
	for i, r := range rows {
		out[i] = r.ComputedAt
	}
	return out, err
}

// EvaluatedCycles are the times of the cycles of a module since a time that have an evaluation.
func (dao *RecommendationResultDAO) EvaluatedCycles(ctx context.Context, moduleID uint, since time.Time) ([]time.Time, error) {
	var rows []*model.RecommendationEvaluation
	err := dao.db.WithContext(ctx).Select("computed_at").Where("module_id = ? AND computed_at >= ? AND adopted = ?", moduleID, since.UTC(), true).
		Order("computed_at DESC").Limit(maxSeriesRows).Find(&rows).Error
	out := make([]time.Time, len(rows))
	for i, r := range rows {
		out[i] = r.ComputedAt
	}
	return out, err
}

// Cycle returns the rows of one cycle of a module.
func (dao *RecommendationResultDAO) Cycle(ctx context.Context, moduleID uint, at time.Time) ([]*model.RecommendationResult, error) {
	var rows []*model.RecommendationResult
	err := dao.db.WithContext(ctx).Where("module_id = ? AND computed_at = ?", moduleID, at).Order("id ASC").Find(&rows).Error
	return rows, err
}

// SaveEvaluations stores the evaluations of one cycle.
func (dao *RecommendationResultDAO) SaveEvaluations(ctx context.Context, rows []*model.RecommendationEvaluation) error {
	if len(rows) == 0 {
		return nil
	}
	return dao.db.WithContext(ctx).Create(&rows).Error
}

// RecEvaluationFilter narrows the actual evaluations; Covered "" is both, "yes" those that fitted, "no" those that did not.
type RecEvaluationFilter struct {
	ModuleID    uint
	Cluster     string
	Caliber     string
	Covered     string
	AdoptedOnly bool
	Since       *time.Time
	Until       *time.Time
}

func (f RecEvaluationFilter) apply(q *gorm.DB) *gorm.DB {
	if f.ModuleID != 0 {
		q = q.Where("module_id = ?", f.ModuleID)
	}
	q = onlyCluster(q, f.Cluster)
	if f.Caliber != "" {
		q = q.Where("caliber = ?", f.Caliber)
	}
	switch f.Covered {
	case "yes":
		q = q.Where("covered = ?", true)
	case "no":
		q = q.Where("covered = ?", false)
	}
	if f.AdoptedOnly {
		q = q.Where("adopted = ?", true)
	}
	if f.Since != nil {
		q = q.Where("computed_at >= ?", f.Since.UTC())
	}
	if f.Until != nil {
		q = q.Where("computed_at <= ?", f.Until.UTC())
	}
	return q
}

// Evaluations lists the actual evaluations, newest cycle first.
func (dao *RecommendationResultDAO) Evaluations(ctx context.Context, f RecEvaluationFilter, page, pageSize int) ([]*model.RecommendationEvaluation, int64, error) {
	q := f.apply(dao.db.WithContext(ctx).Model(&model.RecommendationEvaluation{}))
	var total int64
	if err := countBounded(q, &total); err != nil {
		return nil, 0, err
	}
	page, pageSize = normalizePage(page, pageSize)
	var list []*model.RecommendationEvaluation
	err := q.Order("computed_at DESC").Order("id ASC").Offset(pageOffset(page, pageSize)).Limit(pageSize).Find(&list).Error
	return list, total, err
}

// CaliberScore sums the actual evaluations of one basis of one module (ModuleID 0 when they are summed over modules).
type CaliberScore struct {
	ModuleID      uint    `json:"module_id"`
	Caliber       string  `json:"caliber"`
	Evaluations   int64   `json:"evaluations"`
	Covered       int64   `json:"covered"`
	CPUChecked    int64   `json:"cpu_checked"`
	CPUCovered    int64   `json:"cpu_covered"`
	CPUSpare      float64 `json:"cpu_spare"`
	MemoryChecked int64   `json:"memory_checked"`
	MemoryCovered int64   `json:"memory_covered"`
	MemorySpare   float64 `json:"memory_spare"`
}

// Scores sums the actual evaluations of a filter by basis, and by module too when perModule. The spares are the means over the evaluations that checked the resource.
func (dao *RecommendationResultDAO) Scores(ctx context.Context, f RecEvaluationFilter, perModule bool) ([]*CaliberScore, error) {
	group := "caliber"
	if perModule {
		group = "module_id, caliber"
	}
	// CASE with a bound true is read the same way by SQLite, MySQL and PostgreSQL
	fields := group + `, COUNT(*) AS evaluations,
		SUM(CASE WHEN covered = ? THEN 1 ELSE 0 END) AS covered,
		SUM(CASE WHEN cpu_checked = ? THEN 1 ELSE 0 END) AS cpu_checked,
		SUM(CASE WHEN cpu_checked = ? AND cpu_covered = ? THEN 1 ELSE 0 END) AS cpu_covered,
		COALESCE(AVG(CASE WHEN cpu_checked = ? THEN cpu_spare END), 0) AS cpu_spare,
		SUM(CASE WHEN memory_checked = ? THEN 1 ELSE 0 END) AS memory_checked,
		SUM(CASE WHEN memory_checked = ? AND memory_covered = ? THEN 1 ELSE 0 END) AS memory_covered,
		COALESCE(AVG(CASE WHEN memory_checked = ? THEN memory_spare END), 0) AS memory_spare`
	var out []*CaliberScore
	err := f.apply(dao.db.WithContext(ctx).Model(&model.RecommendationEvaluation{})).
		Select(fields, true, true, true, true, true, true, true, true, true).Group(group).Scan(&out).Error
	return out, err
}

// RunFilter narrows the records of the cycles.
type RunFilter struct {
	ModuleID uint
	Cluster  string
	Status   string
	Since    *time.Time
	Until    *time.Time
}

func (f RunFilter) apply(q *gorm.DB) *gorm.DB {
	if f.ModuleID != 0 {
		q = q.Where("module_id = ?", f.ModuleID)
	}
	q = onlyCluster(q, f.Cluster)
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

// RunCounts counts the cycles since a time, by module and status.
func (dao *RecommendationResultDAO) RunCounts(ctx context.Context, since time.Time) (map[uint]map[string]int64, error) {
	var rows []struct {
		ModuleID uint
		Status   string
		N        int64
	}
	if err := dao.db.WithContext(ctx).Model(&model.RecommendationRun{}).Where("started_at >= ?", since.UTC()).
		Select("module_id, status, COUNT(*) AS n").Group("module_id, status").Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := map[uint]map[string]int64{}
	for _, r := range rows {
		if out[r.ModuleID] == nil {
			out[r.ModuleID] = map[string]int64{}
		}
		out[r.ModuleID][r.Status] = r.N
	}
	return out, nil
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

// Prune deletes the results and the cycle records older than history, and the evaluations older than evaluations, at most limit rows of each table at a time.
func (dao *RecommendationResultDAO) Prune(ctx context.Context, history, evaluations time.Time, limit int) error {
	for _, t := range []struct {
		row    any
		column string
		before time.Time
	}{
		{&model.RecommendationResult{}, "computed_at", history},
		{&model.RecommendationRun{}, "started_at", history},
		{&model.RecommendationEvaluation{}, "computed_at", evaluations},
	} {
		var ids []uint
		if err := dao.db.WithContext(ctx).Model(t.row).Where(t.column+" < ?", t.before.UTC()).Order("id ASC").Limit(limit).Pluck("id", &ids).Error; err != nil {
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
