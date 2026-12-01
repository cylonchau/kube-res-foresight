package controller

import (
	"fmt"

	autoscalingv2 "k8s.io/api/autoscaling/v2"
)

// maxHPAMetrics bounds the metrics told of one autoscaler.
const maxHPAMetrics = 8

// hpaMetrics are the metrics an autoscaler decides on, each as "name current / target": a utilization in percent of the Requests, else the value as Kubernetes writes it.
// A metric whose current value the autoscaler has not reported shows "-" in its place.
func hpaMetrics(h *autoscalingv2.HorizontalPodAutoscaler) []string {
	current := map[string]autoscalingv2.MetricValueStatus{}
	for _, m := range h.Status.CurrentMetrics {
		switch {
		case m.Resource != nil:
			current[string(m.Resource.Name)] = m.Resource.Current
		case m.ContainerResource != nil:
			current[m.ContainerResource.Container+"/"+string(m.ContainerResource.Name)] = m.ContainerResource.Current
		case m.Pods != nil:
			current[m.Pods.Metric.Name] = m.Pods.Current
		case m.Object != nil:
			current[m.Object.Metric.Name] = m.Object.Current
		case m.External != nil:
			current[m.External.Metric.Name] = m.External.Current
		}
	}
	var out []string
	add := func(name string, target autoscalingv2.MetricTarget) {
		if len(out) >= maxHPAMetrics {
			return
		}
		now, found := current[name]
		want, have := "-", "-"
		switch {
		case target.AverageUtilization != nil:
			want = fmt.Sprintf("%d%%", *target.AverageUtilization)
			if found && now.AverageUtilization != nil {
				have = fmt.Sprintf("%d%%", *now.AverageUtilization)
			}
		case target.AverageValue != nil:
			want = target.AverageValue.String()
			if found && now.AverageValue != nil {
				have = now.AverageValue.String()
			}
		case target.Value != nil:
			want = target.Value.String()
			if found && now.Value != nil {
				have = now.Value.String()
			}
		}
		out = append(out, fmt.Sprintf("%s %s / %s", name, have, want))
	}
	for _, m := range h.Spec.Metrics {
		switch {
		case m.Resource != nil:
			add(string(m.Resource.Name), m.Resource.Target)
		case m.ContainerResource != nil:
			add(m.ContainerResource.Container+"/"+string(m.ContainerResource.Name), m.ContainerResource.Target)
		case m.Pods != nil:
			add(m.Pods.Metric.Name, m.Pods.Target)
		case m.Object != nil:
			add(m.Object.Metric.Name, m.Object.Target)
		case m.External != nil:
			add(m.External.Metric.Name, m.External.Target)
		}
	}
	return out
}
