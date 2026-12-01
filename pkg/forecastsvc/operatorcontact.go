package forecastsvc

import (
	"context"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/logger"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// OperatorOfflineAfter is how long the operator of a cluster may be silent before the modules it scales say it is away. An operator asks for its modules every
// operator.sync_interval_seconds (30 seconds) and reports itself at least once a minute; the clusters page counts it as connected within the same time.
const OperatorOfflineAfter = 5 * time.Minute

// WithOperators adds to the summaries of the modules in auto mode when their operator was last heard from, and changes the state of those whose operator is away: when
// the operator stops, nothing scales and nothing else would say so, as the replicas simply stay where they are.
func (s *Service) WithOperators(ctx context.Context, modules []*model.ForecastModule, summaries map[uint]rdb.ModuleSummary) error {
	if s.Clusters == nil {
		return nil
	}
	clusters, err := s.Clusters.List(ctx)
	if err != nil {
		// the operator's presence is said beside the state of a module: a list that cannot be read costs that and nothing else
		logger.Warn("the clusters could not be read, so the operators are not checked", logger.Err(err))
		return nil
	}
	byName := make(map[string]*model.Cluster, len(clusters))
	var fallback *model.Cluster
	for i := range clusters {
		byName[clusters[i].Name] = &clusters[i]
		if clusters[i].IsDefault {
			fallback = &clusters[i]
		}
	}
	now := s.now()
	for _, m := range modules {
		if m.Mode != model.ModeAuto || !m.Enabled || !m.HasReplicas() {
			continue
		}
		cluster := byName[m.Cluster]
		if m.Cluster == "" {
			cluster = fallback
		}
		if cluster == nil {
			continue
		}
		summary := summaries[m.ID]
		summary.OperatorSeenAt = cluster.LastSeenAt
		summary.OperatorOffline = cluster.LastSeenAt == nil || now.Sub(*cluster.LastSeenAt) > OperatorOfflineAfter
		summary.State = model.WithOperator(summary.State, m, summary.OperatorOffline)
		summaries[m.ID] = summary
	}
	return nil
}
