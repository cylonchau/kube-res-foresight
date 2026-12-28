package forecastsvc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCompareHistoryConfiguration(t *testing.T) {
	f := opFixture(t)
	f.withRequests(t, 1.5)
	ctx := context.Background()
	m, err := f.svc.Modules.Get(ctx, f.module.ID)
	require.NoError(t, err)
	run := dataOf(m)
	run.AllSources = true
	for _, kind := range []string{"memory", "cpu"} {
		src := run.FirstOfKind(kind)
		require.NotNil(t, src)
		opts := CompareOptions{Metric: src.Key, From: f.clock.Add(-time.Hour), To: *f.clock, WithConfig: true}
		out, err := f.svc.Compare(ctx, m.ID, opts)
		require.NoError(t, err)
		require.NotNil(t, out.Actual)
		require.NotNil(t, out.ActualReplicas)
		require.NotNil(t, out.Requests)
		require.NotNil(t, out.Limits)
		require.Empty(t, out.Requests.Error)
		require.Empty(t, out.Limits.Error)
		require.NotEmpty(t, out.Requests.Series.Candles)
		require.NotEmpty(t, out.Limits.Series.Candles)
		factor := float64(1)
		if kind == "memory" {
			factor = float64(costGiB)
		}
		require.Equal(t, 16*factor, out.Requests.Series.Candles[0].Close)
		require.Equal(t, 24*factor, out.Limits.Series.Candles[0].Close)
		opts.SkipActual = true
		out, err = f.svc.Compare(ctx, m.ID, opts)
		require.NoError(t, err)
		require.Nil(t, out.Requests)
		require.Nil(t, out.Limits)
	}
}
