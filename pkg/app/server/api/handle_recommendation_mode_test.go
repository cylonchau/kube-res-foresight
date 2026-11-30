package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

	board := decodeData(t, performJSON(t, r, http.MethodGet, "/recommendation-mode/leaderboard", "", nil).Body.Bytes())
	first := board["list"].([]any)[0].(map[string]any)
	assert.Equal(t, "P95", first["caliber"], "everything fitted and the least was left unused")
	assert.EqualValues(t, 1, first["rank"])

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
