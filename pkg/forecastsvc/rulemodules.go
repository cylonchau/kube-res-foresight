package forecastsvc

import (
	"context"
	"sort"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// The states of the calculation of a module of the recommendation mode: how its newest cycle went (model.RunComputed, RunUncertain, RunFailed), or why there is none.
const (
	// RuleStateDisabled is a module that is switched off: the background task does not calculate it.
	RuleStateDisabled = "disabled"
	// RuleStateWaiting is a module that is on and has no cycle yet: the next run of the task makes the first.
	RuleStateWaiting = "waiting"
)

// RuleModule is a module of the recommendation mode with how its calculation goes: its newest cycle and the result at the basis it has chosen.
type RuleModule struct {
	ModuleID     uint   `json:"module_id"`
	Name         string `json:"name"`
	Cluster      string `json:"cluster"`
	Namespace    string `json:"namespace"`
	Workload     string `json:"workload"`
	WorkloadKind string `json:"workload_kind"`
	Enabled      bool   `json:"enabled"`
	Mode         string `json:"mode"`
	// Caliber is the basis of the module and Period its statistics window, as they are set now.
	Caliber string `json:"caliber"`
	Period  string `json:"period"`
	// State is the outcome of the newest cycle, or disabled or waiting when there is none to speak of.
	State string `json:"state"`
	// Run is the record of the newest cycle (nil when there is none) and Result what it gave at the basis the module had chosen (nil when it gave nothing).
	Run    *model.RecommendationRun    `json:"run,omitempty"`
	Result *model.RecommendationResult `json:"result,omitempty"`
	// Results are what the newest cycle gave at every basis (P90, P95, P99, MAX).
	Results []*model.RecommendationResult `json:"results,omitempty"`
}

// RuleModules are the modules that follow the recommendation mode, by name, whether or not they have been calculated yet.
func (s *Service) RuleModules(ctx context.Context) ([]*RuleModule, error) {
	modules, err := s.Modules.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	var following []*model.ForecastModule
	var ids []uint
	for _, m := range modules {
		if m.FollowsRule() {
			following, ids = append(following, m), append(ids, m.ID)
		}
	}
	out := make([]*RuleModule, 0, len(following))
	if len(following) == 0 {
		return out, nil
	}
	runs := map[uint]*model.RecommendationRun{}
	cycles := map[uint][]*model.RecommendationResult{}
	if s.Results != nil {
		if runs, err = s.Results.LatestRuns(ctx, ids); err != nil {
			return nil, err
		}
		if cycles, err = s.Results.LatestCycles(ctx, ids); err != nil {
			return nil, err
		}
	}
	for _, m := range following {
		row := &RuleModule{ModuleID: m.ID, Name: m.Name, Cluster: m.Cluster, Namespace: m.Namespace, Workload: m.Workload, WorkloadKind: m.WorkloadKind, Enabled: m.Enabled, Mode: m.Mode,
			Caliber: model.CaliberName(m.RecCaliber), Period: periodLabel(s.recMinutes(ctx, m)), Run: runs[m.ID]}
		row.Results = cycles[m.ID]
		for _, r := range cycles[m.ID] {
			if r.Adopted {
				row.Result = r
			}
		}
		switch {
		case !m.Enabled:
			row.State = RuleStateDisabled
		case row.Run == nil:
			row.State = RuleStateWaiting
		default:
			row.State = row.Run.Status
		}
		out = append(out, row)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
