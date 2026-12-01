package forecastsvc

import (
	"context"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
)

// Where the resource class of a module comes from.
const (
	// ClassFromModule is the class set on the module.
	ClassFromModule = "module"
	// ClassFromUsage is the class worked out of the use measured.
	ClassFromUsage = "usage"
	// ClassFromGPU is the GPU class of a module whose Pods ask for GPUs (the least or the default GPUs of the module).
	ClassFromGPU = "gpu_request"
)

// ClassRules are the thresholds of the resource classes, from the system parameters, and the shares of the Requests the percentiles aim at (what MAX weighs them by).
type ClassRules struct {
	// CPUBelow and MemoryFrom are memory per core (GiB): below the first the module is CPU-intensive, from the second memory-intensive, between them balanced.
	CPUBelow   float64
	MemoryFrom float64
	// GPUFrom is the GPUs one Pod uses from which the module is GPU-intensive (0.5 = half a card).
	GPUFrom float64
	// Targets are the shares of the Requests P90, P95 and P99 aim at.
	Targets [3]float64
}

// ModuleClass is the resource class of a module at one basis (P90, P95, P99 or MAX), with what it comes from. There is one way of working it out and every page, the recommendation,
// its records and the node pool recommendation use it.
//
// The class compares the two needs of one Pod with each other: memory per CPU core, against the thresholds. It does not look at either figure on its own, nor at the Requests the Pod has.
type ModuleClass struct {
	// Class is one of model.ResourceClasses, "" when it is not evaluated yet.
	Class string `json:"class"`
	From  string `json:"from,omitempty"`
	// Caliber is the basis: P90, P95, P99 or MAX.
	Caliber string `json:"caliber"`
	// CPUCores, MemoryBytes and GPUCards are the figures of one Pod the class was worked out of: the use at the percentile of the basis; for MAX the largest need of the three
	// percentiles (the use over the share of the Requests that percentile aims at), and CPUAt and MemoryAt name the percentile that gave each.
	CPUCores    float64 `json:"cpu_cores,omitempty"`
	MemoryBytes float64 `json:"memory_bytes,omitempty"`
	GPUCards    float64 `json:"gpu_cards,omitempty"`
	CPUAt       string  `json:"cpu_at,omitempty"`
	MemoryAt    string  `json:"memory_at,omitempty"`
	// GiBPerCore is the memory over the CPU; CPUBelow, MemoryFrom and GPUFrom the thresholds it was held against.
	GiBPerCore float64    `json:"gib_per_core,omitempty"`
	CPUBelow   float64    `json:"cpu_below"`
	MemoryFrom float64    `json:"memory_from"`
	GPUFrom    float64    `json:"gpu_from"`
	Period     string     `json:"period,omitempty"`
	At         *time.Time `json:"at,omitempty"`
}

// ClassRulesOf are the rules in force for a module: the thresholds of the platform and the shares the module aims its percentiles at.
func (s *Service) ClassRulesOf(ctx context.Context, m *model.ForecastModule) ClassRules {
	return classRules(float64(s.Count(ctx, timing.ClassCPUBelow)), float64(s.Count(ctx, timing.ClassMemoryFrom)), float64(s.Count(ctx, timing.ClassGPUFrom))/100,
		moduleParams(s.OverprovisionParams(ctx), m))
}

func classRules(cpuBelow, memoryFrom, gpuFrom float64, p overprovision.Params) ClassRules {
	return ClassRules{CPUBelow: cpuBelow, MemoryFrom: memoryFrom, GPUFrom: gpuFrom, Targets: [3]float64{p.P90.Target, p.P95.Target, p.P99.Target}}
}

// figureAt is the figure of one resource at a basis, and for MAX the percentile it comes from. values are the use at P90, P95 and P99.
func figureAt(values [3]float64, targets [3]float64, caliber string) (float64, string) {
	names := [3]string{model.CaliberP90, model.CaliberP95, model.CaliberP99}
	for i, name := range names {
		if caliber == name {
			return values[i], ""
		}
	}
	best, from := 0.0, ""
	for i, v := range values {
		target := targets[i]
		if target <= 0 {
			continue
		}
		if need := v / target; need > best {
			best, from = need, names[i]
		}
	}
	return best, from
}

// classAt is the class of a module at a basis (P90, P95, P99 or MAX) out of its newest calculation (nil when it has none). It is pure.
func classAt(m *model.ForecastModule, last *model.RuleDecision, caliber string, r ClassRules) ModuleClass {
	out := ModuleClass{Caliber: caliber, CPUBelow: r.CPUBelow, MemoryFrom: r.MemoryFrom, GPUFrom: r.GPUFrom}
	if last != nil {
		cpu, cpuAt := figureAt([3]float64{last.CPUP90, last.CPUP95, last.CPUP99}, r.Targets, caliber)
		memory, memoryAt := figureAt([3]float64{last.MemoryP90, last.MemoryP95, last.MemoryP99}, r.Targets, caliber)
		gpu, _ := figureAt([3]float64{last.GPUP90, last.GPUP95, last.GPUP99}, r.Targets, caliber)
		if caliber == model.CaliberMax {
			// the cards a Pod uses are held against the threshold as they were measured, not weighed by a share
			gpu = max(last.GPUP90, last.GPUP95, last.GPUP99)
		}
		at := last.CheckedAt
		if cpu > 0 && memory > 0 {
			out.CPUCores, out.MemoryBytes, out.CPUAt, out.MemoryAt = cpu, memory, cpuAt, memoryAt
			out.GiBPerCore = memory / (1 << 30) / cpu
			out.From, out.Period, out.At = ClassFromUsage, last.Period, &at
			switch {
			case out.GiBPerCore >= r.MemoryFrom:
				out.Class = model.ResourceClassMemory
			case out.GiBPerCore < r.CPUBelow:
				out.Class = model.ResourceClassCPU
			default:
				out.Class = model.ResourceClassBalanced
			}
		}
		if gpu > 0 {
			out.GPUCards, out.Period, out.At = gpu, last.Period, &at
			if r.GPUFrom > 0 && gpu >= r.GPUFrom {
				out.Class, out.From = model.ResourceClassGPU, ClassFromUsage
			}
		}
	}
	// a Pod that asks for GPUs can only run on nodes that have them
	if m.MinGPU > 0 || m.FallbackGPU > 0 {
		out.Class, out.From = model.ResourceClassGPU, ClassFromGPU
	}
	// what is set on the module wins; the measured figures stay beside it, to be read against it
	if m.ResourceClass != "" {
		out.Class, out.From = m.ResourceClass, ClassFromModule
	}
	return out
}

// latestRule is the newest calculation of a module, nil when it has none.
func (s *Service) latestRule(ctx context.Context, moduleID uint) (*model.RuleDecision, error) {
	if s.Rules == nil {
		return nil, nil
	}
	return s.Rules.Latest(ctx, moduleID)
}

// ClassOf is the resource class of a module now, at the basis of the module.
func (s *Service) ClassOf(ctx context.Context, m *model.ForecastModule) (ModuleClass, error) {
	last, err := s.latestRule(ctx, m.ID)
	return classAt(m, last, model.CaliberName(m.RecCaliber), s.ClassRulesOf(ctx, m)), err
}

// ClassesByCaliber is the resource class of a module at each of the four bases.
func (s *Service) ClassesByCaliber(ctx context.Context, m *model.ForecastModule) (map[string]ModuleClass, error) {
	last, err := s.latestRule(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	rules := s.ClassRulesOf(ctx, m)
	out := make(map[string]ModuleClass, len(model.ResultCalibers))
	for _, c := range model.ResultCalibers {
		out[c] = classAt(m, last, c, rules)
	}
	return out, nil
}

// ClassesOf are the resource classes of the modules, by module id, at the basis given ("" takes the basis of each module).
func (s *Service) ClassesOf(ctx context.Context, modules []*model.ForecastModule, caliber string) (map[uint]ModuleClass, error) {
	tables, err := s.ClassTables(ctx, modules)
	if err != nil {
		return nil, err
	}
	out := make(map[uint]ModuleClass, len(modules))
	for _, m := range modules {
		basis := caliber
		if basis == "" {
			basis = model.CaliberName(m.RecCaliber)
		}
		out[m.ID] = tables[m.ID][basis]
	}
	return out, nil
}

// ClassTables are the resource classes of the modules at each of the four bases, by module id.
func (s *Service) ClassTables(ctx context.Context, modules []*model.ForecastModule) (map[uint]map[string]ModuleClass, error) {
	latest := map[uint]*model.RuleDecision{}
	if s.Rules != nil && len(modules) > 0 {
		var err error
		if latest, err = s.Rules.LatestOfAll(ctx); err != nil {
			return nil, err
		}
	}
	// the thresholds are the platform's and are read once; only the shares a module aims at are its own
	cpuBelow, memoryFrom, gpuFrom := float64(s.Count(ctx, timing.ClassCPUBelow)), float64(s.Count(ctx, timing.ClassMemoryFrom)), float64(s.Count(ctx, timing.ClassGPUFrom))/100
	platform := s.OverprovisionParams(ctx)
	out := make(map[uint]map[string]ModuleClass, len(modules))
	for _, m := range modules {
		rules := classRules(cpuBelow, memoryFrom, gpuFrom, moduleParams(platform, m))
		table := make(map[string]ModuleClass, len(model.ResultCalibers))
		for _, c := range model.ResultCalibers {
			table[c] = classAt(m, latest[m.ID], c, rules)
		}
		out[m.ID] = table
	}
	return out, nil
}
