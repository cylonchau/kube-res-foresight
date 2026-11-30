package forecastsvc

import (
	"context"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
)

// Where the resource class of a module comes from.
const (
	// ClassFromModule is the class set on the module.
	ClassFromModule = "module"
	// ClassFromUsage is the class worked out of the use measured: the memory of a Pod over its CPU, both at P95.
	ClassFromUsage = "usage"
)

// ModuleClass is the resource class of a module, with what it comes from. There is one evaluation for a module and every page, the recommendation, its records and the node pool
// recommendation read it: the class set on the module, else the memory per core of the use of one Pod at P95 in the newest calculation of the module, against the threshold
// of the system parameters. A module with neither has no class yet.
type ModuleClass struct {
	// Class is model.ResourceClassCPU or ResourceClassMemory, "" when it is not evaluated yet.
	Class string `json:"class"`
	From  string `json:"from,omitempty"`
	// CPUCores and MemoryBytes are the use of one Pod at P95 the class was worked out of, GiBPerCore their ratio, Threshold the ratio from which a module is memory-intensive.
	CPUCores    float64    `json:"cpu_cores,omitempty"`
	MemoryBytes float64    `json:"memory_bytes,omitempty"`
	GiBPerCore  float64    `json:"gib_per_core,omitempty"`
	Threshold   float64    `json:"threshold"`
	Period      string     `json:"period,omitempty"`
	At          *time.Time `json:"at,omitempty"`
}

// memoryHeavyFrom is the memory per core (GiB) from which a module counts as memory-intensive.
func (s *Service) memoryHeavyFrom(ctx context.Context) float64 {
	return float64(s.Count(ctx, timing.OPNodeMemoryHeavy))
}

// classOf is the class of a module out of its newest calculation (nil when it has none). It is pure.
func classOf(m *model.ForecastModule, last *model.RuleDecision, threshold float64) ModuleClass {
	out := ModuleClass{Threshold: threshold}
	if last != nil && last.CPUP95 > 0 && last.MemoryP95 > 0 {
		at := last.CheckedAt
		out.CPUCores, out.MemoryBytes, out.Period, out.At = last.CPUP95, last.MemoryP95, last.Period, &at
		out.GiBPerCore = last.MemoryP95 / (1 << 30) / last.CPUP95
		out.From, out.Class = ClassFromUsage, model.ResourceClassCPU
		if out.GiBPerCore >= threshold {
			out.Class = model.ResourceClassMemory
		}
	}
	// what is set on the module wins; the measured figures stay beside it, to be read against it
	if m.ResourceClass != "" {
		out.Class, out.From = m.ResourceClass, ClassFromModule
	}
	return out
}

// ClassOf is the resource class of a module now.
func (s *Service) ClassOf(ctx context.Context, m *model.ForecastModule) (ModuleClass, error) {
	var last *model.RuleDecision
	if s.Rules != nil {
		row, err := s.Rules.Latest(ctx, m.ID)
		if err != nil {
			return classOf(m, nil, s.memoryHeavyFrom(ctx)), err
		}
		last = row
	}
	return classOf(m, last, s.memoryHeavyFrom(ctx)), nil
}

// ClassesOf are the resource classes of the modules, by module id.
func (s *Service) ClassesOf(ctx context.Context, modules []*model.ForecastModule) (map[uint]ModuleClass, error) {
	latest := map[uint]*model.RuleDecision{}
	if s.Rules != nil && len(modules) > 0 {
		var err error
		if latest, err = s.Rules.LatestOfAll(ctx); err != nil {
			return nil, err
		}
	}
	threshold := s.memoryHeavyFrom(ctx)
	out := make(map[uint]ModuleClass, len(modules))
	for _, m := range modules {
		out[m.ID] = classOf(m, latest[m.ID], threshold)
	}
	return out, nil
}
