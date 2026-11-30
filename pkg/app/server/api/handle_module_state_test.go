package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The module list says the state of every module and its resource class, and the report of a module says what the state rests on and what the operator last did.
func TestTheModuleListAndTheReportSayTheStateOfAModule(t *testing.T) {
	r, cpu := forecastTestRouter(t)
	m := seedModule(t, cpu.ID, model.ModeRecommend, func(m *model.ForecastModule) {
		m.Name, m.Workload, m.PredictEnabled, m.DecisionSource = "shop-api", "shop-api", false, model.DecisionRule
	})
	at := time.Now().UTC().Add(-time.Minute)
	require.NoError(t, model.DB.Create(&model.RuleDecision{ModuleID: m.ID, CheckedAt: at, Period: "7d", CPUP95: 0.25, MemoryP95: 2 << 30}).Error)
	require.NoError(t, model.DB.Create(&model.Recommendation{ModuleID: m.ID, Version: 1, Mode: m.Mode, CreatedAt: at, ValidUntil: at.Add(time.Hour), ReplicasSet: true, Replicas: 4, ReplicasSource: "rule",
		DecisionMode: model.DecisionModeRule, Degraded: true, DegradeReasons: `{"memory":"rule_uncertain"}`,
		Detail: `{"decision_mode":"recommend","replicas":{"set":true,"value":4,"source":"rule"},"memory":{"set":false,"value":0,"source":"original"},"degraded":{"memory":"rule_uncertain"},"degrade_notes":{"memory":"low confidence"},"rule":{"source":"rule","unavailable":"low confidence"}}`}).Error)
	require.NoError(t, model.DB.Create(&model.ScalingExecution{ModuleID: m.ID, Namespace: "shop", Scaler: "shop-api", TargetKind: "Deployment", TargetName: "shop-api", Current: 2, Ready: 2, Desired: 4, Action: "ScaleUp", Result: model.ExecApplied}).Error)

	list := decodeData(t, performJSON(t, r, http.MethodGet, "/modules", "", nil).Body.Bytes())
	row := list["list"].([]any)[0].(map[string]any)
	summary := row["summary"].(map[string]any)
	assert.Equal(t, "degraded", summary["state"])
	assert.Equal(t, "rule_uncertain", summary["degraded_fields"].(map[string]any)["memory"])
	assert.EqualValues(t, 4, summary["replicas"])
	assert.Equal(t, "memory", row["class"].(map[string]any)["class"], "8 GiB per core used")
	assert.Equal(t, "usage", row["class"].(map[string]any)["from"])

	report := decodeData(t, performJSON(t, r, http.MethodGet, fmt.Sprintf("/modules/%d/state", m.ID), "", nil).Body.Bytes())
	assert.Equal(t, "degraded", report["state"])
	assert.Equal(t, "rule", report["basis"].(map[string]any)["kind"])
	assert.Equal(t, "low confidence", report["basis"].(map[string]any)["rule_why"])
	assert.EqualValues(t, 4, report["replicas"].(map[string]any)["value"])
	assert.EqualValues(t, 2, report["replicas"].(map[string]any)["current"])
	assert.EqualValues(t, 4, report["operator"].(map[string]any)["desired"])
	assert.Equal(t, "memory", report["class"].(map[string]any)["class"])
	require.NotNil(t, report["degradation"])
	assert.Equal(t, http.StatusNotFound, performJSON(t, r, http.MethodGet, "/modules/99999/state", "", nil).Code)
}
