// Package controller holds the scaling engine of kube-res-foresight-operator. The scaling rules live in MakePlan, a pure
// function, so every safety rule can be tested without a cluster; the Applier only gathers its inputs and applies its result.
package controller

import (
	"fmt"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/utils"
)

// Decision is the desired replica count read from a decision source.
type Decision struct {
	Guarded          bool // temporary evidence cannot outlive the platform deadline
	NoScaleIn        bool
	DemandBeforeHold int32
	HoldCause        string
	// Hold is the platform's answer that there is nothing to apply and nothing wrong: the replicas stay, without the fallback (Replicas is not read).
	Hold       bool
	Replicas   int32
	Source     string
	Version    int64
	ValidUntil *time.Time // nil = never expires
	CreatedAt  *time.Time // when the source made the decision, nil when it does not say
	Reason     string
	// Algorithm and Score are the algorithm instance behind the decision and its score (platform decisions).
	Algorithm string
	Score     float64
	// MinReplicas is the floor and MaxReplicas the most the module may be scaled out to, as the platform holds them now; 0 = not
	// stated. A decision outside them is pulled back, whatever the spec allows.
	MinReplicas int32
	MaxReplicas int32
	// Urgent says the platform raised the replicas because the load measured now needs more than its forecast gave. The cooldown and the step hold for it as for any other
	// change; the reason of the action says it was urgent.
	Urgent bool
	// LastScaledAt is the latest action the platform was told of (nil = none): it stands beside the operator's own memory, which a restart empties.
	LastScaledAt *time.Time
	// Cached says the platform could not be reached and this is its last answer, remembered by the operator (see CachingDecider); CacheAge is
	// how old that answer is. Recovering says the platform has just come back from an outage and has not yet answered enough times in a
	// row. Neither is ever followed down: a stale or a first answer raises the replicas, it does not shrink the workload.
	Cached     bool
	CacheAge   time.Duration
	Recovering bool
	// PodSpec is what the module asks the operator to write on the Pod template besides the replicas (auto mode); nil = nothing. The operator writes it only when it was started
	// to adjust the Pod spec (see Applier.AdjustPodSpec), and never from a cached or a recovering answer.
	PodSpec *PodSpecChange
}

// PodSpecChange is the Pod spec the platform asks for. A figure that is 0 is left as the workload has it.
type PodSpecChange struct {
	Version int64 `json:"version"`
	// Container is the container the Requests and Limits are for; empty means the only container of the template (see targetContainer).
	Container        string            `json:"container"`
	CPUMilli         int64             `json:"cpu_milli"`
	MemoryBytes      int64             `json:"memory_bytes"`
	LimitCPUMilli    int64             `json:"limit_cpu_milli"`
	LimitMemoryBytes int64             `json:"limit_memory_bytes"`
	NodePool         string            `json:"node_pool"`
	NodeSelector     map[string]string `json:"node_selector"`
	DropSelectorKeys []string          `json:"drop_selector_keys"`
}

// Action is what a reconcile does to the target.
type Action string

const (
	ActionNone Action = "None"
	ActionUp   Action = "ScaleUp"
	ActionDown Action = "ScaleDown"
)

// PlanInput is everything the scaling rules depend on.
type PlanInput struct {
	Now       time.Time
	Spec      Spec
	Current   int32
	Ready     int32
	LastScale *time.Time
	// Decision is nil when the source could not be read; DecisionErr says why.
	Decision    *Decision
	DecisionErr string
	// Conflict is non-empty when another autoscaler controls the same target.
	Conflict string
	// Degrade is StateHolding or StateDegraded when the platform cannot be reached and nothing usable is remembered (see CachingDecider),
	// else empty; FallbackCooldown is the least time between two applications of the fallback in state degraded.
	Degrade          string
	FallbackCooldown time.Duration
}

// Plan is the outcome of the rules.
type Plan struct {
	Desired       int32
	Action        Action
	DecisionValid bool
	UsedSource    string // "decision", "cache" (the platform's last answer, remembered), "fallback" or "frozen"
	Reason        string
	Blocked       string // why a wanted change was held back (cooldown, not ready, conflict)
}

// MakePlan applies the scaling rules, in order:
//  1. A conflicting autoscaler means the operator does nothing.
//  2. A fresh decision is the target. An answer that asks to hold keeps the replicas as they are: no fallback. A missing or expired decision uses the fallback, else freezes the
//     current replicas; while the platform is unreachable and nothing usable is remembered the replicas are held first (Degrade),
//     and the fallback comes after the hold, paced by the degrade cooldown. Anything but a fresh decision never scales down.
//  3. The target is clamped to [min, max]; the bounds also apply when the current count is outside them.
//  4. Scaling down is held while not every replica is Ready, unless the current count exceeds the maximum.
//  5. A direction acts only after its cooldown, counted from the latest scaling action.
//  6. A direction moves at most MaxStep replicas per action.
//
// Rules 5 and 6 hold for every change, whatever asks for it: a fresh or a remembered decision, the fallback, a load above the forecast, a platform that has just come back and
// the bounds themselves. Nothing moves a workload by more than the module allows.

func MakePlan(in PlanInput) Plan {
	p := Plan{Desired: in.Current, Action: ActionNone, UsedSource: "frozen"}
	if in.Conflict != "" {
		p.Reason, p.Blocked = "another autoscaler controls this target", in.Conflict
		return p
	}
	spec := in.Spec

	target := in.Current
	requested := in.Current
	held := in.Decision != nil && (in.Decision.Hold || in.Decision.Guarded && (in.Decision.ValidUntil == nil || !in.Now.Before(*in.Decision.ValidUntil)))
	switch {
	case held:
		p.UsedSource = "hold"
		p.Reason = "the platform asks to leave the replicas as they are: " + in.Decision.Reason
		if in.Decision.Cached {
			p.Reason = fmt.Sprintf("platform unreachable: its answer of %s ago stands in; %s", in.Decision.CacheAge.Round(time.Second), p.Reason)
		}
	case in.Decision != nil && (in.Decision.ValidUntil == nil || in.Now.Before(*in.Decision.ValidUntil)):
		target, p.UsedSource, p.DecisionValid = in.Decision.Replicas, "decision", true
		p.Reason = fmt.Sprintf("decision from %s", in.Decision.Source)
		if in.Decision.Cached {
			p.UsedSource = "cache"
			p.Reason = fmt.Sprintf("platform unreachable: the decision of %s ago (%s) stands in", in.Decision.CacheAge.Round(time.Second), in.Decision.Source)
		}
	case in.Decision != nil:
		p.Reason = "decision expired"
	case in.DecisionErr != "":
		p.Reason = "decision unavailable: " + in.DecisionErr
	default:
		p.Reason = "no decision"
	}
	if !p.DecisionValid && !held {
		if in.Degrade == StateHolding {
			// the platform is away and nothing usable is remembered: the fallback is the module's default and may be far from the
			// workload as it is, so it waits for the hold to end
			p.Reason += "; holding the current replicas (the fallback waits for the hold to end)"
		} else if spec.FallbackReplicas != nil {
			target, p.UsedSource = *spec.FallbackReplicas, "fallback"
			p.Reason += "; using fallback replicas"
		} else {
			p.Reason += "; freezing the current replicas"
		}
		requested = target
		if target < in.Current {
			target = in.Current
			p.Reason += "; scale-down is never done without a fresh decision"
		}
		if in.Degrade == StateDegraded && p.UsedSource == "fallback" && target > in.Current {
			p.Reason += "; degraded: the platform has been away past the hold"
		}
	}

	if p.DecisionValid {
		// A hold prevents scale-in. Its sampled floor cannot request scale-out
		// after the live count changes, including when replaying a cached decision.
		if d := in.Decision; d.Guarded && d.NoScaleIn && d.DemandBeforeHold > 0 {
			target = min(target, d.DemandBeforeHold)
		}
		requested = target
	}
	if held && in.Decision.Guarded && in.Decision.Replicas > 0 && in.Decision.Replicas != in.Current {
		requested = in.Decision.Replicas
		if !in.Decision.Hold {
			p.Reason = "replica protection evidence expired"
		}
	}
	if p.DecisionValid && in.Decision.NoScaleIn && target < in.Current {
		target = in.Current
		p.Reason += "; replica protection holds scale-in"
		if in.Decision.HoldCause != "" {
			p.Reason += " (" + in.Decision.HoldCause + ")"
		}
	}
	// a remembered decision, or the first answers of a platform that is just back, can raise the replicas but never lower them
	if p.DecisionValid && (in.Decision.Cached || in.Decision.Recovering) && target < in.Current {
		target = in.Current
		if in.Decision.Cached {
			p.Reason += "; scale-down is never done on a remembered decision"
		} else {
			p.Reason += "; scale-down waits until the platform has answered again"
		}
	}

	// the minimum and the maximum the platform holds the module to now hold even when the spec the operator read earlier is wider
	if p.DecisionValid {
		if hi := in.Decision.MaxReplicas; hi > 0 && target > hi {
			target = hi
			p.Reason += fmt.Sprintf("; limited to the platform's maximum of %d replicas", hi)
		}
		if lo := in.Decision.MinReplicas; lo > 0 && target < lo {
			target = lo
			p.Reason += fmt.Sprintf("; raised to the platform's minimum of %d replicas", lo)
		}
	}

	// hard bounds; an out-of-range current count is corrected even without a fresh decision
	boundsForced := false
	if target < spec.MinReplicas {
		p.Reason += fmt.Sprintf("; raised to the module minimum of %d replicas", spec.MinReplicas)
		target = spec.MinReplicas
	}
	if target > spec.MaxReplicas {
		p.Reason += fmt.Sprintf("; limited to the module maximum of %d replicas", spec.MaxReplicas)
		target = spec.MaxReplicas
	}
	if in.Current > spec.MaxReplicas {
		boundsForced = true
	}
	if in.Current < spec.MinReplicas {
		boundsForced = true
	}

	switch {
	case target > in.Current:
		p.Action = ActionUp
	case target < in.Current:
		p.Action = ActionDown
	default:
		// A safety gate can bring a requested change back to the current size.
		// Keep this distinct from a quiet evaluation with no change requested.
		if requested != in.Current {
			p.Blocked = fmt.Sprintf("blocked replica change %d -> %d", in.Current, requested)
		}
		p.Desired = in.Current
		return p
	}

	if p.Action == ActionDown && in.Ready < in.Current && !(boundsForced && in.Current > spec.MaxReplicas) {
		p.Blocked = fmt.Sprintf("only %d of %d replicas are Ready: scale-down is held", in.Ready, in.Current)
		p.Desired, p.Action = in.Current, ActionNone
		return p
	}

	// the fallback of a degraded module is applied in steps spaced by the degrade cooldown, whatever the module's own cooldown is
	if !boundsForced && p.UsedSource == "fallback" && in.Degrade == StateDegraded && in.FallbackCooldown > 0 && in.LastScale != nil {
		if since := in.Now.Sub(*in.LastScale); since < in.FallbackCooldown {
			p.Blocked = fmt.Sprintf("degraded: %s since the last scaling action, the fallback is applied once per %s", since.Round(time.Second), in.FallbackCooldown)
			p.Desired, p.Action = in.Current, ActionNone
			return p
		}
	}

	rule := spec.Behavior.ScaleUp
	if p.Action == ActionDown {
		rule = spec.Behavior.ScaleDown
	}
	if p.Action == ActionUp && p.DecisionValid && in.Decision.Urgent {
		p.Reason += "; urgent: the load is above the forecast (the limits of the module still hold)"
	}
	hold := func(why string) Plan {
		p.Blocked, p.Desired, p.Action = why, in.Current, ActionNone
		return p
	}
	if last := lastScaled(in); rule.Cooldown > 0 && last != nil {
		if since := in.Now.Sub(*last); since < rule.Cooldown {
			return hold(fmt.Sprintf("cooldown: %s since the last scaling action, %s required", since.Round(time.Second), rule.Cooldown))
		}
	}

	p.Desired = utils.NextReplicaCount(in.Current, target, spec.Behavior.ScaleUp.MaxStep, spec.Behavior.ScaleDown.MaxStep)
	if p.Desired != target {
		p.Reason += fmt.Sprintf("; limited to %d replicas per action", rule.MaxStep)
	}
	return p
}

// lastScaled is the latest scaling action known: the operator's own, or the one the platform was told of when it is later (an operator that restarted has none of its own).
func lastScaled(in PlanInput) *time.Time {
	last := in.LastScale
	if d := in.Decision; d != nil && d.LastScaledAt != nil && !d.LastScaledAt.After(in.Now.Add(clockSkew)) && (last == nil || d.LastScaledAt.After(*last)) {
		last = d.LastScaledAt
	}
	return last
}

// clockSkew is how far ahead of the operator's clock a time of the platform may be and still be believed.
const clockSkew = time.Minute
