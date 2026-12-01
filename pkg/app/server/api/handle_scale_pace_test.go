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

// The pace of a module is its steps and its cooldowns: the time window and the least change of earlier releases are not stored or answered, and the decision says when the module
// was last scaled, as far back as a cooldown reaches.
func TestThePaceOfAModuleIsItsStepsAndCooldowns(t *testing.T) {
	r, cpu := forecastTestRouter(t)

	made := performJSON(t, r, http.MethodPost, "/modules", "", map[string]any{"name": "plain", "namespace": "prod", "workload": "plain", "mode": "observe",
		"scale_up_max_step": 3, "scale_window_max_up": 4, "scale_min_step": 2})
	require.Equal(t, http.StatusOK, made.Code, made.Body.String())
	data := decodeData(t, made.Body.Bytes())
	assert.EqualValues(t, 3, data["scale_up_max_step"])
	for _, gone := range []string{"scale_window_seconds", "scale_window_max_up", "scale_window_max_down", "scale_min_step"} {
		assert.NotContains(t, data, gone)
	}
	url := "/modules/" + strconv.Itoa(int(data["id"].(float64)))
	changed := performJSON(t, r, http.MethodPut, url, "", map[string]any{"scale_down_cooldown_seconds": 600, "scale_window_seconds": 5})
	require.Equal(t, http.StatusOK, changed.Code, changed.Body.String())
	assert.EqualValues(t, 600, decodeData(t, changed.Body.Bytes())["scale_down_cooldown_seconds"])

	m := seedModule(t, cpu.ID, model.ModeAuto, func(m *model.ForecastModule) { m.ScaleDownCooldownSeconds = 3600 })
	seedRecommendation(t, m, nil)
	decision := "/operator/decisions?module=" + m.Name
	data = answer(t, performJSON(t, r, http.MethodGet, decision, "", nil).Body.Bytes())
	require.Equal(t, true, data["available"], data["reason"])
	assert.Nil(t, data["last_scaled_at"])

	report := func(id string, ago time.Duration, from, to int, action, result string) {
		body := map[string]any{"module": m.Name, "namespace": "prod", "scaler": "api", "target_kind": "Deployment", "target_name": "api", "current": from, "ready": from,
			"desired": to, "action": action, "result": result, "record_id": id, "occurred_at": runtimeNow.Add(-ago).Format(time.RFC3339)}
		require.Equal(t, http.StatusOK, performJSON(t, r, http.MethodPost, "/operator/reports", "", body).Code)
	}
	report("p-1", 2*time.Hour, 9, 4, "ScaleDown", "applied") // before the longer cooldown
	report("p-2", 30*time.Minute, 4, 7, "ScaleUp", "applied")
	report("p-3", 2*time.Minute, 8, 12, "ScaleUp", "error") // not made
	data = answer(t, performJSON(t, r, http.MethodGet, decision, "", nil).Body.Bytes())
	assert.NotContains(t, data, "window_used_up")
	last, err := time.Parse(time.RFC3339, data["last_scaled_at"].(string))
	require.NoError(t, err)
	assert.WithinDuration(t, runtimeNow.Add(-30*time.Minute), last, time.Second)
}

// The platform says when an answer without a decision is meant as "leave it alone", and when a decision that should be there is missing.
func TestADecisionThatAsksToHoldSaysSo(t *testing.T) {
	r, cpu := forecastTestRouter(t)
	m := seedModule(t, cpu.ID, model.ModeAuto, nil)
	url := "/operator/decisions?module=" + m.Name
	ask := func() map[string]any {
		return answer(t, performJSON(t, r, http.MethodGet, url, "", nil).Body.Bytes())
	}
	data := ask()
	assert.Equal(t, true, data["hold"], "no recommendation yet: %v", data["reason"])
	seedRecommendation(t, m, func(rec *model.Recommendation) {
		rec.Advisory, rec.AdvisoryReason = true, "the newest calculation of the fixed formula is not certain"
	})
	assert.Equal(t, true, ask()["hold"], "shown only")
	require.NoError(t, model.DB.Model(&model.Recommendation{}).Where("module_id = ?", m.ID).Updates(map[string]any{"advisory": false, "valid_until": runtimeNow.Add(-time.Minute)}).Error)
	data = ask()
	assert.Equal(t, false, data["available"])
	assert.NotContains(t, data, "hold", "an expired decision is a missing one: the fallback may apply")
}
