package rdb

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// order turns a requested sort into an ORDER BY from a whitelist (never from user text), newest first by default.
func order(sort, dir string, allowed map[string]string, fallback string) string {
	column, ok := allowed[sort]
	if !ok {
		return fallback
	}
	if strings.EqualFold(dir, "asc") {
		return column + " ASC, id ASC"
	}
	return column + " DESC, id DESC"
}

// RecommendationFilter narrows the recommendation snapshots.
type RecommendationFilter struct {
	ModuleID uint
	// Cluster narrows to the modules of one cluster (its name; "" is every cluster).
	Cluster string
	Mode    string
	Version int
	// Source matches any of the three fields (algorithm, fallback, original, fixed_period, bypass, oom_floor).
	Source   string
	Degraded *bool
	OOMFloor *bool
	// LatestOnly keeps the newest snapshot of each module: the current one. Older versions are read per module.
	LatestOnly bool
	Since      *time.Time
	Until      *time.Time
	Sort       string
	Dir        string
}

var recommendationSorts = map[string]string{
	"created_at": "created_at", "version": "version", "replicas": "replicas", "cpu_milli": "cpu_milli", "memory_bytes": "memory_bytes",
}

func (f RecommendationFilter) apply(q *gorm.DB) *gorm.DB {
	// what was recommended for a module that is gone is not listed: it is no recommendation of anything now
	q = q.Where("module_id IN (SELECT id FROM forecast_module)")
	if f.ModuleID != 0 {
		q = q.Where("module_id = ?", f.ModuleID)
	}
	q = onlyCluster(q, f.Cluster)
	if f.Mode != "" {
		q = q.Where("mode = ?", f.Mode)
	}
	if f.Version > 0 {
		q = q.Where("version = ?", f.Version)
	}
	if f.Source != "" {
		q = q.Where("cpu_source = ? OR memory_source = ? OR replicas_source = ?", f.Source, f.Source, f.Source)
	}
	if f.LatestOnly {
		q = q.Where("id IN (SELECT MAX(id) FROM recommendation GROUP BY module_id)")
	}
	if f.Degraded != nil {
		q = q.Where("degraded = ?", *f.Degraded)
	}
	if f.OOMFloor != nil {
		q = q.Where("oom_floor = ?", *f.OOMFloor)
	}
	if f.Since != nil {
		q = q.Where("created_at >= ?", *f.Since)
	}
	if f.Until != nil {
		q = q.Where("created_at <= ?", *f.Until)
	}
	return q
}

// SearchRecommendations lists snapshots with filters and a whitelisted sort.
func (dao *PredictionDAO) SearchRecommendations(ctx context.Context, f RecommendationFilter, page, pageSize int) ([]*model.Recommendation, int64, error) {
	q := f.apply(dao.db.WithContext(ctx).Model(&model.Recommendation{}))
	var total int64
	if err := countBounded(q, &total); err != nil {
		return nil, 0, err
	}
	page, pageSize = normalizePage(page, pageSize)
	var list []*model.Recommendation
	err := q.Order(order(f.Sort, f.Dir, recommendationSorts, "id DESC")).Offset(pageOffset(page, pageSize)).Limit(pageSize).Find(&list).Error
	return list, total, err
}

// FallbackFilter narrows the degradation records: snapshots where a field fell back, kept its original value or
// was raised by the OOM protection.
type FallbackFilter struct {
	ModuleID uint
	Cluster  string
	// Reason matches a reason code of any degraded field.
	Reason string
	Since  *time.Time
	Until  *time.Time
	Sort   string
	Dir    string
}

// SearchFallbacks lists the degraded snapshots.
func (dao *PredictionDAO) SearchFallbacks(ctx context.Context, f FallbackFilter, page, pageSize int) ([]*model.Recommendation, int64, error) {
	q := dao.db.WithContext(ctx).Model(&model.Recommendation{}).Where("(degraded = ? OR oom_floor = ?) AND module_id IN (SELECT id FROM forecast_module)", true, true)
	if f.ModuleID != 0 {
		q = q.Where("module_id = ?", f.ModuleID)
	}
	q = onlyCluster(q, f.Cluster)
	if f.Reason != "" {
		if f.Reason == "oom_floor" {
			q = q.Where("oom_floor = ?", true)
		} else {
			// reason codes are a closed set of [a-z_] words, stored as JSON values: "field":"code"
			q = q.Where("degrade_reasons LIKE ?", "%\""+strings.ReplaceAll(strings.ReplaceAll(f.Reason, "%", ""), "\"", "")+"\"%")
		}
	}
	if f.Since != nil {
		q = q.Where("created_at >= ?", *f.Since)
	}
	if f.Until != nil {
		q = q.Where("created_at <= ?", *f.Until)
	}
	var total int64
	if err := countBounded(q, &total); err != nil {
		return nil, 0, err
	}
	page, pageSize = normalizePage(page, pageSize)
	var list []*model.Recommendation
	err := q.Order(order(f.Sort, f.Dir, recommendationSorts, "id DESC")).Offset(pageOffset(page, pageSize)).Limit(pageSize).Find(&list).Error
	return list, total, err
}

// NextHealthy returns the first later snapshot of the module that is neither degraded nor floored, or nil while the
// module is still degraded: its time is when the degradation ended.
func (dao *PredictionDAO) NextHealthy(ctx context.Context, moduleID uint, afterVersion int) (*model.Recommendation, error) {
	var rec model.Recommendation
	err := dao.db.WithContext(ctx).Where("module_id = ? AND version > ? AND degraded = ? AND oom_floor = ?", moduleID, afterVersion, false, false).
		Order("version ASC").Limit(1).Find(&rec).Error
	if err != nil || rec.ID == 0 {
		return nil, err
	}
	return &rec, nil
}

// DegradedSince is when the running episode of a degradation began: the time of the first degraded recommendation after the newest one before version that was not degraded;
// nil when there is none. A module that has been degraded for longer than the recommendations are kept is said to have been since the oldest of them.
func (dao *PredictionDAO) DegradedSince(ctx context.Context, moduleID uint, version int) (*time.Time, error) {
	var healthy []int
	if err := dao.db.WithContext(ctx).Model(&model.Recommendation{}).Where("module_id = ? AND version < ? AND degraded = ?", moduleID, version, false).
		Order("version DESC").Limit(1).Pluck("version", &healthy).Error; err != nil {
		return nil, err
	}
	after := 0
	if len(healthy) > 0 {
		after = healthy[0]
	}
	var at []time.Time
	if err := dao.db.WithContext(ctx).Model(&model.Recommendation{}).Where("module_id = ? AND version > ? AND version <= ? AND degraded = ?", moduleID, after, version, true).
		Order("version ASC").Limit(1).Pluck("created_at", &at).Error; err != nil || len(at) == 0 {
		return nil, err
	}
	return &at[0], nil
}

// ExecutionFilter narrows the scaling execution reports.
type ExecutionFilter struct {
	VersionFrom, VersionUntil uint
	ChangesOnly               bool
	ModuleID                  uint
	Cluster                   string
	Result                    string
	Action                    string
	Keyword                   string
	Since                     *time.Time
	Until                     *time.Time
	Sort                      string
	Dir                       string
	// Source narrows to one source of change ("operator" or "hpa").
	Source string
}

var executionSorts = map[string]string{
	"created_at": "created_at", "desired": "desired", "current": "current", "decision_version": "decision_version",
}

// SearchExecutions lists execution reports with filters and a whitelisted sort.
func (dao *PredictionDAO) SearchExecutions(ctx context.Context, f ExecutionFilter, page, pageSize int) ([]*model.ScalingExecution, int64, error) {
	q := dao.db.WithContext(ctx).Model(&model.ScalingExecution{})
	if f.ChangesOnly {
		// Apply before counting and paging. Holds, conflicts and errors can also have equal counts.
		q = q.Where("NOT (result IN ? AND current = desired AND LOWER(action) IN ? AND COALESCE(reason, '') NOT LIKE ?)", []string{model.ExecApplied, model.ExecObserved}, []string{"none", ""}, "%Pod spec written (%")
	}
	if f.ModuleID != 0 {
		q = q.Where("module_id = ?", f.ModuleID)
	}
	if f.ModuleID > 0 && f.VersionFrom > 0 {
		q = q.Where("decision_version >= ?", f.VersionFrom)
		if f.VersionUntil > 0 {
			q = q.Where("decision_version < ?", f.VersionUntil)
		}
	}
	q = onlyCluster(q, f.Cluster)
	if f.Result != "" {
		q = q.Where("result = ?", f.Result)
	}
	if f.Action != "" {
		q = q.Where("action = ?", f.Action)
	}
	if f.Source != "" {
		q = q.Where("source = ?", f.Source)
	}
	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("target_name LIKE ? OR namespace LIKE ? OR scaler LIKE ? OR reason LIKE ?", like, like, like, like)
	}
	if f.Since != nil {
		q = q.Where("created_at >= ?", *f.Since)
	}
	if f.Until != nil {
		q = q.Where("created_at <= ?", *f.Until)
	}
	total, err := boundedCount(q)
	if err != nil {
		return nil, 0, err
	}
	page, pageSize = normalizePage(page, pageSize)
	var list []*model.ScalingExecution
	// by when the change was made: a report that came late, or the record of an autoscaler, has its place among the others by that time and not by when it was stored
	err = q.Order(order(f.Sort, f.Dir, executionSorts, "created_at DESC, id DESC")).Offset(pageOffset(page, pageSize)).Limit(pageSize).Find(&list).Error
	return list, total, err
}

// RecommendationByVersion returns one snapshot of a module.
func (dao *PredictionDAO) RecommendationByVersion(ctx context.Context, moduleID uint, version int) (*model.Recommendation, error) {
	var rec model.Recommendation
	if err := dao.db.WithContext(ctx).Where("module_id = ? AND version = ?", moduleID, version).First(&rec).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

// BacktestFilter narrows the backtest records.
type BacktestFilter struct {
	ModuleID    uint
	Metric      string
	AlgorithmID string
	Promoted    *bool
	Since       *time.Time
	Until       *time.Time
	Sort        string
	Dir         string
}

var backtestSorts = map[string]string{"created_at": "created_at", "algorithm_id": "algorithm_id", "promoted": "promoted"}

// SearchBacktests lists backtest records with filters and a whitelisted sort.
func (dao *PredictionDAO) SearchBacktests(ctx context.Context, f BacktestFilter, page, pageSize int) ([]*model.BacktestRun, int64, error) {
	q := dao.db.WithContext(ctx).Model(&model.BacktestRun{})
	if f.ModuleID != 0 {
		q = q.Where("module_id = ?", f.ModuleID)
	}
	if f.Metric != "" {
		q = q.Where("metric = ?", f.Metric)
	}
	if f.AlgorithmID != "" {
		q = q.Where("algorithm_id = ?", f.AlgorithmID)
	}
	if f.Promoted != nil {
		q = q.Where("promoted = ?", *f.Promoted)
	}
	if f.Since != nil {
		q = q.Where("created_at >= ?", *f.Since)
	}
	if f.Until != nil {
		q = q.Where("created_at <= ?", *f.Until)
	}
	var total int64
	if err := countBounded(q, &total); err != nil {
		return nil, 0, err
	}
	page, pageSize = normalizePage(page, pageSize)
	var list []*model.BacktestRun
	err := q.Order(order(f.Sort, f.Dir, backtestSorts, "id DESC")).Offset(pageOffset(page, pageSize)).Limit(pageSize).Find(&list).Error
	return list, total, err
}

// ModuleSummary is what a module has produced, for the module list: the newest recommendation and whether it is
// degraded now.
type ModuleSummary struct {
	// State is the running state of the module (see model.ModuleStateOf), and DegradedFields the figures of its newest recommendation that fell back, field -> reason code.
	State          string            `json:"state"`
	DegradedFields map[string]string `json:"degraded_fields,omitempty"`
	ValidUntil     *time.Time        `json:"valid_until,omitempty"`
	ReplicasSource string            `json:"replicas_source,omitempty"`
	LatestVersion  int               `json:"latest_version"`
	LatestLabel    string            `json:"latest_label"`
	LatestAt       *time.Time        `json:"latest_at"`
	// AdvisoryReason says why the newest recommendation is only shown ("" when it may be acted on).
	AdvisoryReason string `json:"advisory_reason,omitempty"`
	// OperatorSeenAt is when the operator of the module's cluster was last heard from, and OperatorOffline that it has been away too long; both are filled for a module in
	// auto mode only.
	OperatorSeenAt  *time.Time `json:"operator_seen_at,omitempty"`
	OperatorOffline bool       `json:"operator_offline,omitempty"`
	Degraded        bool       `json:"degraded"`
	DegradeReasons  string     `json:"degrade_reasons"`
	OOMFloor        bool       `json:"oom_floor"`
	ConsecutiveFail int        `json:"consecutive_failures"`
	LastError       string     `json:"last_error"`
	HealthyCycles   int        `json:"healthy_cycles"`
	// Current is the configuration the workload is meant to run with now: what the newest snapshot sets, a resource it does not
	// set is null (shown empty), and the replica count the operator last reported (Actual*).
	CPUMilli       *int64 `json:"cpu_milli"`
	MemoryBytes    *int64 `json:"memory_bytes"`
	Replicas       *int   `json:"replicas"`
	GPU            *int   `json:"gpu"`
	ActualReplicas *int   `json:"actual_replicas"`
	ReadyReplicas  *int   `json:"ready_replicas"`
	// ActualFrom says where the replicas now come from: "execution" (the operator's last report of a scaling action) or "inventory" (what the operator last read from the
	// Kubernetes API); ActualAt is when. The newer of the two is shown, so a module that is only recommended and never scaled has its replicas too.
	ActualFrom string     `json:"actual_from,omitempty"`
	ActualAt   *time.Time `json:"actual_at,omitempty"`
}

// ModuleSummaries builds the summaries of the given modules with one query per table.
func (dao *PredictionDAO) ModuleSummaries(ctx context.Context, modules []*model.ForecastModule) (map[uint]ModuleSummary, error) {
	out := make(map[uint]ModuleSummary, len(modules))
	if len(modules) == 0 {
		return out, nil
	}
	ids := make([]uint, len(modules))
	for i, m := range modules {
		ids[i] = m.ID
		out[m.ID] = ModuleSummary{}
	}

	var latest []model.Recommendation
	if err := dao.db.WithContext(ctx).Table("recommendation AS r").
		Select("r.module_id, r.version, r.created_at, r.valid_until, r.degraded, r.degrade_reasons, r.oom_floor, r.cpu_set, r.cpu_milli, r.memory_set, r.memory_bytes, r.replicas_set, r.replicas, r.replicas_source, r.gpu_set, r.gpu, r.advisory, r.advisory_kind, r.advisory_reason, r.version_label").
		Joins("JOIN (SELECT module_id, MAX(version) AS v FROM recommendation WHERE module_id IN ? GROUP BY module_id) AS m ON m.module_id = r.module_id AND m.v = r.version", ids).
		Scan(&latest).Error; err != nil {
		return nil, err
	}
	newest := make(map[uint]*model.Recommendation, len(latest))
	for i := range latest {
		r := latest[i]
		newest[r.ModuleID] = &latest[i]
		s := out[r.ModuleID]
		at, until := r.CreatedAt, r.ValidUntil
		s.LatestVersion, s.LatestAt, s.Degraded, s.DegradeReasons, s.OOMFloor = r.Version, &at, r.Degraded, r.DegradeReasons, r.OOMFloor
		s.ValidUntil, s.ReplicasSource = &until, r.ReplicasSource
		s.LatestLabel, s.AdvisoryReason = r.VersionLabel, r.AdvisoryReason
		if r.Degraded && r.DegradeReasons != "" {
			_ = json.Unmarshal([]byte(r.DegradeReasons), &s.DegradedFields)
		}
		if r.CPUSet {
			v := r.CPUMilli
			s.CPUMilli = &v
		}
		if r.MemorySet {
			v := r.MemoryBytes
			s.MemoryBytes = &v
		}
		if r.ReplicasSet {
			v := r.Replicas
			s.Replicas = &v
		}
		if r.GPUSet {
			v := r.GPU
			s.GPU = &v
		}
		out[r.ModuleID] = s
	}

	// the replica count the operator reported last, per module
	var executions []model.ScalingExecution
	if err := dao.db.WithContext(ctx).Table("scaling_execution AS e").
		Select("e.module_id, e.current, e.ready, e.created_at").
		Joins("JOIN (SELECT module_id, MAX(id) AS id FROM scaling_execution WHERE module_id IN ? AND source <> ? GROUP BY module_id) AS m ON m.id = e.id", ids, model.ScalingSourceHPA).
		Scan(&executions).Error; err != nil {
		return nil, err
	}
	for _, e := range executions {
		s := out[e.ModuleID]
		current, ready, at := e.Current, e.Ready, e.CreatedAt
		s.ActualReplicas, s.ReadyReplicas, s.ActualFrom, s.ActualAt = &current, &ready, "execution", &at
		out[e.ModuleID] = s
	}

	// what the operator last read of the workload from the Kubernetes API: a module that is only recommended is never scaled, so it has no scaling report, and the replicas it
	// runs with are these. The newer of the two reports is the one shown.
	if dao.db.Migrator().HasTable(&model.WorkloadConfig{}) {
		var workloads []model.WorkloadConfig
		if err := dao.db.WithContext(ctx).Select("module_id, desired, ready, observed_at").
			Where("module_id IN ? AND missing = ? AND error = ?", ids, false, "").Find(&workloads).Error; err != nil {
			return nil, err
		}
		for _, w := range workloads {
			s := out[w.ModuleID]
			if s.ActualAt != nil && !w.ObservedAt.After(*s.ActualAt) {
				continue
			}
			desired, ready, at := w.Desired, w.Ready, w.ObservedAt
			s.ActualReplicas, s.ReadyReplicas, s.ActualFrom, s.ActualAt = &desired, &ready, "inventory", &at
			out[w.ModuleID] = s
		}
	}

	var states []model.ModuleRunState
	if err := dao.db.WithContext(ctx).Where("module_id IN ?", ids).Find(&states).Error; err != nil {
		return nil, err
	}
	for _, st := range states {
		s := out[st.ModuleID]
		s.ConsecutiveFail, s.LastError, s.HealthyCycles = st.ConsecutiveFailures, st.LastError, st.HealthyCycles
		out[st.ModuleID] = s
	}
	now := time.Now()
	for _, m := range modules {
		s := out[m.ID]
		s.State = model.ModuleStateOf(m, newest[m.ID], s.ConsecutiveFail, now)
		out[m.ID] = s
	}
	return out, nil
}

// RecommendationRef names one recommendation: the module and its version.
type RecommendationRef struct {
	ModuleID uint
	Version  int
}

// DecisionModesOf are the ways of deciding of the recommendations named, for the records that acted on them. A recommendation that is no longer kept is left out.
func (dao *PredictionDAO) DecisionModesOf(ctx context.Context, refs []RecommendationRef) (map[RecommendationRef]string, error) {
	out := map[RecommendationRef]string{}
	wanted := map[RecommendationRef]bool{}
	var modules []uint
	var versions []int
	for _, r := range refs {
		if r.ModuleID == 0 || r.Version <= 0 || wanted[r] {
			continue
		}
		wanted[r] = true
		modules, versions = append(modules, r.ModuleID), append(versions, r.Version)
	}
	if len(wanted) == 0 {
		return out, nil
	}
	var rows []model.Recommendation
	if err := dao.db.WithContext(ctx).Select("module_id", "version", "decision_mode").Where("module_id IN ? AND version IN ?", modules, versions).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		if ref := (RecommendationRef{r.ModuleID, r.Version}); wanted[ref] {
			out[ref] = r.DecisionMode
		}
	}
	return out, nil
}
