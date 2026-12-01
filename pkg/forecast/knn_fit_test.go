package forecast

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A history of exactly the length the algorithm says it needs is enough, whatever shape it has: the windows chosen by closeness alone can leave no room for the last of them.
func TestKNNForecastsFromExactlyTheHistoryItAsksFor(t *testing.T) {
	m := KNN{Window: 10, K: 5, Normalize: "relative"}
	for _, horizon := range []int{1, 5, 10} {
		need := m.MinSamplesFor(horizon)
		for seed := 1; seed <= 50; seed++ {
			values := make([]float64, need)
			for i := range values {
				values[i] = 10 + 3*math.Sin(float64(i*seed)/7) + float64((i*seed*31)%11)/10
			}
			in := Input{Values: values, Step: time.Minute, End: time.Unix(1_700_000_000, 0).UTC()}
			out, err := m.Forecast(context.Background(), in, horizon)
			require.NoError(t, err, "horizon %d seed %d", horizon, seed)
			assert.Len(t, out, horizon)
		}
		// one step less is not enough, and it is said
		short := Input{Values: make([]float64, need-1), Step: time.Minute, End: time.Unix(1_700_000_000, 0).UTC()}
		_, err := m.Forecast(context.Background(), short, horizon)
		assert.ErrorIs(t, err, ErrInsufficientHistory)
	}
}
