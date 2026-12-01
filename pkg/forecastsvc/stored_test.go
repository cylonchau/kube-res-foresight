package forecastsvc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// measuredFixture is a module that forecast with two algorithms and had the forecasts measured.
func measuredFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	ctx := context.Background()
	f.bind(t, "cpu", "naive", nil, 0)
	f.bind(t, "cpu", "ewma", map[string]any{"alpha": 0.5}, 1)
	_, err := f.collect(ctx)
	require.NoError(t, err)
	_, err = f.predict(ctx)
	require.NoError(t, err)
	*f.clock = testNow.Add(20 * time.Minute)
	_, err = f.collect(ctx)
	require.NoError(t, err)
	_, err = f.evaluate(ctx)
	require.NoError(t, err)
	return f
}

// What was forecast and measured stays readable after the module is decided by something else, and the refusal to score says why, not that no algorithm is on.
func TestResultsOfAModuleThatLeftTheForecastModeStayReadable(t *testing.T) {
	f := measuredFixture(t)
	ctx := context.Background()
	f.setModule(t, func(m *model.ForecastModule) { m.DecisionSource, m.PredictEnabled = model.DecisionRule, false })

	board, err := f.svc.Leaderboard(ctx, f.module.ID, "cpu", nil, nil)
	require.NoError(t, err)
	require.Len(t, board, 2)
	for i, e := range board {
		assert.Equal(t, i+1, e.Rank, "ranked among themselves: nothing else runs for the module")
		assert.Equal(t, StatusInactive, e.Status)
		assert.Positive(t, e.Points)
		assert.Contains(t, e.Reason, "decided by the recommendation mode")
		assert.NotNil(t, e.EvaluatedAt)
	}

	cmp, err := f.svc.Compare(ctx, f.module.ID, CompareOptions{Metric: "cpu", From: testNow.Add(-time.Hour), To: testNow.Add(time.Hour), WithPredictions: true})
	require.NoError(t, err)
	assert.Len(t, cmp.Algorithms, 2, "the forecasts made while it forecast are its history")
	require.NotNil(t, cmp.LatestForecastAt)

	scores, err := f.svc.MetricScores(ctx, f.module.ID, nil, nil)
	require.NoError(t, err)
	assert.NotEmpty(t, scores.Metrics)

	_, err = f.svc.ScoreModule(ctx, f.module.ID)
	require.ErrorIs(t, err, ErrNothingToScore)
	require.ErrorIs(t, err, ErrNotConfigured)
	assert.Contains(t, err.Error(), "not in the forecast mode")
	assert.NotContains(t, err.Error(), "no algorithm is enabled")
	assert.NotContains(t, err.Error(), "not configured for this step")
}

// A range without evaluations says when the newest one was; an algorithm that was switched off keeps its evaluations, marked and after the ones that run.
func TestLeaderboardSaysWhereTheEvaluationsAreAndKeepsSwitchedOffAlgorithms(t *testing.T) {
	f := measuredFixture(t)
	ctx := context.Background()
	later := testNow.Add(30 * 24 * time.Hour)
	board, err := f.svc.Leaderboard(ctx, f.module.ID, "cpu", &later, nil)
	require.NoError(t, err)
	require.Len(t, board, 2)
	for _, e := range board {
		assert.Zero(t, e.Rank)
		require.NotNil(t, e.EvaluatedAt)
		assert.Contains(t, e.Reason, "no evaluation in this range")
	}

	require.NoError(t, f.db.Model(&model.AlgorithmConfig{}).Where("algorithm_id = ?", "ewma").Update("enabled", false).Error)
	board, err = f.svc.Leaderboard(ctx, f.module.ID, "cpu", nil, nil)
	require.NoError(t, err)
	require.Len(t, board, 2)
	assert.Equal(t, "naive", board[0].AlgorithmID)
	assert.Equal(t, 1, board[0].Rank)
	assert.Equal(t, "ewma", board[1].AlgorithmID)
	assert.Equal(t, StatusInactive, board[1].Status)
	assert.Zero(t, board[1].Rank, "it does not run, so it takes no place")
	assert.Positive(t, board[1].Points)
	assert.Contains(t, board[1].Reason, "switched off")
}

// When the collection stops bringing samples, the reason a forecast is skipped says that, how old the newest sample is and what the last cycle said, and scoring names it too.
func TestSkippedForTheLackOfNewDataSaysSo(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.bind(t, "cpu", "naive", nil, 0)
	_, err := f.collect(ctx)
	require.NoError(t, err)
	*f.clock = testNow.Add(72 * time.Hour)
	require.NoError(t, f.svc.RunStates.SaveRunState(ctx, &model.ModuleRunState{ModuleID: f.module.ID,
		LastError: "web collect cpu: query_range: dial tcp 10.0.0.9:9090: connect: connection refused; web collect memory: other"}))

	outcomes, err := f.predict(ctx)
	require.NoError(t, err)
	require.Len(t, outcomes, 1)
	assert.Equal(t, StatusSkipped, outcomes[0].Status)
	assert.Contains(t, outcomes[0].Reason, "stored history is stale: no new cpu data: the newest sample is from ")
	assert.Contains(t, outcomes[0].Reason, "3 days ago")
	assert.Contains(t, outcomes[0].Reason, "the last cycle could not read it: query_range: dial tcp 10.0.0.9:9090: connect: connection refused")
	assert.NotContains(t, outcomes[0].Reason, "memory: other")

	_, err = f.svc.ScoreModule(ctx, f.module.ID)
	require.ErrorIs(t, err, ErrNothingToScore)
	assert.Contains(t, err.Error(), "no new cpu data")
}
