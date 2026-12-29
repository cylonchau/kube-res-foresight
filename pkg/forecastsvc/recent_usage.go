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
	Samples    []UsageWindow `json:"samples"`
	Replicas   *int          `json:"replicas,omitempty"`
	ReplicasAt int64         `json:"replicas_at,omitempty"`
	At         int64         `json:"at"`
	Windows    []UsageWindow `json:"windows"`
}

type UsageWindow struct {
	LimitTotal  *float64 `json:"limit_total,omitempty"`
	LimitPod    *float64 `json:"limit_pod,omitempty"`
	Resource    string   `json:"resource"`
	Minutes     int      `json:"minutes"`
	Total       *float64 `json:"total"`
	Pod         *float64 `json:"pod"`
	TotalPoints int      `json:"total_points"`
	PodPoints   int      `json:"pod_points"`
	Step        int      `json:"step"`
}

// consecutiveLow uses the same aligned minimum as the emergency guard. Never fill gaps.
func consecutiveLow(series []overprovision.Point, at int64, step, points int) (*float64, int) {
	if points < 2 || step <= 0 {
		return nil, 0
	}
	_, low, n, last := windowStats(series, at-int64(step*points), at, step)
	if n != points || last != at {
		return nil, n
	}
	return &low, n
}

// windowStats counts each finite, aligned observation once in (start,end].
// Only the job applies coverage, threshold and confirmation gates.
func windowStats(points []overprovision.Point, start, end int64, step int) (mean, lowest float64, n int, last int64) {
	lowest = math.Inf(1)
	if step <= 0 {
		return
	}
	for _, p := range points {
		if p.TS <= start || p.TS <= last || p.TS > end || (end-p.TS)%int64(step) != 0 || p.V < 0 || math.IsNaN(p.V) || math.IsInf(p.V, 0) {
			continue
		}
		last = p.TS
		n++
		mean += (p.V - mean) / float64(n)
		lowest = math.Min(lowest, p.V)
	}
	return
}

func usageMean(points []overprovision.Point, start, end int64, step int) (*float64, int) {
	// Coarse mappings can start off the guard grid. They are display-only:
	// keep distinct timestamps without pretending the last sample is at end.
	if step > 0 && 60%step != 0 {
		step = 1
	}
	mean, _, n, _ := windowStats(points, start, end, step)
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
	l := s.newLiveLoader(work, m, at.Add(-time.Duration(max(c["fast"]*60, c["medium"]*60, c["slow"]*60, c["points"]*c["step"]))*time.Second), at)
	l.guardStep = time.Duration(c["step"]) * time.Second
	l.only = map[string]bool{"cpu": true, "memory": true, "replicas": true, "k8s_cpu_limits": true, "k8s_mem_limits": true}
	l.readLive()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if n := len(l.reps); n > 0 {
		last := l.reps[n-1]
		if last.TS <= out.At && out.At-last.TS <= int64(l.live.repMaxAge/time.Second) && last.Value >= 0 && !math.IsInf(last.Value, 0) {
			count := int(math.Round(last.Value))
			out.Replicas = &count
			out.ReplicasAt = last.TS
		}
	}
	limits := map[string]*opSeries{"cpu": l.cache["k8s_cpu_limits"], "memory": l.cache["k8s_mem_limits"]}
	for _, kind := range []string{"cpu", "memory"} {
		sample := UsageWindow{Resource: kind}
		if series := l.cache[kind]; series != nil && series.step <= c["step"] {
			sample.Step = series.step
			sample.Total, sample.TotalPoints = consecutiveLow(series.total, out.At, series.step, c["points"])
			sample.Pod, sample.PodPoints = consecutiveLow(series.pod, out.At, series.step, c["points"])
		}
		out.Samples = append(out.Samples, sample)
	}
	for _, minutes := range []int{c["fast"], c["medium"], c["slow"]} {
		start := out.At - int64(minutes)*60
		for _, kind := range []string{"cpu", "memory"} {
			w := UsageWindow{Minutes: minutes, Resource: kind}
			if series := l.cache[kind]; series != nil {
				w.Step = series.step
				w.Total, w.TotalPoints = usageMean(series.total, start, out.At, series.step)
				w.Pod, w.PodPoints = usageMean(series.pod, start, out.At, series.step)
			}
			if limit := limits[kind]; limit != nil {
				w.LimitTotal, _ = usageMean(limit.total, start, out.At, limit.step)
				w.LimitPod, _ = usageMean(limit.pod, start, out.At, limit.step)
			}
			out.Windows = append(out.Windows, w)
		}
	}
	return out, nil
}
