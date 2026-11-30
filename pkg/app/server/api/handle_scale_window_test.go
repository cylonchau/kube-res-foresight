package api

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every module has a scaling time window, and the decision says how much of it the reports of the operator have used.
func TestAModuleAlwaysHasAScalingTimeWindowAndTheDecisionCountsWhatWasUsed(t *testing.T) {
	r, cpu := forecastTestRouter(t)

	made := performJSON(t, r, http.MethodPost, "/modules", "", map[string]any{"name": "plain", "namespace": "prod", "workload": "plain", "mode": "observe"})
	require.Equal(t, http.StatusOK, made.Code, made.Body.String())
	data := decodeData(t, made.Body.Bytes())
	assert.EqualValues(t, model.DefaultScaleWindowSeconds, data["scale_window_seconds"])
	assert.EqualValues(t, model.DefaultScaleWindowMaxUp, data["scale_window_max_up"])
	assert.EqualValues(t, model.DefaultScaleWindowMaxDown, data["scale_window_max_down"])
	assert.EqualValues(t, model.DefaultScaleMinStep, data["scale_min_step"])

	url := "/modules/" + strconv.Itoa(int(data["id"].(float64)))
	refused := performJSON(t, r, http.MethodPut, url, "", map[string]any{"scale_min_step": 5, "scale_window_max_down": 3})
	assert.Equal(t, http.StatusBadRequest, refused.Code)
	assert.Contains(t, refused.Body.String(), "scale_min_step")
	assert.Equal(t, http.StatusBadRequest, performJSON(t, r, http.MethodPut, url, "", map[string]any{"scale_window_seconds": 5}).Code)
	changed := performJSON(t, r, http.MethodPut, url, "", map[string]any{"scale_window_seconds": 300, "scale_window_max_up": 4, "scale_window_max_down": 0})
	require.Equal(t, http.StatusOK, changed.Code, changed.Body.String())
	data = decodeData(t, changed.Body.Bytes())
	assert.EqualValues(t, 300, data["scale_window_seconds"])
	assert.EqualValues(t, 4, data["scale_window_max_up"])
	assert.EqualValues(t, model.DefaultScaleWindowMaxDown, data["scale_window_max_down"], "0 takes the default: there is no window without a limit")

	m := seedModule(t, cpu.ID, model.ModeAuto, func(m *model.ForecastModule) { m.ScaleWindowSeconds, m.ScaleDownCooldownSeconds = 600, 3600 })
	seedRecommendation(t, m, nil)
	decision := "/operator/decisions?module=" + m.Name
	data = answer(t, performJSON(t, r, http.MethodGet, decision, "", nil).Body.Bytes())
	require.Equal(t, true, data["available"], data["reason"])
	assert.Nil(t, data["window_used_up"])
	assert.Nil(t, data["last_scaled_at"])

	report := func(id string, ago time.Duration, from, to int, action, result string) {
		body := map[string]any{"module": m.Name, "namespace": "prod", "scaler": "api", "target_kind": "Deployment", "target_name": "api", "current": from, "ready": from,
			"desired": to, "action": action, "result": result, "record_id": id, "occurred_at": runtimeNow.Add(-ago).Format(time.RFC3339)}
		require.Equal(t, http.StatusOK, performJSON(t, r, http.MethodPost, "/operator/reports", "", body).Code)
	}
	report("w-1", 30*time.Minute, 9, 4, "ScaleDown", "applied") // within the cooldown of an hour, outside the window
	report("w-2", 8*time.Minute, 4, 7, "ScaleUp", "applied")
	report("w-3", 6*time.Minute, 7, 6, "ScaleDown", "applied")
	report("w-4", 4*time.Minute, 6, 8, "ScaleUp", "applied")
	report("w-5", 2*time.Minute, 8, 12, "ScaleUp", "error") // not made
	report("w-6", time.Minute, 8, 8, "None", "applied")     // a change of the Pod spec only
	data = answer(t, performJSON(t, r, http.MethodGet, decision, "", nil).Body.Bytes())
	assert.EqualValues(t, 5, data["window_used_up"])
	assert.EqualValues(t, 1, data["window_used_down"])
	last, err := time.Parse(time.RFC3339, data["last_scaled_at"].(string))
	require.NoError(t, err)
	assert.WithinDuration(t, runtimeNow.Add(-4*time.Minute), last, time.Second)
}
