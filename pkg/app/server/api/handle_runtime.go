package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/app/query"
	"github.com/cylonchau/kube-res-foresight/pkg/assistant"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/forecastsvc"
	"github.com/cylonchau/kube-res-foresight/pkg/inventorysvc"
	"github.com/cylonchau/kube-res-foresight/pkg/logger"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RuntimeRouter serves the two machine consumers of recommendations: kube-res-foresight-operator (replicas) and the
// Kyverno admission policy (requests). Both are read-mostly, fail closed (they answer "do not apply" whenever
// anything is doubtful) and are reached with developer credentials limited to these routes.
type RuntimeRouter struct {
	Modules     *rdb.ModuleDAO
	Predictions *rdb.PredictionDAO
	// NodePools gives the Node Selector of the pool recommended for a new Pod; nil answers admission without one.
	NodePools *rdb.NodePoolDAO
	// Config holds the switches that open the modes writing to the cluster. Without it every mode is closed.
	Config *rdb.SysConfigDAO
	// admissionMu serialises the decision about an admission request and its record (see recordAdmission).
	admissionMu sync.Mutex
	// Fresh makes the recommendation of a module again, on the load as it is, when the stored one is older than the operator should
	// act on. Without it the operator reads what the scheduled task stored.
	Fresh interface {
		FreshRecommendation(ctx context.Context, moduleID uint, maxAge time.Duration) (*model.Recommendation, bool, error)
		DecisionMaxAge(ctx context.Context) time.Duration
		RefreshWait(ctx context.Context) time.Duration
	}
	// Gate says which cluster an operator's request is for (P12 E1): an operator only reads, decides for and reports the modules of its own cluster. Nil is a platform
	// with no cluster registered, where every module is the operator's.
	Gate *ClusterGate
	Now  func() time.Time
}

// moduleOfCaller is true when the module is one the calling operator may act on: a module of another cluster is answered as forbidden. cl is nil when no cluster is
// registered.
func (r *RuntimeRouter) moduleOfCaller(c *gin.Context, m *model.ForecastModule, cl *model.Cluster) bool {
	if inventorysvc.InCluster(m, cl) {
		return true
	}
	query.Forbidden(c, fmt.Errorf("module %q belongs to another cluster than the one this operator is for", m.Name))
	return false
}

// moduleNamedForCaller is the module of the name in the cluster of the caller: another cluster may have a module of the same name, and that is not the one an operator asks for. A name
// that only another cluster has is refused as it always was; one nobody has is not found.
func (r *RuntimeRouter) moduleNamedForCaller(c *gin.Context, name string, cl *model.Cluster) (*model.ForecastModule, bool) {
	ctx := c.Request.Context()
	m, err := r.Modules.ByNameIn(ctx, name, inventorysvc.ClusterNames(cl))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if other, otherErr := r.Modules.ByName(ctx, name); otherErr == nil {
			r.moduleOfCaller(c, other, cl)
			return nil, false
		}
	}
	if err != nil {
		query.HandleDBError(c, err)
		return nil, false
	}
	return m, true
}

func (r *RuntimeRouter) now() time.Time {
	if r.Now != nil {
		return r.Now().UTC()
	}
	return time.Now().UTC()
}

// storedDetail reads the explanation saved with a recommendation.
// modeOpen reports whether an administrator has opened a mode that writes to the cluster. It is checked on every
// answer, not only when a module is configured, so turning the switch off stops admission and the operator
// at once (within the short cache of the setting). A missing setting or a read error counts as closed.
func (r *RuntimeRouter) modeOpen(c *gin.Context, key string) bool {
	if r.Config == nil {
		return false
	}
	open, err := r.Config.GetBool(c.Request.Context(), key, false)
	return err == nil && open
}

func storedDetail(rec *model.Recommendation) forecastsvc.RecommendDetail {
	var d forecastsvc.RecommendDetail
	_ = json.Unmarshal([]byte(rec.Detail), &d)
	return d
}

// OperatorSettings answers GET /operator/settings with the time limits the operator runs on (request timeout, sync interval, cache
// lifetimes, how often to ask again). They are system parameters; the operator keeps the last answer and asks again from time to time,
// so a change reaches a running operator without a restart or a new flag.
// @Summary Operator settings
// @Tags Forecast
// @Router /api/v1/operator/settings [get]
func (r *RuntimeRouter) OperatorSettings(c *gin.Context) {
	assistant.MarkOperatorSeen(r.now())
	settings := timing.DefaultOperatorSettings()
	if r.Config != nil {
		ctx := c.Request.Context()
		settings = timing.LoadOperator(func(key string) (string, bool) {
			v, err := r.Config.GetValueOrDefault(ctx, key, "")
			return v, err == nil && v != ""
		})
	}
	query.SuccessResponse(c, nil, settings)
}

// OperatorDecision is the answer to the operator.
type OperatorDecision struct {
	Guarded    bool       `json:"guarded,omitempty"`
	NoScaleIn  bool       `json:"no_scale_in,omitempty"`
	Available  bool       `json:"available"`
	Module     string     `json:"module"`
	Version    int        `json:"version,omitempty"`
	Replicas   int        `json:"replicas,omitempty"`
	ValidUntil *time.Time `json:"valid_until,omitempty"`
	// CreatedAt is when the recommendation was made, so the operator can report the age of the decision it uses.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	Source    string     `json:"source,omitempty"`
	Reason    string     `json:"reason"`
	// Hold says there is nothing to apply and nothing wrong: leave the replicas as they are, without the fallback. It is set when the platform means it (auto mode closed,
	// the module not scaled, a recommendation that is only shown or keeps the original); not when a decision that should be there has expired.
	Hold bool `json:"hold,omitempty"`
	// Algorithm and Score are the algorithm instance whose forecast decided the replicas and its score.
	Algorithm string  `json:"algorithm,omitempty"`
	Score     float64 `json:"score,omitempty"`
	// Refreshed says the platform made this recommendation again for this request, because the stored one was older than the
	// operator should act on (the decision comes before the action).
	Refreshed bool `json:"refreshed,omitempty"`
	// Urgent says the replicas come from the load measured now, because the forecast was behind it. The cooldown and the step of the module hold for it as for any other
	// change.
	Urgent bool `json:"urgent,omitempty"`
	// Calculation is set for a decision made of the recommendation mode: the basis it was calculated at and the cycle that last confirmed it.
	Calculation *OperatorCalculation `json:"calculation,omitempty"`
	// MinReplicas is the floor and MaxReplicas the most the module may be scaled out to: the two bounds of the module, nothing else. The operator refuses a decision outside them.
	MinReplicas int `json:"min_replicas,omitempty"`
	MaxReplicas int `json:"max_replicas,omitempty"`
	// LastScaledAt is the latest action the operator reported within the longer of the module's cooldowns (nil = none): an operator that has just started counts from it,
	// so a restart does not end a cooldown.
	LastScaledAt *time.Time `json:"last_scaled_at,omitempty"`
	// PodSpec is what the module asks the operator to put on the Pod template of the workload besides the replicas: the CPU and memory Requests (and the Limits the module
	// manages) and the Node Selector of the recommended node pool. It is there only for a module in auto mode; an operator that is not set to adjust the Pod spec ignores it.
	PodSpec *OperatorPodSpec `json:"pod_spec,omitempty"`
}

// OperatorCalculation says which calculation of the recommendation mode a decision is made of.
type OperatorCalculation struct {
	Caliber string    `json:"caliber"`
	CycleAt time.Time `json:"cycle_at"`
}

// OperatorPodSpec is the Pod spec of the recommendation as the operator is to write it. A figure that is 0 is left as the workload has it.
type OperatorPodSpec struct {
	Version int `json:"version"`
	// Container is the container the figures are for, as the module names it; empty when it names none (the operator then writes to a Pod of one container only).
	Container        string `json:"container,omitempty"`
	CPUMilli         int64  `json:"cpu_milli,omitempty"`
	MemoryBytes      int64  `json:"memory_bytes,omitempty"`
	LimitCPUMilli    int64  `json:"limit_cpu_milli,omitempty"`
	LimitMemoryBytes int64  `json:"limit_memory_bytes,omitempty"`
	NodePool         string `json:"node_pool,omitempty"`
	// NodeSelector is put on the Pod template; DropSelectorKeys are the labels of the other pools that the template must not keep (a workload that moves from one pool to
	// another leaves the labels of the first behind otherwise, and no node has both).
	NodeSelector     map[string]string `json:"node_selector,omitempty"`
	DropSelectorKeys []string          `json:"drop_selector_keys,omitempty"`
}

// podSpecOf is the Pod spec the operator is asked to write for a module: the Requests of the recommendation within the bounds of the module (the same checks admission makes), the Limits
// the module manages, and the Node Selector of the pool. nil when there is nothing to write.
func (r *RuntimeRouter) podSpecOf(ctx context.Context, m *model.ForecastModule, rec *model.Recommendation) *OperatorPodSpec {
	spec := &OperatorPodSpec{Version: rec.Version, Container: m.Container}
	if rec.CPUSet && rec.CPUMilli >= 1 && (m.FloorCPUMilli() == 0 || rec.CPUMilli >= m.FloorCPUMilli()) && (m.MaxCPUMilli == 0 || rec.CPUMilli <= m.MaxCPUMilli) {
		spec.CPUMilli = rec.CPUMilli
		if m.LimitCPURatio > 0 {
			spec.LimitCPUMilli = int64(math.Ceil(float64(rec.CPUMilli) * m.LimitCPURatio))
		}
	}
	if rec.MemorySet && rec.MemoryBytes >= 1 && (m.FloorMemoryBytes() == 0 || rec.MemoryBytes >= m.FloorMemoryBytes()) && (m.MaxMemoryBytes == 0 || rec.MemoryBytes <= m.MaxMemoryBytes) {
		spec.MemoryBytes = rec.MemoryBytes
		if m.LimitMemoryRatio > 0 {
			spec.LimitMemoryBytes = int64(math.Ceil(float64(rec.MemoryBytes) * m.LimitMemoryRatio))
		}
	}
	if m.NodePoolEnabled && rec.NodePoolID > 0 && r.NodePools != nil {
		if pool, err := r.NodePools.Get(ctx, rec.NodePoolID); err == nil && pool.Enabled && len(pool.NodeSelector) > 0 {
			spec.NodePool, spec.NodeSelector = pool.Name, pool.NodeSelector
			if all, _, err := r.NodePools.List(ctx, rdb.NodePoolFilter{Size: 500}); err == nil {
				drop := map[string]bool{}
				for _, p := range all {
					for k := range p.NodeSelector {
						if _, keep := pool.NodeSelector[k]; !keep {
							drop[k] = true
						}
					}
				}
				for k := range drop {
					spec.DropSelectorKeys = append(spec.DropSelectorKeys, k)
				}
				sort.Strings(spec.DropSelectorKeys)
			}
		}
	}
	if spec.CPUMilli == 0 && spec.MemoryBytes == 0 && len(spec.NodeSelector) == 0 {
		return nil
	}
	return spec
}

// latestRecommendation is the recommendation the operator should act on: the stored one when it is recent enough, else one the platform
// makes first (see forecastsvc.FreshRecommendation). A refresh that fails or runs out of time leaves the stored one.
func (r *RuntimeRouter) latestRecommendation(c *gin.Context, moduleID uint) (*model.Recommendation, bool, error) {
	ctx := c.Request.Context()
	if r.Fresh != nil {
		if maxAge := r.Fresh.DecisionMaxAge(ctx); maxAge > 0 {
			// how long the request waits is a system parameter, always below the time the operator waits for its own request: the
			// answer comes before the operator hangs up, and the refresh itself goes on and the next poll finds its result
			refreshCtx, cancel := context.WithTimeout(ctx, r.Fresh.RefreshWait(ctx))
			defer cancel()
			rec, refreshed, err := r.Fresh.FreshRecommendation(refreshCtx, moduleID, maxAge)
			if err == nil {
				return rec, refreshed, nil
			}
			logger.Warn("refreshing the decision for the operator failed, the stored one is used", logger.Int("module", int(moduleID)), logger.Err(err))
		}
	}
	rec, err := r.Predictions.LatestRecommendation(ctx, moduleID)
	return rec, false, err
}

// Decision answers GET /operator/decisions?module=<name> with the replicas the operator may apply.
func (r *RuntimeRouter) Decision(c *gin.Context) {
	name := strings.TrimSpace(c.Query("module"))
	if name == "" {
		query.BadRequest(c, fmt.Errorf("module is required"))
		return
	}
	cl, ok := r.Gate.For(c)
	if !ok {
		return
	}
	m, ok := r.moduleNamedForCaller(c, name, cl)
	if !ok {
		return
	}
	out := OperatorDecision{Module: m.Name}
	deny := func(reason string) {
		out.Reason = reason
		query.SuccessResponse(c, nil, out)
	}
	// hold answers that the workload is to stay as it is: the operator keeps the replicas and does not take the fallback
	hold := func(reason string) {
		out.Hold = true
		deny(reason)
	}
	switch {
	case !r.modeOpen(c, ConfigAllowAutoMode):
		hold("auto mode is switched off by an administrator (forecast.allow_auto_mode)")
		return
	case !m.Enabled:
		hold("module is disabled")
		return
	case m.Mode != model.ModeAuto:
		hold(fmt.Sprintf("module is in %s mode, not auto", m.Mode))
		return
	case m.Bypass:
		hold("module is in bypass: the operator must leave the replicas alone")
		return
	case !m.HasReplicas():
		hold("a DaemonSet has no replica count: the operator has nothing to scale")
		return
	}
	rec, refreshed, err := r.latestRecommendation(c, m.ID)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	out.Refreshed = refreshed
	switch {
	case rec == nil:
		hold("no recommendation has been made yet")
		return
	case !r.now().Before(rec.ValidUntil):
		deny("the latest recommendation has expired")
		return
	case rec.Advisory:
		hold("the latest recommendation is shown only and not acted on: " + rec.AdvisoryReason)
		return
	case !rec.ReplicasSet || rec.Replicas < 1:
		hold("the latest recommendation keeps the original replicas")
		return
	}
	switch {
	case m.MaxReplicas > 0 && rec.Replicas > m.MaxReplicas, rec.Replicas < m.MinReplicas:
		hold("the latest recommendation is outside the module's current replica bounds")
		return
	}
	validUntil := rec.ValidUntil.UTC()
	detail := storedDetail(rec)
	g := detail.Guard
	if m.FollowsRule() || g != nil && g.Settings["mode"] == 2 {
		cfg, err := r.Config.GuardSettings(c.Request.Context())
		if err != nil || cfg.Override(m.RecProtection) != nil {
			hold("replica protection configuration unavailable")
			return
		}
		cfg = cfg.Effective()
		if cfg["mode"] == 2 || g != nil && g.Settings["mode"] == 2 {
			if !m.FollowsRule() || g == nil || cfg["mode"] != 2 || !reflect.DeepEqual(g.Settings, cfg) || g.ModuleVersion != m.UpdatedAt.UnixNano() || g.Base < 1 || g.RuleAt <= 0 {
				hold("waiting for a recommendation under the current replica protection settings")
				return
			}
			deadline := time.Unix(g.Until, 0).UTC()
			ruleEnd := time.Unix(g.RuleAt, 0).UTC().Add(forecastsvc.RuleMaxAge)
			if ruleEnd.Before(deadline) {
				deadline = ruleEnd
			}
			if !r.now().Before(deadline) {
				hold("replica protection evidence expired")
				return
			}
			if deadline.Before(validUntil) {
				validUntil = deadline
			}
			out.Guarded, out.NoScaleIn = true, g.Hold
		}
	}
	out.Available, out.Version, out.Replicas, out.ValidUntil, out.Source = true, rec.Version, rec.Replicas, &validUntil, rec.ReplicasSource
	createdAt := rec.CreatedAt.UTC()
	out.CreatedAt = &createdAt
	out.Reason = detail.Replicas.Reason
	out.Algorithm, out.Score = rec.Algorithm, rec.Score
	out.Urgent = rec.Urgent
	if rec.RuleCycleAt != nil {
		out.Calculation = &OperatorCalculation{Caliber: rec.RuleCaliber, CycleAt: rec.RuleCycleAt.UTC()}
	}
	out.MinReplicas, out.MaxReplicas = m.MinReplicas, m.MaxReplicas
	out.PodSpec = r.podSpecOf(c.Request.Context(), m, rec)
	if err := r.scalingSoFar(c.Request.Context(), m, &out); err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, out)
}

// scalingSoFar fills when the module was last scaled, from the actions the operator reported, as far back as a cooldown of the module reaches.
func (r *RuntimeRouter) scalingSoFar(ctx context.Context, m *model.ForecastModule, out *OperatorDecision) error {
	back := max(time.Duration(m.ScaleUpCooldownSeconds)*time.Second, time.Duration(m.ScaleDownCooldownSeconds)*time.Second)
	if back <= 0 {
		return nil
	}
	done, err := r.Predictions.ScalingSince(ctx, m.ID, r.now().Add(-back))
	if err != nil {
		return err
	}
	for _, e := range done {
		if out.LastScaledAt == nil || e.CreatedAt.After(*out.LastScaledAt) {
			at := e.CreatedAt.UTC()
			out.LastScaledAt = &at
		}
	}
	return nil
}

// OperatorModule is one workload the operator scales, read from the module configuration: the platform is the only place
// the replicas, their bounds and the pace of the changes are configured, so nothing has to be generated into the cluster.
type OperatorModule struct {
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	WorkloadKind string `json:"workload_kind"`
	Workload     string `json:"workload"`
	// MinReplicas and MaxReplicas are the bounds of the module: the floor, and the most it may be scaled out to.
	MinReplicas int `json:"min_replicas"`
	MaxReplicas int `json:"max_replicas"`
	// FallbackReplicas is what the operator uses while there is no fresh decision (never below the current replicas); 0 = none.
	FallbackReplicas         int `json:"fallback_replicas"`
	ScaleUpMaxStep           int `json:"scale_up_max_step"`
	ScaleDownMaxStep         int `json:"scale_down_max_step"`
	ScaleUpCooldownSeconds   int `json:"scale_up_cooldown_seconds"`
	ScaleDownCooldownSeconds int `json:"scale_down_cooldown_seconds"`
}

// OperatorModules answers GET /operator/modules with the workloads the operator may scale now: enabled modules in auto
// mode that are not in bypass, while an administrator allows auto mode. An empty list is a valid answer.
func (r *RuntimeRouter) OperatorModules(c *gin.Context) {
	assistant.MarkOperatorSeen(r.now())
	cl, ok := r.Gate.For(c)
	if !ok {
		return
	}
	// the module sync is the request an operator makes most often: it is how the platform knows the operator is there
	r.Gate.Seen(c, cl)
	out := struct {
		AutoAllowed bool             `json:"auto_allowed"`
		Modules     []OperatorModule `json:"modules"`
	}{Modules: []OperatorModule{}}
	if !r.modeOpen(c, ConfigAllowAutoMode) {
		query.SuccessResponse(c, nil, out)
		return
	}
	out.AutoAllowed = true
	modules, err := r.Modules.ListEnabled(c.Request.Context())
	if err != nil {
		query.InternalError(c, err)
		return
	}
	for _, m := range modules {
		if !inventorysvc.InCluster(m, cl) {
			continue
		}
		if m.Mode != model.ModeAuto || m.Bypass || !m.HasReplicas() || (m.WorkloadKind != model.KindDeployment && m.WorkloadKind != model.KindStatefulSet) {
			continue
		}
		out.Modules = append(out.Modules, OperatorModule{Name: m.Name, Namespace: m.Namespace, WorkloadKind: m.WorkloadKind, Workload: m.Workload,
			MinReplicas: m.MinReplicas, MaxReplicas: m.MaxReplicas, FallbackReplicas: m.FallbackReplicas,
			ScaleUpMaxStep: m.ScaleUpMaxStep, ScaleDownMaxStep: m.ScaleDownMaxStep,
			ScaleUpCooldownSeconds: m.ScaleUpCooldownSeconds, ScaleDownCooldownSeconds: m.ScaleDownCooldownSeconds})
	}
	query.SuccessResponse(c, nil, out)
}

// ReportReq is the operator's report after an evaluation.
type ReportReq struct {
	Module          string `json:"module" binding:"required"`
	Namespace       string `json:"namespace" binding:"required"`
	Scaler          string `json:"scaler" binding:"required"`
	TargetKind      string `json:"target_kind" binding:"required"`
	TargetName      string `json:"target_name" binding:"required"`
	Current         int    `json:"current"`
	Ready           int    `json:"ready"`
	Desired         int    `json:"desired"`
	Action          string `json:"action" binding:"required"`
	Result          string `json:"result" binding:"required"`
	Reason          string `json:"reason"`
	DecisionVersion int64  `json:"decision_version"`
	// RecordID is the operator's id of the action (unique; a repeat is acknowledged and not stored again), OccurredAt when the operator
	// took it (a report that was queued during an outage arrives late), DecisionSource, State and Operator what it followed, the state of
	// the module in an outage and the Pod.
	RecordID       string     `json:"record_id"`
	OccurredAt     *time.Time `json:"occurred_at"`
	DecisionSource string     `json:"decision_source"`
	State          string     `json:"state"`
	Operator       string     `json:"operator"`
}

// maxReportAge and maxReportSkew bound the time an operator may claim for an action: a queued report may be old (a long outage) but not
// older than the data kept, and it cannot be from the future.
const (
	maxReportAge  = 30 * 24 * time.Hour
	maxReportSkew = 5 * time.Minute
)

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// Report records what the operator did.
func (r *RuntimeRouter) Report(c *gin.Context) {
	var req ReportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		query.BadRequest(c, err)
		return
	}
	switch req.Result {
	case model.ExecApplied, model.ExecObserved, model.ExecHeld, model.ExecConflict, model.ExecError:
	default:
		query.BadRequest(c, fmt.Errorf("unknown result %q", req.Result))
		return
	}
	if req.Current < 0 || req.Ready < 0 || req.Desired < 0 {
		query.BadRequest(c, fmt.Errorf("replica counts must not be negative"))
		return
	}
	cl, ok := r.Gate.For(c)
	if !ok {
		return
	}
	m, ok := r.moduleNamedForCaller(c, req.Module, cl)
	if !ok {
		return
	}
	row := &model.ScalingExecution{
		ModuleID: m.ID, Namespace: clip(req.Namespace, 253), Scaler: clip(req.Scaler, 253), TargetKind: clip(req.TargetKind, 32),
		TargetName: clip(req.TargetName, 253), Current: req.Current, Ready: req.Ready, Desired: req.Desired,
		Action: clip(req.Action, 16), Result: req.Result, Reason: clip(req.Reason, 512), DecisionVersion: req.DecisionVersion,
		DecisionSource: clip(req.DecisionSource, 16), DegradeState: clip(req.State, 16), Operator: clip(req.Operator, 253), Source: model.ScalingSourceOperator,
	}
	if req.DecisionVersion > 0 {
		var err error
		if row.DecisionLabel, err = r.Predictions.VersionLabel(c.Request.Context(), m.ID, int(req.DecisionVersion)); err != nil {
			query.InternalError(c, err)
			return
		}
	}
	now := r.now()
	row.ReportedAt, row.CreatedAt = &now, now
	if id := strings.TrimSpace(req.RecordID); id != "" {
		id = clip(id, 64)
		row.RecordID = &id
	}
	// the action is dated when the operator took it, not when the platform heard of it
	if at := req.OccurredAt; at != nil && !at.IsZero() && at.After(now.Add(-maxReportAge)) && !at.After(now.Add(maxReportSkew)) {
		row.CreatedAt = at.UTC()
	}
	if _, err := r.Predictions.SaveExecutionOnce(c.Request.Context(), row); err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, "ok")
}

// ListExecutions serves GET /scaling-decisions.
func (r *RuntimeRouter) ListExecutions(c *gin.Context) {
	page, size := pageParams(c)
	f := executionFilter(c)
	var days int
	f.Since, days = searchWindow(c.Request.Context(), r.Config, f.Keyword != "", f.Since)
	list, total, err := r.Predictions.SearchExecutions(c.Request.Context(), f, page, size)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	refs := make([]rdb.RecommendationRef, len(list))
	for i, e := range list {
		refs[i] = rdb.RecommendationRef{ModuleID: e.ModuleID, Version: int(e.DecisionVersion)}
	}
	modes, err := r.Predictions.DecisionModesOf(c.Request.Context(), refs)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	rows := make([]executionRow, len(list))
	for i, e := range list {
		rows[i] = executionRow{ScalingExecution: e, DecisionMode: modes[refs[i]]}
	}
	query.SuccessResponse(c, nil, gin.H{"list": rows, "total": total, "total_capped": total >= rdb.MaxCountedRows, "page": page, "pageSize": size, "search_window_days": days})
}

// executionRow is a scaling record with the way of deciding of the recommendation it acted on ("" when it followed none that is kept).
type executionRow struct {
	*model.ScalingExecution
	DecisionMode string `json:"decision_mode"`
}

// ListScaleOutcomes serves GET /scale-outcomes: the scale-ups the platform decided ahead of the load, with whether each was in time.
func (r *RuntimeRouter) ListScaleOutcomes(c *gin.Context) {
	page, size := pageParams(c)
	moduleID, _ := strconv.ParseUint(c.Query("module_id"), 10, 64)
	list, total, err := r.Predictions.ListOutcomes(c.Request.Context(), uint(moduleID), c.Query("verdict"), page, size)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	query.SuccessResponse(c, nil, gin.H{"list": list, "total": total, "page": page, "pageSize": size})
}

// AdmissionAnswer is what the Kyverno policy reads. Apply false means "leave the Pod alone".
type AdmissionAnswer struct {
	// Managed says whether a module manages the workload at all, whatever the answer is: a policy that wants every workload
	// to have a module (and refuses the others) reads this, not the free text of Reason.
	Managed    bool       `json:"managed"`
	Apply      bool       `json:"apply"`
	Reason     string     `json:"reason"`
	Module     string     `json:"module,omitempty"`
	Version    int        `json:"version,omitempty"`
	ValidUntil *time.Time `json:"valid_until,omitempty"`
	// Container is the container of the Pod the resources are for; a policy changes that one and no other.
	Container string `json:"container,omitempty"`
	Resources struct {
		CPUMilli    int64 `json:"cpu_milli,omitempty"`
		MemoryBytes int64 `json:"memory_bytes,omitempty"`
		// GPU is the number of GPU cards of a new Pod; it applies to new Pods only, never to running ones.
		GPU int `json:"gpu,omitempty"`
	} `json:"resources"`
	// Limits are set only for a module that manages them (limit_cpu_ratio, limit_memory_ratio): the recommended
	// request times the ratio. A resource that is absent keeps the limit the workload declares.
	Limits struct {
		CPUMilli    int64 `json:"cpu_milli,omitempty"`
		MemoryBytes int64 `json:"memory_bytes,omitempty"`
	} `json:"limits"`
	// NodePool and NodeSelector are the node pool recommended for a new Pod and the labels that select its nodes (the Node Selector to put on the Pod); present only for a module
	// that uses node pools.
	NodePool     string            `json:"node_pool,omitempty"`
	NodeSelector map[string]string `json:"node_selector,omitempty"`
	// Algorithm and Score say which algorithm instance produced the values and how it scored.
	Algorithm string  `json:"algorithm,omitempty"`
	Score     float64 `json:"score,omitempty"`
}

// recordAdmission keeps the record of an admission, only for a request that carries the uid of a real admission request: the creation of a workload, and the first Pod of a revision the platform had not seen
// (a deployment or an update). Scaling up and a replaced Pod create more Pods of a revision that was already answered for: they are
// answered the same, but they are not admissions of a deployment, an update or a creation, so no record is kept (there is no switch for
// it). The decision about a request and its record are made under one lock, so the Pods of one rollout that arrive together are one
// rollout, not several.
func (r *RuntimeRouter) recordAdmission(c *gin.Context, m *model.ForecastModule, namespace, workload, container string, out *AdmissionAnswer, original [2]int64) {
	ctx := c.Request.Context()
	// A record stands for a real admission request: the caller (the Kyverno policy) names it by its uid. A call without one is a person
	// or a script asking what the answer would be, or the operator: it is answered like any other and leaves no record. A uid that
	// already has a record is a retry of the same request.
	uid := clip(strings.TrimSpace(c.Query("request_uid")), 64)
	if uid == "" {
		return
	}
	revision := clip(strings.TrimSpace(c.Query("revision")), 64)
	r.admissionMu.Lock()
	defer r.admissionMu.Unlock()
	if seen, err := r.Predictions.HasAdmissionRequest(ctx, uid); err != nil || seen {
		return
	}
	origin := ""
	switch {
	case container == "-":
		origin = model.AdmissionDeploy
	case revision != "":
		origin = model.AdmissionRollout
		if last, err := r.Predictions.LatestAdmission(ctx, m.ID); err == nil && last != nil && last.Revision == revision {
			return // one more Pod of a revision already answered for: scaling or a replaced Pod, not an admission to record
		}
	}
	label, _ := r.Predictions.VersionLabel(ctx, m.ID, out.Version)
	_ = r.Predictions.SaveAdmission(ctx, &model.AdmissionDecision{ModuleID: m.ID, Namespace: clip(namespace, 253), VersionLabel: label,
		Workload: clip(workload, 253), Container: clip(container, 253), Applied: out.Apply, Reason: clip(out.Reason, 512), Version: out.Version,
		CPUMilli: out.Resources.CPUMilli, MemoryBytes: out.Resources.MemoryBytes, GPU: out.Resources.GPU,
		OriginalCPUMilli: original[0], OriginalMemoryBytes: original[1], LimitCPUMilli: out.Limits.CPUMilli, LimitMemoryBytes: out.Limits.MemoryBytes,
		WorkloadKind: clip(c.Query("kind"), 16), Mode: m.Mode, Algorithm: clip(out.Algorithm, 40), Revision: revision, Origin: origin,
		RequestUID: &uid, Operation: clip(strings.ToUpper(strings.TrimSpace(c.Query("operation"))), 12)})
}

// Admission answers GET /admission/recommendations?namespace=&kind=&workload=&containers= with the requests a new Pod
// of that workload may be given. Only a module of the caller's cluster answers (the cluster the credential is bound to, else the default
// one; a caller may name it in the X-kube-res-foresight-Cluster header). The answer names the one container it is for (see
// admissionTarget). It never answers with replicas; limits only for a module that manages them. A request above a limit the container
// keeps is dropped, since the API server would reject such a Pod: the limits come with the containers, or in limit_cpu_milli and
// limit_memory_bytes.
func (r *RuntimeRouter) Admission(c *gin.Context) {
	namespace, workload, container := c.Query("namespace"), c.Query("workload"), c.Query("container")
	if namespace == "" || workload == "" {
		query.BadRequest(c, fmt.Errorf("namespace and workload are required"))
		return
	}
	cl, ok := r.Gate.For(c)
	if !ok {
		return
	}
	containers := parseAdmissionContainers(c.Query("containers"))
	if container == "" && len(containers) > 0 {
		container = containers[0].Name
	}
	var out AdmissionAnswer
	var found *model.ForecastModule
	var original [2]int64
	// answer sends the answer and keeps a record of it, so every admission can be audited afterwards
	answer := func() {
		if found != nil && r.Predictions != nil {
			r.recordAdmission(c, found, namespace, workload, container, &out, original)
		}
		query.SuccessResponse(c, nil, out)
	}
	deny := func(reason string) {
		out.Apply, out.Reason = false, reason
		answer()
	}
	// a module is a workload: namespace, kind (when the caller knows it) and name
	modules, err := r.Modules.ForWorkload(c.Request.Context(), namespace, c.Query("kind"), workload)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	var m *model.ForecastModule
	for _, candidate := range modules {
		// the same workload name in another cluster is another workload
		if inventorysvc.InCluster(candidate, cl) {
			m = candidate
			break
		}
	}
	// every answer about a module is kept, a refusal as much as an applied one: that includes the answer given while the
	// switch is off, otherwise a platform whose Kyverno policy calls it would show no admission record at all
	found = m
	out.Managed = m != nil
	original[0], _ = strconv.ParseInt(c.Query("cpu_milli"), 10, 64)
	original[1], _ = strconv.ParseInt(c.Query("memory_bytes"), 10, 64)
	if !r.modeOpen(c, ConfigAllowAdmissionMode) {
		deny("admission mode is switched off by an administrator (forecast.allow_admission_mode)")
		return
	}
	switch {
	case m == nil:
		deny("no module manages this workload")
		return
	case m.Mode != model.ModeAdmission && m.Mode != model.ModeAuto:
		// auto adds the replicas to what admission does, so it answers admission requests too
		deny(fmt.Sprintf("module %q is in %s mode, not admission", m.Name, m.Mode))
		return
	case m.Bypass:
		deny(fmt.Sprintf("module %q is in bypass", m.Name))
		return
	}
	out.Module = m.Name
	rec, err := r.Predictions.LatestRecommendation(c.Request.Context(), m.ID)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	if rec == nil {
		deny("no recommendation has been made yet")
		return
	}
	if !r.now().Before(rec.ValidUntil) {
		deny("the latest recommendation has expired")
		return
	}
	if rec.Advisory {
		deny("the latest recommendation is shown only and not acted on: " + rec.AdvisoryReason)
		return
	}
	validUntil := rec.ValidUntil.UTC()
	out.Version, out.ValidUntil = rec.Version, &validUntil

	limitCPU, _ := strconv.ParseInt(c.Query("limit_cpu_milli"), 10, 64)
	limitMem, _ := strconv.ParseInt(c.Query("limit_memory_bytes"), 10, 64)
	// a question about the creation of a workload ("-") is about no container
	if container != "-" {
		target, why := admissionTarget(m, containers, container)
		if why != "" {
			deny(why)
			return
		}
		out.Container, container = target.Name, target.Name
		if len(containers) > 0 {
			original[0], original[1] = target.CPUMilli, target.MemoryBytes
			limitCPU, limitMem = target.LimitCPUMilli, target.LimitMemoryBytes
		}
	}
	var notes []string
	if rec.CPUSet {
		switch {
		case rec.CPUMilli < 1 || (m.FloorCPUMilli() > 0 && rec.CPUMilli < m.FloorCPUMilli()) || (m.MaxCPUMilli > 0 && rec.CPUMilli > m.MaxCPUMilli):
			notes = append(notes, "cpu is outside the module's current bounds")
		case limitCPU > 0 && m.LimitCPURatio == 0 && rec.CPUMilli > limitCPU:
			notes = append(notes, "cpu request would exceed the container's limit")
		default:
			out.Resources.CPUMilli = rec.CPUMilli
		}
	}
	if rec.MemorySet {
		switch {
		case rec.MemoryBytes < 1 || (m.FloorMemoryBytes() > 0 && rec.MemoryBytes < m.FloorMemoryBytes()) || (m.MaxMemoryBytes > 0 && rec.MemoryBytes > m.MaxMemoryBytes):
			notes = append(notes, "memory is outside the module's current bounds")
		case limitMem > 0 && m.LimitMemoryRatio == 0 && rec.MemoryBytes > limitMem:
			notes = append(notes, "memory request would exceed the container's limit")
		default:
			out.Resources.MemoryBytes = rec.MemoryBytes
		}
	}
	if rec.GPUSet {
		switch {
		case rec.GPU < 1 || (m.MinGPU > 0 && rec.GPU < m.MinGPU) || (m.MaxGPU > 0 && rec.GPU > m.MaxGPU):
			notes = append(notes, "gpu is outside the module's current bounds")
		default:
			out.Resources.GPU = rec.GPU
		}
	}
	// the limits the module manages follow the requests that are applied
	if m.LimitCPURatio > 0 && out.Resources.CPUMilli > 0 {
		out.Limits.CPUMilli = int64(math.Ceil(float64(out.Resources.CPUMilli) * m.LimitCPURatio))
	}
	if m.LimitMemoryRatio > 0 && out.Resources.MemoryBytes > 0 {
		out.Limits.MemoryBytes = int64(math.Ceil(float64(out.Resources.MemoryBytes) * m.LimitMemoryRatio))
	}
	out.Algorithm, out.Score = rec.Algorithm, rec.Score
	if m.NodePoolEnabled && rec.NodePoolID > 0 && r.NodePools != nil {
		// the pool is read now, so a change of its labels reaches the next Pod
		if pool, err := r.NodePools.Get(c.Request.Context(), rec.NodePoolID); err == nil && pool.Enabled && len(pool.NodeSelector) > 0 {
			out.NodePool, out.NodeSelector = pool.Name, pool.NodeSelector
		}
	}
	if out.Resources.CPUMilli == 0 && out.Resources.MemoryBytes == 0 && out.Resources.GPU == 0 && len(out.NodeSelector) == 0 {
		reason := "the recommendation keeps the original requests"
		if len(notes) > 0 {
			reason = strings.Join(notes, "; ")
		}
		deny(reason)
		return
	}
	out.Apply = true
	version := rec.VersionLabel
	if version == "" {
		version = strconv.Itoa(rec.Version)
	}
	out.Reason = "applied " + version
	if out.NodePool != "" {
		out.Reason += ", on the node pool " + out.NodePool
	}
	if len(notes) > 0 {
		out.Reason += " (" + strings.Join(notes, "; ") + ")"
	}
	answer()
}

func executionFilter(c *gin.Context) rdb.ExecutionFilter {
	moduleID, _ := strconv.ParseUint(c.Query("module_id"), 10, 64)
	return rdb.ExecutionFilter{ModuleID: uint(moduleID), Cluster: c.Query("cluster"), Result: c.Query("result"), Action: c.Query("action"), Keyword: c.Query("keyword"), Source: c.Query("source"),
		Since: timeQuery(c, "from"), Until: timeQuery(c, "to"), Sort: c.Query("sort_by"), Dir: c.Query("sort_order")}
}
