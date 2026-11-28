package forecastsvc

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/cost"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/promclient"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
)

// A module that is slow to answer holds back its own row only: the others are in the table at once, the slow one is marked as being read, and the next ask has it.
func TestASlowModuleDoesNotHideTheFiguresOfTheOthers(t *testing.T) {
	f := opFixture(t)
	ctx := context.Background()
	require.NoError(t, f.db.AutoMigrate(&model.SysConfig{}))
	require.NoError(t, f.db.Create(&model.SysConfig{ConfigKey: timing.HeavyReadWait.Key, ConfigValue: "3", ConfigName: "x"}).Error)
	f.addAux(t, "k8s_cpu_requests")
	require.NoError(t, f.db.Model(&model.MetricSource{}).Where("kind = ?", "k8s_cpu_requests").Update("per", model.PerPod).Error)
	slow := &model.ForecastModule{Name: "slow", Namespace: "prod", WorkloadKind: "Deployment", Workload: "slow-one", Enabled: true}
	require.NoError(t, f.db.Create(slow).Error)
	require.NoError(t, f.db.Create(&model.MetricSource{ModuleID: slow.ID, Name: "req", Key: "k8s_cpu_requests", Kind: "k8s_cpu_requests", Resource: model.ResourceCPU,
		MappingID: f.maps["k8s_cpu_requests"], Per: model.PerPod, Weight: 1, Enabled: true, Purpose: "display"}).Error)
	release := make(chan struct{})
	f.svc.NewCostQuerier = func(*model.Datasource) (cost.Querier, error) {
		return vectorFn(func(q string) []promclient.VectorSample {
			if strings.Contains(q, "slow-one") {
				<-release
				return []promclient.VectorSample{{Value: 2}}
			}
			if strings.Contains(q, "k8s_cpu_requests_series{") {
				return []promclient.VectorSample{{Value: 4}}
			}
			return nil
		}), nil
	}
	byID := func(list *ResourceList) map[uint]*ModuleResources {
		out := map[uint]*ModuleResources{}
		for _, r := range list.Rows {
			out[r.ModuleID] = r
		}
		return out
	}

	started := time.Now()
	got, err := f.svc.OverprovisionResources(ctx)
	require.NoError(t, err)
	assert.Less(t, time.Since(started), 10*time.Second, "the request does not wait for the slow module")
	rows := byID(got)
	assert.Equal(t, 1, got.Pending)
	assert.True(t, rows[slow.ID].Pending)
	require.NotNil(t, rows[f.module.ID].CPURequest, "%v", rows[f.module.ID].Errors)
	assert.InDelta(t, 4.0, *rows[f.module.ID].CPURequest, 1e-9)
	assert.NotNil(t, rows[f.module.ID].ReadAt)

	close(release)
	got, err = f.svc.OverprovisionResources(ctx)
	require.NoError(t, err)
	assert.Zero(t, got.Pending)
	rows = byID(got)
	require.NotNil(t, rows[slow.ID].CPURequest, "%v", rows[slow.ID].Errors)
	assert.InDelta(t, 2.0, *rows[slow.ID].CPURequest, 1e-9)
}
