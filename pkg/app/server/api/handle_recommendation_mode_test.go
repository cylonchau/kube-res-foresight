package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every module of the recommendation mode is listed and found by name, namespace or workload, with the state of its calculation: before the first cycle it waits, switched off it
// is not calculated, after a cycle it shows how that went and what it gave at the basis of the module. A module of another mode is not listed.
func TestEveryModuleOfTheRecommendationModeIsListedAndFound(t *testing.T) {
	r, cpu := forecastTestRouter(t)
	rule := func(name string, enabled bool) *model.ForecastModule {
		return seedModule(t, cpu.ID, model.ModeRecommend, func(m *model.ForecastModule) {
			m.Name, m.Workload, m.Namespace, m.PredictEnabled, m.DecisionSource, m.RecCaliber, m.Enabled = name, name+"-deploy", "shop", false, model.DecisionRule, model.CaliberP95, enabled
		})
	}
	computed, waiting, off := rule("shop-api", true), rule("shop-cart", true), rule("shop-old", false)
	seedModule(t, cpu.ID, model.ModeRecommend, func(m *model.ForecastModule) { m.Name, m.Workload = "shop-forecast", "shop-forecast" })
	at := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	for i, caliber := range model.ResultCalibers {
		require.NoError(t, model.DB.Create(&model.RecommendationResult{ModuleID: computed.ID, ComputedAt: at, Caliber: caliber, Adopted: caliber == "P95", Certain: true, Period: "7d",
			CPUSet: true, CPUMilli: int64(500 + 100*i), MemorySet: true, MemoryBytes: 1 << 30, ReplicasSet: true, Replicas: 3}).Error)
	}
	require.NoError(t, model.DB.Create(&model.RecommendationRun{ModuleID: computed.ID, StartedAt: at.Add(-10 * time.Minute), Status: model.RunFailed, Message: "Prometheus did not answer"}).Error)
	require.NoError(t, model.DB.Create(&model.RecommendationRun{ModuleID: computed.ID, StartedAt: at, Status: model.RunComputed, Caliber: "P95"}).Error)

	read := func(query string) map[string]any {
		return decodeData(t, performJSON(t, r, http.MethodGet, "/recommendation-mode/modules"+query, "", nil).Body.Bytes())
	}
	all := read("")
	assert.EqualValues(t, 3, all["total"])
	list := all["list"].([]any)
	first := list[0].(map[string]any)
	assert.Equal(t, "shop-api", first["name"])
	assert.Equal(t, "computed", first["state"], "the newest cycle")
	assert.EqualValues(t, 600, first["result"].(map[string]any)["cpu_milli"], "the result at the basis of the module")
	assert.Equal(t, "waiting", list[1].(map[string]any)["state"])
	assert.Equal(t, "disabled", list[2].(map[string]any)["state"])
	assert.EqualValues(t, 1, all["counts"].(map[string]any)["waiting"])

	for _, query := range []string{"?keyword=CART", "?keyword=cart-deploy"} {
		found := read(query)
		require.EqualValues(t, 1, found["total"], query)
		assert.EqualValues(t, waiting.ID, found["list"].([]any)[0].(map[string]any)["module_id"], query)
	}
	assert.EqualValues(t, 3, read("?keyword=shop")["total"])
	chosen := read("?module_id=" + itoa(int(waiting.ID)))
	require.EqualValues(t, 1, chosen["total"], "the module chosen from the list")
	assert.EqualValues(t, waiting.ID, chosen["list"].([]any)[0].(map[string]any)["module_id"])
	assert.EqualValues(t, 1, chosen["counts"].(map[string]any)["waiting"])
	assert.EqualValues(t, 0, chosen["counts"].(map[string]any)["computed"])
	only := read("?state=disabled")
	require.EqualValues(t, 1, only["total"])
	assert.EqualValues(t, off.ID, only["list"].([]any)[0].(map[string]any)["module_id"])
	assert.EqualValues(t, 1, only["counts"].(map[string]any)["computed"], "the counts cover every state of the same keyword")

	runs := decodeData(t, performJSON(t, r, http.MethodGet, "/recommendation-mode/runs?status=failed&module_id="+itoa(int(computed.ID)), "", nil).Body.Bytes())
	assert.EqualValues(t, 1, runs["total"])
	assert.Equal(t, "Prometheus did not answer", runs["list"].([]any)[0].(map[string]any)["message"])
}

// The pages of the recommendation mode list what the mode keeps: the lines of the history, the evaluations and the runs with the names of the modules, and the ranking.
func TestTheRecommendationModePagesReadItsOwnRecords(t *testing.T) {
	r, cpu := forecastTestRouter(t)
	m := seedModule(t, cpu.ID, model.ModeRecommend, func(m *model.ForecastModule) {
		m.Name, m.Workload, m.PredictEnabled, m.DecisionSource, m.RecCaliber = "shop-api", "shop-api", false, model.DecisionRule, model.CaliberP95
	})
	at := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)
	for i, caliber := range model.ResultCalibers {
		require.NoError(t, model.DB.Create(&model.RecommendationResult{ModuleID: m.ID, ComputedAt: at, Caliber: caliber, Adopted: caliber == "P95", Certain: true, Period: "7d",
			CPUSet: true, CPUMilli: int64(500 + 100*i), CPUCurrentMilli: 2000, MemorySet: true, MemoryBytes: 1 << 30, ReplicasSet: true, Replicas: 3}).Error)
		require.NoError(t, model.DB.Create(&model.RecommendationEvaluation{ModuleID: m.ID, ComputedAt: at, EvaluatedAt: at.Add(time.Hour), Caliber: caliber, Adopted: caliber == "P95",
			CPUChecked: true, CPUCovered: caliber != "P90", Covered: caliber != "P90", CPUSpare: 0.1 * float64(i+1)}).Error)
	}
	require.NoError(t, model.DB.Create(&model.RecommendationRun{ModuleID: m.ID, StartedAt: at, Status: model.RunComputed, Caliber: "P95"}).Error)
	require.NoError(t, model.DB.Create(&model.RecommendationRun{ModuleID: m.ID, StartedAt: at.Add(time.Minute), Status: model.RunFailed, Message: "Prometheus did not answer"}).Error)

	id := "module_id=" + itoa(int(m.ID))
	history := decodeData(t, performJSON(t, r, http.MethodGet, "/recommendation-mode/history?"+id, "", nil).Body.Bytes())
	series := history["series"].(map[string]any)
	require.Len(t, series, 4)
	assert.EqualValues(t, 600, series["P95"].([]any)[0].(map[string]any)["cpu_milli"])
	assert.EqualValues(t, 2000, history["current"].([]any)[0].(map[string]any)["cpu_milli"])
	assert.Equal(t, http.StatusBadRequest, performJSON(t, r, http.MethodGet, "/recommendation-mode/history", "", nil).Code)

	evaluations := decodeData(t, performJSON(t, r, http.MethodGet, "/recommendation-mode/evaluations?covered=no", "", nil).Body.Bytes())
	assert.EqualValues(t, 1, evaluations["total"])
	assert.Equal(t, "shop-api", evaluations["list"].([]any)[0].(map[string]any)["module"])

	effect := decodeData(t, performJSON(t, r, http.MethodGet, "/recommendation-mode/effect", "", nil).Body.Bytes())
	row := effect["list"].([]any)[0].(map[string]any)
	assert.Equal(t, "P95", row["caliber"])
	assert.EqualValues(t, 1, row["failed"])
	assert.EqualValues(t, 600, row["latest"].(map[string]any)["cpu_milli"])
	assert.EqualValues(t, 1, row["actual"].(map[string]any)["cover_rate"])

	runs := decodeData(t, performJSON(t, r, http.MethodGet, "/recommendation-mode/runs?status=failed", "", nil).Body.Bytes())
	assert.EqualValues(t, 1, runs["total"])
	assert.EqualValues(t, 1, runs["counts"].(map[string]any)["computed"], "the counts cover every status of the same filter")
	assert.Equal(t, "Prometheus did not answer", runs["list"].([]any)[0].(map[string]any)["message"])
}
