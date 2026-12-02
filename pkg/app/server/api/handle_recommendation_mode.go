package api

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/app/query"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/forecastsvc"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/gin-gonic/gin"
)

// The pages of the recommendation mode. They read what that mode keeps of its own (model.RecommendationResult, RecommendationRun, RecommendationEvaluation) and nothing of the
// forecasts.

var errModuleIDRequired = errors.New("module_id is required")

// defaultReportHours is the stretch the reports of the mode cover when none is asked for: a week.
const defaultReportHours = 7 * 24

// reportSince is the start of the stretch a report is asked for ("from", else "hours" back from now, else a week).
func reportSince(c *gin.Context) time.Time {
	if from := timeQuery(c, "from"); from != nil {
		return *from
	}
	if since := sinceHours(c); since != nil {
		return *since
	}
	return time.Now().UTC().Add(-defaultReportHours * time.Hour)
}

// moduleNames names the modules by their id, for the lists.
func (r *ForecastRouter) moduleNames(ctx context.Context) (map[uint]*model.ForecastModule, error) {
	modules, err := r.Modules.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[uint]*model.ForecastModule, len(modules))
	for _, m := range modules {
		out[m.ID] = m
	}
	return out, nil
}

// RecommendationModules serves GET /recommendation-mode/modules: every module of the recommendation mode with its newest cycle, narrowed to one module (module_id) or by a keyword
// (name, namespace or workload) and by the state of the calculation, with how many modules are in each state among those the first two keep.
// @Summary Modules of the recommendation mode with the state of their calculation
// @Tags Forecast
// @Router /api/v1/recommendation-mode/modules [get]
func (r *ForecastRouter) RecommendationModules(c *gin.Context) {
	all, err := r.Service.RuleModules(c.Request.Context())
	if err != nil {
		r.writeError(c, err)
		return
	}
	keyword, state := strings.ToLower(strings.TrimSpace(c.Query("keyword"))), c.Query("state")
	only := uintQuery(c, "module_id")
	inCluster, err := r.modulesOfCluster(c)
	if err != nil {
		r.writeError(c, err)
		return
	}
	counts := map[string]int{model.RunComputed: 0, model.RunUncertain: 0, model.RunFailed: 0, forecastsvc.RuleStateWaiting: 0, forecastsvc.RuleStateDisabled: 0}
	rows := make([]*forecastsvc.RuleModule, 0, len(all))
	for _, row := range all {
		if only != 0 && row.ModuleID != only {
			continue
		}
		if inCluster != nil && !inCluster[row.ModuleID] {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(row.Name+"\n"+row.Namespace+"\n"+row.Workload), keyword) {
			continue
		}
		counts[row.State]++
		if state == "" || row.State == state {
			rows = append(rows, row)
		}
	}
	page, size := pageParams(c)
	list, total := paginate(rows, page, size)
	query.SuccessResponse(c, nil, gin.H{"list": list, "total": total, "counts": counts, "modules": len(all), "page": page, "pageSize": size})
}

// RecommendationHistory serves GET /recommendation-mode/history: the results of one module over a stretch of time, a line per basis.
// @Summary History of the recommendation mode of a module
// @Tags Forecast
// @Router /api/v1/recommendation-mode/history [get]
func (r *ForecastRouter) RecommendationHistory(c *gin.Context) {
	moduleID := uintQuery(c, "module_id")
	if moduleID == 0 {
		query.BadRequest(c, errModuleIDRequired)
		return
	}
	to := time.Now().UTC()
	if t := timeQuery(c, "to"); t != nil {
		to = *t
	}
	out, err := r.Service.RuleHistoryOf(c.Request.Context(), moduleID, reportSince(c), to)
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, out)
}

// RecommendationEffect serves GET /recommendation-mode/effect: module by module, what is recommended now, how the cycles went and how the results held against the use that followed.
// @Summary Effect of the recommendation mode
// @Tags Forecast
// @Router /api/v1/recommendation-mode/effect [get]
func (r *ForecastRouter) RecommendationEffect(c *gin.Context) {
	since := reportSince(c)
	rows, err := r.Service.RuleEffect(c.Request.Context(), since)
	if err != nil {
		r.writeError(c, err)
		return
	}
	inCluster, err := r.modulesOfCluster(c)
	if err != nil {
		r.writeError(c, err)
		return
	}
	if id := uintQuery(c, "module_id"); id != 0 || inCluster != nil {
		kept := rows[:0]
		for _, row := range rows {
			if (id == 0 || row.ModuleID == id) && (inCluster == nil || inCluster[row.ModuleID]) {
				kept = append(kept, row)
			}
		}
		rows = kept
	}
	page, size := pageParams(c)
	list, total := paginate(rows, page, size)
	query.SuccessResponse(c, nil, gin.H{"list": list, "total": total, "page": page, "pageSize": size, "since": since})
}

// modulesOfCluster are the modules of the cluster a list is narrowed to (?cluster=); nil when it is not narrowed.
func (r *ForecastRouter) modulesOfCluster(c *gin.Context) (map[uint]bool, error) {
	cluster := strings.TrimSpace(c.Query("cluster"))
	if cluster == "" {
		return nil, nil
	}
	return r.Modules.IDsInCluster(c.Request.Context(), cluster)
}

type recommendationEvaluationRow struct {
	*model.RecommendationEvaluation
	Module string `json:"module"`
}

// RecommendationEvaluations serves GET /recommendation-mode/evaluations: the results held against the use that followed them, newest first.
// @Summary Actual evaluation records of the recommendation mode
// @Tags Forecast
// @Router /api/v1/recommendation-mode/evaluations [get]
func (r *ForecastRouter) RecommendationEvaluations(c *gin.Context) {
	page, size := pageParams(c)
	ctx := c.Request.Context()
	list, total, err := r.Service.Results.Evaluations(ctx, rdb.RecEvaluationFilter{ModuleID: uintQuery(c, "module_id"), Cluster: c.Query("cluster"), Caliber: c.Query("caliber"), Covered: c.Query("covered"),
		AdoptedOnly: c.Query("adopted") == "true", Since: timeQuery(c, "from"), Until: timeQuery(c, "to")}, page, size)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	names, err := r.moduleNames(ctx)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	rows := make([]recommendationEvaluationRow, len(list))
	for i, e := range list {
		rows[i] = recommendationEvaluationRow{RecommendationEvaluation: e}
		if m := names[e.ModuleID]; m != nil {
			rows[i].Module = m.Name
		}
	}
	query.SuccessResponse(c, nil, gin.H{"list": rows, "total": total, "page": page, "pageSize": size})
}

// RecommendationEvaluate serves POST /recommendation-mode/evaluate: it makes the actual evaluations that are due now, of every module of the mode or of one, as the background task does.
// @Summary Evaluate the results of the recommendation mode that are due
// @Tags Forecast
// @Router /api/v1/recommendation-mode/evaluate [post]
func (r *ForecastRouter) RecommendationEvaluate(c *gin.Context) {
	ctx, cancel := r.stepCtx(c)
	defer cancel()
	id := uintQuery(c, "module_id")
	if id == 0 {
		made, err := r.Service.EvaluateRecommendations(ctx)
		if err != nil && made == 0 {
			r.writeError(c, err)
			return
		}
		query.SuccessResponse(c, nil, gin.H{"done": made, "failed": errorText(err)})
		return
	}
	m, err := r.Modules.Get(ctx, id)
	if err != nil {
		query.HandleDBError(c, err)
		return
	}
	if !m.FollowsRule() {
		query.BadRequest(c, errors.New("the module is not in the recommendation mode, so it has no result to evaluate now"))
		return
	}
	made, err := r.Service.EvaluateModuleRecommendations(ctx, m)
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, gin.H{"done": made})
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

type recommendationRunRow struct {
	*model.RecommendationRun
	Module string `json:"module"`
}

// RecommendationRuns serves GET /recommendation-mode/runs: how the cycles of the background calculation went, newest first.
// @Summary Runs of the recommendation task
// @Tags Forecast
// @Router /api/v1/recommendation-mode/runs [get]
func (r *ForecastRouter) RecommendationRuns(c *gin.Context) {
	page, size := pageParams(c)
	ctx := c.Request.Context()
	list, total, counts, err := r.Service.Results.Runs(ctx, rdb.RunFilter{ModuleID: uintQuery(c, "module_id"), Cluster: c.Query("cluster"), Status: c.Query("status"),
		Since: timeQuery(c, "from"), Until: timeQuery(c, "to")}, page, size)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	names, err := r.moduleNames(ctx)
	if err != nil {
		query.InternalError(c, err)
		return
	}
	rows := make([]recommendationRunRow, len(list))
	for i, run := range list {
		rows[i] = recommendationRunRow{RecommendationRun: run}
		if m := names[run.ModuleID]; m != nil {
			rows[i].Module = m.Name
		}
	}
	query.SuccessResponse(c, nil, gin.H{"list": rows, "total": total, "counts": counts, "page": page, "pageSize": size})
}
