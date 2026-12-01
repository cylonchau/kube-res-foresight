package forecastsvc

import (
	"context"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/nodepool"
)

// ClassAdvice is the resource class of a module at one basis and, when node pools are configured, the pool recommended for it.
type ClassAdvice struct {
	ModuleClass
	// Pools is the pool recommended among the configured ones (nil when no pool is switched on).
	Pools *nodepool.Choice `json:"pools,omitempty"`
}

// NodeAdvice is what the resource dashboard of a module says about its nodes: the resource class and the pool at the basis of the module, and the same at each of the four bases,
// so a reader who looks at another basis sees the class and the pool of that one. The class is the one every page reads (see ModuleClass).
type NodeAdvice struct {
	ClassAdvice
	ByCaliber map[string]ClassAdvice `json:"by_caliber"`
}

// nodeAdviceOf is the advice for a module.
func (s *Service) nodeAdviceOf(ctx context.Context, m *model.ForecastModule) *NodeAdvice {
	classes, err := s.ClassesByCaliber(ctx, m)
	if err != nil {
		return nil
	}
	hasPools := false
	if s.NodePools != nil {
		pools, err := s.NodePools.Enabled(ctx)
		hasPools = err == nil && len(pools) > 0
	}
	out := &NodeAdvice{ByCaliber: make(map[string]ClassAdvice, len(classes))}
	for caliber, class := range classes {
		advice := ClassAdvice{ModuleClass: class}
		if hasPools {
			choice := s.poolFor(ctx, m, class.Class, 0)
			advice.Pools = &choice
		}
		out.ByCaliber[caliber] = advice
	}
	out.ClassAdvice = out.ByCaliber[model.CaliberName(m.RecCaliber)]
	return out
}
