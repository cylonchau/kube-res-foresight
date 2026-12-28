package forecastsvc

import (
	"context"
	"math"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/overprovision"
)

// RecentUsage is an observation only. No job state, inventory or recommendation
// is consulted. A missing basis stays nil, distinct from an observed zero.
type RecentUsage struct {
	At      int64         `json:"at"`
	Windows []UsageWindow `json:"windows"`
}

type UsageWindow struct {
	Resource    string   `json:"resource"`
	Minutes     int      `json:"minutes"`
	Total       *float64 `json:"total"`
	Pod         *float64 `json:"pod"`
	TotalPoints int      `json:"total_points"`
	PodPoints   int      `json:"pod_points"`
	Step        int      `json:"step"`
}

func usageMean(points []overprovision.Point, start, end int64) (*float64, int) {
	var mean float64
	n := 0
	last := start
	for _, p := range points {
		if p.TS <= last || p.TS > end || p.V < 0 || math.IsNaN(p.V) || math.IsInf(p.V, 0) {
			continue
		}
		last = p.TS
		n++
		mean += (p.V - mean) / float64(n)
	}
	if n == 0 {
		return nil, 0
	}
	return &mean, n
}

func (s *Service) RecentUsage(ctx context.Context, id uint) (*RecentUsage, error) {
	m, err := s.Modules.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	defaults, err := s.Config.GuardSettings(ctx)
	if err != nil {
		return nil, err
	}
	c, err := moduleGuardSettings(defaults, m)
	if err != nil {
		return nil, err
	}
	at := s.now().UTC().Truncate(time.Minute)
	out := &RecentUsage{At: at.Unix()}
	work, cancel := context.WithTimeout(ctx, adviceModuleTimeout)
	defer cancel()
	// Query each mapped series once at short-window resolution. The live loader
	// converts each sample with its contemporaneous Prometheus replica count.
	l := s.newLiveLoader(work, m, at.Add(-time.Duration(max(c["fast"], c["medium"], c["slow"]))*time.Minute), at)
	l.guardStep = time.Duration(c["step"]) * time.Second
	l.only = map[string]bool{"cpu": true, "memory": true, "replicas": true}
	l.readLive()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	for _, minutes := range []int{c["fast"], c["medium"], c["slow"]} {
		start := out.At - int64(minutes)*60
		for _, kind := range []string{"cpu", "memory"} {
			w := UsageWindow{Minutes: minutes, Resource: kind}
			if series := l.cache[kind]; series != nil {
				w.Step = series.step
				w.Total, w.TotalPoints = usageMean(series.total, start, out.At)
				w.Pod, w.PodPoints = usageMean(series.pod, start, out.At)
			}
			out.Windows = append(out.Windows, w)
		}
	}
	return out, nil
}
