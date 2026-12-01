package forecastsvc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// A module is degraded for having no forecast only when it forecasts: one on a strategy or with nothing switched on is not, and its report says what decides it.
func TestAModuleThatDoesNotForecastIsNotDegradedForHavingNoForecast(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.RuleDecision{}))
	cases := []struct {
		name  string
		set   func(*model.ForecastModule)
		kind  string
		state string
		need  string
	}{
		{"a fixed count", func(m *model.ForecastModule) {
			m.PredictEnabled, m.FixedReplicasEnabled, m.FixedReplicas = false, true, 5
		}, BasisFixed, model.StateNormal, "strategy"},
		{"time periods", func(m *model.ForecastModule) {
			m.PredictEnabled, m.FixedReplicasEnabled, m.PeriodsEnabled = false, false, true
		}, BasisPeriods, model.StateNormal, "strategy"},
		{"nothing switched on", func(m *model.ForecastModule) { m.PredictEnabled, m.PeriodsEnabled = false, false }, BasisNone, model.StateIdle, "idle"},
	}
	for _, c := range cases {
		f.dynamic(t, c.set)
		rec, detail, err := f.svc.Recommend(ctx, f.module.ID)
		require.NoError(t, err, c.name)
		assert.False(t, rec.Degraded, "%s: %v", c.name, detail.Degraded)
		require.NotNil(t, detail.Need, c.name)
		assert.Equal(t, c.need, detail.Need.Basis, c.name)
		report, err := f.svc.ReportOf(ctx, f.module.ID)
		require.NoError(t, err, c.name)
		assert.Equal(t, c.kind, report.Basis.Kind, c.name)
		assert.Equal(t, c.state, report.State, c.name)
		assert.False(t, report.Outdated, c.name)
		assert.Nil(t, report.Degradation, c.name)
		if c.kind == BasisFixed {
			assert.Equal(t, 5, report.Basis.Fixed)
			assert.EqualValues(t, 5, report.Replicas.Value)
		}
	}
}

// The report of a degraded module says which figures fell back and why, what is in force instead, since when, and how many healthy cycles end it.
func TestTheReportOfADegradedModuleSaysWhyAndSinceWhen(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.RuleDecision{}))
	// the module forecasts and its history is collected; nothing has been forecast yet
	f.bind(t, "cpu", "naive", nil, 0)
	_, err := f.collect(ctx)
	require.NoError(t, err)
	first, detail, err := f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)
	require.True(t, first.Degraded, "%v", detail.Degraded)
	_, _, err = f.svc.Recommend(ctx, f.module.ID)
	require.NoError(t, err)

	report, err := f.svc.ReportOf(ctx, f.module.ID)
	require.NoError(t, err)
	assert.Equal(t, model.StateDegraded, report.State)
	assert.Equal(t, BasisForecast, report.Basis.Kind)
	require.NotNil(t, report.Degradation)
	require.NotNil(t, report.Degradation.Since)
	assert.WithinDuration(t, first.CreatedAt, *report.Degradation.Since, 0, "since the first degraded recommendation of the episode")
	assert.Equal(t, f.module.RecoverCycles, report.Degradation.NeedCycles)
	var cpu ReportField
	for _, field := range report.Fields {
		if field.Field == "cpu" {
			cpu = field
		}
	}
	assert.NotEmpty(t, cpu.Code, "why it fell back")
	assert.NotEmpty(t, cpu.Note)
	assert.Equal(t, "fallback", cpu.Source, "what is in force instead")
	assert.EqualValues(t, 500, cpu.Value)
	assert.Equal(t, 900, report.Recommendation.TTLSeconds)

	// a mode changed after the newest recommendation is said, and what is shown is the basis of the mode the module has now: nothing says that nothing decides it
	f.setModule(t, func(m *model.ForecastModule) { m.PredictEnabled, m.DecisionSource = false, model.DecisionRule })
	report, err = f.svc.ReportOf(ctx, f.module.ID)
	require.NoError(t, err)
	assert.True(t, report.Outdated)
	assert.Equal(t, model.DecisionModeRule, report.DecisionMode)
	assert.Equal(t, BasisRule, report.Basis.Kind)
}
