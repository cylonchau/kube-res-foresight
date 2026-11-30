package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTheStateOfAModuleIsTheFirstThatHolds(t *testing.T) {
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	valid := &Recommendation{ValidUntil: now.Add(time.Minute)}
	degraded := &Recommendation{ValidUntil: now.Add(time.Minute), Degraded: true}
	old := &Recommendation{ValidUntil: now.Add(-time.Minute), Degraded: true}
	on := ForecastModule{Enabled: true, Mode: ModeRecommend, DecisionSource: DecisionRule}
	off, observing, idle := on, on, on
	off.Enabled = false
	observing.Mode = ModeObserve
	idle.DecisionSource = DecisionAlgorithm
	cases := []struct {
		name     string
		module   ForecastModule
		latest   *Recommendation
		failures int
		want     string
	}{
		{"switched off", off, degraded, 3, StateDisabled},
		{"observing", observing, nil, 3, StateObserve},
		{"the newest cycle failed", on, valid, 2, StateFailing},
		{"no recommendation yet", on, nil, 0, StateWaiting},
		{"past its validity", on, old, 0, StateExpired},
		{"fell back", on, degraded, 0, StateDegraded},
		{"nothing decides", idle, valid, 0, StateIdle},
		{"as it should be", on, valid, 0, StateNormal},
	}
	for _, c := range cases {
		module := c.module
		assert.Equal(t, c.want, ModuleStateOf(&module, c.latest, c.failures, now), c.name)
	}
}
