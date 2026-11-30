package controller

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var now = time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)

func spec() Spec {
	return Spec{MinReplicas: 2, MaxReplicas: 20}
}

func fresh(replicas int32) *Decision {
	valid := now.Add(5 * time.Minute)
	return &Decision{Replicas: replicas, Source: "platform", Version: 3, ValidUntil: &valid}
}

func in(current, ready int32, d *Decision) PlanInput {
	return PlanInput{Now: now, Spec: spec(), Current: current, Ready: ready, Decision: d}
}

func TestFreshDecisionIsFollowedBothWays(t *testing.T) {
	up := MakePlan(in(4, 4, fresh(9)))
	assert.Equal(t, ActionUp, up.Action)
	assert.EqualValues(t, 9, up.Desired)
	assert.True(t, up.DecisionValid)
	down := MakePlan(in(9, 9, fresh(4)))
	assert.Equal(t, ActionDown, down.Action)
	assert.EqualValues(t, 4, down.Desired)
	same := MakePlan(in(5, 5, fresh(5)))
	assert.Equal(t, ActionNone, same.Action)
}

func TestDecisionIsClampedToTheHardBounds(t *testing.T) {
	assert.EqualValues(t, 20, MakePlan(in(10, 10, fresh(500))).Desired)
	assert.EqualValues(t, 2, MakePlan(in(10, 10, fresh(0))).Desired)
}

func TestMissingOrExpiredDecisionFreezesInsteadOfScalingDown(t *testing.T) {
	p := MakePlan(in(10, 10, nil))
	assert.Equal(t, ActionNone, p.Action)
	assert.EqualValues(t, 10, p.Desired)
	assert.Equal(t, "frozen", p.UsedSource)
	assert.False(t, p.DecisionValid)

	past := now.Add(-time.Second)
	p = MakePlan(in(10, 10, &Decision{Replicas: 3, ValidUntil: &past}))
	assert.Equal(t, ActionNone, p.Action, "an expired decision to shrink is ignored")
	assert.Contains(t, p.Reason, "expired")

	pi := in(10, 10, nil)
	pi.DecisionErr = "connection refused"
	assert.Contains(t, MakePlan(pi).Reason, "connection refused")
}

func TestFallbackRaisesButNeverLowersReplicas(t *testing.T) {
	fallback := int32(6)
	pi := in(4, 4, nil)
	pi.Spec.FallbackReplicas = &fallback
	p := MakePlan(pi)
	assert.Equal(t, ActionUp, p.Action)
	assert.EqualValues(t, 6, p.Desired)
	assert.Equal(t, "fallback", p.UsedSource)

	pi = in(10, 10, nil)
	pi.Spec.FallbackReplicas = &fallback
	p = MakePlan(pi)
	assert.Equal(t, ActionNone, p.Action, "a fallback below the current replicas does not scale down")
	assert.EqualValues(t, 10, p.Desired)
}

func TestHardBoundsAreEnforcedEvenWithoutAFreshDecision(t *testing.T) {
	p := MakePlan(in(30, 30, nil))
	assert.Equal(t, ActionDown, p.Action)
	assert.EqualValues(t, 20, p.Desired, "above the maximum is always corrected")
	p = MakePlan(in(1, 1, nil))
	assert.Equal(t, ActionUp, p.Action)
	assert.EqualValues(t, 2, p.Desired)
}

func TestScaleDownIsHeldWhileReplicasAreNotReady(t *testing.T) {
	p := MakePlan(in(10, 7, fresh(4)))
	assert.Equal(t, ActionNone, p.Action)
	assert.EqualValues(t, 10, p.Desired)
	assert.Contains(t, p.Blocked, "7 of 10")
	up := MakePlan(in(10, 7, fresh(14)))
	assert.Equal(t, ActionUp, up.Action, "scaling up is never held by unready pods")

	over := MakePlan(in(30, 20, nil))
	assert.Equal(t, ActionDown, over.Action, "exceeding the maximum overrides the readiness hold")
}

func TestCooldownHoldsAThatDirectionOnly(t *testing.T) {
	last := now.Add(-30 * time.Second)
	pi := in(4, 4, fresh(9))
	pi.LastScale = &last
	pi.Spec.Behavior.ScaleUp.Cooldown = time.Minute
	p := MakePlan(pi)
	assert.Equal(t, ActionNone, p.Action)
	assert.Contains(t, p.Blocked, "cooldown")

	pi.Spec.Behavior.ScaleUp.Cooldown = 10 * time.Second
	assert.Equal(t, ActionUp, MakePlan(pi).Action, "the cooldown has passed")

	pi = in(9, 9, fresh(4))
	pi.LastScale = &last
	pi.Spec.Behavior.ScaleUp.Cooldown = time.Hour
	assert.Equal(t, ActionDown, MakePlan(pi).Action, "the up cooldown does not hold a scale-down")
}

func TestBoundsEnforcementKeepsToTheCooldownAndTheStep(t *testing.T) {
	last := now.Add(-time.Second)
	pi := in(30, 30, fresh(10))
	pi.LastScale = &last
	pi.Spec.Behavior.ScaleDown = ScaleRule{Cooldown: time.Hour, MaxStep: 4}
	p := MakePlan(pi)
	assert.Equal(t, ActionNone, p.Action)
	assert.Contains(t, p.Blocked, "cooldown")
	last = now.Add(-time.Hour)
	assert.EqualValues(t, 26, MakePlan(pi).Desired, "back toward the bounds, a step at a time")
}

func TestMaxStepLimitsEachAction(t *testing.T) {
	pi := in(4, 4, fresh(20))
	pi.Spec.Behavior.ScaleUp.MaxStep = 3
	p := MakePlan(pi)
	assert.EqualValues(t, 7, p.Desired)
	assert.Contains(t, p.Reason, "3 replicas per action")

	pi = in(12, 12, fresh(2))
	pi.Spec.Behavior.ScaleDown.MaxStep = 4
	assert.EqualValues(t, 8, MakePlan(pi).Desired)

	pi = in(4, 4, fresh(6))
	pi.Spec.Behavior.ScaleUp.MaxStep = 3
	assert.EqualValues(t, 6, MakePlan(pi).Desired, "a smaller change is not stretched")
}

func TestConflictMeansTheOperatorDoesNothing(t *testing.T) {
	pi := in(4, 4, fresh(9))
	pi.Conflict = "HorizontalPodAutoscaler api also targets Deployment api"
	p := MakePlan(pi)
	assert.Equal(t, ActionNone, p.Action)
	assert.EqualValues(t, 4, p.Desired)
	assert.Contains(t, p.Blocked, "HorizontalPodAutoscaler")
}

func TestStaticDecisionNeverExpires(t *testing.T) {
	p := MakePlan(in(4, 4, &Decision{Replicas: 8, Source: "static"}))
	assert.True(t, p.DecisionValid)
	assert.EqualValues(t, 8, p.Desired)
}

func TestThePlatformsBoundsHoldEvenWhenTheSpecIsWider(t *testing.T) {
	d := fresh(18)
	d.MaxReplicas, d.MinReplicas = 12, 5
	p := MakePlan(in(8, 8, d))
	assert.EqualValues(t, 12, p.Desired, "the maximum of the platform is not passed")
	assert.Contains(t, p.Reason, "platform's maximum")

	d = fresh(3)
	d.MinReplicas = 5
	p = MakePlan(in(8, 8, d))
	assert.EqualValues(t, 5, p.Desired, "the platform's floor is kept")
	assert.Contains(t, p.Reason, "platform's minimum")

	// an expired decision does not carry the bounds along: it freezes as before
	d = fresh(18)
	d.MaxReplicas = 12
	expired := now.Add(-time.Minute)
	d.ValidUntil = &expired
	assert.False(t, MakePlan(in(8, 8, d)).DecisionValid)
}

func TestAnUrgentScaleUpKeepsToTheCooldownTheStepAndTheTimeWindow(t *testing.T) {
	s := spec()
	s.Behavior.ScaleUp = ScaleRule{MaxStep: 2, Cooldown: 5 * time.Minute, WindowMax: 3}
	s.Window = 10 * time.Minute
	last := now.Add(-time.Minute)
	urgent := fresh(14)
	urgent.Urgent = true
	pi := PlanInput{Now: now, Spec: s, Current: 4, Ready: 4, LastScale: &last, Decision: urgent}
	held := MakePlan(pi)
	assert.Equal(t, ActionNone, held.Action, "urgency does not skip the cooldown")
	assert.Contains(t, held.Blocked, "cooldown")

	last = now.Add(-5 * time.Minute)
	p := MakePlan(pi)
	assert.EqualValues(t, 6, p.Desired, "nor the step")
	assert.Contains(t, p.Reason, "urgent")

	pi.Current, pi.Ready, pi.Recent = 6, 6, []ScaleEvent{{At: last, Delta: 2}}
	assert.EqualValues(t, 7, MakePlan(pi).Desired, "nor the window: one replica of the three is left")
}

func TestTheTimeWindowCountsEveryChangeOfItsDirection(t *testing.T) {
	s := spec()
	s.Window = 10 * time.Minute
	s.Behavior = Behavior{ScaleUp: ScaleRule{WindowMax: 6}, ScaleDown: ScaleRule{WindowMax: 2}}
	pi := PlanInput{Now: now, Spec: s, Current: 8, Ready: 8, Decision: fresh(20)}
	assert.EqualValues(t, 14, MakePlan(pi).Desired, "an empty window gives its whole limit")

	pi.Recent = []ScaleEvent{{At: now.Add(-9 * time.Minute), Delta: 4}, {At: now.Add(-3 * time.Minute), Delta: -1}}
	p := MakePlan(pi)
	assert.EqualValues(t, 10, p.Desired, "four of the six are used; a removal does not count against additions")
	assert.Contains(t, p.Reason, "left of the time window")

	pi.Recent[0].Delta = 6
	p = MakePlan(pi)
	assert.Equal(t, ActionNone, p.Action)
	assert.Contains(t, p.Blocked, "time window: 6 replicas added")

	pi.Recent[0].At = now.Add(-10 * time.Minute)
	assert.EqualValues(t, 14, MakePlan(pi).Desired, "a change that left the window is forgotten")

	// down: one of two is used
	pi.Current, pi.Ready, pi.Decision = 8, 8, fresh(2)
	assert.EqualValues(t, 7, MakePlan(pi).Desired)

	// no window, no limit
	pi.Spec.Window = 0
	assert.EqualValues(t, 2, MakePlan(pi).Desired)
}

func TestARestartedOperatorCountsWhatThePlatformWasToldWasChanged(t *testing.T) {
	s := spec()
	s.Window = 10 * time.Minute
	s.Behavior.ScaleUp = ScaleRule{WindowMax: 6, Cooldown: 2 * time.Minute}
	at := now.Add(-time.Minute)
	d := fresh(20)
	d.WindowUsedUp, d.LastScaledAt = 5, &at
	pi := PlanInput{Now: now, Spec: s, Current: 8, Ready: 8, Decision: d}
	p := MakePlan(pi)
	assert.Equal(t, ActionNone, p.Action, "it has no memory of its own, the platform has: the cooldown holds")
	assert.Contains(t, p.Blocked, "cooldown")

	at = now.Add(-3 * time.Minute)
	assert.EqualValues(t, 9, MakePlan(pi).Desired, "one of the six is left")

	// the greater of the two counts, never their sum
	pi.Recent = []ScaleEvent{{At: at, Delta: 4}}
	assert.EqualValues(t, 9, MakePlan(pi).Desired)

	// a remembered answer's count is as old as the answer: the operator's own memory stands
	d.Cached = true
	assert.EqualValues(t, 10, MakePlan(pi).Desired)

	// a time far ahead of the operator's clock is not believed
	ahead := now.Add(time.Hour)
	d.Cached, d.LastScaledAt = false, &ahead
	assert.Equal(t, ActionUp, MakePlan(pi).Action)
}

func TestAChangeBelowTheLeastIsNotMadeUnlessItBringsTheReplicasBackInsideTheBounds(t *testing.T) {
	s := spec()
	s.MinStep = 3
	p := MakePlan(PlanInput{Now: now, Spec: s, Current: 8, Ready: 8, Decision: fresh(10)})
	assert.Equal(t, ActionNone, p.Action)
	assert.Contains(t, p.Blocked, "below the least change of 3")
	assert.EqualValues(t, 11, MakePlan(PlanInput{Now: now, Spec: s, Current: 8, Ready: 8, Decision: fresh(11)}).Desired)
	assert.EqualValues(t, 20, MakePlan(PlanInput{Now: now, Spec: s, Current: 21, Ready: 21}).Desired, "one above the maximum is corrected")
}
