package forecastsvc

import (
	"context"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// resultRuns are the algorithms a page reads the stored results of a module with: the ones that run for the module now, and every other one named in stored (an algorithm that was
// switched off since, or all of them when the module no longer forecasts). current says which run now. Results that were made are not hidden because of what is switched on today.
func (s *Service) resultRuns(ctx context.Context, m *model.ForecastModule, stored []string) (runs []*model.AlgorithmRun, current map[string]bool, err error) {
	now, err := s.runsOf(ctx, m)
	if err != nil {
		return nil, nil, err
	}
	current = make(map[string]bool, len(now))
	for _, r := range now {
		current[r.Key()] = true
	}
	runs = now
	seen := map[string]bool{}
	for _, id := range stored {
		if current[id] || seen[id] {
			continue
		}
		seen[id] = true
		config, err := s.Algorithms.Get(ctx, id)
		if err != nil {
			continue // an algorithm that is no longer in the catalogue has nothing left to be read with
		}
		runs = append(runs, model.NewRun(m, config))
	}
	return runs, current, nil
}
