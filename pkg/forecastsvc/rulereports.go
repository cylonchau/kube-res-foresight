package forecastsvc

import (
	"context"
	"sort"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// The reports of the recommendation mode: the history of its results, how they held against the use that followed, and the ranking of the bases by that. Nothing here reads the
// forecasts of the algorithms.

// historyPoints is the most points of one line of the history chart.
const historyPoints = 400

// RuleHistoryPoint is one cycle of one basis on the chart; a figure that was not recommended is nil.
type RuleHistoryPoint struct {
	At          int64  `json:"at"`
	CPUMilli    *int64 `json:"cpu_milli"`
	MemoryBytes *int64 `json:"memory_bytes"`
	Replicas    *int   `json:"replicas"`
	Certain     bool   `json:"certain"`
	Adopted     bool   `json:"adopted"`
}

// RuleHistory is the history of a module: a line per basis, and the line of what the workload had at each cycle.
type RuleHistory struct {
	ModuleID uint                           `json:"module_id"`
	From     time.Time                      `json:"from"`
	To       time.Time                      `json:"to"`
	Series   map[string][]*RuleHistoryPoint `json:"series"`
	Current  []*RuleHistoryPoint            `json:"current"`
	// LatestAt is when the newest stored result of the module was calculated, so a page whose range holds none can say where they are.
	LatestAt *time.Time `json:"latest_at,omitempty"`
}

// historyOf shapes the rows of a module (oldest first) into the lines of the chart, thinned to historyPoints cycles. It is pure.
func historyOf(rows []*model.RecommendationResult) (series map[string][]*RuleHistoryPoint, current []*RuleHistoryPoint) {
	series = map[string][]*RuleHistoryPoint{}
	for _, c := range model.ResultCalibers {
		series[c] = []*RuleHistoryPoint{}
	}
	current = []*RuleHistoryPoint{}
	var cycles []time.Time
	for _, r := range rows {
		if len(cycles) == 0 || !cycles[len(cycles)-1].Equal(r.ComputedAt) {
			cycles = append(cycles, r.ComputedAt)
		}
	}
	// every stride-th cycle counted from the newest, so the newest is always on the chart
	stride := (len(cycles) + historyPoints - 1) / historyPoints
	keep := map[int64]bool{}
	for i := len(cycles) - 1; i >= 0; i -= max(stride, 1) {
		keep[cycles[i].UnixNano()] = true
	}
	for _, r := range rows {
		if !keep[r.ComputedAt.UnixNano()] {
			continue
		}
		p := &RuleHistoryPoint{At: r.ComputedAt.Unix(), Certain: r.Certain, Adopted: r.Adopted}
		if r.CPUSet {
			v := r.CPUMilli
			p.CPUMilli = &v
		}
		if r.MemorySet {
			v := r.MemoryBytes
			p.MemoryBytes = &v
		}
		if r.ReplicasSet {
			v := r.Replicas
			p.Replicas = &v
		}
		series[r.Caliber] = append(series[r.Caliber], p)
		if len(current) == 0 || current[len(current)-1].At != p.At {
			now := &RuleHistoryPoint{At: p.At, Certain: true}
			if v := r.CPUCurrentMilli; v > 0 {
				now.CPUMilli = &v
			}
			if v := r.MemoryCurrentBytes; v > 0 {
				now.MemoryBytes = &v
			}
			if v := r.CurrentReplicas; v > 0 {
				now.Replicas = &v
			}
			current = append(current, now)
		}
	}
	return series, current
}

// RuleHistoryOf reads the history of a module between two times, with the cycles of the RuleMaxAge before the window: the result in force when the window starts
// was worked out before it, and the lines of the chart start with it.
func (s *Service) RuleHistoryOf(ctx context.Context, moduleID uint, from, to time.Time) (*RuleHistory, error) {
	if _, err := s.Modules.Get(ctx, moduleID); err != nil {
		return nil, err
	}
	since := from.Add(-RuleMaxAge)
	rows, err := s.Results.Series(ctx, rdb.ResultFilter{ModuleID: moduleID, Since: &since, Until: &to})
	if err != nil {
		return nil, err
	}
	out := &RuleHistory{ModuleID: moduleID, From: from, To: to}
	out.Series, out.Current = historyOf(rows)
	latest, err := s.Results.LatestCycles(ctx, []uint{moduleID})
	if err != nil {
		return nil, err
	}
	if cycle := latest[moduleID]; len(cycle) > 0 {
		at := cycle[0].ComputedAt
		out.LatestAt = &at
	}
	return out, nil
}

// RankedCaliber is the score of one basis with its place: the share of the evaluations that fitted comes first, then the less that was left unused.
type RankedCaliber struct {
	*rdb.CaliberScore
	Rank      int     `json:"rank"`
	CoverRate float64 `json:"cover_rate"`
	Module    string  `json:"module,omitempty"`
}

// spare is the mean share left unused over the resources that were checked.
func spare(s *rdb.CaliberScore) float64 {
	total, n := 0.0, 0
	if s.CPUChecked > 0 {
		total, n = total+s.CPUSpare, n+1
	}
	if s.MemoryChecked > 0 {
		total, n = total+s.MemorySpare, n+1
	}
	if n == 0 {
		return 0
	}
	return total / float64(n)
}

// rankCalibers orders the scores and numbers them. It is pure.
func rankCalibers(scores []*rdb.CaliberScore) []*RankedCaliber {
	out := make([]*RankedCaliber, 0, len(scores))
	for _, s := range scores {
		r := &RankedCaliber{CaliberScore: s}
		if s.Evaluations > 0 {
			r.CoverRate = float64(s.Covered) / float64(s.Evaluations)
		}
		out = append(out, r)
	}
	order := map[string]int{}
	for i, c := range model.ResultCalibers {
		order[c] = i
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if d := a.CoverRate - b.CoverRate; d > 1e-9 || d < -1e-9 {
			return a.CoverRate > b.CoverRate
		}
		if d := spare(a.CaliberScore) - spare(b.CaliberScore); d > 1e-9 || d < -1e-9 {
			return spare(a.CaliberScore) < spare(b.CaliberScore)
		}
		if a.Evaluations != b.Evaluations {
			return a.Evaluations > b.Evaluations
		}
		return order[a.Caliber] < order[b.Caliber]
	})
	for i, r := range out {
		r.Rank = i + 1
	}
	return out
}

// RuleEffectRow is the effect of the recommendation mode on one module over a period.
type RuleEffectRow struct {
	ModuleID  uint   `json:"module_id"`
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Workload  string `json:"workload"`
	Mode      string `json:"mode"`
	Enabled   bool   `json:"enabled"`
	// Following says the module is in the recommendation mode now; one that left it is listed for what it made while it was.
	Following bool `json:"following"`
	// Caliber is the basis the module has chosen now.
	Caliber string `json:"caliber"`
	// Latest is the result of the chosen basis in the newest cycle (nil when there is none).
	Latest *model.RecommendationResult `json:"latest"`
	// Computed, Uncertain and Failed count the cycles of the period.
	Computed  int64 `json:"computed"`
	Uncertain int64 `json:"uncertain"`
	Failed    int64 `json:"failed"`
	// Actual is the score of the chosen basis over the period; Best the basis that ranks first (nil when nothing was evaluated).
	Actual *RankedCaliber `json:"actual"`
	Best   *RankedCaliber `json:"best"`
	// Results is what the newest cycle gave at every basis and Calibers how each basis did over the period, best first: the report of one module.
	Results  []*model.RecommendationResult `json:"results"`
	Calibers []*RankedCaliber              `json:"calibers"`
}

// RuleEffect reports the recommendation mode module by module since a time.
func (s *Service) RuleEffect(ctx context.Context, since time.Time) ([]*RuleEffectRow, error) {
	modules, err := s.Modules.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	scores, err := s.Results.Scores(ctx, rdb.RecEvaluationFilter{Since: &since}, true)
	if err != nil {
		return nil, err
	}
	byModule := map[uint][]*rdb.CaliberScore{}
	for _, sc := range scores {
		byModule[sc.ModuleID] = append(byModule[sc.ModuleID], sc)
	}
	counts, err := s.Results.RunCounts(ctx, since)
	if err != nil {
		return nil, err
	}
	// the modules of the mode, and the ones that left it with cycles or evaluations in the period: what was made stays readable
	var ids []uint
	var chosen []*model.ForecastModule
	for _, m := range modules {
		if m.FollowsRule() || counts[m.ID] != nil || len(byModule[m.ID]) > 0 {
			chosen, ids = append(chosen, m), append(ids, m.ID)
		}
	}
	latest, err := s.Results.LatestCycles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*RuleEffectRow, 0, len(chosen))
	for _, m := range chosen {
		row := &RuleEffectRow{ModuleID: m.ID, Name: m.Name, Namespace: m.Namespace, Workload: m.Workload, Mode: m.Mode, Enabled: m.Enabled, Following: m.FollowsRule(), Caliber: model.CaliberName(m.RecCaliber)}
		for _, r := range latest[m.ID] {
			if r.Caliber == row.Caliber {
				row.Latest = r
			}
		}
		if c := counts[m.ID]; c != nil {
			row.Computed, row.Uncertain, row.Failed = c[model.RunComputed], c[model.RunUncertain], c[model.RunFailed]
		}
		ranked := rankCalibers(byModule[m.ID])
		row.Results, row.Calibers = append([]*model.RecommendationResult{}, latest[m.ID]...), ranked
		for _, r := range ranked {
			if r.Caliber == row.Caliber {
				row.Actual = r
			}
		}
		if len(ranked) > 0 {
			row.Best = ranked[0]
		}
		out = append(out, row)
	}
	return out, nil
}
