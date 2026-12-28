package forecastsvc

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/inventory"
)

// ImpactNodes is the cluster capacity and running hosts from the operator's inventory reports.
type ImpactNodes struct {
	Total               int        `json:"total"`
	Ready               int        `json:"ready"`
	ObservedAt          *time.Time `json:"observed_at,omitempty"`
	AllocCPUMilli       int64      `json:"alloc_cpu_milli"`
	AllocMemoryBytes    int64      `json:"alloc_memory_bytes"`
	ReqCPUMilli         int64      `json:"req_cpu_milli"`
	ReqMemoryBytes      int64      `json:"req_memory_bytes"`
	AvgAllocCPUMilli    int64      `json:"avg_alloc_cpu_milli"`
	AvgAllocMemoryBytes int64      `json:"avg_alloc_memory_bytes"`
	HasTrend            bool       `json:"has_trend"`
	StartTotal          int        `json:"start_total"`
	// ObservedDelta is StartTotal - Total (positive means fewer running hosts now than at the start of the window).
	ObservedDelta int `json:"observed_delta"`
}

// ImpactTotals aggregates scaling activity and estimated equivalent host savings across the selected modules over the window.
type ImpactTotals struct {
	Modules               int     `json:"modules"`
	ActiveModules         int     `json:"active_modules"`
	ScaleUpCount          int     `json:"scale_up_count"`
	ScaleDownCount        int     `json:"scale_down_count"`
	PodsAdded             int     `json:"pods_added"`
	PodsReduced           int     `json:"pods_reduced"`
	NetPodsReduced        int     `json:"net_pods_reduced"`
	SavedCPUMilli         int64   `json:"saved_cpu_milli"`
	SavedMemoryBytes      int64   `json:"saved_memory_bytes"`
	EstimatedNodesReduced float64 `json:"estimated_nodes_reduced"`
}

// ModuleImpactRow is one module's scaling activity and estimated equivalent node reduction over the window.
type ModuleImpactRow struct {
	ModuleID              uint       `json:"module_id"`
	Cluster               string     `json:"cluster"`
	Name                  string     `json:"name"`
	Namespace             string     `json:"namespace"`
	WorkloadKind          string     `json:"workload_kind"`
	Workload              string     `json:"workload"`
	ScaleUpCount          int        `json:"scale_up_count"`
	ScaleDownCount        int        `json:"scale_down_count"`
	PodsAdded             int        `json:"pods_added"`
	PodsReduced           int        `json:"pods_reduced"`
	NetPodsReduced        int        `json:"net_pods_reduced"`
	PodCPUMilli           int64      `json:"pod_cpu_milli"`
	PodMemoryBytes        int64      `json:"pod_memory_bytes"`
	SavedCPUMilli         int64      `json:"saved_cpu_milli"`
	SavedMemoryBytes      int64      `json:"saved_memory_bytes"`
	EstimatedNodesReduced float64    `json:"estimated_nodes_reduced"`
	LastAction            string     `json:"last_action,omitempty"`
	LastAt                *time.Time `json:"last_at,omitempty"`
	LastFrom              int        `json:"last_from,omitempty"`
	LastTo                int        `json:"last_to,omitempty"`
}

// ResourceImpact is the answer for the resource dashboard's cluster capacity, scaling activity and estimated node reduction over a window.
type ResourceImpact struct {
	Days    int               `json:"days"`
	Since   time.Time         `json:"since"`
	At      time.Time         `json:"at"`
	Cluster string            `json:"cluster,omitempty"`
	Nodes   ImpactNodes       `json:"nodes"`
	Totals  ImpactTotals      `json:"totals"`
	Modules []ModuleImpactRow `json:"modules"`
}

// ResourceImpact summarises cluster hosts, module scaling executions (pods added/reduced) and estimated equivalent host reduction over the last `days` days.
// Everything is read from stored inventory snapshots and operator scaling executions; nothing calls external networks.
func (s *Service) ResourceImpact(ctx context.Context, days int, cluster string) (*ResourceImpact, error) {
	if days <= 0 {
		days = 7
	}
	if days > 90 {
		days = 90
	}
	cluster = strings.TrimSpace(cluster)
	now := s.now()
	since := now.Add(-time.Duration(days) * 24 * time.Hour)

	out := &ResourceImpact{
		Days:    days,
		Since:   since,
		At:      now,
		Cluster: cluster,
		Modules: []ModuleImpactRow{},
	}

	// Resolve cluster filter for inventory snapshots (default cluster also owns legacy rows with cluster == "").
	var nodeClusters []string
	var allowedModules map[uint]bool
	if cluster != "" {
		nodeClusters = []string{cluster}
		if s.Clusters != nil {
			if cl, err := s.Clusters.ByName(ctx, cluster); err == nil && cl != nil && cl.IsDefault {
				nodeClusters = []string{cluster, ""}
			}
		}
		if ids, err := s.Modules.IDsInCluster(ctx, cluster); err == nil {
			allowedModules = ids
		}
	}

	// 1. Cluster running hosts & capacity from inventory snapshots.
	if s.Inventory != nil {
		nodes, obsAt, err := s.Inventory.LatestNodes(ctx, nodeClusters)
		if err != nil {
			return nil, err
		}
		if len(nodes) > 0 {
			out.Nodes.Total = len(nodes)
			if !obsAt.IsZero() {
				t := obsAt
				out.Nodes.ObservedAt = &t
			}
			for _, n := range nodes {
				if n.Ready {
					out.Nodes.Ready++
				}
				out.Nodes.AllocCPUMilli += n.AllocCPUMilli
				out.Nodes.AllocMemoryBytes += n.AllocMemoryBytes
				out.Nodes.ReqCPUMilli += n.ReqCPUMilli
				out.Nodes.ReqMemoryBytes += n.ReqMemoryBytes
			}
			out.Nodes.AvgAllocCPUMilli = out.Nodes.AllocCPUMilli / int64(len(nodes))
			out.Nodes.AvgAllocMemoryBytes = out.Nodes.AllocMemoryBytes / int64(len(nodes))
		}
		if trend, err := s.Inventory.NodeTrend(ctx, since, nodeClusters); err == nil && len(trend) >= 2 {
			out.Nodes.HasTrend = true
			out.Nodes.StartTotal = trend[0].Total
			out.Nodes.ObservedDelta = trend[0].Total - out.Nodes.Total
		}
	}

	// 2. Modules and their single-Pod Requests (from latest WorkloadConfig, falling back to module Pod*Request fields).
	allModules, err := s.Modules.AllModules(ctx)
	if err != nil {
		return nil, err
	}
	podCPU := map[uint]int64{}
	podMem := map[uint]int64{}
	if s.Inventory != nil {
		if workloads, err := s.Inventory.Workloads(ctx); err == nil {
			for _, w := range workloads {
				var containers []inventory.Container
				if w.Containers != "" && json.Unmarshal([]byte(w.Containers), &containers) == nil {
					var cpuSum, memSum int64
					for _, c := range containers {
						cpuSum += c.Requests.CPUMilli
						memSum += c.Requests.MemoryBytes
					}
					if cpuSum > 0 {
						podCPU[w.ModuleID] = cpuSum
					}
					if memSum > 0 {
						podMem[w.ModuleID] = memSum
					}
				}
			}
		}
	}

	byID := map[uint]*ModuleImpactRow{}
	for _, m := range allModules {
		if allowedModules != nil && !allowedModules[m.ID] {
			continue
		}
		cpu := podCPU[m.ID]
		if cpu <= 0 && m.PodCPURequestMilli > 0 {
			cpu = int64(m.PodCPURequestMilli)
		}
		mem := podMem[m.ID]
		if mem <= 0 && m.PodMemoryRequestBytes > 0 {
			mem = m.PodMemoryRequestBytes
		}
		byID[m.ID] = &ModuleImpactRow{
			ModuleID:       m.ID,
			Cluster:        m.Cluster,
			Name:           m.Name,
			Namespace:      m.Namespace,
			WorkloadKind:   m.WorkloadKind,
			Workload:       m.Workload,
			PodCPUMilli:    cpu,
			PodMemoryBytes: mem,
		}
	}
	out.Totals.Modules = len(byID)

	// 3. Operator scaling executions in the window.
	execs, err := s.Predictions.AppliedExecutionsInWindow(ctx, since)
	if err != nil {
		return nil, err
	}
	for _, e := range execs {
		row := byID[e.ModuleID]
		if row == nil {
			continue
		}
		delta := e.Desired - e.Current
		if delta > 0 {
			row.ScaleUpCount++
			row.PodsAdded += delta
		} else if delta < 0 {
			row.ScaleDownCount++
			row.PodsReduced += -delta
		} else {
			continue
		}
		at := e.CreatedAt
		row.LastAt = &at
		row.LastAction = e.Action
		row.LastFrom = e.Current
		row.LastTo = e.Desired
	}

	// 4. Compute net pod reduction, released resources, and estimated equivalent nodes per module and overall.
	rows := make([]ModuleImpactRow, 0, len(byID))
	for _, row := range byID {
		row.NetPodsReduced = row.PodsReduced - row.PodsAdded
		if row.ScaleUpCount > 0 || row.ScaleDownCount > 0 {
			out.Totals.ActiveModules++
		}
		row.SavedCPUMilli = int64(row.NetPodsReduced) * row.PodCPUMilli
		row.SavedMemoryBytes = int64(row.NetPodsReduced) * row.PodMemoryBytes
		row.EstimatedNodesReduced = estimateEquivalentNodes(
			row.SavedCPUMilli, row.SavedMemoryBytes,
			out.Nodes.AvgAllocCPUMilli, out.Nodes.AvgAllocMemoryBytes,
		)
		out.Totals.ScaleUpCount += row.ScaleUpCount
		out.Totals.ScaleDownCount += row.ScaleDownCount
		out.Totals.PodsAdded += row.PodsAdded
		out.Totals.PodsReduced += row.PodsReduced
		out.Totals.NetPodsReduced += row.NetPodsReduced
		out.Totals.SavedCPUMilli += row.SavedCPUMilli
		out.Totals.SavedMemoryBytes += row.SavedMemoryBytes
		rows = append(rows, *row)
	}
	out.Totals.EstimatedNodesReduced = estimateEquivalentNodes(
		out.Totals.SavedCPUMilli, out.Totals.SavedMemoryBytes,
		out.Nodes.AvgAllocCPUMilli, out.Nodes.AvgAllocMemoryBytes,
	)

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].NetPodsReduced != rows[j].NetPodsReduced {
			return rows[i].NetPodsReduced > rows[j].NetPodsReduced
		}
		return rows[i].ModuleID < rows[j].ModuleID
	})
	out.Modules = rows
	return out, nil
}

// estimateEquivalentNodes converts net released CPU/memory into an approximate number of average cluster nodes,
// picking the dominant resource (CPU or memory) and rounding to 2 decimal places.
func estimateEquivalentNodes(savedCPU, savedMem, avgNodeCPU, avgNodeMem int64) float64 {
	var cpuNodes, memNodes float64
	hasCPU := avgNodeCPU > 0 && savedCPU != 0
	hasMem := avgNodeMem > 0 && savedMem != 0
	if hasCPU {
		cpuNodes = float64(savedCPU) / float64(avgNodeCPU)
	}
	if hasMem {
		memNodes = float64(savedMem) / float64(avgNodeMem)
	}
	if !hasCPU && !hasMem {
		return 0
	}
	var dominant float64
	switch {
	case hasCPU && !hasMem:
		dominant = cpuNodes
	case !hasCPU && hasMem:
		dominant = memNodes
	case math.Abs(cpuNodes) >= math.Abs(memNodes):
		dominant = cpuNodes
	default:
		dominant = memNodes
	}
	return math.Round(dominant*100) / 100
}
