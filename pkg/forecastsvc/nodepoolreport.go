package forecastsvc

import (
	"context"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/nodepool"
)

// ModulePool is what the node pool page says about one module: its resource class at its basis and the pool that class is recommended, worked out now. It does not depend on what
// decides the module: a pool follows the use of the Pods.
type ModulePool struct {
	ModuleID     uint   `json:"module_id"`
	Name         string `json:"name"`
	Cluster      string `json:"cluster"`
	Namespace    string `json:"namespace"`
	Workload     string `json:"workload"`
	Enabled      bool   `json:"enabled"`
	RunMode      string `json:"run_mode"`
	DecisionMode string `json:"decision_mode"`
	// PoolEnabled says the module has node pool recommendation switched on: only then is the pool part of its recommendation and of what is applied.
	PoolEnabled bool             `json:"pool_enabled"`
	Class       ModuleClass      `json:"class"`
	Choice      *nodepool.Choice `json:"choice"`
}

// ModulePools are the classes and the recommended pools of the modules given.
func (s *Service) ModulePools(ctx context.Context, modules []*model.ForecastModule) ([]*ModulePool, error) {
	classes, err := s.ClassesOf(ctx, modules, "")
	if err != nil {
		return nil, err
	}
	out := make([]*ModulePool, 0, len(modules))
	for _, m := range modules {
		row := &ModulePool{ModuleID: m.ID, Name: m.Name, Cluster: m.Cluster, Namespace: m.Namespace, Workload: m.Workload, Enabled: m.Enabled, RunMode: m.Mode,
			DecisionMode: m.DecisionMode(), PoolEnabled: m.NodePoolEnabled, Class: classes[m.ID]}
		if s.NodePools != nil {
			choice := s.poolFor(ctx, m, row.Class.Class, 0)
			row.Choice = &choice
		}
		out = append(out, row)
	}
	return out, nil
}
