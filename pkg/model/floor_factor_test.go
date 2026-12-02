package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const gib = int64(1) << 30

func floorModule() *ForecastModule {
	return &ForecastModule{Name: "api", Namespace: "prod", Workload: "api", MinCPUMilli: 1000, FloorCPUFactor: 0.5, MinMemoryBytes: 2 * gib, FloorMemoryFactor: 0.75}
}

// The floor a person sets is multiplied by its coefficient to give the floor a recommendation is held to: 1000m x 0.5 is 500m, 2 GiB x 0.75 is 1.5 GiB; a recommendation of 80m or 1 GiB is
// raised to them, one above them stands.
func TestTheFloorIsTheFloorSetTimesItsCoefficient(t *testing.T) {
	m := floorModule()
	require.NoError(t, m.Validate())
	assert.EqualValues(t, 500, m.FloorCPUMilli())
	assert.EqualValues(t, gib*3/2, m.FloorMemoryBytes())
	assert.EqualValues(t, 500, m.BoundCPUMilli(80), "80m is held at the effective floor")
	assert.EqualValues(t, gib*3/2, m.BoundMemoryBytes(gib), "1 GiB is held at the effective floor")
	assert.EqualValues(t, 800, m.BoundCPUMilli(800), "a recommendation above the floor stands")
	assert.EqualValues(t, 3*gib, m.BoundMemoryBytes(3*gib))

	// no coefficient set is a coefficient of 1: the floor as it is
	plain := &ForecastModule{MinCPUMilli: 1000, MinMemoryBytes: 2 * gib}
	assert.EqualValues(t, 1000, plain.FloorCPUMilli())
	assert.EqualValues(t, 2*gib, plain.FloorMemoryBytes())
	// no floor set is no floor, whatever the coefficient
	none := &ForecastModule{FloorCPUFactor: 0.5}
	assert.EqualValues(t, 0, none.FloorCPUMilli())
	assert.EqualValues(t, 80, none.BoundCPUMilli(80))
}

// A recommendation or an application of one never changes the floor that was set, so the effective floor does not fall by the coefficient again each time (1000m x 0.5 = 500m, then 250m,
// then 125m would be the error): it is worked out from the floor as it is entered, every time.
func TestTheFloorDoesNotFallWhenARecommendationIsAppliedAgainAndAgain(t *testing.T) {
	m := floorModule()
	for i := 0; i < 5; i++ {
		got := m.BoundCPUMilli(80)
		assert.EqualValues(t, 500, got, "round %d", i+1)
		// what a person applies is the held figure: it goes to the Pod request and the default, not to the floor
		m.PodCPURequestMilli, m.FallbackCPUMilli = got, got
		assert.EqualValues(t, 1000, m.MinCPUMilli, "the floor that was set stays as it is")
		assert.EqualValues(t, 500, m.FloorCPUMilli())
		require.NoError(t, m.Validate())
	}
}

// The cap holds the other end: MIN(MAX(recommended, floor), cap); and a floor that does not fit under the cap is refused.
func TestTheCapHoldsAfterTheFloorAndTheTwoMustFitTogether(t *testing.T) {
	m := floorModule()
	m.MaxCPUMilli, m.MaxMemoryBytes = 2000, 4*gib
	require.NoError(t, m.Validate())
	assert.EqualValues(t, 2000, m.BoundCPUMilli(9000), "above the cap it is cut")
	assert.EqualValues(t, 500, m.BoundCPUMilli(10))
	assert.EqualValues(t, 4*gib, m.BoundMemoryBytes(9*gib))

	// the floor set may be above the cap when its coefficient brings it under: 1000m x 0.5 fits under 600m? no, 500 does
	m.MaxCPUMilli = 600
	require.NoError(t, m.Validate(), "the effective floor 500m is under the cap of 600m")
	m.MaxCPUMilli = 400
	err := m.Validate()
	require.Error(t, err, "the effective floor 500m is above the cap of 400m")
	assert.Contains(t, err.Error(), "exceeds max_cpu_milli")
	m.MaxCPUMilli = 2000
	m.MaxMemoryBytes = gib
	err = m.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "exceeds max_memory_bytes")
	assert.EqualValues(t, gib, BoundResource(10, 5*gib, gib), "a floor above the cap gives the cap")
}

func TestTheFloorCoefficientsKeepTheirRange(t *testing.T) {
	for _, bad := range []float64{-0.1, 0.01, 1.5} {
		m := floorModule()
		m.FloorCPUFactor = bad
		assert.Error(t, m.Validate(), "cpu %v", bad)
		m = floorModule()
		m.FloorMemoryFactor = bad
		assert.Error(t, m.Validate(), "memory %v", bad)
	}
	for _, good := range []float64{0, MinFloorFactor, 0.5, 1} {
		m := floorModule()
		m.FloorCPUFactor, m.FloorMemoryFactor = good, good
		assert.NoError(t, m.Validate(), "%v", good)
	}
}
