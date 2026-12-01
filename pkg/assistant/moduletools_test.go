package assistant

import (
	"encoding/json"
	"testing"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every setting the assistant tells has a name of the console and a meaning, says whether a default applies, and the whole of them fits in what a tool may return.
func TestTheSettingsOfAModuleAreToldWithTheirMeaningAndFitInOneAnswer(t *testing.T) {
	m := &model.ForecastModule{Name: "shop-api", Enabled: true, Mode: model.ModeAuto, MinReplicas: 2, MaxReplicas: 20, ScaleUpMaxStep: 3, LimitMemoryRatio: 1.25}
	settings := settingsOf(m)
	byKey := map[string]moduleSetting{}
	for _, s := range settings {
		assert.NotEmpty(t, s.Name, s.Key)
		assert.NotEmpty(t, s.Meaning, s.Key)
		assert.Contains(t, []string{"module", "default", "none"}, s.From, s.Key)
		_, twice := byKey[s.Key]
		assert.False(t, twice, s.Key)
		byKey[s.Key] = s
	}
	assert.EqualValues(t, 3, byKey["scale_up_max_step"].Value)
	assert.Equal(t, "none", byKey["scale_down_max_step"].From, "not set: nothing applies")
	assert.Equal(t, 1.25, byKey["limit_memory_ratio"].Value)
	assert.Equal(t, "default", byKey["rec_p90_target"].From)
	for _, gone := range []string{"scale_window_seconds", "scale_window_max_up", "scale_window_max_down", "scale_min_step"} {
		assert.NotContains(t, byKey, gone)
	}
	body, err := json.Marshal(map[string]any{"module": m.Name, "workload": "shop/Deployment/shop-api", "settings": settings})
	require.NoError(t, err)
	assert.Less(t, len(body), maxToolOutput, "nothing is cut off")
}
