package forecastsvc

import (
	"context"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/nodepool"
)

// NodeAdvice is what the resource dashboard of a module says about its nodes: the resource class of the module (the one evaluation every page reads, see ModuleClass) and, when
// node pools are configured, the pool recommended for that class.
type NodeAdvice struct {
	ModuleClass
	// Pools is the pool recommended among the configured ones (nil when no pool is switched on).
	Pools *nodepool.Choice `json:"pools,omitempty"`
}

// nodeAdviceOf is the advice for a module.
func (s *Service) nodeAdviceOf(ctx context.Context, m *model.ForecastModule) *NodeAdvice {
	class, err := s.ClassOf(ctx, m)
	if err != nil {
		return nil
	}
	out := &NodeAdvice{ModuleClass: class}
	if s.NodePools != nil {
		if pools, err := s.NodePools.Enabled(ctx); err == nil && len(pools) > 0 {
			choice := s.poolFor(ctx, m, class.Class, 0)
			out.Pools = &choice
		}
	}
	return out
}
