package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/cylonchau/kube-res-foresight/pkg/apis"
	"github.com/cylonchau/kube-res-foresight/pkg/app/query"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/decision"
	"github.com/cylonchau/kube-res-foresight/pkg/forecast"
	"github.com/cylonchau/kube-res-foresight/pkg/forecastsvc"
	"github.com/cylonchau/kube-res-foresight/pkg/job/tasks/asyncrun"
	"github.com/cylonchau/kube-res-foresight/pkg/logger"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/modulecopy"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ForecastRouter serves modules (Kubernetes workloads) with their metric sources and fixed periods, the platform-wide
// algorithm settings and the forecasting pipeline.
type ForecastRouter struct {
	Modules     *rdb.ModuleDAO
	Configs     *rdb.AlgorithmDAO
	Mappings    *rdb.MetricMappingDAO
	Predictions *rdb.PredictionDAO
	Service     *forecastsvc.Service
	Config      *rdb.SysConfigDAO
	// Clusters checks the cluster a module is said to be in; nil in a process that does not register clusters.
	Clusters *rdb.ClusterDAO
	// Async queues the long steps of a module as background tasks; nil in a process that has no job table to write.
	Async *asyncrun.Queue
}

// Configuration keys that open the modes writing to the cluster. They default to false: Admission and Auto
// are enabled by an administrator only after the Kyverno policy and the operator have been verified in the
// target cluster.
const (
	ConfigAllowAdmissionMode = "forecast.allow_admission_mode"
	ConfigAllowAutoMode      = "forecast.allow_auto_mode"
)

// modeAllowed reports whether a module may be put in the mode.
func (r *ForecastRouter) modeAllowed(ctx context.Context, mode string) error {
	key := ""
	switch mode {
	case "", model.ModeObserve, model.ModeRecommend:
		return nil
	case model.ModeAdmission:
		key = ConfigAllowAdmissionMode
	case model.ModeAuto:
		key = ConfigAllowAutoMode
	default:
		return fmt.Errorf("unsupported mode %q", mode)
	}
	if r.Config != nil {
		if allowed, err := r.Config.GetBool(ctx, key, false); err == nil && allowed {
			return nil
		}
	}
	return fmt.Errorf("mode %q is disabled: an administrator must set %s=true after verifying it in the target cluster", mode, key)
}

func (r *ForecastRouter) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, rdb.ErrNameTaken), errors.Is(err, rdb.ErrModuleEnabled), errors.Is(err, forecastsvc.ErrNotConfigured), errors.Is(err, forecastsvc.ErrPredictionOff), errors.Is(err, rdb.ErrWorkloadTaken),
		errors.Is(err, forecastsvc.ErrPreviewInvalid), errors.Is(err, forecastsvc.ErrPreviewTooLong), errors.Is(err, forecastsvc.ErrOverprovisionWindow):
		query.BadRequest(c, err)
	case errors.Is(err, forecastsvc.ErrObserveOnly), errors.Is(err, forecastsvc.ErrStale):
		query.ErrorResponse(c, http.StatusConflict, err)
	default:
		query.HandleDBError(c, err)
	}
}

func (r *ForecastRouter) module(c *gin.Context) (*model.ForecastModule, bool) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return nil, false
	}
	m, err := r.Modules.Get(c.Request.Context(), id)
	if err != nil {
		r.writeError(c, err)
		return nil, false
	}
	return m, true
}

func (r *ForecastRouter) ListModules(c *gin.Context) {
	var req apis.ModuleListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	list, total, err := r.Modules.List(c.Request.Context(), rdb.ModuleFilter{Keyword: req.Keyword, Cluster: strings.TrimSpace(req.Cluster), Namespace: req.Namespace, Mode: req.Mode, Enabled: boolQuery(c, "enabled")}, int(req.Page), int(req.PageSize))
	if err != nil {
		query.InternalError(c, err)
		return
	}
	summaries, err := r.Predictions.ModuleSummaries(c.Request.Context(), list)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	classes := map[uint]map[string]forecastsvc.ModuleClass{}
	if r.Service != nil {
		if err = r.Service.WithOperators(c.Request.Context(), list, summaries); err != nil {
			query.InternalError(c, err)
			return
		}
		if classes, err = r.Service.ClassTables(c.Request.Context(), list); err != nil {
			query.InternalError(c, err)
			return
		}
	}
	out := make([]moduleDTO, len(list))
	for i, m := range list {
		m.EnableBlockers = m.MissingToEnable()
		out[i] = moduleDTO{ForecastModule: m, Summary: summaries[m.ID], Class: classes[m.ID][model.CaliberName(m.RecCaliber)], Classes: classes[m.ID]}
	}
	query.SuccessResponse(c, nil, gin.H{"list": out, "total": total, "page": req.Page, "pageSize": req.PageSize})
}

// moduleDTO is a module with what it is connected to.
type moduleDTO struct {
	*model.ForecastModule
	Summary rdb.ModuleSummary `json:"summary"`
	// Class is the resource class of the module at its own basis, the one every page shows (see forecastsvc.ModuleClass), and Classes the same at each of the four bases.
	Class   forecastsvc.ModuleClass            `json:"class"`
	Classes map[string]forecastsvc.ModuleClass `json:"classes"`
}

func (r *ForecastRouter) GetModule(c *gin.Context) {
	if m, ok := r.module(c); ok {
		m.EnableBlockers = m.MissingToEnable()
		query.SuccessResponse(c, nil, m)
	}
}

func (r *ForecastRouter) CreateModule(c *gin.Context) {
	var req apis.ModuleCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	if err := r.modeAllowed(c.Request.Context(), req.Mode); err != nil {
		query.BadRequest(c, err)
		return
	}
	cluster, err := r.checkCluster(c.Request.Context(), req.Cluster)
	if err != nil {
		query.BadRequest(c, err)
		return
	}
	m := &model.ForecastModule{
		Cluster: cluster,
		Name:    req.Name, Description: req.Description, Enabled: req.Enabled == nil || *req.Enabled, Mode: req.Mode,
		PredictEnabled: req.PredictEnabled != nil && *req.PredictEnabled, PredictMode: req.PredictMode, PredictAlgorithm: req.PredictAlgorithm,
		OOMWeightEnabled: req.OOMWeightEnabled != nil && *req.OOMWeightEnabled,
		// a fixed count given without saying whether it counts is on, as it was before the switch existed
		FixedReplicasEnabled: req.FixedReplicasEnabled == nil && req.FixedReplicas > 0 || req.FixedReplicasEnabled != nil && *req.FixedReplicasEnabled,
		PeriodsEnabled:       req.PeriodsEnabled != nil && *req.PeriodsEnabled, TriggersEnabled: req.TriggersEnabled != nil && *req.TriggersEnabled,
		NodePoolEnabled: req.NodePoolEnabled != nil && *req.NodePoolEnabled, RecCaliber: req.RecCaliber,
		RecWindowMinutes: req.RecWindowMinutes, RecCoveragePercent: req.RecCoveragePercent, ResourceClass: req.ResourceClass,
		DecisionSource: decisionSourceOf(req.DecisionSource),
		Namespace:      strings.TrimSpace(req.Namespace), WorkloadKind: req.WorkloadKind, Workload: strings.TrimSpace(req.Workload), Service: req.Service, Container: req.Container,
		LookbackHours: req.LookbackHours, HorizonMinutes: req.HorizonMinutes, MaxFillSteps: req.MaxFillSteps,
		StepSeconds: req.StepSeconds, MinPoints: req.MinPoints, WindowSteps: req.WindowSteps, RunIntervalMinutes: req.RunIntervalMinutes,
		LimitCPURatio: req.LimitCPURatio, LimitMemoryRatio: req.LimitMemoryRatio,
		ScaleUpMaxStep: req.ScaleUpMaxStep, ScaleDownMaxStep: req.ScaleDownMaxStep,
		ScaleUpCooldownSeconds: req.ScaleUpCooldownSeconds, ScaleDownCooldownSeconds: req.ScaleDownCooldownSeconds,
		FallbackMinHistoryRatio: req.FallbackMinHistoryRatio, MaxMissingRatio: req.MaxMissingRatio,
		TTLSeconds: req.TTLSeconds, MinScore: req.MinScore,
		MinCPUMilli: req.MinCPUMilli, MaxCPUMilli: req.MaxCPUMilli, MinMemoryBytes: req.MinMemoryBytes, MaxMemoryBytes: req.MaxMemoryBytes,
		MinReplicas: req.MinReplicas, MaxReplicas: req.MaxReplicas,
		FallbackCPUMilli: req.FallbackCPUMilli, FallbackMemoryBytes: req.FallbackMemoryBytes, FallbackReplicas: req.FallbackReplicas, FixedReplicas: req.FixedReplicas,
		MinGPU: req.MinGPU, MaxGPU: req.MaxGPU, FallbackGPU: req.FallbackGPU,
		HeadroomRatio: req.HeadroomRatio, PodCapacityRPS: req.PodCapacityRPS, Timezone: req.Timezone,
		ReplicaMode: req.ReplicaMode, CapacityMode: req.CapacityMode,
		PodCPURequestMilli: req.PodCPURequestMilli, PodMemoryRequestBytes: req.PodMemoryRequestBytes, TargetUtilization: req.TargetUtilization,
		OOMCalcWorkingSetRatio: req.OOMCalcWorkingSetRatio, OOMCalcLimitRatio: req.OOMCalcLimitRatio, OOMCalcHistoryRatio: req.OOMCalcHistoryRatio,
		FloorRatio: req.FloorRatio, FloorCPUFactor: req.FloorCPUFactor, FloorMemoryFactor: req.FloorMemoryFactor, MaxShortfall: req.MaxShortfall,
		RecP90Target: req.RecP90Target, RecP95Target: req.RecP95Target, RecP99Target: req.RecP99Target, RecLimitGuard: req.RecLimitGuard, RecSustainMinutes: req.RecSustainMinutes, RecProtection: req.RecProtection,
		RecCPURequestHeadroom: req.RecCPURequestHeadroom, RecMemoryRequestHeadroom: req.RecMemoryRequestHeadroom, RecCPULimitFactor: req.RecCPULimitFactor, RecMemoryLimitFactor: req.RecMemoryLimitFactor,
		OOMLookbackDays: req.OOMLookbackDays, OOMMemoryUplift: req.OOMMemoryUplift, JVMHeapPressure: 0.85, RecoverCycles: req.RecoverCycles,
	}
	if req.JVMHeapPressure != nil {
		m.JVMHeapPressure = *req.JVMHeapPressure
	}
	if req.OOMWeight != nil {
		m.OOMWeight = *req.OOMWeight
	}
	if err := r.validateModule(c.Request.Context(), m); err != nil {
		query.BadRequest(c, err)
		return
	}
	// the sources are checked before anything is stored
	ctx := c.Request.Context()
	if err := r.checkPredictAlgorithm(ctx, m); err != nil {
		query.BadRequest(c, err)
		return
	}
	sources := make([]*model.MetricSource, 0, len(req.Sources))
	var made []uint // mappings written for custom queries, removed again when the module is not created
	for i := range req.Sources {
		src, mapping, err := r.sourceFromReq(ctx, 0, &req.Sources[i])
		if mapping != 0 {
			made = append(made, mapping)
		}
		if err == nil {
			err = r.checkDataset(ctx, m, src)
		}
		if err != nil {
			r.dropMappings(ctx, made)
			query.BadRequest(c, fmt.Errorf("source %q: %w", req.Sources[i].Name, err))
			return
		}
		sources = append(sources, src)
	}
	if err := r.Modules.Create(ctx, m); err != nil {
		r.dropMappings(ctx, made)
		r.writeError(c, err)
		return
	}
	for _, src := range sources {
		src.ModuleID = m.ID
		if err := r.Modules.SaveSource(ctx, src); err != nil {
			_ = r.Modules.Delete(ctx, m.ID)
			r.dropMappings(ctx, made)
			r.writeError(c, err)
			return
		}
	}
	created, err := r.Modules.Get(ctx, m.ID)
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, created)
}

func applyModuleUpdate(m *model.ForecastModule, req *apis.ModuleUpdateReq) {
	if req.RecProtection != nil {
		m.RecProtection = *req.RecProtection
	}
	set := func(dst *string, src *string) {
		if src != nil {
			*dst = strings.TrimSpace(*src)
		}
	}
	set(&m.Name, req.Name)
	set(&m.Cluster, req.Cluster)
	set(&m.Namespace, req.Namespace)
	set(&m.WorkloadKind, req.WorkloadKind)
	set(&m.Workload, req.Workload)
	set(&m.Service, req.Service)
	set(&m.Container, req.Container)
	set(&m.Timezone, req.Timezone)
	set(&m.ReplicaMode, req.ReplicaMode)
	set(&m.CapacityMode, req.CapacityMode)
	set(&m.RecCaliber, req.RecCaliber)
	set(&m.ResourceClass, req.ResourceClass)
	if req.Description != nil {
		m.Description = *req.Description
	}
	if req.Enabled != nil {
		m.Enabled = *req.Enabled
	}
	if req.Mode != nil {
		m.Mode = *req.Mode
	}
	if req.PredictEnabled != nil {
		m.PredictEnabled = *req.PredictEnabled
	}
	if req.PredictMode != nil {
		m.PredictMode = *req.PredictMode
	}
	if req.PredictAlgorithm != nil {
		m.PredictAlgorithm = strings.TrimSpace(*req.PredictAlgorithm)
	}
	if req.OOMWeightEnabled != nil {
		m.OOMWeightEnabled = *req.OOMWeightEnabled
	}
	if req.FixedReplicasEnabled != nil {
		m.FixedReplicasEnabled = *req.FixedReplicasEnabled
	}
	if req.PeriodsEnabled != nil {
		m.PeriodsEnabled = *req.PeriodsEnabled
	}
	if req.NodePoolEnabled != nil {
		m.NodePoolEnabled = *req.NodePoolEnabled
	}
	if req.TriggersEnabled != nil {
		m.TriggersEnabled = *req.TriggersEnabled
	}
	if req.DecisionSource != nil {
		m.DecisionSource = decisionSourceOf(*req.DecisionSource)
	}
	for dst, src := range map[*int]*int{
		&m.LookbackHours: req.LookbackHours, &m.HorizonMinutes: req.HorizonMinutes, &m.MaxFillSteps: req.MaxFillSteps,
		&m.StepSeconds: req.StepSeconds, &m.MinPoints: req.MinPoints, &m.WindowSteps: req.WindowSteps, &m.RunIntervalMinutes: req.RunIntervalMinutes,
		&m.TTLSeconds: req.TTLSeconds, &m.MinReplicas: req.MinReplicas, &m.MaxReplicas: req.MaxReplicas, &m.FallbackReplicas: req.FallbackReplicas, &m.FixedReplicas: req.FixedReplicas,
		&m.MinGPU: req.MinGPU, &m.MaxGPU: req.MaxGPU, &m.FallbackGPU: req.FallbackGPU,
		&m.OOMLookbackDays: req.OOMLookbackDays, &m.RecoverCycles: req.RecoverCycles, &m.RecSustainMinutes: req.RecSustainMinutes,
		&m.ScaleUpMaxStep: req.ScaleUpMaxStep, &m.ScaleDownMaxStep: req.ScaleDownMaxStep,
		&m.ScaleUpCooldownSeconds: req.ScaleUpCooldownSeconds, &m.ScaleDownCooldownSeconds: req.ScaleDownCooldownSeconds,
		&m.RecWindowMinutes: req.RecWindowMinutes, &m.RecCoveragePercent: req.RecCoveragePercent,
	} {
		if src != nil {
			*dst = *src
		}
	}
	for dst, src := range map[*int64]*int64{
		&m.MinCPUMilli: req.MinCPUMilli, &m.MaxCPUMilli: req.MaxCPUMilli, &m.MinMemoryBytes: req.MinMemoryBytes, &m.MaxMemoryBytes: req.MaxMemoryBytes,
		&m.FallbackCPUMilli: req.FallbackCPUMilli, &m.FallbackMemoryBytes: req.FallbackMemoryBytes,
		&m.PodCPURequestMilli: req.PodCPURequestMilli, &m.PodMemoryRequestBytes: req.PodMemoryRequestBytes,
	} {
		if src != nil {
			*dst = *src
		}
	}
	for dst, src := range map[*float64]*float64{
		&m.LimitCPURatio: req.LimitCPURatio, &m.LimitMemoryRatio: req.LimitMemoryRatio, &m.HeadroomRatio: req.HeadroomRatio, &m.PodCapacityRPS: req.PodCapacityRPS, &m.TargetUtilization: req.TargetUtilization,
		&m.OOMCalcWorkingSetRatio: req.OOMCalcWorkingSetRatio, &m.OOMCalcLimitRatio: req.OOMCalcLimitRatio, &m.OOMCalcHistoryRatio: req.OOMCalcHistoryRatio,
		&m.FloorRatio: req.FloorRatio, &m.FloorCPUFactor: req.FloorCPUFactor, &m.FloorMemoryFactor: req.FloorMemoryFactor, &m.MaxShortfall: req.MaxShortfall,
		&m.RecP90Target: req.RecP90Target, &m.RecP95Target: req.RecP95Target, &m.RecP99Target: req.RecP99Target, &m.RecLimitGuard: req.RecLimitGuard,
		&m.RecCPURequestHeadroom: req.RecCPURequestHeadroom, &m.RecMemoryRequestHeadroom: req.RecMemoryRequestHeadroom, &m.RecCPULimitFactor: req.RecCPULimitFactor, &m.RecMemoryLimitFactor: req.RecMemoryLimitFactor,
		&m.FallbackMinHistoryRatio: req.FallbackMinHistoryRatio, &m.MaxMissingRatio: req.MaxMissingRatio,
		&m.OOMMemoryUplift: req.OOMMemoryUplift, &m.OOMWeight: req.OOMWeight, &m.JVMHeapPressure: req.JVMHeapPressure, &m.MinScore: req.MinScore,
	} {
		if src != nil {
			*dst = *src
		}
	}
}

func (r *ForecastRouter) UpdateModule(c *gin.Context) {
	m, ok := r.module(c)
	if !ok {
		return
	}
	var req apis.ModuleUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	if req.Mode != nil {
		if err := r.modeAllowed(c.Request.Context(), *req.Mode); err != nil {
			query.BadRequest(c, err)
			return
		}
	}
	if req.Cluster != nil {
		cluster, err := r.checkCluster(c.Request.Context(), *req.Cluster)
		if err != nil {
			query.BadRequest(c, err)
			return
		}
		req.Cluster = &cluster
	}
	wasEnabled := m.Enabled
	applyModuleUpdate(m, &req)
	if err := r.validateModule(c.Request.Context(), m); err != nil {
		query.BadRequest(c, err)
		return
	}
	// a module the platform registered by itself is switched on only once what it needs is there: the maximum of its replicas and a metric source. What is missing is told in
	// full, so it is completed in one go; the update as a whole is refused, nothing of it is kept.
	if m.Enabled && !wasEnabled {
		if missing := m.MissingToEnable(); len(missing) > 0 {
			query.BadRequest(c, fmt.Errorf("the module was registered by itself and cannot be switched on yet: %s", model.JoinBlockers(missing)))
			return
		}
	}
	if err := r.checkPredictAlgorithm(c.Request.Context(), m); err != nil {
		query.BadRequest(c, err)
		return
	}
	for _, src := range m.Sources {
		if err := r.checkDataset(c.Request.Context(), m, src); err != nil {
			query.BadRequest(c, fmt.Errorf("source %q: %w", src.Name, err))
			return
		}
	}
	if err := r.Modules.Update(c.Request.Context(), m); err != nil {
		r.writeError(c, err)
		return
	}
	if r.Service != nil {
		r.Service.RecomputeSoon(c.Request.Context(), m)
	}
	m.EnableBlockers = m.MissingToEnable()
	query.SuccessResponse(c, nil, m)
}

// CopyConfigReq says which module the parameters come from and which groups are taken (none named = all of them).
type CopyConfigReq struct {
	FromID uint     `json:"from_id" binding:"required"`
	Groups []string `json:"groups"`
}

// CopyConfig serves POST /modules/:id/copy-config: the parameters of another module onto this one, which has to be switched off (see package modulecopy for what is and is not taken).
// The module is changed in one step and its form is then edited as usual.
// @Summary Copy the parameters of another module onto this one
// @Tags Module
// @Router /api/v1/modules/{id}/copy-config [post]
func (r *ForecastRouter) CopyConfig(c *gin.Context) {
	m, ok := r.module(c)
	if !ok {
		return
	}
	var req CopyConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	res, err := (&modulecopy.Copier{Modules: r.Modules, Mappings: r.Mappings}).Copy(c.Request.Context(), req.FromID, m.ID, req.Groups)
	switch {
	case err == nil:
		query.SuccessResponse(c, nil, res)
	case errors.Is(err, modulecopy.ErrSame), errors.Is(err, modulecopy.ErrTargetEnabled), errors.Is(err, modulecopy.ErrNoGroup):
		query.BadRequest(c, err)
	case errors.Is(err, gorm.ErrRecordNotFound):
		query.ErrorResponse(c, http.StatusNotFound, errors.New("the module to copy from does not exist"))
	default:
		r.writeError(c, err)
	}
}

// BatchCopyConfigReq says which module the parameters come from, which modules they are put on and which groups are taken (none named = all of them).
type BatchCopyConfigReq struct {
	FromID    uint     `json:"from_id" binding:"required"`
	TargetIDs []uint   `json:"target_ids" binding:"required,min=1"`
	Groups    []string `json:"groups"`
}

// maxBatchCopyTargets is the most modules one batch copy puts the parameters on.
const maxBatchCopyTargets = 200

// BatchCopyRow is what became of one target of a batch copy: the result of the copy (what was taken and what the module still lacks to be switched on), or why it was not done.
type BatchCopyRow struct {
	ID     uint               `json:"id"`
	Name   string             `json:"name"`
	OK     bool               `json:"ok"`
	Error  string             `json:"error,omitempty"`
	Result *modulecopy.Result `json:"result,omitempty"`
}

// BatchCopyConfig serves POST /modules/batch-copy-config: the parameters of one module onto several, each as CopyConfig does it (a module that is switched on, or is the source itself, is
// refused with its reason and the others go on). The answer lists every target.
// @Summary Copy the parameters of a module onto several modules
// @Tags Module
// @Router /api/v1/modules/batch-copy-config [post]
func (r *ForecastRouter) BatchCopyConfig(c *gin.Context) {
	var req BatchCopyConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	if len(req.TargetIDs) > maxBatchCopyTargets {
		query.BadRequest(c, fmt.Errorf("at most %d modules at a time", maxBatchCopyTargets))
		return
	}
	ctx := c.Request.Context()
	if _, err := r.Modules.Get(ctx, req.FromID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			query.ErrorResponse(c, http.StatusNotFound, errors.New("the module to copy from does not exist"))
			return
		}
		r.writeError(c, err)
		return
	}
	if _, err := modulecopy.Clean(req.Groups); err != nil {
		query.BadRequest(c, err)
		return
	}
	copier := &modulecopy.Copier{Modules: r.Modules, Mappings: r.Mappings}
	rows := make([]BatchCopyRow, 0, len(req.TargetIDs))
	done := 0
	seen := map[uint]bool{}
	for _, id := range req.TargetIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		row := BatchCopyRow{ID: id}
		if m, err := r.Modules.Get(ctx, id); err == nil {
			row.Name = m.Name
		}
		res, err := copier.Copy(ctx, req.FromID, id, req.Groups)
		switch {
		case err == nil:
			row.OK, row.Result = true, res
			done++
		case errors.Is(err, gorm.ErrRecordNotFound):
			row.Error = "the module does not exist"
		default:
			row.Error = err.Error()
		}
		rows = append(rows, row)
	}
	query.SuccessResponse(c, nil, gin.H{"results": rows, "copied": done, "failed": len(rows) - done})
}

// checkCluster refuses a module that says it is in a cluster the platform has not registered, and says the cluster as the module stores it: empty for the default
// cluster (whether it was left empty or named), else the name.
func (r *ForecastRouter) checkCluster(ctx context.Context, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || r.Clusters == nil {
		return name, nil
	}
	row, err := r.Clusters.ByName(ctx, name)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", fmt.Errorf("cluster %q is not registered: add it on the clusters page first", name)
		}
		return "", err
	}
	if row.IsDefault {
		return "", nil
	}
	return row.Name, nil
}

// checkPredictAlgorithm refuses a fixed prediction mode that names an algorithm the platform does not have.
func (r *ForecastRouter) checkPredictAlgorithm(ctx context.Context, m *model.ForecastModule) error {
	if m.PredictMode != model.PredictFixed || m.PredictAlgorithm == "" {
		return nil
	}
	if err := r.Service.EnsureAlgorithms(ctx); err != nil {
		return err
	}
	if _, err := r.Configs.Get(ctx, m.PredictAlgorithm); err != nil {
		return fmt.Errorf("predict_algorithm %q is not an algorithm of the platform", m.PredictAlgorithm)
	}
	return nil
}

func (r *ForecastRouter) DeleteModule(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := r.Modules.Delete(c.Request.Context(), id); err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, "ok")
}

func (r *ForecastRouter) AlgorithmSchema(c *gin.Context) {
	if err := r.Service.EnsureAlgorithms(c.Request.Context()); err != nil {
		query.InternalError(c, err)
		return
	}
	def, ok := forecast.Lookup(c.Param("id"))
	if !ok {
		query.NotFound(c, query.ErrRecordNotFound)
		return
	}
	query.SuccessResponse(c, nil, def)
}

func (r *ForecastRouter) ListPeriods(c *gin.Context) {
	m, ok := r.module(c)
	if !ok {
		return
	}
	list, err := r.Modules.Periods(c.Request.Context(), m.ID)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, list)
}

func periodFromReq(moduleID uint, req *apis.PeriodReq) (*model.ModulePeriod, error) {
	p := &model.ModulePeriod{
		ModuleID: moduleID, Name: strings.TrimSpace(req.Name), Enabled: req.Enabled == nil || *req.Enabled, Priority: req.Priority,
		Weekdays: req.Weekdays, StartMinute: req.StartMinute, EndMinute: req.EndMinute, AbsStart: req.AbsStart, AbsEnd: req.AbsEnd,
		CPUMilli: req.CPUMilli, MemoryBytes: req.MemoryBytes, Replicas: req.Replicas, ReplicaMode: req.ReplicaMode, Remark: req.Remark,
	}
	if p.ReplicaMode == "" {
		p.ReplicaMode = decision.ReplicaWindowFixed
	}
	if p.Weekdays < 0 || p.Weekdays > 127 {
		return nil, fmt.Errorf("weekdays must be a bit mask between 0 and 127")
	}
	err := decision.ValidatePeriod(decision.FixedPeriod{
		Name: p.Name, Weekdays: uint8(p.Weekdays), StartMinute: p.StartMinute, EndMinute: p.EndMinute, AbsStart: p.AbsStart, AbsEnd: p.AbsEnd,
		CPUMilli: p.CPUMilli, MemoryBytes: p.MemoryBytes, Replicas: p.Replicas, ReplicaMode: p.ReplicaMode,
	})
	return p, err
}

func (r *ForecastRouter) CreatePeriod(c *gin.Context) {
	m, ok := r.module(c)
	if !ok {
		return
	}
	var req apis.PeriodReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	p, err := periodFromReq(m.ID, &req)
	if err != nil {
		query.BadRequest(c, err)
		return
	}
	if err := r.Modules.SavePeriod(c.Request.Context(), p); err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, p)
}

func (r *ForecastRouter) UpdatePeriod(c *gin.Context) {
	m, ok := r.module(c)
	if !ok {
		return
	}
	pid, ok := parseUintParam(c, "pid")
	if !ok {
		return
	}
	existing, err := r.Modules.GetPeriod(c.Request.Context(), pid)
	if err != nil || existing.ModuleID != m.ID {
		query.NotFound(c, query.ErrRecordNotFound)
		return
	}
	var req apis.PeriodReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	p, err := periodFromReq(m.ID, &req)
	if err != nil {
		query.BadRequest(c, err)
		return
	}
	p.ID, p.CreatedAt = existing.ID, existing.CreatedAt
	if err := r.Modules.SavePeriod(c.Request.Context(), p); err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, p)
}

func (r *ForecastRouter) DeletePeriod(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	pid, ok := parseUintParam(c, "pid")
	if !ok {
		return
	}
	if err := r.Modules.DeletePeriod(c.Request.Context(), id, pid); err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, "ok")
}

func (r *ForecastRouter) ListTriggers(c *gin.Context) {
	m, ok := r.module(c)
	if !ok {
		return
	}
	list, err := r.Modules.Triggers(c.Request.Context(), m.ID)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, list)
}

// triggerFromReq builds and checks a trigger: its metric is a source of the module, or the JVM heap pressure.
func (r *ForecastRouter) triggerFromReq(c *gin.Context, moduleID uint, req *apis.TriggerReq) (*model.ModuleTrigger, error) {
	t := &model.ModuleTrigger{
		ModuleID: moduleID, Name: req.Name, Enabled: req.Enabled == nil || *req.Enabled, Priority: req.Priority, Weight: req.Weight, Metric: req.Metric, Stat: req.Stat,
		WindowMinutes: req.WindowMinutes, Operator: req.Operator, Threshold: req.Threshold, Action: req.Action, Unit: req.Unit, Amount: req.Amount,
		Weekdays: req.Weekdays, StartMinute: req.StartMinute, EndMinute: req.EndMinute, Remark: req.Remark,
	}
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if t.Metric != model.TriggerJVMHeap && t.Metric != model.TriggerRuleGap {
		sources, err := r.Modules.Sources(c.Request.Context(), moduleID)
		if err != nil {
			return nil, err
		}
		known := false
		for _, s := range sources {
			known = known || s.Key == t.Metric
		}
		if !known {
			return nil, fmt.Errorf("metric %q is not a metric of the module (add it to the module's metrics first) and is not %s", t.Metric, model.TriggerJVMHeap)
		}
	}
	return t, nil
}

func (r *ForecastRouter) CreateTrigger(c *gin.Context) {
	m, ok := r.module(c)
	if !ok {
		return
	}
	var req apis.TriggerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	t, err := r.triggerFromReq(c, m.ID, &req)
	if err != nil {
		query.BadRequest(c, err)
		return
	}
	if err := r.Modules.SaveTrigger(c.Request.Context(), t); err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, t)
}

func (r *ForecastRouter) UpdateTrigger(c *gin.Context) {
	m, ok := r.module(c)
	if !ok {
		return
	}
	tid, ok := parseUintParam(c, "tid")
	if !ok {
		return
	}
	existing, err := r.Modules.GetTrigger(c.Request.Context(), tid)
	if err != nil || existing.ModuleID != m.ID {
		query.NotFound(c, query.ErrRecordNotFound)
		return
	}
	var req apis.TriggerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	t, err := r.triggerFromReq(c, m.ID, &req)
	if err != nil {
		query.BadRequest(c, err)
		return
	}
	t.ID, t.CreatedAt = existing.ID, existing.CreatedAt
	if err := r.Modules.SaveTrigger(c.Request.Context(), t); err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, t)
}

func (r *ForecastRouter) DeleteTrigger(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	tid, ok := parseUintParam(c, "tid")
	if !ok {
		return
	}
	if err := r.Modules.DeleteTrigger(c.Request.Context(), id, tid); err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, "ok")
}

// Recommend decides and stores a new recommendation version for a module outside observe mode.
func (r *ForecastRouter) Recommend(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	// a module of the recommendation mode is given a recent calculation first, as the scheduled run gives it one: a recommendation asked for by hand is made of the use as it is now
	if err := r.Service.RefreshRule(c.Request.Context(), id); err != nil {
		logger.Warn("calculating for the recommendation mode failed", logger.Int("module", int(id)), logger.Err(err))
	}
	rec, detail, err := r.Service.Recommend(c.Request.Context(), id)
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, gin.H{"recommendation": rec, "detail": detail})
}

// ModuleNeed answers what the forecasts say a module needs (replicas, and the CPU and memory of one Pod, with the totals) next to what it is
// set to and what runs now. It reads only: nothing is stored or applied, and a module that is disabled or in observe mode is answered too, so
// the need can be read before the module is configured to act.
func (r *ForecastRouter) ModuleNeed(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	ctx, cancel := r.stepCtx(c)
	defer cancel()
	rec, detail, err := r.Service.DisplayNeed(ctx, id)
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, gin.H{"version": rec.Version, "version_label": rec.VersionLabel, "replica_guard": detail.Guard, "need": detail.Need, "algorithm": detail.Algorithm, "score": detail.Score, "degraded": detail.Degraded,
		"degrade_notes": detail.DegradeNotes, "predict": detail.Predict, "valid_until": rec.ValidUntil})
}

// ModuleCapacity is the capacity of one Pod of the module with where each figure comes from (module management shows it beside the capacity settings).
func (r *ForecastRouter) ModuleCapacity(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	ctx, cancel := r.stepCtx(c)
	defer cancel()
	rep, err := r.Service.CapacityReportOf(ctx, id)
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, rep)
}

func recommendationFilter(c *gin.Context) rdb.RecommendationFilter {
	moduleID, _ := strconv.ParseUint(c.Query("module_id"), 10, 64)
	version, _ := strconv.Atoi(c.Query("version"))
	return rdb.RecommendationFilter{ModuleID: uint(moduleID), Cluster: c.Query("cluster"), Mode: c.Query("mode"), Version: version, Source: c.Query("source"),
		Degraded: boolQuery(c, "degraded"), OOMFloor: boolQuery(c, "oom_floor"), LatestOnly: c.Query("latest") == "true" || c.Query("latest") == "1",
		Since: timeQuery(c, "from"), Until: timeQuery(c, "to"), Sort: c.Query("sort_by"), Dir: c.Query("sort_order")}
}

func (r *ForecastRouter) ListRecommendations(c *gin.Context) {
	page, size := pageParams(c)
	list, total, err := r.Predictions.SearchRecommendations(c.Request.Context(), recommendationFilter(c), page, size)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, gin.H{"list": list, "total": total, "page": page, "pageSize": size})
}

func jsonMarshal(v any) (string, error) {
	data, err := json.Marshal(v)
	return string(data), err
}

// Leaderboard ranks the algorithm instances bound to a module on the sources of one kind by observed accuracy.
func (r *ForecastRouter) Leaderboard(c *gin.Context) {
	m, ok := r.module(c)
	if !ok {
		return
	}
	kind := c.Query("kind")
	if _, known := model.MetricKinds[kind]; !known {
		query.BadRequest(c, fmt.Errorf("kind must be a metric kind such as cpu or memory"))
		return
	}
	entries, err := r.Service.Leaderboard(c.Request.Context(), m.ID, kind, sinceHours(c), timeQuery(c, "to"))
	if err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, entries)
}

func marshalJSON(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// decisionSourceOf reads the source a module follows from a request: nothing means the forecasts; anything else is kept as it is, for the validation of the module to refuse.
func decisionSourceOf(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return model.DecisionAlgorithm
	}
	return s
}

func (r *ForecastRouter) validateModule(ctx context.Context, m *model.ForecastModule) error {
	if err := m.Validate(); err != nil {
		return err
	}
	if !m.FollowsRule() || m.RecProtection == "" {
		return nil
	}
	cfg, err := r.Config.GuardSettings(ctx)
	if err != nil {
		return err
	}
	if err := cfg.Override(m.RecProtection); err != nil {
		return err
	}
	if cfg["mode"] != 0 && !cfg.ValidWindows() {
		return errors.New("invalid replica protection windows, step or switches")
	}
	return nil
}
