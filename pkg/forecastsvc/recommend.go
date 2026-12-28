package forecastsvc

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/decision"
	"github.com/cylonchau/kube-res-foresight/pkg/forecast"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/multimetric"
	"github.com/cylonchau/kube-res-foresight/pkg/nodepool"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
)

// Considered records what happened to one algorithm instance on one source while a decision was made, eligible or not.
type Considered struct {
	Metric         string    `json:"metric"`
	AlgorithmID    string    `json:"algorithm_id"`
	Eligible       bool      `json:"eligible"`
	Reason         string    `json:"reason"`
	PredictionTime time.Time `json:"prediction_time,omitempty"`
	Peak           float64   `json:"peak,omitempty"`
}

// SelectionRow is one algorithm instance in the ranking behind a recommendation.
type SelectionRow struct {
	Algorithm string  `json:"algorithm"`
	Catalog   string  `json:"catalog"`
	Score     float64 `json:"score"`
	Scored    bool    `json:"scored"`
	Weight    float64 `json:"weight"`
	// Value is Score x Weight, what the ranking compares.
	Value    float64 `json:"value"`
	Rank     int     `json:"rank"`
	Eligible bool    `json:"eligible"`
	Reason   string  `json:"reason"`
	Chosen   bool    `json:"chosen"`
	// Tracked says the newest forecasts of the algorithm could be compared with the load that came; then how many steps were
	// compared, how far off they were (WAPE) and in which direction (Bias: positive = above the load). Lagging is true when that
	// took the algorithm out of the running.
	Tracked        bool    `json:"tracked"`
	TrackingPoints int     `json:"tracking_points"`
	TrackingWAPE   float64 `json:"tracking_wape"`
	TrackingBias   float64 `json:"tracking_bias"`
	Lagging        bool    `json:"lagging"`
}

// PeriodDetail is a fixed period of the module as the decision saw it: whether it applied at that moment, and the values
// it pins (0 = not pinned, the algorithm decides). A disabled period is listed with Enabled false and never applies.
type PeriodDetail struct {
	Name        string     `json:"name"`
	Enabled     bool       `json:"enabled"`
	Active      bool       `json:"active"`
	Priority    int        `json:"priority"`
	Weekly      bool       `json:"weekly"`
	Start       *time.Time `json:"start,omitempty"`
	End         *time.Time `json:"end,omitempty"`
	Replicas    int        `json:"replicas"`
	ReplicaMode string     `json:"replica_mode,omitempty"`
	CPUMilli    int64      `json:"cpu_milli"`
	MemoryBytes int64      `json:"memory_bytes"`
}

// SourceDetail says where one metric of the module comes from: the datasource and the query it runs, and how the values
// were shaped. It is what a recommended CPU, memory or replica figure is calculated from.
type SourceDetail struct {
	Key        string  `json:"key"`
	Name       string  `json:"name"`
	Kind       string  `json:"kind"`
	Resource   string  `json:"resource"`
	Enabled    bool    `json:"enabled"`
	Datasource string  `json:"datasource,omitempty"`
	Query      string  `json:"query,omitempty"`
	Level      string  `json:"level,omitempty"`
	Unit       string  `json:"unit,omitempty"`
	Step       int     `json:"step_seconds,omitempty"`
	Stat       string  `json:"stat"`
	Basis      string  `json:"basis"`
	Scale      float64 `json:"scale"`
}

// RecommendDetail is stored with every recommendation so it can be explained and replayed.
type RecommendDetail struct {
	Guard *ReplicaGuard `json:"replica_guard,omitempty"`
	// NodePool is the node pool recommended for the Pod (nil when the module does not use pools): the pool, why, and the pools that fitted less well.
	NodePool *nodepool.Choice `json:"node_pool,omitempty"`
	// DecisionMode is what decided the module: "strategy:<name>", "algorithm", "recommend" or "none" (see model.ForecastModule.DecisionMode).
	DecisionMode  string         `json:"decision_mode"`
	Bypass        bool           `json:"bypass"`
	BypassReason  string         `json:"bypass_reason,omitempty"`
	CPU           decision.Field `json:"cpu"`
	Memory        decision.Field `json:"memory"`
	Replicas      decision.Field `json:"replicas"`
	GPU           decision.Field `json:"gpu"`
	Considered    []Considered   `json:"considered"`
	ActivePeriods []string       `json:"active_periods"`
	// ReplicaWindow is true when a floor or a cap of a period moved the replica count (the reason says which).
	ReplicaWindow bool `json:"replica_window,omitempty"`
	// Periods lists every fixed period of the module with whether it applied; Sources the metrics the figures come from.
	Periods []PeriodDetail                  `json:"periods,omitempty"`
	Sources []SourceDetail                  `json:"sources,omitempty"`
	Policy  map[string]any                  `json:"policy"`
	Inputs  map[string][]decision.Candidate `json:"inputs"`
	// Selection ranks the algorithm instances; Algorithm and Score are the one that decided, Multi its calculation
	// source by source (the figures behind every recommended value).
	Selection []SelectionRow      `json:"selection,omitempty"`
	Algorithm string              `json:"algorithm,omitempty"`
	Score     float64             `json:"score,omitempty"`
	Multi     *multimetric.Result `json:"multi,omitempty"`
	// Replica explains the dynamic replica solve; nil in fixed mode.
	Replica *ReplicaDetail `json:"replica,omitempty"`
	// Predict says how the module predicts: off, none (fixed default configuration), fixed (one named algorithm) or dynamic (by score).
	Predict *PredictDetail `json:"predict,omitempty"`
	// Ahead explains the forward-looking part of the replica decision: the lead, the windows, the vote of every algorithm, the live load.
	Ahead *AheadDetail `json:"ahead,omitempty"`
	// Degraded maps a field that fell back (module fallback or the original value) to the reason code, and
	// DegradeNotes to the sentence behind it. Empty when every field came from a usable forecast.
	Degraded     map[string]string `json:"degraded,omitempty"`
	DegradeNotes map[string]string `json:"degrade_notes,omitempty"`
	// ResourceSpec says how the Pod CPU and memory of the snapshot were decided: rounded, and kept or changed.
	ResourceSpec *ResourceSpecDetail `json:"resource_spec,omitempty"`
	// Need is what the forecast asks for before the module's bounds, next to what was recommended and what runs now.
	Need *NeedDetail `json:"need,omitempty"`
	// OOM and Heap say what the OOM protection and the JVM heap rule saw, whether or not they acted.
	OOM  *OOMFloor     `json:"oom,omitempty"`
	Heap *HeapPressure `json:"heap,omitempty"`
	// Triggers is every metric trigger of the module with what it saw (see TriggerState); TriggerOutcome how the ones that fired were combined with the count the
	// forecast, the fallback or the fixed count gave (nil when none fired).
	Triggers       []TriggerState           `json:"triggers,omitempty"`
	TriggerOutcome *decision.TriggerOutcome `json:"trigger_outcome,omitempty"`
	// Rule says which source the module follows and, when it follows the fixed formula, what the formula gave and whether it was taken (see RuleDetail).
	Rule *RuleDetail `json:"rule,omitempty"`
}

// RuleDetail is the part of a recommendation about the two sources of a decision. Source is what the module follows; for the fixed formula DecisionID is the calculation, Applied says it
// was taken (replicas, CPU, memory) and Unavailable says why it was not; the figures the forecasts gave are kept beside it, so the two can be read side by side.
type RuleDetail struct {
	Source     string `json:"source"`
	DecisionID uint   `json:"decision_id,omitempty"`
	// Calculation is the calculation of the recommendation mode the figures come from: the percentiles of the use, the basis, the formulas, and whether it is certain.
	Calculation *model.RuleDecision `json:"calculation,omitempty"`
	Unavailable string              `json:"unavailable,omitempty"`
	Replicas    bool                `json:"replicas_taken,omitempty"`
	// ReplicasFirst says the decision changes the replicas and leaves the Requests as they are (see oneWayAtATime).
	ReplicasFirst bool `json:"replicas_first,omitempty"`
	CPU           bool `json:"cpu_taken,omitempty"`
	Memory        bool `json:"memory_taken,omitempty"`
	// what the algorithms said, before the rule took the field (absent when the field did not come from an algorithm)
	AlgorithmReplicas int64 `json:"algorithm_replicas,omitempty"`
	AlgorithmCPUMilli int64 `json:"algorithm_cpu_milli,omitempty"`
	AlgorithmMemory   int64 `json:"algorithm_memory_bytes,omitempty"`
}

// takeRule puts the replicas of the fixed formula in the recommendation, in place of what the algorithms gave, unless something outranks the computed values (a bypass, a fixed period,
// a fixed count). It returns whether it did.
func takeRule(rec *decision.Recommendation, rd *model.RuleDecision, d *RuleDetail) bool {
	if rd == nil || !rd.ReplicasSet || rd.RecommendedReplicas <= 0 {
		return false
	}
	switch rec.Replicas.Source {
	case decision.SourceBypass, decision.SourceFixedPeriod, decision.SourceFixedCount:
		return false
	}
	if rec.Replicas.Source == decision.SourceAlgorithm {
		d.AlgorithmReplicas = rec.Replicas.Value
	}
	reason := fmt.Sprintf("the fixed formula over %s: %d needed against %d now", rd.Period, rd.RecommendedReplicas, rd.CurrentReplicas)
	if rd.ReplicasFormula != "" {
		reason += "; " + rd.ReplicasFormula
	}
	rec.Replicas = decision.Field{Set: true, Value: int64(rd.RecommendedReplicas), Source: decision.SourceRule, Detail: "rule#" + fmt.Sprint(rd.ID), Reason: reason}
	return true
}

// basisName is the basis of a calculation in words.
func basisName(caliber string) string {
	if caliber == "" {
		return "MAX"
	}
	return caliber
}

// takeRuleResources puts the Pod CPU and memory of the fixed formula in the recommendation. The bounds and the rounding of the Pod spec apply to them afterwards, as to any value.
func takeRuleResources(rec *decision.Recommendation, rd *model.RuleDecision, d *RuleDetail) {
	if rd == nil {
		return
	}
	outranked := func(f decision.Field) bool {
		return f.Source == decision.SourceBypass || f.Source == decision.SourceFixedPeriod
	}
	if rd.CPUSet && rd.CPURecommendedMilli > 0 && !outranked(rec.CPUMilli) {
		if rec.CPUMilli.Source == decision.SourceAlgorithm {
			d.AlgorithmCPUMilli = rec.CPUMilli.Value
		}
		rec.CPUMilli = decision.Field{Set: true, Value: rd.CPURecommendedMilli, Source: decision.SourceRule, Detail: "rule#" + fmt.Sprint(rd.ID),
			Reason: fmt.Sprintf("the fixed formula over %s at %s: %.3g cores of one Pod", rd.Period, basisName(rd.Caliber), float64(rd.CPURecommendedMilli)/1000)}
		d.CPU = true
	}
	if rd.MemorySet && rd.MemoryRecommendedBytes > 0 && !outranked(rec.MemoryBytes) {
		if rec.MemoryBytes.Source == decision.SourceAlgorithm {
			d.AlgorithmMemory = rec.MemoryBytes.Value
		}
		rec.MemoryBytes = decision.Field{Set: true, Value: rd.MemoryRecommendedBytes, Source: decision.SourceRule, Detail: "rule#" + fmt.Sprint(rd.ID),
			Reason: fmt.Sprintf("the fixed formula over %s at %s: %.0f MiB of one Pod", rd.Period, basisName(rd.Caliber), float64(rd.MemoryRecommendedBytes)/(1<<20))}
		d.Memory = true
	}
}

// ErrObserveOnly is returned when a recommendation is requested for a module in observe mode.
var ErrObserveOnly = errors.New("module is in observe mode and produces no recommendations")

func toPeriod(p *model.ModulePeriod) decision.FixedPeriod {
	return decision.FixedPeriod{
		Name: p.Name, Priority: p.Priority, Weekdays: uint8(p.Weekdays), StartMinute: p.StartMinute, EndMinute: p.EndMinute,
		AbsStart: p.AbsStart, AbsEnd: p.AbsEnd, CPUMilli: p.CPUMilli, MemoryBytes: p.MemoryBytes, Replicas: p.Replicas, ReplicaMode: p.ReplicaMode,
	}
}

// sourceForecast is what one instance offers for one source.
type sourceForecast struct {
	values []float64
	reason string // why it is unusable; empty when usable
}

func (f sourceForecast) usable() bool { return f.reason == "" }

// instanceState is one algorithm after the eligibility checks.
type instanceState struct {
	inst     *model.AlgorithmRun
	bm       *boundModel
	forecast map[string]sourceForecast // by source key
	score    float64
	scored   bool
	value    float64
	eligible bool
	reason   string
	// tracking is how the newest forecasts followed the load (tracked: there was something to compare); lagging is set when that
	// took the algorithm out of the running.
	tracking Tracking
	tracked  bool
	lagging  bool
}

func (st *instanceState) hasUsableForecast() bool {
	for _, f := range st.forecast {
		if f.usable() {
			return true
		}
	}
	return false
}

// instanceCalc is the multi-metric calculation of one usable instance.
type instanceCalc struct {
	st  *instanceState
	res multimetric.Result
	// values are the values each source was calculated from; their count is how many forecast steps it rests on. why is, for the
	// sources that had none, the reason.
	values map[string][]float64
	why    map[string]string
}

// weight is what the algorithm's config multiplies its score by when the module ranks the algorithms.
func (st *instanceState) weight() float64 {
	if st.inst.Weight <= 0 {
		return 1
	}
	return st.inst.Weight
}

// evalInstance checks what an instance offers for each of its forecast-basis sources. A forecast is usable when the
// instance is a baseline or its latest backtest on that source was promoted for the same parameters and version, and
// its newest forecast is still fresh (made within the TTL) and covers a step in the future. The algorithm a module is fixed to (fixed) is
// the administrator's choice: it needs no promoting backtest, and its forecast may be FixedGraceFactor times as old before it is stale.
func (s *Service) evalInstance(ctx context.Context, inst *model.AlgorithmRun, now time.Time, ttl time.Duration, fixed bool, minSeasons int) (*instanceState, []Considered, error) {
	st := &instanceState{inst: inst, forecast: map[string]sourceForecast{}}
	var considered []Considered
	bm, err := bind(inst)
	if err != nil {
		st.reason = "invalid instance: " + err.Error()
		return st, []Considered{{AlgorithmID: inst.Key(), Reason: st.reason}}, nil
	}
	st.bm = bm
	for _, key := range inst.SourceKeys() {
		c := Considered{Metric: key, AlgorithmID: inst.Key()}
		fail := func(reason string) {
			c.Reason = reason
			considered = append(considered, c)
			st.forecast[key] = sourceForecast{reason: reason}
		}
		// an algorithm that learns a cycle decides only on a history that holds enough repeats of it (the administrator's own choice is exempt)
		if !fixed {
			if why := s.seasonCoverage(ctx, inst, bm, key, minSeasons); why != "" {
				fail(why)
				continue
			}
		}
		if !bm.def.Baseline && !fixed {
			run, err := s.Predictions.LatestBacktest(ctx, inst.ID, key, inst.Key())
			if err != nil {
				return nil, nil, err
			}
			switch {
			case run == nil:
				fail("not eligible: never backtested")
				continue
			case !run.Promoted:
				fail("not eligible: " + run.Reason)
				continue
			case run.Params != bm.params || run.ModelVersion != bm.version:
				fail("not eligible: parameters or version changed since the promoting backtest")
				continue
			}
		}
		rows, err := s.Predictions.LatestRun(ctx, inst.ID, key, inst.Key())
		if err != nil {
			return nil, nil, err
		}
		if len(rows) == 0 {
			fail("no prediction yet")
			continue
		}
		c.PredictionTime = rows[0].PredictionTime
		limit := ttl
		if fixed {
			limit = ttl * model.FixedGraceFactor
		}
		if age := now.Sub(rows[0].PredictionTime); age > limit {
			fail(fmt.Sprintf("stale prediction made %s ago (ttl %s)", age.Round(time.Second), limit))
			continue
		}
		peak, any := math.Inf(-1), false
		var values []float64
		for _, r := range rows {
			if r.TargetTime.Before(now) { // only the part of the horizon that is still ahead matters
				continue
			}
			peak, any = math.Max(peak, r.Value), true
			values = append(values, r.Value)
		}
		if !any {
			fail("prediction horizon has already passed")
			continue
		}
		c.Eligible, c.Peak, c.Reason = true, peak, "eligible"
		considered = append(considered, c)
		st.forecast[key] = sourceForecast{values: values}
	}
	return st, considered, nil
}

// historyValues are the measured values of a history-basis source over its window.
func (s *Service) historyValues(ctx context.Context, inst *model.AlgorithmRun, src *model.MetricSource, now time.Time) ([]float64, string) {
	series, err := s.Samples.Series(ctx, inst.ID, src.Key)
	if err != nil {
		return nil, "no collected history"
	}
	hours := src.WindowHours
	if hours <= 0 {
		hours = 24
	}
	rows, err := s.Samples.Range(ctx, series.ID, now.Add(-time.Duration(hours)*time.Hour), now)
	if err != nil {
		return nil, err.Error()
	}
	if len(rows) == 0 {
		return nil, fmt.Sprintf("no samples in the last %d hours", hours)
	}
	out := make([]float64, len(rows))
	for i, r := range rows {
		out[i] = r.Value
	}
	return out, ""
}

// fixedKey is the algorithm a module is fixed to, or "" when it is not.
func fixedKey(m *model.ForecastModule) string {
	if m.PredictMode == model.PredictFixed {
		return m.PredictAlgorithm
	}
	return ""
}

// rankInstances orders the eligible instances by score x weight and applies the switching rule: the instance in use
// keeps its place until another has led it by more than SwitchMargin for SwitchCycles evaluations in a row.
func rankInstances(m *model.ForecastModule, states []*instanceState, run *model.ModuleRunState) (ordered []*instanceState, selected, challenger string, cycles int) {
	var eligible []*instanceState
	for _, st := range states {
		if st.eligible {
			eligible = append(eligible, st)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		if eligible[i].value != eligible[j].value {
			return eligible[i].value > eligible[j].value
		}
		return eligible[i].inst.Key() < eligible[j].inst.Key()
	})
	if len(eligible) == 0 {
		return nil, "", "", 0
	}
	top := eligible[0]
	selected = top.inst.Key()
	if run == nil || run.Selected == "" || run.Selected == top.inst.Key() {
		return eligible, selected, "", 0
	}
	for i, st := range eligible {
		if st.inst.Key() != run.Selected {
			continue
		}
		// the instance in use is still eligible: the leader must win by the margin, repeatedly
		if top.value-st.value <= model.DefaultSwitchMargin {
			break
		}
		challenger, cycles = top.inst.Key(), 1
		if run.Challenger == challenger {
			cycles = run.ChallengerCycles + 1
		}
		if cycles >= model.DefaultSwitchCycles {
			return eligible, selected, "", 0
		}
		rest := append([]*instanceState{st}, append(append([]*instanceState{}, eligible[:i]...), eligible[i+1:]...)...)
		return rest, st.inst.Key(), challenger, cycles
	}
	return eligible, selected, "", 0
}

// Recommend decides the module's resources and replicas from fresh, eligible predictions and stores a new
// recommendation version. It does not apply anything.
func (s *Service) Recommend(ctx context.Context, moduleID uint) (*model.Recommendation, *RecommendDetail, error) {
	return s.recommend(ctx, moduleID, nil, false)
}

// recommend is Recommend with what the same pipeline cycle learned: failed maps a source whose algorithms failed in
// this cycle to why, so the fallback reason is the real one rather than "no forecast". advance records the choice
// of the algorithm in the run state (the scheduled pipeline does; a manual request only looks).
func (s *Service) recommend(ctx context.Context, moduleID uint, failed map[string]string, advance bool) (*model.Recommendation, *RecommendDetail, error) {
	return s.decide(ctx, moduleID, failed, advance, false)
}

// Estimate is what the forecasts say the module needs now, without anything being stored or applied: the same decision as Recommend,
// read-only, and for a module that is not allowed to produce recommendations yet (disabled, or in observe mode), so the need of a module can
// be read before it is configured to act. The row is not stored (it has no ID or version).
func (s *Service) Estimate(ctx context.Context, moduleID uint) (*model.Recommendation, *RecommendDetail, error) {
	return s.decide(ctx, moduleID, nil, false, true)
}

// decide is the decision behind a recommendation. dry reads without storing: no recommendation is saved, no state is advanced, and a
// disabled module or one in observe mode is answered too (see Estimate).
func (s *Service) decide(ctx context.Context, moduleID uint, failed map[string]string, advance, dry bool) (*model.Recommendation, *RecommendDetail, error) {
	m, err := s.Modules.Get(ctx, moduleID)
	if err != nil {
		return nil, nil, err
	}
	if !dry && !m.Enabled {
		return nil, nil, fmt.Errorf("%w: module is disabled", ErrNotConfigured)
	}
	if !dry && m.Mode == model.ModeObserve {
		return nil, nil, ErrObserveOnly
	}
	now := s.now()
	ttl := time.Duration(m.TTLSeconds) * time.Second
	loc, err := time.LoadLocation(m.Timezone)
	if err != nil {
		return nil, nil, fmt.Errorf("timezone %q: %w", m.Timezone, err)
	}
	ceiling := m.MaxReplicas
	in := decision.Inputs{
		Now: now, Bypass: m.Bypass, BypassReason: m.BypassReason,
		Policy: decision.Policy{
			Bounds: decision.Bounds{MinCPUMilli: floorOf(m.FloorCPUMilli(), m.PodCPURequestMilli, m.FloorRatio), MaxCPUMilli: m.MaxCPUMilli, MinMemoryBytes: floorOf(m.FloorMemoryBytes(), m.PodMemoryRequestBytes, m.FloorRatio),
				MaxMemoryBytes: m.MaxMemoryBytes, MinReplicas: m.MinReplicas, MaxReplicas: ceiling, MinGPU: m.MinGPU, MaxGPU: m.MaxGPU},
			Fallback:      decision.Fallback{CPUMilli: m.FallbackCPUMilli, MemoryBytes: m.FallbackMemoryBytes, Replicas: m.FallbackReplicas, GPU: m.FallbackGPU},
			HeadroomRatio: m.HeadroomRatio, CapacityReserve: m.CapacityReserve(), PodCapacityRPS: m.PodCapacityRPS, Location: loc, TTL: ttl,
			FixedReplicas: m.ActiveFixedReplicas(),
		},
	}
	periods, err := s.Modules.Periods(ctx, m.ID)
	if err != nil {
		return nil, nil, err
	}
	periodsOn := m.ActiveStrategy() == model.StrategyPeriods
	detail := &RecommendDetail{DecisionMode: m.DecisionMode(), Bypass: m.Bypass, BypassReason: m.BypassReason, ActivePeriods: []string{},
		Inputs: map[string][]decision.Candidate{}}
	for _, p := range periods {
		fp := toPeriod(p)
		pd := PeriodDetail{Name: p.Name, Enabled: p.Enabled, Priority: p.Priority, Weekly: p.AbsStart == nil && p.AbsEnd == nil,
			Start: p.AbsStart, End: p.AbsEnd, Replicas: p.Replicas, ReplicaMode: p.ReplicaMode, CPUMilli: p.CPUMilli, MemoryBytes: p.MemoryBytes}
		if p.Enabled && periodsOn {
			in.Periods = append(in.Periods, fp)
			if decision.ValidatePeriod(fp) == nil && fp.Active(now, loc) {
				detail.ActivePeriods = append(detail.ActivePeriods, fp.Name)
				pd.Active = true
			}
		}
		detail.Periods = append(detail.Periods, pd)
	}
	detail.Sources = s.sourceDetails(ctx, m)
	detail.Predict = predictDetailOf(m)
	run, err := s.RunStates.RunState(ctx, m.ID)
	if err != nil {
		return nil, nil, err
	}
	held := heldFields(run, m)
	detail.Degraded, detail.DegradeNotes = map[string]string{}, map[string]string{}

	// ---- which algorithm instances can be used, and in what order
	bs, err := s.boundSet(ctx, m)
	if err != nil {
		return nil, nil, err
	}
	data := dataSet(m, bs)
	scores, err := s.Predictions.LatestScores(ctx, m.ID)
	if err != nil {
		return nil, nil, err
	}
	minSeasons := s.Count(ctx, timing.MinSeasons)
	var states []*instanceState
	for _, b := range bs {
		st, considered, err := s.evalInstance(ctx, b, now, ttl, m.PredictMode == model.PredictFixed && b.Key() == m.PredictAlgorithm, minSeasons)
		if err != nil {
			return nil, nil, err
		}
		detail.Considered = append(detail.Considered, considered...)
		if sc, ok := scores[b.Key()]; ok {
			st.score, st.scored = sc.Score, true
		}
		st.value = st.score * st.weight()
		switch {
		case st.bm == nil:
			// reason already set
		case !m.AlgorithmDecides(b.Key()):
			// the module is fixed to another algorithm: this one forecasts, is scored and drawn, and is never followed
			st.reason = fmt.Sprintf("the module is fixed to %s: this algorithm is scored and drawn for comparison, only %s decides", m.PredictAlgorithm, m.PredictAlgorithm)
		case st.hasUsableForecast():
			st.eligible, st.reason = true, "eligible"
			switch {
			case m.MinScore > 0 && !st.scored && m.PredictMode != model.PredictFixed:
				st.eligible, st.reason = false, fmt.Sprintf("not scored yet; the module needs a score of at least %.0f", m.MinScore)
			case m.MinScore > 0 && st.score < m.MinScore && m.PredictMode != model.PredictFixed:
				st.eligible, st.reason = false, fmt.Sprintf("score %.1f is below the module minimum %.0f", st.score, m.MinScore)
			}
		default:
			st.reason = "no usable forecast for any of its sources"
			for _, key := range b.SourceKeys() {
				if f, ok := st.forecast[key]; ok {
					st.reason = key + ": " + f.reason
					break
				}
			}
		}
		if st.eligible {
			if err := s.trackInstance(ctx, st, now); err != nil {
				return nil, nil, err
			}
		}
		states = append(states, st)
	}
	// an algorithm whose forecasts have just missed the load by far is not the one to follow, whatever its score says
	dropLagging(states, fixedKey(m))
	ordered, selected, challenger, cycles := rankInstances(m, states, run)
	rank := map[string]int{}
	for i, st := range ordered {
		rank[st.inst.Key()] = i + 1
	}
	for _, st := range states {
		detail.Selection = append(detail.Selection, SelectionRow{Algorithm: st.inst.Key(), Catalog: st.inst.AlgorithmID, Score: st.score, Scored: st.scored,
			Weight: st.weight(), Value: st.value, Rank: rank[st.inst.Key()], Eligible: st.eligible, Reason: st.reason, Chosen: st.eligible && st.inst.Key() == selected,
			Tracked: st.tracked, TrackingPoints: st.tracking.Points, TrackingWAPE: st.tracking.WAPE, TrackingBias: st.tracking.Bias, Lagging: st.lagging})
	}
	sort.SliceStable(detail.Selection, func(i, j int) bool {
		a, b := detail.Selection[i], detail.Selection[j]
		if (a.Rank == 0) != (b.Rank == 0) {
			return a.Rank != 0
		}
		return a.Rank < b.Rank
	})
	if advance {
		run.Selected, run.Challenger, run.ChallengerCycles = selected, challenger, cycles
	}

	// ---- the multi-metric calculation of each usable instance, best first: each on the sources it owns
	cfg := multimetric.Config{}
	var calcs []instanceCalc
	for _, st := range ordered {
		values := map[string][]float64{}
		why := map[string]string{}
		for _, src := range st.inst.ActiveSources() {
			if src.Basis == model.BasisHistory {
				if v, reason := s.historyValues(ctx, st.inst, src, now); len(v) > 0 {
					values[src.Key] = v
				} else {
					why[src.Key] = reason
				}
				continue
			}
			if f, ok := st.forecast[src.Key]; ok && f.usable() {
				values[src.Key] = f.values
				continue
			}
			if f, ok := st.forecast[src.Key]; ok {
				why[src.Key] = f.reason
			} else {
				why[src.Key] = "this algorithm does not forecast the source"
			}
		}
		res := multimetric.Compute(cfg, calcInputs(st.inst, values, why))
		calcs = append(calcs, instanceCalc{st, res, values, why})
	}

	// the sources a resource would need, to tell "no forecast expected" from "a forecast failed". A forecast is expected only of a module that forecasts: one on a strategy, on the
	// recommendation mode (which says its own reasons below) or with nothing switched on is not degraded for having none.
	expected := map[string]bool{}
	if m.Predicts() {
		for field, resource := range resourceOfField {
			if len(bs.forecastOfResource(resource)) > 0 {
				expected[field] = true
			}
		}
	}
	urgent := false
	current := s.currentReplicas(ctx, m.ID, now)
	// what the workload is set to in Kubernetes is the replicas now, before any report of an action or a count of series
	if w := s.workloadReplicas(ctx, m, now); w.OK {
		current = w.Desired
	}
	if current == 0 {
		if rs := data.firstOfKind("replicas"); rs != nil {
			if v, ok := s.latestValue(ctx, rs.Inst, rs.Src.Key); ok && v > 0 {
				current = int(math.Round(v))
			}
		}
	}
	if current == 0 {
		// a module that is not predicted has no algorithm run to read its replicas through: its own replicas metric is read directly
		current = s.measuredReplicas(ctx, m, now)
	}
	for _, c := range calcs {
		algo := c.st.inst.Key()
		if v, ok := c.res.Resources[multimetric.ResourceCPU]; ok {
			in.CPUCores = append(in.CPUCores, decision.Candidate{Algorithm: algo, Peak: v.Value})
		}
		if v, ok := c.res.Resources[multimetric.ResourceMemory]; ok {
			in.MemoryBytes = append(in.MemoryBytes, decision.Candidate{Algorithm: algo, Peak: v.Value})
		}
		if v, ok := c.res.Resources[multimetric.ResourceGPU]; ok {
			in.GPU = append(in.GPU, decision.Candidate{Algorithm: algo, Peak: v.Value})
		}
		if v, ok := c.res.Resources[multimetric.ResourceReplicas]; ok {
			in.RPS = append(in.RPS, decision.Candidate{Algorithm: algo, Peak: v.Value})
		}
	}
	// a field whose recovery is still being held back gets no forecast candidates: it stays on the fallback chain
	for field := range held {
		switch field {
		case "cpu":
			in.CPUCores = nil
		case "memory":
			in.MemoryBytes = nil
		case "gpu":
			in.GPU = nil
		case "replicas":
			in.RPS = nil
		}
		if expected[field] {
			detail.Degraded[field] = DegradeRecovering
			detail.DegradeNotes[field] = fmt.Sprintf("the forecast is usable again; held back until %d healthy cycles in a row", m.RecoverCycles)
		}
	}
	detail.Inputs["cpu"], detail.Inputs["memory"], detail.Inputs["gpu"], detail.Inputs["replicas"] = in.CPUCores, in.MemoryBytes, in.GPU, in.RPS
	var top *instanceCalc
	if len(calcs) > 0 {
		top = &calcs[0]
		if !held["replicas"] && (top.res.Pressure > 0 || top.res.MaxRatio > 0) {
			if n, why := top.res.ReplicasFor(current); n > 0 {
				in.PressureReplicas, in.PressureReason = n, why
			}
		}
		detail.Algorithm, detail.Score = top.st.inst.Key(), top.st.score
		multi := top.res
		detail.Multi = &multi
	}

	oom, err := s.oomFloor(ctx, m, data, now)
	if err != nil {
		return nil, nil, err
	}
	detail.OOM = &oom
	if oom.Active {
		in.Policy.OOMFloorBytes, in.Policy.OOMFloorReason = oom.FloorBytes, oom.Reason
	}
	heap, err := s.heapPressure(ctx, m, data, now)
	if err != nil {
		return nil, nil, err
	}
	detail.Heap = &heap
	rec := decision.Decide(in)
	// the same decision without the module's minimum and maximum: what the forecast asks for, to read next to what was recommended
	free := in
	free.Policy.Bounds = decision.Bounds{}
	recFree := decision.Decide(free)
	var plan0 *decision.ReplicaPlan
	var podUtil float64 // the target utilization the replica count was solved with (0 = none)

	if m.HasReplicas() && m.ReplicaMode == model.ReplicaModeDynamic && top != nil && !held["replicas"] {
		cache := uncertaintyCache{}
		series, notes := s.solverSeries(ctx, m, calcs, now, cache)
		replica, plans, solverCfg, err := s.solveReplicas(ctx, m, bs, series, notes, now, heap, in.PressureReplicas, in.PressureReason, top.st.inst.Key(), current, ceiling)
		if err != nil {
			return nil, nil, err
		}
		detail.Replica = replica
		podUtil = solverCfg.TargetUtilization
		if len(plans) > 0 {
			first := plans[0]
			plan0 = &first
		}
		// bypass and an administrator's fixed period outrank any computed value
		if len(plans) > 0 && rec.Replicas.Source != decision.SourceBypass && rec.Replicas.Source != decision.SourceFixedPeriod &&
			rec.Replicas.Source != decision.SourceFixedCount {
			plan := plans[0]
			rec.Replicas = decision.Field{Set: true, Value: int64(plan.Replicas), Source: decision.SourceAlgorithm, Detail: plan.Algorithm,
				Reason: plan.Reason, Clamped: plan.Clamped}
			// every algorithm votes on the replicas the look-ahead window needs; the top-ranked one is not followed alone
			ahead, err := s.scaleAhead(ctx, m, bs, states, calcs, plans, solverCfg, current, ceiling, now, advance)
			if err != nil {
				return nil, nil, err
			}
			if ahead != nil {
				detail.Ahead = ahead
				if st := ahead.Settlement; st.Replicas > 0 {
					who, reason := ahead.Leader, st.Reason+"; "+describeAhead(ahead)
					for _, p := range plans {
						if p.Algorithm == who {
							reason += "; " + p.Reason
						}
					}
					if who == "" || who == "live" {
						who = plan.Algorithm
					}
					rec.Replicas = decision.Field{Set: true, Value: int64(st.Replicas), Source: decision.SourceAlgorithm, Detail: who, Reason: reason}
					urgent = st.Emergency
				}
			}
		}
	}

	// ---- the recommendation mode: a module that follows the fixed formula takes its replicas and its Pod spec from the newest calculation, and from nothing else
	ruleDetail := &RuleDetail{Source: m.DecisionSource}
	if ruleDetail.Source == "" {
		ruleDetail.Source = model.DecisionAlgorithm
	}
	var ruleRow *model.RuleDecision
	ruleWhy := ""
	var ruleStatus RuleStatus
	if m.FollowsRule() {
		lock := &s.guardLocks[m.ID%uint(len(s.guardLocks))]
		lock.Lock()
		defer lock.Unlock()
		// a calculation that is not certain is shown as it is, and nothing acts on it; with none that is recent there are no figures
		ruleStatus = s.RuleStatusOf(ctx, m)
		ruleRow, ruleWhy = ruleStatus.Row, ruleStatus.Why
		if ruleRow != nil {
			ruleDetail.DecisionID, ruleDetail.Calculation = ruleRow.ID, ruleRow
			if m.HasReplicas() {
				ruleDetail.Replicas = takeRule(&rec, ruleRow, ruleDetail)
				if ruleDetail.Replicas && ruleWhy == "" {
					detail.Guard, err = s.mergeGuard(ctx, m, ruleRow, &rec.Replicas, now)
					if g := detail.Guard; g != nil && g.Settings["mode"] == 2 && g.Current > 0 {
						current = g.Current
					}
					if err != nil {
						return nil, nil, err
					}
				}
			}
		}
		ruleDetail.Unavailable = ruleWhy
	}
	detail.Rule = ruleDetail

	// ---- the replica ceiling is the maximum of the module and nothing else; a DaemonSet has no replicas to bound
	effectiveMax := m.MaxReplicas
	if !m.HasReplicas() {
		// a DaemonSet runs one pod per node: only its requests are adjusted
		rec.Replicas = decision.Field{Set: false, Source: decision.SourceOriginal, Reason: "a DaemonSet has no replica count to set"}
	}
	// ---- the metric triggers: the strategy of the module that reads a metric against a threshold. They come after the forecast and its ceiling and before the periods and
	// the bounds, so a floor or a cap of a period, the module's minimum and maximum and the pace limits of the operator all hold over what a trigger asks for
	// Under the time period strategy and the metric trigger strategy nothing forecasts the count: with no window and no trigger asking for another, the replicas stay what they are. The
	// default of the module (its fallback replicas) is not a count to move to, so it is not the base of a window or a trigger.
	if m.HasReplicas() && current > 0 && (m.ActiveStrategy() == model.StrategyPeriods || m.ActiveStrategy() == model.StrategyTriggers) &&
		rec.Replicas.Source != decision.SourceFixedPeriod && rec.Replicas.Source != decision.SourceBypass {
		rec.Replicas = decision.Field{Set: true, Value: int64(current), Source: decision.SourceOriginal, Reason: "no period or trigger asks for another count: the replicas that run now stay"}
	}
	// the triggers are read only while the strategy of the metric triggers is the one that is on: a module on another strategy, the forecast or the recommendation mode does not read them
	if m.HasReplicas() && m.ActiveStrategy() == model.StrategyTriggers {
		states, fired, err := s.evaluateTriggers(ctx, m, data, loc, now)
		if err != nil {
			return nil, nil, err
		}
		detail.Triggers = states
		if len(fired) > 0 {
			block := ""
			switch {
			case oom.Active:
				block = "an OOM kill within the last " + strconv.Itoa(m.OOMLookbackDays) + " days"
			case heap.Over:
				block = "the JVM heap is over its threshold"
			}
			rec.Replicas, detail.TriggerOutcome = decision.ApplyTriggers(rec.Replicas, current, fired, block, m.MinReplicas, effectiveMax)
		}
	}
	// the floors and caps of the periods keep the count, whoever decided it, within the bounds of the module
	if m.HasReplicas() && (rec.Replicas.Set || len(in.Periods) > 0) {
		before := rec.Replicas
		rec.Replicas = decision.ApplyReplicaWindows(rec.Replicas, decision.ActivePeriods(in), int64(m.MinReplicas), int64(effectiveMax))
		if rec.Replicas != before {
			detail.ReplicaWindow = true
		}
	}
	if advance {
		run.EffectiveMaxReplicas = effectiveMax
		if err := s.RunStates.SaveRunState(ctx, run); err != nil {
			return nil, nil, err
		}
	}

	// A source that returns the workload total (all the Pods added up) gives the CPU and memory of a Pod only when it is divided by the Pods it
	// is spread over: the replicas just decided, else the ones that run. The decision above read the total as one Pod's value, which the bounds
	// then cut to the largest a Pod may have.
	cpuTotal, memTotal := s.resourceIsWorkloadTotal(ctx, bs, model.ResourceCPU), s.resourceIsWorkloadTotal(ctx, bs, model.ResourceMemory)
	neededPods := 0
	if plan0 != nil {
		neededPods = plan0.Needed
	} else if recFree.Replicas.Set && recFree.Replicas.Source == decision.SourceAlgorithm {
		neededPods = int(recFree.Replicas.Value)
	}
	if cpuTotal || memTotal {
		pods := current
		if rec.Replicas.Set && rec.Replicas.Value > 0 {
			pods = int(rec.Replicas.Value)
		}
		if pods > 0 {
			again := decision.Decide(perPodInputs(in, cpuTotal, memTotal, pods, podUtil))
			if cpuTotal {
				rec.CPUMilli = again.CPUMilli
			}
			if memTotal {
				rec.MemoryBytes = again.MemoryBytes
			}
		}
		if neededPods <= 0 {
			neededPods = pods
		}
		if neededPods > 0 {
			againFree := decision.Decide(perPodInputs(free, cpuTotal, memTotal, neededPods, podUtil))
			if cpuTotal {
				recFree.CPUMilli = againFree.CPUMilli
			}
			if memTotal {
				recFree.MemoryBytes = againFree.MemoryBytes
			}
		}
	}

	takeRuleResources(&rec, ruleRow, ruleDetail)
	if m.FollowsRule() {
		onlyTheCalculation(&rec, ruleWhy)
		oneWayAtATime(m, &rec, current, ruleDetail)
	}
	// the sentence of a figure nothing gave speaks of a forecast only where one is made
	if !m.Predicts() {
		for _, f := range []*decision.Field{&rec.CPUMilli, &rec.MemoryBytes, &rec.Replicas, &rec.GPU} {
			if spokeOfAForecast(*f) {
				f.Reason = "nothing decides this figure: the value the workload has stays"
			}
		}
	}

	// a module fixed to one algorithm does not fall back to the default the moment that algorithm has nothing usable: the last result of the
	// algorithm is held for a while (see holdFixedResult)
	prevRec, err := s.Predictions.LatestRecommendation(ctx, m.ID)
	if err != nil {
		return nil, nil, err
	}
	heldNotes := s.holdFixedResult(m, now, ttl, detail, prevRec, &rec, expected)

	// the Pod resource spec is decided apart from the replica count: rounded, and kept while the forecast has not moved enough
	spec, _, err := s.pinResources(ctx, m, now, in.Policy.Bounds, &rec)
	if err != nil {
		return nil, nil, err
	}
	detail.ResourceSpec = spec

	// the node pool the Pod of this decision fits best, worked out from the CPU and memory that were decided
	detail.NodePool = s.chooseNodePool(ctx, m, rec)

	// a field that came from the fallback chain although a forecast was expected is a degradation, with the reason
	fields := map[string]decision.Field{"cpu": rec.CPUMilli, "memory": rec.MemoryBytes, "replicas": rec.Replicas, "gpu": rec.GPU}
	for field, f := range fields {
		if !expected[field] || (f.Source != decision.SourceFallback && f.Source != decision.SourceOriginal && f.Source != decision.SourceOOMFloor) {
			if f.Source == decision.SourceAlgorithm {
				delete(detail.Degraded, field)
			}
			continue
		}
		if _, held := detail.Degraded[field]; held {
			continue // already marked as recovering
		}
		code, note := s.fieldDegradeCode(ctx, bs, field, detail, failed, run, states)
		detail.Degraded[field], detail.DegradeNotes[field] = code, note
	}
	// a module of the forecast mode for which nothing at all can be forecast keeps what it has or its defaults: that is said, not passed off as a normal result
	if m.Predicts() && len(expected) == 0 {
		code, note := DegradeNoForecastData, "no metric of the module is forecast: there is nothing for an algorithm to work on"
		for _, src := range m.Sources {
			if src.Enabled && src.Basis == model.BasisForecast {
				code, note = DegradeNotEligible, "no algorithm is switched on, so nothing of the module is forecast"
			}
		}
		for field, f := range fields {
			if field == "gpu" || (field == "replicas" && !m.HasReplicas()) {
				continue
			}
			if f.Source == decision.SourceFallback || f.Source == decision.SourceOriginal || f.Source == decision.SourceOOMFloor {
				detail.Degraded[field], detail.DegradeNotes[field] = code, note
			}
		}
	}
	for field, note := range heldNotes {
		detail.Degraded[field], detail.DegradeNotes[field] = DegradeHeldLast, note
	}
	detail.CPU, detail.Memory, detail.Replicas, detail.GPU = rec.CPUMilli, rec.MemoryBytes, rec.Replicas, rec.GPU
	conservatism := ""
	if top != nil && top.st.bm != nil {
		conservatism = forecast.ConservatismOf(top.st.bm.model)
	}
	detail.Need = s.needOf(ctx, m, bs, detail, rec, recFree, plan0, current, effectiveMax, conservatism, now)
	if m.FollowsRule() {
		ruleNeed(detail.Need, ruleRow)
		// only a fault degrades: waiting for a calculation and a history still too short are the ordinary course of the mode
		if ruleStatus.Fault() {
			code := DegradeRuleUnavailable
			if ruleStatus.Kind == RuleNoData {
				code = DegradeRuleNoData
			}
			fields := []string{"cpu", "memory"}
			if m.HasReplicas() {
				fields = append(fields, "replicas")
			}
			for _, field := range fields {
				detail.Degraded[field], detail.DegradeNotes[field] = code, ruleWhy
			}
		}
	}
	// the need of a module that does not forecast is said as what it is: its strategy decides, or nothing does
	if !m.FollowsRule() && detail.Need != nil && !m.Predicts() {
		detail.Need.Basis, detail.Need.Algorithm, detail.Need.RangeNote = "idle", "", ""
		detail.Need.Replicas.Advice, detail.Need.Replicas.SuggestMin, detail.Need.Replicas.SuggestMax = "", 0, 0
		if m.ActiveStrategy() != "" {
			detail.Need.Basis = "strategy"
		}
	}
	detail.Policy = map[string]any{"headroom_ratio": m.HeadroomRatio, "pod_capacity_rps": m.PodCapacityRPS, "ttl_seconds": m.TTLSeconds,
		"timezone": m.Timezone, "min_score": m.MinScore,
		// the figures the time window of a result and the conditions of a degradation are said with
		"horizon_minutes": m.HorizonMinutes, "lookback_hours": m.LookbackHours, "min_seasons": minSeasons, "rule_max_age_minutes": int(RuleMaxAge.Minutes())}

	row := &model.Recommendation{
		ModuleID: m.ID, Mode: m.Mode, ValidUntil: rec.ValidUntil,
		CPUSet: rec.CPUMilli.Set, CPUMilli: rec.CPUMilli.Value, CPUSource: string(rec.CPUMilli.Source),
		MemorySet: rec.MemoryBytes.Set, MemoryBytes: rec.MemoryBytes.Value, MemorySource: string(rec.MemoryBytes.Source),
		ReplicasSet: rec.Replicas.Set, Replicas: int(rec.Replicas.Value), ReplicasSource: string(rec.Replicas.Source),
		GPUSet: rec.GPU.Set, GPU: int(rec.GPU.Value), GPUSource: string(rec.GPU.Source),
		Algorithm: detail.Algorithm, Score: detail.Score, EffectiveMaxReplicas: effectiveMax,
		Detail: marshal(detail), Degraded: len(detail.Degraded) > 0, OOMFloor: rec.MemoryBytes.Floored,
		ResourceVersion: spec.Version, ResourceChangedAt: spec.ChangedAt, ResourceHeld: spec.Held, Urgent: urgent && rec.Replicas.Source == decision.SourceAlgorithm,
	}
	// the recommendation says which calculation it considered, taken or outranked (the detail says which fields it took)
	row.RuleDecisionID = ruleDetail.DecisionID
	if ruleRow != nil && ruleRow.ID == row.RuleDecisionID {
		at := ruleRow.CheckedAt
		row.RuleCaliber, row.RuleCycleAt = model.CaliberName(ruleRow.Caliber), &at
	}
	row.DecisionMode = detail.DecisionMode
	if ruleWhy != "" {
		row.Advisory, row.AdvisoryKind, row.AdvisoryReason = true, ruleStatus.Kind, clip(ruleWhy, 400)
	}
	// with no way of deciding on, the module is only shown: neither admission nor the operator changes its workload, not even towards the defaults
	if detail.DecisionMode == model.DecisionModeNone {
		row.Advisory, row.AdvisoryKind, row.AdvisoryReason = true, model.AdvisoryNoMode, NoModeReason
	}
	if np := detail.NodePool; np != nil && np.Pool != nil {
		row.NodePoolID, row.NodePool = np.Pool.PoolID, np.Pool.Name
	}
	if len(detail.Degraded) > 0 {
		row.DegradeReasons = marshal(detail.Degraded)
	}
	if dry {
		return row, detail, nil
	}
	s.Telemetry.recordRecommend(row.Degraded, row.OOMFloor)
	for field, code := range detail.Degraded {
		s.Telemetry.recordFallback(code, field)
	}
	if row.OOMFloor {
		s.Telemetry.recordFallback("oom_floor", "memory")
	}
	prev := prevRec
	last, err := s.Predictions.LastSnapshotAt(ctx, m.ID)
	if err != nil {
		return nil, nil, err
	}
	if g := detail.Guard; g != nil && g.Settings["mode"] == 2 {
		latest, err := s.Modules.Get(ctx, m.ID)
		if err != nil {
			return nil, nil, err
		}
		if !latest.UpdatedAt.Equal(m.UpdatedAt) || s.now().Unix() >= g.Until {
			return nil, nil, errors.New("replica guard inputs changed during calculation")
		}
	}
	row.Snapshot, row.SnapshotReason = snapshotWorthKeeping(row, prev, last, now)
	if err := s.Predictions.SaveRecommendation(ctx, row); err != nil {
		// a concurrent run may have taken the version; one retry resolves it
		if err2 := s.Predictions.SaveRecommendation(ctx, row); err2 != nil {
			return nil, nil, err
		}
	}
	if advance && row.ReplicasSet && !row.Advisory && row.ReplicasSource == string(decision.SourceRule) {
		if err := s.recordRuleOutcome(ctx, m, row, current, now); err != nil {
			return nil, nil, err
		}
	}
	if advance && row.ReplicasSet && row.ReplicasSource == string(decision.SourceAlgorithm) {
		if err := s.recordOutcome(ctx, m, row, detail.Ahead, now); err != nil {
			return nil, nil, err
		}
	}
	return row, detail, nil
}

// oneWayAtATime keeps a module the platform scales and sets the Pod spec of (auto mode) to one of the two ways of adjusting it. The formula gives the replicas that carry the use
// with the Requests the Pods have now, and the Requests that carry it with the replicas that run now: each is right with the other left alone, and applying both counts the
// difference twice (a workload with generous Requests would lose replicas and Requests at once and be left short). When the decision changes the replicas the Requests stay;
// they are taken again once the replicas stand where the formula puts them. The memory an OOM kill asks for is raised whatever happens.
func oneWayAtATime(m *model.ForecastModule, rec *decision.Recommendation, current int, d *RuleDetail) {
	if m.Mode != model.ModeAuto || !m.HasReplicas() || rec.Replicas.Source != decision.SourceRule || !rec.Replicas.Set {
		return
	}
	if current > 0 && rec.Replicas.Value == int64(current) {
		return
	}
	for _, f := range []*decision.Field{&rec.CPUMilli, &rec.MemoryBytes} {
		if f.Source != decision.SourceRule || f.Floored {
			continue
		}
		*f = decision.Field{Source: decision.SourceOriginal, Reason: fmt.Sprintf(
			"this decision changes the replicas from %d to %d, worked out with the Requests the Pods have: the Requests stay. Changing the Pod instead is the other way, and applying both would count the same difference twice",
			current, rec.Replicas.Value)}
	}
	d.ReplicasFirst = true
}

// onlyTheCalculation leaves a module of the recommendation mode with what its calculation gave: a field the calculation did not give is left as the workload has it, not filled with the
// default of the module (a default that stands where a calculation is expected reads as its result). The floor of an OOM kill stays, it protects the Pod whatever decides.
func onlyTheCalculation(rec *decision.Recommendation, why string) {
	if why == "" {
		why = "the calculation gave no figure for it"
	}
	for _, f := range []*decision.Field{&rec.CPUMilli, &rec.MemoryBytes, &rec.Replicas, &rec.GPU} {
		if f.Source == decision.SourceFallback || f.Source == decision.SourceAlgorithm || spokeOfAForecast(*f) {
			*f = decision.Field{Source: decision.SourceOriginal, Reason: "recommendation mode: " + why + "; the value the workload has stays"}
		}
	}
}

// spokeOfAForecast says a figure was left as it is with the sentence of the forecast mode.
func spokeOfAForecast(f decision.Field) bool {
	return f.Source == decision.SourceOriginal && strings.HasPrefix(f.Reason, "no usable prediction")
}

// ruleNeed puts what the calculation of the recommendation mode asks for where the need of a forecast is shown (the "need" window of the module).
func ruleNeed(n *NeedDetail, rd *model.RuleDecision) {
	if n == nil {
		return
	}
	// a range of replicas out of forecasts says nothing about a module that does not follow them
	n.Basis, n.Algorithm, n.RangeNote = "rule", "", ""
	n.Replicas.Advice, n.Replicas.SuggestMin, n.Replicas.SuggestMax = "", 0, 0
	if rd == nil {
		return
	}
	if rd.CPUSet {
		n.CPU.Needed = rd.CPURecommendedMilli
		n.CPU.Bound = bounded(n.CPU.Needed, n.CPU.Recommended, n.CPU.Min, n.CPU.Max)
	}
	if rd.MemorySet {
		n.Memory.Needed = rd.MemoryRecommendedBytes
		n.Memory.Bound = bounded(n.Memory.Needed, n.Memory.Recommended, n.Memory.Min, n.Memory.Max)
	}
	if rd.ReplicasSet {
		n.Replicas.Needed = int64(rd.RecommendedReplicas)
		n.Replicas.Bound = bounded(n.Replicas.Needed, n.Replicas.Recommended, n.Replicas.Min, n.Replicas.Max)
		if rd.CurrentReplicas > 0 {
			n.Replicas.Current = int64(rd.CurrentReplicas)
		}
	}
	// the figures the formula was worked out with are the ones to read its result against
	if rd.CPUCurrentMilli > 0 {
		n.CPU.Current, n.CurrentFrom = rd.CPUCurrentMilli, "calculation"
	}
	if rd.MemoryCurrentBytes > 0 {
		n.Memory.Current, n.CurrentFrom = rd.MemoryCurrentBytes, "calculation"
	}
	n.Total = totalsOfTheRunningPods(n)
}

// totalsOfTheRunningPods are the totals of a calculation of the recommendation mode: the Pods that run times the figure of one Pod of each column. The replicas the formula
// asks for are the other way to the same end, worked out with the Requests as they are, so they are not multiplied with the recommended Requests.
func totalsOfTheRunningPods(n *NeedDetail) NeedTotals {
	pods := n.Replicas.Current
	return NeedTotals{
		NeededCPUMilli: pods * n.CPU.Needed, RecommendedCPUMilli: pods * n.CPU.Recommended, CurrentCPUMilli: pods * n.CPU.Current,
		NeededMemoryBytes: pods * n.Memory.Needed, RecommendedMemoryBytes: pods * n.Memory.Recommended, CurrentMemoryBytes: pods * n.Memory.Current,
	}
}

// PipelineResult is what one pipeline run did and what went wrong. Each step reports its own error; a failing step
// does not stop the following ones that can still work from stored data.
type PipelineResult struct {
	Collect   []CollectResult       `json:"collect,omitempty"`
	Predict   []PredictOutcome      `json:"predict,omitempty"`
	Recommend *model.Recommendation `json:"recommend,omitempty"`
	Errors    []string              `json:"errors,omitempty"`
}

// RunCollect collects the newest samples of the sources of one module and forecasts nothing: the measured load of now is what a decision
// made between two scheduled runs needs, and the forecasts of the last run are still good.
func (s *Service) RunCollect(ctx context.Context, moduleID uint) (*PipelineResult, error) {
	lock := s.pipelineLock(moduleID)
	lock.Lock()
	defer lock.Unlock()
	a, err := s.Modules.Get(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	res := &PipelineResult{}
	s.collectInto(ctx, a, res)
	return res, nil
}

// collectInto collects the history of the sources of a module into res, with the errors it met.
func (s *Service) collectInto(ctx context.Context, a *model.ForecastModule, res *PipelineResult) {
	if collected, err := s.Collect(ctx, a.ID); err != nil {
		res.Errors = append(res.Errors, a.Name+" collect: "+err.Error())
	} else {
		res.Collect = collected
		for _, c := range collected {
			if c.Error != "" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s collect %s: %s", a.Name, c.Metric, c.Error))
			}
		}
	}
}

// RunData performs the scheduled data work of one module: collect the history of its sources, then run every
// enabled algorithm on it. It reports the algorithm forecasts that failed in failed, keyed by algorithm and source.
func (s *Service) RunData(ctx context.Context, moduleID uint, failed map[string]string) (*PipelineResult, error) {
	lock := s.pipelineLock(moduleID)
	lock.Lock()
	defer lock.Unlock()
	a, err := s.Modules.Get(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	res := &PipelineResult{}
	s.collectInto(withPhase(ctx, 0, 2), a, res)
	if predicted, err := s.Predict(withPhase(ctx, 1, 2), a.ID); errors.Is(err, ErrPredictionOff) {
		// not an error: the module is not asked to forecast
	} else if err != nil {
		res.Errors = append(res.Errors, a.Name+" predict: "+err.Error())
	} else {
		res.Predict = predicted
		for _, p := range predicted {
			if p.Status == StatusFailed {
				res.Errors = append(res.Errors, fmt.Sprintf("%s predict %s %s: %s", a.Name, p.AlgorithmID, p.Metric, p.Reason))
				if failed != nil {
					failed[pairKey(p.AlgorithmID, p.Metric)] = p.Reason
				}
			}
		}
	}
	return res, nil
}

// RunModule performs the scheduled work of one module once its data has run: outside observe mode, decide a
// recommendation, then fold the cycle into the run state. failed says which algorithm forecasts failed in this cycle.
func (s *Service) RunModule(ctx context.Context, moduleID uint, failed map[string]string, cycleErrors []string) (*PipelineResult, error) {
	lock := s.pipelineLock(moduleID)
	lock.Lock()
	defer lock.Unlock()
	m, err := s.Modules.Get(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	res := &PipelineResult{Errors: append([]string(nil), cycleErrors...)}
	health := cycleHealth{Errors: res.Errors}
	if m.Mode != model.ModeObserve {
		if err := s.refreshRule(ctx, m); err != nil {
			res.Errors = append(res.Errors, "recommendation mode calculation: "+err.Error())
			health.Errors = res.Errors
		}
		if rec, detail, err := s.recommend(ctx, m.ID, failed, true); err != nil {
			res.Errors = append(res.Errors, "recommend: "+err.Error())
			health.Errors = res.Errors
		} else {
			res.Recommend = rec
			health.Degraded = detail.Degraded
		}
	}
	s.updateRunState(ctx, m.ID, s.now(), health)
	return res, nil
}

// RunPipeline runs a module end to end: its data and every algorithm, then the module itself.
func (s *Service) RunPipeline(ctx context.Context, moduleID uint) (*PipelineResult, error) {
	failed := map[string]string{}
	data, err := s.RunData(ctx, moduleID, failed)
	if err != nil {
		return nil, err
	}
	out := &PipelineResult{Collect: data.Collect, Predict: data.Predict, Errors: data.Errors}
	mod, err := s.RunModule(ctx, moduleID, failed, out.Errors)
	if err != nil {
		return nil, err
	}
	out.Recommend, out.Errors = mod.Recommend, mod.Errors
	return out, nil
}

// resourceOfField maps a recommendation field to the resource that drives it.
var resourceOfField = map[string]string{"cpu": model.ResourceCPU, "memory": model.ResourceMemory, "gpu": model.ResourceGPU, "replicas": model.ResourceReplicas}

// latestValue is the newest stored sample of a source.
func (s *Service) latestValue(ctx context.Context, a *model.AlgorithmRun, key string) (float64, bool) {
	series, err := s.Samples.Series(ctx, a.ID, key)
	if err != nil {
		return 0, false
	}
	at, ok, err := s.Samples.Latest(ctx, series.ID)
	if err != nil || !ok {
		return 0, false
	}
	rows, err := s.Samples.Range(ctx, series.ID, at, at)
	if err != nil || len(rows) == 0 {
		return 0, false
	}
	return rows[len(rows)-1].Value, true
}

// sourceDetails describes the metric sources of a module for the explanation. A source whose mapping or datasource can
// no longer be read is still listed, without them: an explanation never fails the recommendation.
func (s *Service) sourceDetails(ctx context.Context, m *model.ForecastModule) []SourceDetail {
	sources, err := s.Modules.Sources(ctx, m.ID)
	if err != nil {
		return nil
	}
	out := make([]SourceDetail, 0, len(sources))
	names := map[uint]string{}
	for _, src := range sources {
		if src.IsDisplay() {
			continue // what is only shown is no part of the recommendation
		}
		d := SourceDetail{Key: src.Key, Name: src.Name, Kind: src.Kind, Resource: src.Resource, Enabled: src.Enabled, Stat: src.Stat, Basis: src.Basis, Scale: src.Scale}
		if mapping, err := s.Mappings.GetByID(ctx, src.MappingID); err == nil && mapping != nil {
			d.Query, d.Level, d.Unit, d.Step = mapping.Query, mapping.Level, mapping.Unit, mapping.StepSeconds
			name, ok := names[mapping.DatasourceID]
			if !ok {
				if ds, err := s.Datasources.GetByID(ctx, mapping.DatasourceID); err == nil && ds != nil {
					name = ds.Name
				}
				names[mapping.DatasourceID] = name
			}
			d.Datasource = name
		}
		out = append(out, d)
	}
	return out
}

// holdFixedResult keeps the last result of the algorithm a module is fixed to when that algorithm has nothing usable for a field right now
// (a failed cycle, a gap in the data), instead of sending the field to the default configuration at once and back a cycle later: the
// replicas and requests of the workload would jump twice for a pause that may last a minute. The result is held while the algorithm's own
// newest forecast is no older than FixedGraceFactor times the TTL; after that the fallback chain takes over, as before. Only a field the
// previous recommendation took from an algorithm is held, and the note says what is being held and until when. It returns the
// notes by field; the caller marks them as degraded (code held_last), because the field is not from a fresh forecast.
func (s *Service) holdFixedResult(m *model.ForecastModule, now time.Time, ttl time.Duration, detail *RecommendDetail, prev *model.Recommendation,
	rec *decision.Recommendation, expected map[string]bool) map[string]string {
	notes := map[string]string{}
	if m.PredictMode != model.PredictFixed || prev == nil || ttl <= 0 {
		return notes
	}
	var newest time.Time
	for _, c := range detail.Considered {
		if c.AlgorithmID == m.PredictAlgorithm && c.PredictionTime.After(newest) {
			newest = c.PredictionTime
		}
	}
	if newest.IsZero() {
		return notes
	}
	until := newest.Add(model.FixedGraceFactor * ttl)
	if now.After(until) {
		return notes
	}
	hold := func(field string, f *decision.Field, set bool, value int64, source string) {
		fallsBack := f.Source == decision.SourceFallback || f.Source == decision.SourceOriginal
		if !expected[field] || !fallsBack || !set || source != string(decision.SourceAlgorithm) {
			return
		}
		why := f.Reason
		*f = decision.Field{Set: true, Value: value, Source: decision.SourceAlgorithm, Detail: prev.Algorithm,
			Reason: fmt.Sprintf("held: the last result of %s, because it has no usable forecast right now (%s)", m.PredictAlgorithm, why)}
		notes[field] = fmt.Sprintf("%s has no usable forecast right now: its last result is held until %s (%d x the TTL after its newest forecast), then the default applies",
			m.PredictAlgorithm, until.UTC().Format("15:04:05 UTC"), model.FixedGraceFactor)
	}
	hold("cpu", &rec.CPUMilli, prev.CPUSet, prev.CPUMilli, prev.CPUSource)
	hold("memory", &rec.MemoryBytes, prev.MemorySet, prev.MemoryBytes, prev.MemorySource)
	hold("replicas", &rec.Replicas, prev.ReplicasSet, int64(prev.Replicas), prev.ReplicasSource)
	hold("gpu", &rec.GPU, prev.GPUSet, int64(prev.GPU), prev.GPUSource)
	return notes
}

// resourceIsWorkloadTotal says every forecast source of a resource returns the workload total (all the Pods added up), so a value of it is
// not the value of one Pod. A resource with no forecast source, or with one that is per Pod or per container, is not.
func (s *Service) resourceIsWorkloadTotal(ctx context.Context, bs boundSet, resource string) bool {
	refs := bs.forecastOfResource(resource)
	if len(refs) == 0 {
		return false
	}
	for _, ref := range refs {
		if !s.workloadLevel(ctx, ref.Inst, ref.Src.Key) {
			return false
		}
	}
	return true
}

// perPodInputs is the decision input with the CPU and the memory of the sources that are workload totals spread over pods Pods: the value
// of one Pod. When the replicas were solved with a target utilization (0 < util < 1) the Pod is sized for that load level, the same one the
// replica count assumed: its request is its share of the load divided by util, and that replaces the headroom ratio (two margins on one figure
// would size the Pod twice). Without it the headroom ratio applies as before. The candidates are copied; the input given is not changed.
func perPodInputs(in decision.Inputs, cpuTotal, memTotal bool, pods int, util float64) decision.Inputs {
	divisor := float64(pods)
	sized := util > 0 && util < 1
	if sized {
		divisor *= util
	}
	share := func(list []decision.Candidate) []decision.Candidate {
		out := make([]decision.Candidate, len(list))
		for i, c := range list {
			c.Peak /= divisor
			out[i] = c
		}
		return out
	}
	out := in
	if sized && (cpuTotal || memTotal) {
		out.Policy.HeadroomRatio = 1
	}
	if cpuTotal {
		out.CPUCores = share(in.CPUCores)
	}
	if memTotal {
		out.MemoryBytes = share(in.MemoryBytes)
	}
	return out
}
