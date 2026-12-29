package forecastsvc

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/decision"
	"github.com/cylonchau/kube-res-foresight/pkg/logger"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
)

// The report of a module is the answer to "what state is it in, why, what decides it and from what": its state with what the state rests on, every figure that fell back with
// the reason and what is in force instead, and the basis of the replicas as the newest recommendation was made, next to what runs now and what the run mode lets happen. It
// reads what is stored and calculates nothing, so it says exactly what the newest recommendation was made of.

// The kinds of basis the replicas of a module rest on.
const (
	BasisForecast = "forecast"
	BasisRule     = "rule"
	BasisPeriods  = "periods"
	BasisTriggers = "triggers"
	BasisFixed    = "fixed"
	BasisNone     = "none"
)

// ReportRecommendation is the newest recommendation of the module.
type ReportRecommendation struct {
	Version        int       `json:"version"`
	VersionLabel   string    `json:"version_label"`
	ComputedAt     time.Time `json:"computed_at"`
	ValidUntil     time.Time `json:"valid_until"`
	TTLSeconds     int       `json:"ttl_seconds"`
	DecisionMode   string    `json:"decision_mode"`
	Advisory       bool      `json:"advisory"`
	AdvisoryKind   string    `json:"advisory_kind,omitempty"`
	AdvisoryReason string    `json:"advisory_reason,omitempty"`
}

// ReportField is one figure of the recommendation: what it is, where it came from, and the sentence behind it. Code is set when it fell back: the reason code of the degradation.
type ReportField struct {
	Field  string `json:"field"`
	Set    bool   `json:"set"`
	Value  int64  `json:"value"`
	Source string `json:"source"`
	Reason string `json:"reason,omitempty"`
	Code   string `json:"code,omitempty"`
	Note   string `json:"note,omitempty"`
}

// ReportDegradation is the running episode of a degradation: when it began, how many healthy cycles end it and how many have passed.
type ReportDegradation struct {
	Since         *time.Time `json:"since,omitempty"`
	HealthyCycles int        `json:"healthy_cycles"`
	NeedCycles    int        `json:"need_cycles"`
}

// ReportRun is how the scheduled cycles of the module went.
type ReportRun struct {
	Failures      int        `json:"failures"`
	LastError     string     `json:"last_error,omitempty"`
	LastRunAt     *time.Time `json:"last_run_at,omitempty"`
	LastSuccessAt *time.Time `json:"last_success_at,omitempty"`
}

// ReportReplicas is the replicas the recommendation asks for next to the ones that run.
type ReportReplicas struct {
	// Applies is false for a DaemonSet, which has no replica count.
	Applies bool `json:"applies"`
	ReportField
	// Needed is what the way of deciding asked for before the bounds of the module, 0 when it gave nothing.
	Needed      int64      `json:"needed"`
	Current     *int       `json:"current,omitempty"`
	Ready       *int       `json:"ready,omitempty"`
	CurrentFrom string     `json:"current_from,omitempty"`
	CurrentAt   *time.Time `json:"current_at,omitempty"`
	Min         int        `json:"min"`
	Max         int        `json:"max"`
}

// ReportForecast is the basis of a module of the forecast mode.
type ReportForecast struct {
	Algorithm   string  `json:"algorithm"`
	Score       float64 `json:"score"`
	PredictMode string  `json:"predict_mode"`
	ReplicaMode string  `json:"replica_mode"`
	// Headroom is the recommendation coefficient, Reserve the capacity reserve coefficient and PodRPS the safe load of one Pod.
	Headroom float64 `json:"headroom"`
	Reserve  float64 `json:"reserve"`
	PodRPS   float64 `json:"pod_rps"`
	// CPUPeak (cores), MemoryPeak (bytes) and RPSPeak are the peaks of the forecast of the algorithm that decided, 0 when it gave none.
	CPUPeak    float64               `json:"cpu_peak"`
	MemoryPeak float64               `json:"memory_peak"`
	RPSPeak    float64               `json:"rps_peak"`
	Parts      *NeedParts            `json:"parts,omitempty"`
	Plan       *decision.ReplicaPlan `json:"plan,omitempty"`
}

// ReportBasis is what the replicas rest on: the part that belongs to the way of deciding the recommendation was made with.
type ReportBasis struct {
	Kind     string                   `json:"kind"`
	Forecast *ReportForecast          `json:"forecast,omitempty"`
	Rule     *model.RuleDecision      `json:"rule,omitempty"`
	RuleWhy  string                   `json:"rule_why,omitempty"`
	Periods  []PeriodDetail           `json:"periods,omitempty"`
	Triggers []TriggerState           `json:"triggers,omitempty"`
	Outcome  *decision.TriggerOutcome `json:"trigger_outcome,omitempty"`
	Fixed    int                      `json:"fixed,omitempty"`
}

// ReportPace is how fast the operator may move the replicas.
type ReportPace struct {
	StepUp              int `json:"step_up"`
	StepDown            int `json:"step_down"`
	CooldownUpSeconds   int `json:"cooldown_up_seconds"`
	CooldownDownSeconds int `json:"cooldown_down_seconds"`
}

// ModuleReport is the report of one module.
type ModuleReport struct {
	SnapshotNeed *NeedDetail   `json:"snapshot_need,omitempty"`
	Guard        *ReplicaGuard `json:"replica_guard,omitempty"`
	// OperatorSeenAt and OperatorOffline say when the operator of the module's cluster was last heard from (a module in auto mode only).
	OperatorSeenAt  *time.Time `json:"operator_seen_at,omitempty"`
	OperatorOffline bool       `json:"operator_offline,omitempty"`
	ModuleID        uint       `json:"module_id"`
	Name            string     `json:"name"`
	At              time.Time  `json:"at"`
	State           string     `json:"state"`
	Enabled         bool       `json:"enabled"`
	RunMode         string     `json:"run_mode"`
	DecisionMode    string     `json:"decision_mode"`
	// Outdated says the newest recommendation was made with another way of deciding than the module has now: the next cycle uses the new one.
	Outdated       bool                  `json:"outdated"`
	Recommendation *ReportRecommendation `json:"recommendation,omitempty"`
	Fields         []ReportField         `json:"fields"`
	Degradation    *ReportDegradation    `json:"degradation,omitempty"`
	Run            ReportRun             `json:"run"`
	Replicas       ReportReplicas        `json:"replicas"`
	Basis          ReportBasis           `json:"basis"`
	OOM            *OOMFloor             `json:"oom,omitempty"`
	// Operator is the newest report of an action of the operator on the module (nil when it has made none).
	Operator *model.ScalingExecution `json:"operator,omitempty"`
	Pace     ReportPace              `json:"pace"`
	Class    ModuleClass             `json:"class"`
	// The figures the conditions of the states are said with.
	RuleMaxAgeMinutes int     `json:"rule_max_age_minutes"`
	MinScore          float64 `json:"min_score"`
	MinSeasons        int     `json:"min_seasons"`
}

// basisKind is the kind of basis of a way of deciding (see model.ForecastModule.DecisionMode).
func basisKind(mode string) string {
	switch mode {
	case model.ModeStrategyPrefix + model.StrategyPeriods:
		return BasisPeriods
	case model.ModeStrategyPrefix + model.StrategyTriggers:
		return BasisTriggers
	case model.ModeStrategyPrefix + model.StrategyFixed:
		return BasisFixed
	case model.DecisionModeRule:
		return BasisRule
	case model.DecisionModeAlgo:
		return BasisForecast
	}
	return BasisNone
}

// peakAmong is the peak the algorithm that decided gave for a resource, else the first one there is.
func peakAmong(candidates []decision.Candidate, algorithm string) float64 {
	for _, c := range candidates {
		if c.Algorithm == algorithm {
			return c.Peak
		}
	}
	if len(candidates) > 0 {
		return candidates[0].Peak
	}
	return 0
}

// basisOf is the basis out of a stored recommendation. It is pure.
func basisOf(m *model.ForecastModule, mode string, d *RecommendDetail) ReportBasis {
	out := ReportBasis{Kind: basisKind(mode)}
	if d == nil {
		return out
	}
	switch out.Kind {
	case BasisForecast:
		f := &ReportForecast{Algorithm: d.Algorithm, Score: d.Score, PredictMode: m.PredictMode, ReplicaMode: m.ReplicaMode, Headroom: m.HeadroomRatio, Reserve: m.CapacityReserve(), PodRPS: m.PodCapacityRPS,
			CPUPeak: peakAmong(d.Inputs["cpu"], d.Algorithm), MemoryPeak: peakAmong(d.Inputs["memory"], d.Algorithm), RPSPeak: peakAmong(d.Inputs["replicas"], d.Algorithm)}
		if d.Need != nil {
			f.Parts = d.Need.Parts
		}
		if d.Replica != nil {
			for i := range d.Replica.Plans {
				if p := &d.Replica.Plans[i]; f.Plan == nil || p.Algorithm == d.Algorithm {
					f.Plan = p
				}
			}
		}
		out.Forecast = f
	case BasisRule:
		if d.Rule != nil {
			out.Rule, out.RuleWhy = d.Rule.Calculation, d.Rule.Unavailable
		}
	case BasisPeriods:
		out.Periods = d.Periods
	case BasisTriggers:
		out.Triggers, out.Outcome = d.Triggers, d.TriggerOutcome
	case BasisFixed:
		out.Fixed = m.FixedReplicas
	}
	return out
}

// ReportOf is the report of a module.
func (s *Service) ReportOf(ctx context.Context, moduleID uint) (*ModuleReport, error) {
	m, err := s.Modules.Get(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	latest, err := s.Predictions.LatestRecommendation(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	run := &model.ModuleRunState{ModuleID: m.ID}
	if s.RunStates != nil {
		if run, err = s.RunStates.RunState(ctx, m.ID); err != nil {
			return nil, err
		}
	}
	out := &ModuleReport{ModuleID: m.ID, Name: m.Name, At: now, Enabled: m.Enabled, RunMode: m.Mode, DecisionMode: m.DecisionMode(),
		State: model.ModuleStateOf(m, latest, run.ConsecutiveFailures, now), Fields: []ReportField{},
		Run:               ReportRun{Failures: run.ConsecutiveFailures, LastError: run.LastError, LastRunAt: run.LastRunAt, LastSuccessAt: run.LastSuccessAt},
		Pace:              ReportPace{StepUp: m.ScaleUpMaxStep, StepDown: m.ScaleDownMaxStep, CooldownUpSeconds: m.ScaleUpCooldownSeconds, CooldownDownSeconds: m.ScaleDownCooldownSeconds},
		Replicas:          ReportReplicas{Applies: m.HasReplicas(), ReportField: ReportField{Field: "replicas"}, Min: m.MinReplicas, Max: m.MaxReplicas},
		RuleMaxAgeMinutes: int(RuleMaxAge / time.Minute), MinScore: m.MinScore, MinSeasons: s.Count(ctx, timing.MinSeasons)}
	if out.Class, err = s.ClassOf(ctx, m); err != nil {
		return nil, err
	}
	summaries, err := s.Predictions.ModuleSummaries(ctx, []*model.ForecastModule{m})
	if err != nil {
		return nil, err
	}
	if err := s.WithOperators(ctx, []*model.ForecastModule{m}, summaries); err != nil {
		return nil, err
	}
	sum := summaries[m.ID]
	out.State = model.WithOperator(out.State, m, sum.OperatorOffline)
	out.OperatorSeenAt, out.OperatorOffline = sum.OperatorSeenAt, sum.OperatorOffline
	out.Replicas.Current, out.Replicas.Ready, out.Replicas.CurrentFrom, out.Replicas.CurrentAt = sum.ActualReplicas, sum.ReadyReplicas, sum.ActualFrom, sum.ActualAt
	executions, _, err := s.Predictions.SearchExecutions(ctx, rdb.ExecutionFilter{ModuleID: m.ID, Source: model.ScalingSourceOperator}, 1, 1)
	if err != nil {
		return nil, err
	}
	if len(executions) > 0 {
		out.Operator = executions[0]
	}
	var detail *RecommendDetail
	if latest != nil {
		out.Outdated = latest.DecisionMode != "" && latest.DecisionMode != out.DecisionMode
		out.Recommendation = &ReportRecommendation{Version: latest.Version, ComputedAt: latest.CreatedAt, ValidUntil: latest.ValidUntil, TTLSeconds: m.TTLSeconds, DecisionMode: latest.DecisionMode,
			Advisory: latest.Advisory, AdvisoryKind: latest.AdvisoryKind, AdvisoryReason: latest.AdvisoryReason, VersionLabel: latest.VersionLabel}
		if latest.Detail != "" {
			var d RecommendDetail
			if err := json.Unmarshal([]byte(latest.Detail), &d); err != nil {
				return nil, errors.New("the detail of the newest recommendation cannot be read: " + err.Error())
			}
			detail = &d
		}
	}
	// the newest recommendation was made by another way of deciding: what is shown is what the way of now gives, read without storing it (the next cycle stores it)
	if out.Outdated {
		_, now, err := s.Estimate(ctx, m.ID)
		if err != nil {
			logger.Warn("the figures of a module in its new mode could not be read", logger.Int("module", int(m.ID)), logger.Err(err))
			now = nil
		}
		detail = now
	}
	if detail != nil {
		out.Guard = detail.Guard
		out.SnapshotNeed = detail.Need
		for _, f := range []struct {
			name  string
			field decision.Field
		}{{"replicas", detail.Replicas}, {"cpu", detail.CPU}, {"memory", detail.Memory}, {"gpu", detail.GPU}} {
			row := ReportField{Field: f.name, Set: f.field.Set, Value: f.field.Value, Source: string(f.field.Source), Reason: f.field.Reason, Code: detail.Degraded[f.name], Note: detail.DegradeNotes[f.name]}
			switch {
			case f.name == "replicas":
				if !m.HasReplicas() {
					continue
				}
				out.Replicas.ReportField = row
				if detail.Need != nil {
					out.Replicas.Needed = detail.Need.Replicas.Needed
				}
			case f.name == "gpu" && !row.Set && row.Code == "":
				continue
			}
			out.Fields = append(out.Fields, row)
		}
		if detail.OOM != nil && detail.OOM.Active {
			out.OOM = detail.OOM
		}
	}
	out.Basis = basisOf(m, out.DecisionMode, detail)
	if latest != nil && latest.Degraded {
		episode := &ReportDegradation{HealthyCycles: run.HealthyCycles, NeedCycles: m.RecoverCycles}
		// the forecast waits for healthy cycles in a row before it is taken again; the recommendation mode recovers with its next calculation
		if !m.Predicts() {
			episode.HealthyCycles, episode.NeedCycles = 0, 0
		}
		since, err := s.Predictions.DegradedSince(ctx, m.ID, latest.Version)
		if err != nil {
			return nil, err
		}
		episode.Since = since
		out.Degradation = episode
	}
	return out, nil
}
