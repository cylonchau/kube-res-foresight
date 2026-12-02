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

// forget empties the readings kept of the table, so the next ask reads again.
func (f *fixture) forgetResources() {
	f.svc.resources.mu.Lock()
	f.svc.resources.entries = nil
	f.svc.resources.mu.Unlock()
}

func (f *fixture) report(t *testing.T, age time.Duration, desired int, containers string) {
	t.Helper()
	require.NoError(t, f.db.AutoMigrate(&model.WorkloadConfig{}))
	f.svc.Inventory = rdb.NewInventoryDAO(f.db)
	require.NoError(t, f.db.Where("module_id = ?", f.module.ID).Delete(&model.WorkloadConfig{}).Error)
	require.NoError(t, f.db.Create(&model.WorkloadConfig{ModuleID: f.module.ID, ObservedAt: f.svc.now().Add(-age), Desired: desired, Ready: desired, Containers: containers, Pods: "[]"}).Error)
}

const fullTemplate = `[{"name":"app","requests":{"cpu_milli":500,"memory_bytes":1073741824},"limits":{"cpu_milli":1000,"memory_bytes":2147483648}}]`

// The figures come from the two sources, a figure at a time: the operator's recent report first, Prometheus for what it does not give, and the last report however old when neither does;
// a figure nothing gives is missing with the reason of each source, never 0. (Prometheus here answers the Requests, 16 over the 4 replicas, and no Limits.)
func TestTheResourceFiguresComeFromTheOperatorThenPrometheusThenAnOldReport(t *testing.T) {
	ctx := context.Background()
	f := opFixture(t)
	f.withReplicas()
	f.withRequests(t, 0)
	require.NoError(t, f.db.AutoMigrate(&model.WorkloadConfig{}))
	f.svc.Inventory = rdb.NewInventoryDAO(f.db)

	// no report at all: Prometheus for the Requests, and the Limits are missing with the reason of each source
	got, err := f.svc.OverprovisionResources(ctx)
	require.NoError(t, err)
	row := got.Rows[0]
	require.NotNil(t, row.CPURequest, "%v", row.Errors)
	assert.InDelta(t, 4.0, *row.CPURequest, 1e-9)
	assert.Equal(t, "prometheus", row.Sources["cpu_request"])
	assert.Nil(t, row.CPULimit, "no Limits anywhere is not a Limits of 0")
	assert.Contains(t, row.Errors["cpu_limit"], "the operator has not reported this workload")

	// a report that is too old: Prometheus still answers the Requests; the Limits it has not are the old report's, marked as old and with the time it was made
	f.forgetResources()
	f.report(t, time.Hour, 4, fullTemplate)
	got, _ = f.svc.OverprovisionResources(ctx)
	row = got.Rows[0]
	assert.Equal(t, "prometheus", row.Sources["cpu_request"])
	assert.Equal(t, "kubernetes_stale", row.Sources["cpu_limit"])
	assert.InDelta(t, 1.0, *row.CPULimit, 1e-9)
	assert.InDelta(t, float64(2<<30), *row.MemoryLimit, 1)
	require.NotNil(t, row.OperatorAt)

	// a recent report is the Pod template: what it sets is taken, what it does not set is said not to be set, and Prometheus does not fill it in
	f.forgetResources()
	f.report(t, time.Minute, 4, `[{"name":"app","requests":{"cpu_milli":500,"memory_bytes":1073741824},"limits":{"cpu_milli":1000}}]`)
	got, _ = f.svc.OverprovisionResources(ctx)
	row = got.Rows[0]
	assert.Equal(t, "kubernetes", row.Sources["cpu_request"])
	assert.InDelta(t, 0.5, *row.CPURequest, 1e-9)
	assert.Nil(t, row.MemoryLimit)
	assert.Equal(t, notInPodSpec, row.Errors["memory_limit"])

	// a workload scaled to zero still has its template; one that sets nothing is a template that sets nothing, not a failed read
	f.forgetResources()
	f.report(t, time.Minute, 0, fullTemplate)
	got, _ = f.svc.OverprovisionResources(ctx)
	assert.Equal(t, "kubernetes", got.Rows[0].Sources["memory_limit"])
	f.forgetResources()
	f.report(t, time.Minute, 3, `[{"name":"app","requests":{},"limits":{}}]`)
	got, _ = f.svc.OverprovisionResources(ctx)
	for _, field := range []string{"cpu_request", "cpu_limit", "memory_request", "memory_limit"} {
		assert.Equal(t, notInPodSpec, got.Rows[0].Errors[field], field)
	}
	assert.Nil(t, got.Rows[0].CPURequest, "a figure that is not set is not 0")
}

// Neither source: the figure is missing, with the reason of each, and nothing stands in for it.
func TestAFigureNoSourceGivesIsMissingWithTheReasonOfEach(t *testing.T) {
	f := opFixture(t)
	f.withReplicas()
	got, err := f.svc.OverprovisionResources(context.Background())
	require.NoError(t, err)
	row := got.Rows[0]
	assert.Nil(t, row.CPURequest)
	assert.Nil(t, row.CPULimit)
	why := row.Errors["cpu_request"]
	assert.Contains(t, why, "the operator has not reported this workload")
	assert.Contains(t, why, " | ", "the reason of the operator and the reason of Prometheus")
	assert.Contains(t, why, "k8s_cpu_requests")
}

// The order is a system parameter: with Prometheus first it answers with its own figure even where the operator has one, and the operator gives what Prometheus does not.
func TestTheOrderOfTheSourcesIsASystemParameter(t *testing.T) {
	f := opFixture(t)
	f.withReplicas()
	f.withRequests(t, 0)
	ctx := context.Background()
	f.report(t, time.Minute, 4, fullTemplate)
	f.svc.Config = rdb.NewSysConfigDAO(f.db)

	got, _ := f.svc.OverprovisionResources(ctx)
	assert.Equal(t, "kubernetes", got.Rows[0].Sources["cpu_request"], "the default order")
	assert.InDelta(t, 0.5, *got.Rows[0].CPURequest, 1e-9)

	require.NoError(t, f.db.Create(&model.SysConfig{ConfigKey: KeyResourceSources, ConfigValue: "prometheus,operator", ConfigName: "order"}).Error)
	f.svc.Config = rdb.NewSysConfigDAO(f.db)
	f.forgetResources()
	got, _ = f.svc.OverprovisionResources(ctx)
	assert.Equal(t, "prometheus", got.Rows[0].Sources["cpu_request"])
	assert.InDelta(t, 4.0, *got.Rows[0].CPURequest, 1e-9)
	assert.Equal(t, "kubernetes", got.Rows[0].Sources["cpu_limit"], "what Prometheus does not give is the operator's")
	assert.Equal(t, []string{"operator", "prometheus"}, (&Service{}).resourceSourceOrder(ctx))
}
