package forecastsvc

import (
	"context"

	"github.com/cylonchau/kube-res-foresight/pkg/decision"
	"github.com/cylonchau/kube-res-foresight/pkg/inventorysvc"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/nodepool"
)

// chooseNodePool is the node pool recommended for a module with its decision (see package nodepool), nil for a module that does not use pools. The pool is one of the type of the
// module's resource class (see ModuleClass) with nodes in its cluster; a Pod that asks for GPUs is given none.
func (s *Service) chooseNodePool(ctx context.Context, m *model.ForecastModule, rec decision.Recommendation) *nodepool.Choice {
	if !m.NodePoolEnabled || s.NodePools == nil {
		return nil
	}
	class, err := s.ClassOf(ctx, m)
	if err != nil {
		return &nodepool.Choice{Code: nodepool.CodeUnread, Reason: "the resource class could not be read: " + err.Error()}
	}
	gpu := 0
	if rec.GPU.Set && rec.GPU.Value > 0 {
		gpu = int(rec.GPU.Value)
	}
	choice := s.poolFor(ctx, m, class.Class, gpu)
	return &choice
}

// poolFor is the pool of a module of a resource class, out of the pools that are switched on and the nodes of its cluster.
func (s *Service) poolFor(ctx context.Context, m *model.ForecastModule, class string, gpu int) nodepool.Choice {
	pools, err := s.NodePools.Enabled(ctx)
	if err != nil {
		return nodepool.Choice{Code: nodepool.CodeUnread, Class: class, Reason: "the node pools could not be read: " + err.Error()}
	}
	return nodepool.Pick(pools, nodepool.Demand{Class: class, GPU: gpu}, s.clusterNodes(ctx, m))
}

// clusterNodes counts the nodes of the cluster of a module by their labels; nil when the cluster has reported none (an operator of an earlier release, or no operator).
func (s *Service) clusterNodes(ctx context.Context, m *model.ForecastModule) nodepool.Nodes {
	if s.Inventory == nil {
		return nil
	}
	// a module that names no cluster belongs to the default one, whose name is a system parameter; rows written before clusters were registered name none
	standard := inventorysvc.DefaultCluster
	if s.Config != nil {
		if row, err := s.Config.GetByKey(ctx, inventorysvc.KeyClusterName); err == nil && row != nil && row.ConfigValue != "" {
			standard = row.ConfigValue
		}
	}
	names := []string{m.Cluster}
	switch m.Cluster {
	case "":
		names = []string{"", standard}
	case standard:
		names = []string{"", standard}
	}
	rows, err := s.Inventory.NodeLabels(ctx, names)
	if err != nil || len(rows) == 0 {
		return nil
	}
	return func(labels map[string]string) (int, bool) {
		count := 0
	next:
		for _, node := range rows {
			for k, v := range labels {
				if node.Labels[k] != v {
					continue next
				}
			}
			count++
		}
		return count, true
	}
}
