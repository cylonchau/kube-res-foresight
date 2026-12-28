package api

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/app/query"
	"github.com/cylonchau/kube-res-foresight/pkg/forecastsvc"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
	"github.com/gin-gonic/gin"
)

// windowQuery reads the window of a request: window_minutes, or window as one of the labels (15m, 30m, 1h, 1d, 7d, 15d, 30d); 0 is the baseline window.
func windowQuery(c *gin.Context) (int, bool) {
	if raw := c.Query("window_minutes"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			query.BadRequest(c, err)
			return 0, false
		}
		return n, true
	}
	if label := c.Query("window"); label != "" {
		for _, w := range overprovision.Windows {
			if w.Label == label {
				return w.Minutes, true
			}
		}
		query.BadRequest(c, forecastsvc.ErrOverprovisionWindow)
		return 0, false
	}
	return 0, true
}

// OverprovisionBoard serves GET /overprovision?window=: the dashboard of the over-provisioning analysis, from the newest stored results of the window.
// @Summary Over-provisioning dashboard
// @Tags Forecast
// @Router /api/v1/overprovision [get]
func (r *ForecastRouter) OverprovisionBoard(c *gin.Context) {
	minutes, ok := windowQuery(c)
	if !ok {
		return
	}
	out, err := r.Service.OverprovisionBoard(c.Request.Context(), minutes)
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, out)
}

// OverprovisionRun serves POST /overprovision/run?module_id=: analyse a module (every enabled module without module_id) now and store the results. It
// holds to the budget of a manual step; the modules it did not reach are left to the scheduled task.
// @Summary Analyse the modules now
// @Tags Forecast
// @Router /api/v1/overprovision/run [post]
func (r *ForecastRouter) OverprovisionRun(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), r.Service.SyncBudget(c.Request.Context(), timing.PipelineTimeout))
	defer cancel()
	done, err := r.Service.RunOverprovision(ctx, uintQuery(c, "module_id"))
	out := gin.H{"analyzed": done, "at": time.Now().UTC()}
	if err != nil {
		if done == 0 {
			r.writeError(c, err)
			return
		}
		out["failed"] = err.Error()
	}
	query.SuccessResponse(c, nil, out)
}

// OverprovisionAdvice serves GET /overprovision/advice?module_id=&limit=: the analysis of the resource dashboard of one module, or of the modules that most need a look
// (a module that is short or limited first, then the one with the most to give back), in the short form the AI reads. Every figure is the dashboard's; nothing is changed.
// @Summary Advice of the resource dashboard
// @Tags Forecast
// @Router /api/v1/overprovision/advice [get]
func (r *ForecastRouter) OverprovisionAdvice(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	out, err := r.Service.ResourceAdvice(c.Request.Context(), uintQuery(c, "module_id"), limit)
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, out)
}

// ModuleOverprovision serves GET /modules/:id/overprovision?window=&from=&to=: one module analysed live over a window of the list or a custom range
// (RFC 3339), read from Prometheus: the series of its chart, its JVM metrics and the query of each metric. Nothing stored is read.
// @Summary Over-provisioning of a module
// @Param view query string false "recent_usage for live Prometheus means, replica_guard for job evidence or preview_guard for a read-only one-round calculation"
// @Tags Forecast
// @Router /api/v1/modules/{id}/overprovision [get]
func (r *ForecastRouter) ModuleOverprovision(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if c.Query("view") == "recent_usage" {
		c.Header("Cache-Control", "no-store")
		out, err := r.Service.RecentUsage(c.Request.Context(), id)
		if err != nil {
			r.writeError(c, err)
			return
		}
		query.SuccessResponse(c, nil, out)
		return
	}
	if view := c.Query("view"); view == "replica_guard" || view == "preview_guard" {
		c.Header("Cache-Control", "no-store")
		out, err := r.Service.ReplicaAnalysis(c.Request.Context(), id, view == "preview_guard")
		if err != nil {
			r.writeError(c, err)
			return
		}
		query.SuccessResponse(c, nil, out)
		return
	}
	minutes, ok := windowQuery(c)
	if !ok {
		return
	}
	var from, to time.Time
	if f := timeQuery(c, "from"); f != nil {
		from = *f
	}
	if t := timeQuery(c, "to"); t != nil {
		to = *t
	}
	out, kept, err := r.Service.OverprovisionDetailCached(c.Request.Context(), id, minutes, from, to)
	if err != nil {
		if answerPending(c, err) {
			return
		}
		r.writeError(c, err)
		return
	}
	cacheHeaders(c, kept)
	query.SuccessResponse(c, nil, out)
}

// OverprovisionCluster serves GET /overprovision/cluster?module_id=&datasource_id=: what the cluster of the data source of the module has to give and
// has given out (nodes, allocatable, the requests of the Running Pods), asked of the Prometheus data source now. Nothing is stored.
// @Summary The capacity of the cluster
// @Tags Forecast
// @Router /api/v1/overprovision/cluster [get]
func (r *ForecastRouter) OverprovisionCluster(c *gin.Context) {
	out, kept, err := r.Service.ClusterCapacityCached(c.Request.Context(), uintQuery(c, "module_id"), uintQuery(c, "datasource_id"))
	if err != nil {
		if answerPending(c, err) {
			return
		}
		if errors.Is(err, forecastsvc.ErrCostNoDatasource) || errors.Is(err, forecastsvc.ErrCostCluster) {
			query.BadRequest(c, err)
			return
		}
		r.writeError(c, err)
		return
	}
	cacheHeaders(c, kept)
	query.SuccessResponse(c, nil, out)
}

// ModulePrometheusStats serves GET /modules/:id/overprovision/prometheus?window=&from=&to=&scope=: scope=core is the CPU and the memory, scope=more the other metrics, none all of them. the P50, P90, P95, P99 and the maximum of the CPU, the memory and every
// other metric of the module, as the Prometheus data source computes them now (quantile_over_time over a subquery of the PromQL of the metric mapping), with
// the PromQL that was sent. Nothing is stored.
// @Summary The quantiles of a module, from Prometheus
// @Tags Forecast
// @Router /api/v1/modules/{id}/overprovision/prometheus [get]
func (r *ForecastRouter) ModulePrometheusStats(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	minutes, ok := windowQuery(c)
	if !ok {
		return
	}
	var from, to time.Time
	if f := timeQuery(c, "from"); f != nil {
		from = *f
	}
	if t := timeQuery(c, "to"); t != nil {
		to = *t
	}
	out, kept, err := r.Service.PrometheusStatsScopedCached(c.Request.Context(), id, minutes, from, to, c.Query("scope"))
	if err != nil {
		if answerPending(c, err) {
			return
		}
		r.writeError(c, err)
		return
	}
	cacheHeaders(c, kept)
	query.SuccessResponse(c, nil, out)
}

// OverprovisionClusters serves GET /overprovision/clusters: the clusters the platform manages (the Prometheus data sources that have cluster metric templates
// declared, and the one the system parameter names) and how many there are, for the cluster dashboard.
// @Summary The managed clusters
// @Tags Forecast
// @Router /api/v1/overprovision/clusters [get]
func (r *ForecastRouter) OverprovisionClusters(c *gin.Context) {
	out, err := r.Service.ClusterList(c.Request.Context())
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, out)
}

// OverprovisionResources serves GET /overprovision/resources: the CPU and memory requests and limits of one Pod of every module, each asked of the
// Prometheus data source of the module's metric mapping (nothing from the module's own settings), for the table of the resource dashboard. What has been read is
// answered, with the modules still being read marked pending; a reading is kept a few minutes.
// @Summary Requests and limits of the modules, from Prometheus
// @Tags Forecast
// @Router /api/v1/overprovision/resources [get]
func (r *ForecastRouter) OverprovisionResources(c *gin.Context) {
	// the table is answered as it is read: the modules still being read are marked pending, and the page asks again for them
	out, err := r.Service.OverprovisionResources(c.Request.Context())
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, out)
}

// OverprovisionImpact serves GET /overprovision/impact?days=7&cluster=: cluster hosts, module scaling pods added/reduced,
// and estimated equivalent host reduction over the selected window.
// @Summary Resource dashboard scaling impact and host reduction
// @Tags Forecast
// @Param days query int false "Trailing days, default 7, maximum 90"
// @Param cluster query string false "Registered cluster name"
// @Param summary query bool false "Only capacity and scaling counts, no module breakdown"
// @Router /api/v1/overprovision/impact [get]
func (r *ForecastRouter) OverprovisionImpact(c *gin.Context) {
	days, _ := strconv.Atoi(c.Query("days"))
	load := r.Service.ResourceImpact
	if c.Query("summary") == "true" {
		load = r.Service.ClusterImpact
	}
	out, err := load(c.Request.Context(), days, c.Query("cluster"))
	if err != nil {
		r.writeError(c, err)
		return
	}
	query.SuccessResponse(c, nil, out)
}
