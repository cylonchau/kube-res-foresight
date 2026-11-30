package api

import (
	"context"
	"strings"

	"github.com/cylonchau/kube-res-foresight/pkg/app/query"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/forecastsvc"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/gin-gonic/gin"
)

// The page of the recommendation mode: the modules that follow it with how their calculation goes, and the records of the cycles of one of them. It reads what that mode keeps of
// its own (model.RecommendationResult and RecommendationRun) and nothing of the forecasts.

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

// RecommendationModules serves GET /recommendation-mode/modules: every module of the recommendation mode with its newest cycle, narrowed by a keyword (name, namespace or workload)
// and by the state of the calculation, with how many modules are in each state among those of the keyword.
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
	counts := map[string]int{model.RunComputed: 0, model.RunUncertain: 0, model.RunFailed: 0, forecastsvc.RuleStateWaiting: 0, forecastsvc.RuleStateDisabled: 0}
	rows := make([]*forecastsvc.RuleModule, 0, len(all))
	for _, row := range all {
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
	list, total, counts, err := r.Service.Results.Runs(ctx, rdb.RunFilter{ModuleID: uintQuery(c, "module_id"), Status: c.Query("status"),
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
