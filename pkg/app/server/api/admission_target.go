package api

import (
	"fmt"
	"strings"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"k8s.io/apimachinery/pkg/api/resource"
)

// admissionContainer is one container of the Pod an admission request asks about: its name and what it declares (CPU in millicores,
// memory in bytes, 0 where it declares nothing).
type admissionContainer struct {
	Name             string
	CPUMilli         int64
	MemoryBytes      int64
	LimitCPUMilli    int64
	LimitMemoryBytes int64
}

// parseAdmissionContainers reads the containers a policy sends: "name~cpuRequest~memoryRequest~cpuLimit~memoryLimit" for each, joined
// by commas, the quantities as Kubernetes writes them (500m, 1Gi), empty where the container declares none. An entry with no name is
// left out; a quantity that cannot be read counts as not declared.
func parseAdmissionContainers(raw string) []admissionContainer {
	var out []admissionContainer
	for _, entry := range strings.Split(raw, ",") {
		parts := strings.Split(entry, "~")
		name := strings.TrimSpace(parts[0])
		if name == "" {
			continue
		}
		value := func(i int, milli bool) int64 {
			if i >= len(parts) || strings.TrimSpace(parts[i]) == "" {
				return 0
			}
			q, err := resource.ParseQuantity(strings.TrimSpace(parts[i]))
			if err != nil {
				return 0
			}
			if milli {
				return q.MilliValue()
			}
			return q.Value()
		}
		out = append(out, admissionContainer{Name: name, CPUMilli: value(1, true), MemoryBytes: value(2, false), LimitCPUMilli: value(3, true), LimitMemoryBytes: value(4, false)})
	}
	return out
}

// admissionTarget is the one container of a Pod the resources of a module are for: the container the module names, else the only container
// of the Pod. A recommendation is worked out for one workload container, so it is never written to every container of a Pod (a sidecar
// keeps its own). The reason says why there is none. A policy that does not list the containers is answered for the name the module has,
// else for the one it asks about.
func admissionTarget(m *model.ForecastModule, containers []admissionContainer, asked string) (admissionContainer, string) {
	if len(containers) == 0 {
		if m.Container != "" {
			return admissionContainer{Name: m.Container}, ""
		}
		return admissionContainer{Name: asked}, ""
	}
	if m.Container != "" {
		for _, c := range containers {
			if c.Name == m.Container {
				return c, ""
			}
		}
		return admissionContainer{}, fmt.Sprintf("the Pod has no container %q, which the module names", m.Container)
	}
	if len(containers) == 1 {
		return containers[0], ""
	}
	return admissionContainer{}, fmt.Sprintf("the Pod has %d containers and the module names none: name the container on the module", len(containers))
}
