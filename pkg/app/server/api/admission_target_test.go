package api

import (
	"net/http"
	"testing"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdmissionContainersAreReadAsKubernetesWritesThem(t *testing.T) {
	got := parseAdmissionContainers("app~500m~1Gi~1~2Gi,proxy~~~~, ~1~1,bad~x~y")
	require.Len(t, got, 3)
	assert.Equal(t, admissionContainer{Name: "app", CPUMilli: 500, MemoryBytes: 1 << 30, LimitCPUMilli: 1000, LimitMemoryBytes: 2 << 30}, got[0])
	assert.Equal(t, admissionContainer{Name: "proxy"}, got[1])
	assert.Equal(t, admissionContainer{Name: "bad"}, got[2], "a quantity that cannot be read counts as not declared")
}

func TestAdmissionIsForOneContainer(t *testing.T) {
	pod := parseAdmissionContainers("app~100m~,proxy~~")
	target, why := admissionTarget(&model.ForecastModule{Container: "proxy"}, pod, "app")
	assert.Empty(t, why)
	assert.Equal(t, "proxy", target.Name)
	_, why = admissionTarget(&model.ForecastModule{Container: "gone"}, pod, "app")
	assert.Contains(t, why, `no container "gone"`)
	_, why = admissionTarget(&model.ForecastModule{}, pod, "app")
	assert.Contains(t, why, "2 containers")
	target, why = admissionTarget(&model.ForecastModule{}, pod[:1], "app")
	assert.Empty(t, why)
	assert.Equal(t, "app", target.Name)
}

// A module answers only for its own cluster: the same namespace and name in another cluster is a workload nobody configured here.
func TestAdmissionAnswersOnlyTheModuleOfTheCallersCluster(t *testing.T) {
	c := newClusterRig(t)
	status, _ := c.call(t, http.MethodPost, "/clusters", map[string]any{"name": "east"})
	require.Equal(t, http.StatusOK, status)
	require.NoError(t, c.db.Create(&model.SysConfig{ConfigKey: ConfigAllowAdmissionMode, ConfigValue: "true", ConfigName: "x"}).Error)
	c.autoModule(t, "api", "east")

	url := "/admission/recommendations?namespace=prod&kind=Deployment&workload=api&containers=api~100m~128Mi~~"
	// a credential bound to no cluster acts for the default one, which has no such module
	status, data := c.call(t, http.MethodGet, url, nil)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, false, data["managed"])
	assert.Equal(t, false, data["apply"])
	assert.Equal(t, "no module manages this workload", data["reason"])
	// the credential of the cluster of the module is answered about it
	status, data = c.call(t, http.MethodGet, url, nil, "X-Test-Bound", "east")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, true, data["managed"])
	// a credential cannot ask for another cluster than its own
	status, _ = c.call(t, http.MethodGet, url, nil, "X-Test-Bound", "east", "X-kube-res-foresight-Cluster", "main")
	assert.Equal(t, http.StatusForbidden, status)
}
