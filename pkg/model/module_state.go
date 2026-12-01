package model

import "time"

// The running state of a module as the module list and the report of a module show it: one of these, told from what is stored (see ModuleStateOf).
const (
	// StateDisabled is a module that is switched off: nothing is collected, calculated or applied for it.
	StateDisabled = "disabled"
	// StateObserve is a module in the observe run mode: its history is collected and no recommendation is made.
	StateObserve = "observe"
	// StateFailing is a module whose newest cycle failed.
	StateFailing = "failing"
	// StateWaiting is a module that is on and has no recommendation yet.
	StateWaiting = "waiting"
	// StateExpired is a module whose newest recommendation is past its validity: nothing may act on it.
	StateExpired = "expired"
	// StateDegraded is a module whose newest recommendation could not take a figure from the way that should decide it, and used a safe one instead.
	StateDegraded = "degraded"
	// StateUncertain is a module of the recommendation mode whose newest calculation is only shown: its history is still too short to act on. It is not a fault.
	StateUncertain = "uncertain"
	// StateOperatorOffline is a module the platform scales (auto mode) whose operator has not been heard from: the decision stands and nothing carries it out.
	StateOperatorOffline = "operator_offline"
	// StateIdle is a module with no way of deciding switched on: its recommendation holds the defaults.
	StateIdle = "idle"
	// StateNormal is a module whose newest recommendation is valid and was made the way it should be.
	StateNormal = "normal"
)

// The kinds of an advisory recommendation that are not faults (see Recommendation.AdvisoryKind).
const (
	AdvisoryPending   = "pending"
	AdvisoryUncertain = "uncertain"
	// AdvisoryNoMode is a module with no way of deciding switched on: what its recommendation holds is shown and nothing acts on it.
	AdvisoryNoMode = "no_mode"
)

// WithOperator is the state of a module once it is known whether its operator is there: a module that is scaled and would otherwise read as fine says the operator is away.
func WithOperator(state string, m *ForecastModule, offline bool) string {
	if !offline || m.Mode != ModeAuto || !m.HasReplicas() {
		return state
	}
	switch state {
	case StateNormal, StateIdle, StateUncertain, StateWaiting:
		return StateOperatorOffline
	}
	return state
}

// ModuleStateOf is the state of a module: the first of these that holds, in this order. latest is the newest recommendation (nil when there is none) and failures the number of
// cycles in a row that failed.
func ModuleStateOf(m *ForecastModule, latest *Recommendation, failures int, now time.Time) string {
	switch {
	case !m.Enabled:
		return StateDisabled
	case m.Mode == ModeObserve:
		return StateObserve
	case failures > 0:
		return StateFailing
	case latest == nil:
		return StateWaiting
	case !latest.ValidUntil.IsZero() && now.After(latest.ValidUntil):
		return StateExpired
	case latest.Degraded:
		return StateDegraded
	case latest.Advisory && latest.AdvisoryKind == AdvisoryPending:
		return StateWaiting
	case latest.Advisory && latest.AdvisoryKind == AdvisoryUncertain:
		return StateUncertain
	case m.DecisionMode() == DecisionModeNone:
		return StateIdle
	}
	return StateNormal
}
