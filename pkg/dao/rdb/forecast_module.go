package rdb

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"gorm.io/gorm"
)

// ErrModuleEnabled blocks deleting a module that is still enabled.
var ErrModuleEnabled = errors.New("disable the module before deleting it")

// ErrWorkloadTaken is returned when another module already manages the workload.
var ErrWorkloadTaken = errors.New("another module already manages this workload")

// ModuleDAO manages forecast modules with their metric sources and fixed periods.
type ModuleDAO struct {
	db *gorm.DB
}

func NewModuleDAO(db *gorm.DB) *ModuleDAO { return &ModuleDAO{db: db} }

func (dao *ModuleDAO) Get(ctx context.Context, id uint) (*model.ForecastModule, error) {
	var m model.ForecastModule
	if err := dao.db.WithContext(ctx).First(&m, id).Error; err != nil {
		return nil, err
	}
	if err := dao.loadSources(ctx, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// loadSources attaches the metric sources to the modules, one query for all of them.
func (dao *ModuleDAO) loadSources(ctx context.Context, modules ...*model.ForecastModule) error {
	if len(modules) == 0 {
		return nil
	}
	ids := make([]uint, len(modules))
	for i, m := range modules {
		ids[i] = m.ID
	}
	var sources []*model.MetricSource
	if err := dao.db.WithContext(ctx).Where("module_id IN ?", ids).Order("priority ASC, id ASC").Find(&sources).Error; err != nil {
		return err
	}
	by := map[uint][]*model.MetricSource{}
	for _, s := range sources {
		by[s.ModuleID] = append(by[s.ModuleID], s)
	}
	for _, m := range modules {
		m.Sources = by[m.ID]
		if m.Sources == nil {
			m.Sources = []*model.MetricSource{}
		}
	}
	return nil
}

// nameTaken reports whether another module of the cluster has the name: a name is unique within its cluster, and the same name in another cluster is another module.
func (dao *ModuleDAO) nameTaken(ctx context.Context, cluster, name string, exceptID uint) (bool, error) {
	var count int64
	q := dao.db.WithContext(ctx).Model(&model.ForecastModule{}).Where("name = ? AND cluster IN ?", name, dao.clusterNames(ctx, cluster))
	if exceptID != 0 {
		q = q.Where("id <> ?", exceptID)
	}
	err := q.Count(&count).Error
	return count > 0, err
}

// workloadTaken reports whether another module already manages the workload: two modules adjusting one workload
// would fight over its requests and replicas.
func (dao *ModuleDAO) workloadTaken(ctx context.Context, m *model.ForecastModule) (bool, error) {
	var count int64
	// the same workload name in another cluster is another workload; a module that names no cluster, or names the default one, is in the default cluster
	q := dao.db.WithContext(ctx).Model(&model.ForecastModule{}).
		Where("cluster IN ? AND namespace = ? AND workload_kind = ? AND workload = ?", dao.clusterNames(ctx, m.Cluster), m.Namespace, m.WorkloadKind, m.Workload)
	if m.ID != 0 {
		q = q.Where("id <> ?", m.ID)
	}
	err := q.Count(&count).Error
	return count > 0, err
}

// clusterNames are the names a module of the cluster may carry in its cluster column: the default cluster is "" as well as its own name (a module written before
// clusters were registered names none); another cluster is its name only. Before the table of clusters exists (a database not migrated yet) the name stands alone.
func (dao *ModuleDAO) clusterNames(ctx context.Context, name string) []string {
	return clusterNamesOf(dao.db.WithContext(ctx), name)
}

// onlyCluster narrows a query of rows that carry a module_id to the modules of one cluster (the name of the cluster; "" is every cluster), so what is listed of a module is
// listed of the module of that cluster: two clusters may each have a module of the same name.
func onlyCluster(q *gorm.DB, cluster string) *gorm.DB {
	cluster = strings.TrimSpace(cluster)
	if cluster == "" {
		return q
	}
	fresh := q.Session(&gorm.Session{NewDB: true})
	return q.Where("module_id IN (?)", fresh.Model(&model.ForecastModule{}).Select("id").Where("cluster IN ?", clusterNamesOf(fresh, cluster)))
}

func clusterNamesOf(db *gorm.DB, name string) []string {
	var def []string
	if db.Migrator().HasTable(&model.Cluster{}) {
		_ = db.Session(&gorm.Session{NewDB: true}).Model(&model.Cluster{}).Where("is_default = ?", true).Limit(1).Pluck("name", &def).Error
	}
	if name == "" || (len(def) > 0 && name == def[0]) {
		if len(def) > 0 {
			return []string{"", def[0]}
		}
		return []string{""}
	}
	return []string{name}
}

func (dao *ModuleDAO) Create(ctx context.Context, m *model.ForecastModule) error {
	if taken, err := dao.nameTaken(ctx, m.Cluster, m.Name, 0); err != nil {
		return err
	} else if taken {
		return ErrNameTaken
	}
	if taken, err := dao.workloadTaken(ctx, m); err != nil {
		return err
	} else if taken {
		return ErrWorkloadTaken
	}
	if err := dao.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	if err := forgetTombstone(dao.db.WithContext(ctx), m); err != nil {
		return err
	}
	if m.JVMHeapPressure == 0 {
		// the column default (0.85) replaces a zero on insert; an explicit 0 means the rule is off
		return dao.db.WithContext(ctx).Model(m).Select("jvm_heap_pressure").Updates(map[string]any{"jvm_heap_pressure": 0}).Error
	}
	return nil
}

func (dao *ModuleDAO) Update(ctx context.Context, m *model.ForecastModule) error {
	if taken, err := dao.nameTaken(ctx, m.Cluster, m.Name, m.ID); err != nil {
		return err
	} else if taken {
		return ErrNameTaken
	}
	if taken, err := dao.workloadTaken(ctx, m); err != nil {
		return err
	} else if taken {
		return ErrWorkloadTaken
	}
	return dao.db.WithContext(ctx).Omit("Sources").Save(m).Error
}

// ModuleFilter narrows List.
type ModuleFilter struct {
	Keyword string
	// Cluster narrows to one cluster (its name; the default cluster also holds the modules that name none); "" = every cluster.
	Cluster   string
	Namespace string
	Mode      string
	Enabled   *bool
}

func (dao *ModuleDAO) List(ctx context.Context, f ModuleFilter, page, pageSize int) ([]*model.ForecastModule, int64, error) {
	q := dao.db.WithContext(ctx).Model(&model.ForecastModule{})
	if f.Keyword != "" {
		q = q.Where("name LIKE ? OR workload LIKE ?", like(f.Keyword), like(f.Keyword))
	}
	if f.Cluster != "" {
		q = q.Where("cluster IN ?", dao.clusterNames(ctx, f.Cluster))
	}
	if f.Namespace != "" {
		q = q.Where("namespace = ?", f.Namespace)
	}
	if f.Mode != "" {
		q = q.Where("mode = ?", f.Mode)
	}
	if f.Enabled != nil {
		q = q.Where("enabled = ?", *f.Enabled)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize = normalizePage(page, pageSize)
	var list []*model.ForecastModule
	if err := q.Order("id DESC").Offset(pageOffset(page, pageSize)).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, dao.loadSources(ctx, list...)
}

// IDsInCluster are the ids of the modules of one cluster (the name of the cluster; the default cluster also holds the modules that name none).
func (dao *ModuleDAO) IDsInCluster(ctx context.Context, cluster string) (map[uint]bool, error) {
	var ids []uint
	if err := dao.db.WithContext(ctx).Model(&model.ForecastModule{}).Where("cluster IN ?", dao.clusterNames(ctx, cluster)).Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// ListEnabled returns every enabled module.
func (dao *ModuleDAO) ListEnabled(ctx context.Context) ([]*model.ForecastModule, error) {
	var list []*model.ForecastModule
	if err := dao.db.WithContext(ctx).Where("enabled = ?", true).Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, dao.loadSources(ctx, list...)
}

// ListAll returns every module, enabled or not, with its metric sources.
func (dao *ModuleDAO) ListAll(ctx context.Context) ([]*model.ForecastModule, error) {
	var list []*model.ForecastModule
	if err := dao.db.WithContext(ctx).Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, dao.loadSources(ctx, list...)
}

// Delete removes a disabled module with its metric sources, the history collected for them, fixed periods, scores, run
// state, predictions, backtests, evaluations, training records and recommendations: nothing of a module that is gone is
// worth listing. The operator reports and admission decisions stay as the audit trail of what was done to the workload.
func (dao *ModuleDAO) Delete(ctx context.Context, id uint) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m model.ForecastModule
		if err := tx.First(&m, id).Error; err != nil {
			return err
		}
		if m.Enabled {
			return ErrModuleEnabled
		}
		var seriesIDs []uint
		if err := tx.Model(&model.MetricSeries{}).Where("module_id = ?", id).Pluck("id", &seriesIDs).Error; err != nil {
			return err
		}
		if len(seriesIDs) > 0 {
			if err := tx.Where("series_id IN ?", seriesIDs).Delete(&model.MetricSample{}).Error; err != nil {
				return err
			}
		}
		for _, table := range []interface{}{&model.MetricSeries{}, &model.MetricSource{}, &model.ModulePeriod{}, &model.ModuleTrigger{}, &model.ModuleRunState{}, &model.AlgorithmScore{},
			&model.Recommendation{}, &model.Prediction{}, &model.PredictionEvaluation{}, &model.BacktestRun{}, &model.TrainingRun{}, &model.ScaleOutcome{}, &model.RuleDecision{}, &model.ReplicaGuardSample{},
			&model.RecommendationResult{}, &model.RecommendationRun{}} {
			if err := tx.Where("module_id = ?", id).Delete(table).Error; err != nil {
				return err
			}
		}
		// a module that registered itself and is deleted by a person is not registered again by the next report of the operator
		if err := writeTombstone(tx, &m); err != nil {
			return err
		}
		return tx.Delete(&model.ForecastModule{}, id).Error
	})
}

// SetBypass switches the module-level bypass.
func (dao *ModuleDAO) SetBypass(ctx context.Context, id uint, bypass bool, reason string) error {
	res := dao.db.WithContext(ctx).Model(&model.ForecastModule{}).Where("id = ?", id).
		Updates(map[string]interface{}{"bypass": bypass, "bypass_reason": trimTo(reason, 255)})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Periods returns a module's fixed periods.
func (dao *ModuleDAO) Periods(ctx context.Context, moduleID uint) ([]*model.ModulePeriod, error) {
	var list []*model.ModulePeriod
	err := dao.db.WithContext(ctx).Where("module_id = ?", moduleID).Order("priority DESC, name ASC").Find(&list).Error
	return list, err
}

func (dao *ModuleDAO) GetPeriod(ctx context.Context, id uint) (*model.ModulePeriod, error) {
	var p model.ModulePeriod
	if err := dao.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (dao *ModuleDAO) SavePeriod(ctx context.Context, p *model.ModulePeriod) error {
	var count int64
	q := dao.db.WithContext(ctx).Model(&model.ModulePeriod{}).Where("module_id = ? AND name = ?", p.ModuleID, p.Name)
	if p.ID != 0 {
		q = q.Where("id <> ?", p.ID)
	}
	if err := q.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrNameTaken
	}
	return dao.db.WithContext(ctx).Save(p).Error
}

func (dao *ModuleDAO) DeletePeriod(ctx context.Context, moduleID, id uint) error {
	res := dao.db.WithContext(ctx).Where("module_id = ? AND id = ?", moduleID, id).Delete(&model.ModulePeriod{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ---- metric triggers

// Triggers returns a module's metric triggers, the highest priority first.
func (dao *ModuleDAO) Triggers(ctx context.Context, moduleID uint) ([]*model.ModuleTrigger, error) {
	var list []*model.ModuleTrigger
	err := dao.db.WithContext(ctx).Where("module_id = ?", moduleID).Order("priority DESC, name ASC").Find(&list).Error
	return list, err
}

func (dao *ModuleDAO) GetTrigger(ctx context.Context, id uint) (*model.ModuleTrigger, error) {
	var t model.ModuleTrigger
	if err := dao.db.WithContext(ctx).First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (dao *ModuleDAO) SaveTrigger(ctx context.Context, t *model.ModuleTrigger) error {
	var count int64
	q := dao.db.WithContext(ctx).Model(&model.ModuleTrigger{}).Where("module_id = ? AND name = ?", t.ModuleID, t.Name)
	if t.ID != 0 {
		q = q.Where("id <> ?", t.ID)
	}
	if err := q.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrNameTaken
	}
	return dao.db.WithContext(ctx).Save(t).Error
}

func (dao *ModuleDAO) DeleteTrigger(ctx context.Context, moduleID, id uint) error {
	res := dao.db.WithContext(ctx).Where("module_id = ? AND id = ?", moduleID, id).Delete(&model.ModuleTrigger{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ---- metric sources

// Sources returns a module's metric sources, enabled or not.
func (dao *ModuleDAO) Sources(ctx context.Context, moduleID uint) ([]*model.MetricSource, error) {
	var list []*model.MetricSource
	err := dao.db.WithContext(ctx).Where("module_id = ?", moduleID).Order("priority ASC, id ASC").Find(&list).Error
	return list, err
}

func (dao *ModuleDAO) GetSource(ctx context.Context, id uint) (*model.MetricSource, error) {
	var s model.MetricSource
	if err := dao.db.WithContext(ctx).First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// freeKey returns a series key for the kind that no other source of the module uses: the kind itself, then
// kind_2, kind_3 and so on (at most 20 characters, the width of the series column).
func freeKey(taken map[string]bool, kind string) string {
	if len(kind) > 14 {
		kind = kind[:14]
	}
	if !taken[kind] {
		return kind
	}
	for n := 2; ; n++ {
		key := fmt.Sprintf("%s_%d", kind, n)
		if !taken[key] {
			return key
		}
	}
}

// SaveSource creates or updates a source. A new source gets its series key from its kind; the key and the kind of
// an existing one never change, because stored history and predictions are filed under them.
func (dao *ModuleDAO) SaveSource(ctx context.Context, s *model.MetricSource) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var others []*model.MetricSource
		if err := tx.Where("module_id = ?", s.ModuleID).Find(&others).Error; err != nil {
			return err
		}
		taken := map[string]bool{}
		for _, o := range others {
			if o.ID == s.ID {
				continue
			}
			taken[o.Key] = true
			if strings.EqualFold(o.Name, s.Name) {
				return ErrNameTaken
			}
		}
		if s.ID == 0 {
			s.Key = freeKey(taken, s.Kind)
			return tx.Create(s).Error
		}
		var current model.MetricSource
		if err := tx.First(&current, s.ID).Error; err != nil {
			return err
		}
		if current.ModuleID != s.ModuleID {
			return gorm.ErrRecordNotFound
		}
		s.Key, s.Kind = current.Key, current.Kind
		return tx.Save(s).Error
	})
}

// DeleteSource removes a source and everything stored for it: its history, and the forecasts, evaluations, backtests and training records filed under its key.
func (dao *ModuleDAO) DeleteSource(ctx context.Context, moduleID, id uint) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var s model.MetricSource
		if err := tx.Where("module_id = ? AND id = ?", moduleID, id).First(&s).Error; err != nil {
			return err
		}
		var series []uint
		if err := tx.Model(&model.MetricSeries{}).Where("module_id = ? AND metric = ?", moduleID, s.Key).Pluck("id", &series).Error; err != nil {
			return err
		}
		if len(series) > 0 {
			if err := tx.Where("series_id IN ?", series).Delete(&model.MetricSample{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ?", series).Delete(&model.MetricSeries{}).Error; err != nil {
				return err
			}
		}
		// What was made from the source is filed under its key (forecasts, their evaluations, backtests, training records). The key is
		// free again once the source is gone, and the next source of the same kind takes it: without this it would show the forecasts
		// and training records of the source that was removed as its own.
		for _, row := range []any{&model.Prediction{}, &model.PredictionEvaluation{}, &model.BacktestRun{}, &model.TrainingRun{}} {
			if err := tx.Where("module_id = ? AND metric = ?", moduleID, s.Key).Delete(row).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&model.MetricSource{}, id).Error
	})
}
