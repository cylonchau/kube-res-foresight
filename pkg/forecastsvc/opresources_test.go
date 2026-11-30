package forecastsvc

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cylonchau/kube-res-foresight/pkg/collector"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
)

// gatedRange holds the queries that contain hold until release is closed.
type gatedRange struct {
	inner   collector.RangeQuerier
	hold    string
	release chan struct{}
}

func (q gatedRange) QueryRange(ctx context.Context, query string, start, end time.Time, step time.Duration) ([]collector.Point, error) {
	if strings.Contains(query, q.hold) {
		<-q.release
	}
	return q.inner.QueryRange(ctx, query, start, end, step)
}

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
	inner := f.svc.NewQuerier
	f.svc.NewQuerier = func(ds *model.Datasource) (collector.RangeQuerier, error) {
		q, err := inner(ds)
		if err != nil {
			return nil, err
		}
		return gatedRange{inner: q, hold: "slow-one", release: release}, nil
	}
	value := f.querier.value
	f.querier.value = func(query string, ts time.Time) float64 {
		switch {
		case strings.Contains(query, "slow-one"):
			return 2
		case strings.Contains(query, "k8s_cpu_requests_series{"):
			return 4
		}
		return value(query, ts)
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

// The figures of the table are the ones the analysis of a module shows: the Pod template Kubernetes has comes first, with nothing asked of Prometheus; without it a metric of the module
// is read over the last hour, and a Requests bound under the CPU usage is read as what its query asks for.
func TestTheResourceTableReadsWhatTheAnalysisReads(t *testing.T) {
	f := opFixture(t)
	ctx := context.Background()
	f.withReplicas()
	f.withRequests(t, 1.5)
	require.NoError(t, f.db.AutoMigrate(&model.WorkloadConfig{}))
	f.svc.Inventory = rdb.NewInventoryDAO(f.db)
	require.NoError(t, f.db.Create(&model.WorkloadConfig{ModuleID: f.module.ID, ObservedAt: f.svc.now(), Desired: 4, Ready: 4,
		Containers: `[{"name":"app","requests":{"cpu_milli":500,"memory_bytes":1073741824},"limits":{"cpu_milli":1000}}]`, Pods: "[]"}).Error)
	got, err := f.svc.OverprovisionResources(ctx)
	require.NoError(t, err)
	row := got.Rows[0]
	require.NotNil(t, row.CPURequest, "%v", row.Errors)
	assert.InDelta(t, 0.5, *row.CPURequest, 1e-9, "the Pod template, as Kubernetes has it")
	assert.InDelta(t, 1.0, *row.CPULimit, 1e-9)
	assert.InDelta(t, float64(1<<30), *row.MemoryRequest, 1)
	assert.Equal(t, "kubernetes", row.Sources["cpu_request"])
	assert.Nil(t, row.MemoryLimit)
	assert.Equal(t, notInPodSpec, row.Errors["memory_limit"], "a Limits the Pod does not set is said, not filled from elsewhere")

	detail, err := f.svc.OverprovisionDetail(ctx, f.module.ID, 24*60, time.Time{}, time.Time{})
	require.NoError(t, err)
	require.NotNil(t, detail.Recommend.CPU)
	assert.InDelta(t, *row.CPURequest, detail.Recommend.CPU.Request, 1e-9, "the same figure on both pages")
}

// The table says the class of each module: set on the module first, else by the memory per core of the Requests of a Pod.
func TestTheClassOfARowIsTheModulesElseThatOfItsFigures(t *testing.T) {
	cpu, mem := 0.5, float64(4<<30)
	row := &ModuleResources{CPURequest: &cpu, MemoryRequest: &mem}
	classOfRow(row, &model.ForecastModule{}, nil, 4)
	assert.Equal(t, model.ResourceClassMemory, row.Class)
	assert.Equal(t, "requests", row.ClassFrom)
	classOfRow(row, &model.ForecastModule{}, []*model.RecommendationResult{{Adopted: true, ResourceClass: model.ResourceClassCPU}}, 4)
	assert.Equal(t, model.ResourceClassCPU, row.Class)
	assert.Equal(t, "recommendation", row.ClassFrom)
	classOfRow(row, &model.ForecastModule{ResourceClass: model.ResourceClassMemory}, []*model.RecommendationResult{{Adopted: true, ResourceClass: model.ResourceClassCPU}}, 4)
	assert.Equal(t, "module", row.ClassFrom)
	empty := &ModuleResources{}
	classOfRow(empty, &model.ForecastModule{}, nil, 4)
	assert.Empty(t, empty.Class)
}
