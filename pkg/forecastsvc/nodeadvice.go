package forecastsvc

import (
	"context"
	"fmt"
	"math"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/nodepool"
)

// NodeAdvice is the kind of node the Pod of a module suits, beside the recommendation of the resource dashboard: from the CPU and memory the recommendation asks of one Pod (the use it was
// worked out of, at the basis of the module). A Pod with a lot of memory for its CPU suits memory-intensive nodes, else CPU-intensive ones; with node pools configured, the pool whose
// nodes the Pod fills best is named too.
type NodeAdvice struct {
	// Kind is model.NodePoolCPU or model.NodePoolMemory; Set says it is the resource class set on the module, else it is worked out of the Pod.
	Kind string `json:"kind"`
	Set  bool   `json:"set"`
	// GiBPerCore is the memory of the recommended Pod over its CPU, Threshold the ratio from which a Pod counts as memory-intensive (a system parameter).
	GiBPerCore  float64 `json:"gib_per_core"`
	Threshold   float64 `json:"threshold"`
	CPUMilli    int64   `json:"cpu_milli"`
	MemoryBytes int64   `json:"memory_bytes"`
	// Caliber is the basis the figures of the Pod were taken at ("" = MAX).
	Caliber string `json:"caliber"`
	// Pools is the pool recommended among the configured ones (nil when none is configured and switched on for the cluster of the module).
	Pools *nodepool.Choice `json:"pools,omitempty"`
}

// nodeAdviceOf works the advice out of the recommendation of an analysis; nil when the analysis recommends no CPU or no memory for the Pod.
func (s *Service) nodeAdviceOf(ctx context.Context, m *model.ForecastModule, rec *WindowOverprovision) *NodeAdvice {
	if rec == nil || rec.CPU == nil || rec.Memory == nil {
		return nil
	}
	cores, _, _ := atCaliber(rec.CPU, m.RecCaliber)
	bytes, _, _ := atCaliber(rec.Memory, m.RecCaliber)
	if cores <= 0 || bytes <= 0 {
		return nil
	}
	out := &NodeAdvice{GiBPerCore: bytes / (1 << 30) / cores, Threshold: s.memoryHeavyFrom(ctx),
		CPUMilli: int64(math.Ceil(cores * 1000)), MemoryBytes: int64(math.Ceil(bytes)), Caliber: m.RecCaliber, Set: m.ResourceClass != ""}
	out.Kind = resourceClass(m, out.CPUMilli, out.MemoryBytes, out.Threshold)
	if s.NodePools != nil {
		pools, err := s.NodePools.Enabled(ctx)
		if err != nil {
			out.Pools = &nodepool.Choice{Reason: fmt.Sprintf("the node pools could not be read: %v", err)}
			return out
		}
		for _, p := range pools {
			if p.Cluster == "" || p.Cluster == m.Cluster {
				choice := nodepool.Pick(pools, m.Cluster, nodepool.Demand{CPUMilli: out.CPUMilli, MemoryBytes: out.MemoryBytes, Class: out.Kind})
				out.Pools = &choice
				break
			}
		}
	}
	return out
}
