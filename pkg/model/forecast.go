package model

import (
	"fmt"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
	"math"
	"strings"
	"time"
)

func init() {
	RegisterModel(&ForecastModule{})
	RegisterModel(&ModulePeriod{})
	RegisterModel(&MetricSeries{})
	RegisterModel(&MetricSample{})
	RegisterModel(&Prediction{})
	RegisterModel(&BacktestRun{})
	RegisterModel(&Recommendation{})
}

// Module modes. Each mode adds one capability on top of the previous one; Observe never writes anywhere.
const (
	ModeObserve   = "observe"
	ModeRecommend = "recommend"
	ModeAdmission = "admission"
	ModeAuto      = "auto"
)

// Prediction modes of a module (ForecastModule.PredictMode). They apply only while PredictEnabled is true.
const (
	// PredictNone does not forecast: the module runs on its fixed default configuration (the fallback values, else what the workload
	// declares).
	PredictNone = "none"
	// PredictFixed forecasts with the one algorithm the module names (PredictAlgorithm); no ranking, no switching.
	PredictFixed = "fixed"
	// PredictDynamic forecasts with every enabled algorithm and follows them by their scores (the ranking of the algorithm center).
	PredictDynamic = "dynamic"
)

// PredictModes lists the prediction modes.
var PredictModes = []string{PredictNone, PredictFixed, PredictDynamic}

// AlgorithmDecides says whether the algorithm may decide the recommendation of the module: every one may in dynamic mode (by score),
// only the named one in fixed mode. The others still forecast, are scored and drawn; they are never followed.
func (m *ForecastModule) AlgorithmDecides(key string) bool {
	return m.PredictMode != PredictFixed || key == m.PredictAlgorithm
}

// FixedGraceFactor is how many times the TTL the forecast of the algorithm a module is fixed to may be old before it counts as stale:
// the administrator named it, so one failed cycle or a short gap in the data does not send the module back to the default.
const FixedGraceFactor = 3

// DefaultTimezone is the zone the weekly fixed periods of a module are read in when it names none: UTC+8, the zone of the platform.
const DefaultTimezone = "Asia/Shanghai"

// DefaultOOMWeight is the share of the memory score one OOM kill takes away when the OOM weight is switched on and sets no value of its
// own.
const DefaultOOMWeight = 0.2

// MaxDatasetStepSeconds is the coarsest sampling step of a dataset (one day).
const MaxDatasetStepSeconds = 86400

// Forecast metrics a module can predict, matching MetricMapping.Metric.
const (
	MetricCPU    = "cpu"
	MetricMemory = "memory"
	MetricRPS    = "rps"
	// MetricReplicas is collected for capacity estimation only; it is never forecast.
	MetricReplicas = "replicas"
)

// ForecastMetrics lists the metrics that drive a recommendation.
var ForecastMetrics = []string{MetricCPU, MetricMemory, MetricRPS}

// CollectedMetrics are the metrics a module collects history for: the forecast ones plus the ready replica
// count used to estimate one pod's capacity.
var CollectedMetrics = []string{MetricCPU, MetricMemory, MetricRPS, MetricReplicas}

// Replica modes. Fixed keeps the original formula (peak x headroom / fixed capacity); dynamic solves the
// replica count against throughput, CPU and memory with the measured uncertainty of each algorithm.
const (
	ReplicaModeFixed   = "fixed"
	ReplicaModeDynamic = "dynamic"
)

// Capacity modes: where the throughput of one pod comes from.
const (
	CapacityModeManual   = "manual"
	CapacityModeEstimate = "estimate"
)

// Workload kinds a module can manage. A DaemonSet has no replica count: only its requests are adjusted.
const (
	KindDeployment  = "Deployment"
	KindStatefulSet = "StatefulSet"
	KindDaemonSet   = "DaemonSet"
)

// WorkloadKinds lists the supported kinds.
var WorkloadKinds = []string{KindDeployment, KindStatefulSet, KindDaemonSet}

// Defaults of the algorithm ranking that are not worth a setting of their own: how many recent windows an algorithm
// instance is scored on, how many points a challenger must lead by and for how many evaluations in a row before it
// replaces the instance in use.
const (
	DefaultScoreWindows = 6
	// DefaultEventWindows is how many of the windows in which the load rose most are graded besides the newest ones, and EventMinRise the
	// rise (0.15 = the peak of the window is 15% above the peak of the one before) below which a window is not an event.
	DefaultEventWindows = 6
	EventMinRise        = 0.15
	DefaultSwitchMargin = 2.0
	DefaultSwitchCycles = 2
)

// ForecastModule is a Kubernetes workload that kube-res-foresight adjusts: a Deployment, StatefulSet or DaemonSet named by
// its namespace and name. It owns the metrics to read (its metric sources, with their thresholds), the history window
// and the forecast period, and the policy for applying recommendations (bounds, fallback, headroom, mode). Every
// enabled algorithm (see AlgorithmConfig) is applied to it automatically. Rows are hard-deleted so the unique name
// can be reused. Zero values of the optional numbers mean "unset".
type ForecastModule struct {
	ID        uint      `gorm:"primaryKey" json:"id" column_setting:"true"`
	CreatedAt time.Time `json:"created_at" column_setting:"true"`
	UpdatedAt time.Time `json:"updated_at" column_setting:"true"`

	// Name is unique within its cluster: two clusters may each have a module of the same name (the cluster and the name together identify a module).
	Name        string `gorm:"type:varchar(100);not null;uniqueIndex:idx_module_cluster_name,priority:2" json:"name" column_setting:"true"`
	Description string `gorm:"type:varchar(255)" json:"description" column_setting:"true"`
	Enabled     bool   `gorm:"not null" json:"enabled" column_setting:"true"`
	// Cluster is the cluster the workload is in (P12 E1); empty = the default cluster. An operator only reads and scales the modules of its own cluster.
	Cluster string `gorm:"type:varchar(64);not null;default:'';uniqueIndex:idx_module_workload,priority:1;uniqueIndex:idx_module_cluster_name,priority:1" json:"cluster" column_setting:"true"`
	Mode    string `gorm:"type:varchar(16);not null;default:'observe'" json:"mode" column_setting:"true"`

	// The workload: namespace, kind and name. Nothing else identifies it (a container or a Service plays no part).
	Namespace    string `gorm:"type:varchar(253);not null;uniqueIndex:idx_module_workload,priority:2" json:"namespace" column_setting:"true"`
	WorkloadKind string `gorm:"type:varchar(16);not null;default:'Deployment';uniqueIndex:idx_module_workload,priority:3" json:"workload_kind" column_setting:"true"`
	Workload     string `gorm:"type:varchar(253);not null;uniqueIndex:idx_module_workload,priority:4" json:"workload" column_setting:"true"`

	// Service and Container are optional values for the {{service}} and {{container}} variables of the PromQL templates
	// of the metric sources (a request-rate mapping reads the Service, a per-container mapping the container). They
	// play no part in what the module is, and requests and limits are adjusted for every container of the workload.
	Service   string `gorm:"type:varchar(253)" json:"service" column_setting:"false"`
	Container string `gorm:"type:varchar(253)" json:"container" column_setting:"false"`

	// LookbackHours is the history collected, kept and trained on; HorizonMinutes the forecast period (how far
	// ahead every algorithm forecasts); MaxFillSteps the longest gap that may be interpolated.
	// StepSeconds is the sampling granularity of the dataset: every source is collected and aggregated onto a grid of
	// this step (5m, 15m, 1h, 1d ...), so all algorithms see the same time points. 0 keeps the step of each source's
	// own query. MinPoints is the fewest points the dataset of a source must have before it is forecast at all (on
	// top of what each algorithm needs); RunIntervalMinutes how often the module is collected and forecast by the
	// scheduler (0 = every cycle of the task).
	StepSeconds int `gorm:"not null;default:0" json:"step_seconds" column_setting:"false"`
	// WindowSteps is how many of the newest steps an algorithm trains on (the window length); 0 uses the whole history
	// range. The history range keeps more than the window, so a window can be changed without collecting again.
	WindowSteps        int `gorm:"not null;default:0" json:"window_steps" column_setting:"false"`
	MinPoints          int `gorm:"not null;default:0" json:"min_points" column_setting:"false"`
	RunIntervalMinutes int `gorm:"not null;default:0" json:"run_interval_minutes" column_setting:"false"`

	LookbackHours  int `gorm:"not null;default:720" json:"lookback_hours" column_setting:"false"`
	HorizonMinutes int `gorm:"not null;default:15" json:"horizon_minutes" column_setting:"false"`
	MaxFillSteps   int `gorm:"not null;default:3" json:"max_fill_steps" column_setting:"false"`
	// Data quality: a source whose history covers less than FallbackMinHistoryRatio of what was observed as one
	// contiguous run, or that misses more than MaxMissingRatio of its steps, is not forecast.
	FallbackMinHistoryRatio float64 `gorm:"not null;default:0.8" json:"fallback_min_history_ratio" column_setting:"false"`
	MaxMissingRatio         float64 `gorm:"not null;default:0.3" json:"max_missing_ratio" column_setting:"false"`

	// PredictEnabled turns the forecasting of the module on. It is off by default: a new module only collects its history and runs on its
	// fixed default configuration until someone switches the prediction on. PredictMode says how it then predicts (none, fixed, dynamic) and
	// PredictAlgorithm names the algorithm of the fixed mode.
	PredictEnabled   bool   `gorm:"not null;default:false" json:"predict_enabled" column_setting:"true"`
	PredictMode      string `gorm:"type:varchar(10);not null;default:'dynamic'" json:"predict_mode" column_setting:"true"`
	PredictAlgorithm string `gorm:"type:varchar(40)" json:"predict_algorithm" column_setting:"false"`

	// OOM protection, apart from every other resource setting. It concerns memory only: when the workload was OOM-killed within
	// OOMLookbackDays the memory recommendation is never below the working set before the kill (or the limit) times OOMMemoryUplift, and
	// the kills count against the memory score of an algorithm that under-provisioned memory (never against the CPU score) when
	// OOMWeightEnabled is on, by OOMWeight of the memory score per kill. Off, the kills do not enter any score.
	OOMLookbackDays  int     `gorm:"not null;default:14" json:"oom_lookback_days" column_setting:"false"`
	OOMMemoryUplift  float64 `gorm:"not null;default:1.2" json:"oom_memory_uplift" column_setting:"false"`
	OOMWeightEnabled bool    `gorm:"not null;default:false" json:"oom_weight_enabled" column_setting:"false"`
	OOMWeight        float64 `gorm:"not null;default:0.2" json:"oom_weight" column_setting:"false"`
	// JVMHeapPressure is the heap used / heap max above which the replica recommendation is raised; 0 disables.
	JVMHeapPressure float64 `gorm:"not null;default:0.85" json:"jvm_heap_pressure" column_setting:"false"`
	// RecoverCycles is how many successful cycles in a row end a degradation.
	RecoverCycles int `gorm:"not null;default:2" json:"recover_cycles" column_setting:"false"`

	// TTLSeconds is how long a recommendation, and the forecast it rests on, stays valid.
	TTLSeconds int `gorm:"not null;default:900" json:"ttl_seconds" column_setting:"false"`

	Bypass       bool   `gorm:"not null" json:"bypass" column_setting:"true"`
	BypassReason string `gorm:"type:varchar(255)" json:"bypass_reason" column_setting:"false"`

	// MinScore is the lowest score (0-100) an algorithm instance may have for its forecast to be used; below it the
	// fallback values apply. 0 accepts any score.
	MinScore float64 `gorm:"not null;default:0" json:"min_score" column_setting:"false"`

	// The replicas are bounded by MinReplicas and MaxReplicas below, and only by them: MinReplicas is the floor, MaxReplicas the most the module may be scaled out to.
	// (The ceiling that could be raised under "dynamic expansion", with its own hard maximum, is retired: two maximums said two things. Its columns stay in an old
	// database with their defaults and are not read.)

	// Hard bounds and the module fallback; 0 = unset.
	MinCPUMilli    int64 `gorm:"not null;default:0" json:"min_cpu_milli" column_setting:"false"`
	MaxCPUMilli    int64 `gorm:"not null;default:0" json:"max_cpu_milli" column_setting:"false"`
	MinMemoryBytes int64 `gorm:"not null;default:0" json:"min_memory_bytes" column_setting:"false"`
	MaxMemoryBytes int64 `gorm:"not null;default:0" json:"max_memory_bytes" column_setting:"false"`
	MinReplicas    int   `gorm:"not null;default:0" json:"min_replicas" column_setting:"false"`
	MaxReplicas    int   `gorm:"not null;default:0" json:"max_replicas" column_setting:"false"`

	// How fast the operator moves the replicas of the workload, per direction: the most replicas one action adds or
	// removes and the time that must pass since the last action in that direction. 0 = no limit. These four are the whole
	// pace of a module (the time window and the least change of earlier releases are gone; their columns stay in an old
	// database with their defaults and are not read).
	ScaleUpMaxStep           int `gorm:"not null;default:0" json:"scale_up_max_step" column_setting:"false"`
	ScaleDownMaxStep         int `gorm:"not null;default:0" json:"scale_down_max_step" column_setting:"false"`
	ScaleUpCooldownSeconds   int `gorm:"not null;default:0" json:"scale_up_cooldown_seconds" column_setting:"false"`
	ScaleDownCooldownSeconds int `gorm:"not null;default:0" json:"scale_down_cooldown_seconds" column_setting:"false"`

	// LimitCPURatio and LimitMemoryRatio make admission set the limits of a new Pod too: limit = recommended request x
	// ratio (at least 1). 0 leaves the limit as the workload declares it. Memory is the one to watch: a ratio of 1
	// makes the request the OOM line.
	LimitCPURatio    float64 `gorm:"not null;default:0" json:"limit_cpu_ratio" column_setting:"false"`
	LimitMemoryRatio float64 `gorm:"not null;default:0" json:"limit_memory_ratio" column_setting:"false"`

	FallbackCPUMilli    int64 `gorm:"not null;default:0" json:"fallback_cpu_milli" column_setting:"false"`
	FallbackMemoryBytes int64 `gorm:"not null;default:0" json:"fallback_memory_bytes" column_setting:"false"`
	FallbackReplicas    int   `gorm:"not null;default:0" json:"fallback_replicas" column_setting:"false"`
	// FixedReplicas, when positive, keeps the module at that many replicas whatever the forecast, the triggers and the periods say: only a bypass or a period that fixes the count outranks it, and the bounds of the module hold.
	FixedReplicas int `gorm:"not null;default:0" json:"fixed_replicas" column_setting:"false"`
	// DecisionSource is what the replicas and the Pod spec of the module follow: the forecasts of its algorithms (the default) or the fixed formula of the resource analysis, made of
	// the P90, P95 and P99 of the real use. They are two sources and one is chosen: the other still shows its figures, and decides nothing.
	DecisionSource string `gorm:"type:varchar(12);not null;default:'algorithm'" json:"decision_source" column_setting:"false"`
	// FixedReplicasEnabled is the switch of FixedReplicas: off, the count stays stored and takes no part in the replicas (see ActiveFixedReplicas).
	FixedReplicasEnabled bool `gorm:"not null;default:false" json:"fixed_replicas_enabled" column_setting:"false"`
	// PeriodsEnabled and TriggersEnabled are the switches of the time period strategy and of the metric trigger strategy (the third is FixedReplicasEnabled). At most one of the three is on, and
	// while one is on the forecast and the recommendation mode are off: a strategy decides the replicas itself (see ActiveStrategy).
	// RecCaliber is the basis of the recommendation mode: which percentile of the real use the Requests, the Limits and the replicas are worked out of. "" is MAX, the largest of the needs of
	// P90, P95 and P99; "P90", "P95" and "P99" take that percentile alone. It plays no part in the forecast mode.
	RecCaliber string `gorm:"type:varchar(8);not null;default:''" json:"rec_caliber" column_setting:"false"`
	// RecWindowMinutes is the statistics window of the recommendation mode of the module: the use the percentiles are read over. 0 takes the platform's (the system parameter
	// "Recommendation Analysis Period"); else 1, 7, 15 or 30 days.
	RecWindowMinutes int `gorm:"not null;default:0" json:"rec_window_minutes" column_setting:"false"`
	// RecCoveragePercent is the share of that window that must have data before the recommendation mode gives any figure for the module (5 to 99). 0 takes the platform's (the system
	// parameter "Data Coverage For Any Suggestion"). It is the recommendation mode's own: the forecast mode has its own data requirements and neither reads the other. A result made
	// under the platform's share only because the module asked for less is provisional: it may raise the figures, never lower them.
	RecCoveragePercent int `gorm:"not null;default:0" json:"rec_coverage_percent" column_setting:"false"`
	// ResourceClass sets the resource class of the module (one of ResourceClasses); "" leaves it to the calculation, which compares the memory and the CPU one Pod uses (see
	// forecastsvc.ModuleClass).
	ResourceClass string `gorm:"type:varchar(8);not null;default:''" json:"resource_class" column_setting:"false"`
	// NodePoolEnabled makes the platform recommend the node pool whose nodes the Pod of the module fills best (see NodePool), with the CPU, the memory and the replicas. The run mode decides
	// whether the module is moved to it: admission sets the Node Selector of a new Pod, auto adjusts the workload; the other modes only show it.
	NodePoolEnabled bool `gorm:"not null;default:false" json:"node_pool_enabled" column_setting:"false"`
	PeriodsEnabled  bool `gorm:"not null;default:false" json:"periods_enabled" column_setting:"false"`
	TriggersEnabled bool `gorm:"not null;default:false" json:"triggers_enabled" column_setting:"false"`
	MinGPU          int  `gorm:"not null;default:0" json:"min_gpu" column_setting:"false"`
	MaxGPU          int  `gorm:"not null;default:0" json:"max_gpu" column_setting:"false"`
	FallbackGPU     int  `gorm:"not null;default:0" json:"fallback_gpu" column_setting:"false"`

	// HeadroomRatio >= 1 multiplies the predicted peak (the recommendation coefficient); PodCapacityRPS is the verified safe load of one pod, in requests per second.
	HeadroomRatio  float64 `gorm:"not null;default:1" json:"headroom_ratio" column_setting:"false"`
	PodCapacityRPS float64 `gorm:"not null;default:0" json:"pod_capacity_rps" column_setting:"false"`

	// The coefficients of the calculation that have no home among the fields above, so no number in a formula is written in the code (module management has
	// them in one place; TargetUtilization is the capacity reserve coefficient and OOMMemoryUplift the OOM protection coefficient):
	// OOMCalc*Ratio are what each kind of base of the OOM floor is multiplied by before the largest is taken (the working set before the kill, the memory limit
	// in force, the memory history when there is no other); FloorRatio, when positive, keeps the CPU and memory recommendation from going below the Pod request the module
	// states times it (0 = off); MaxShortfall is the largest peak shortfall of an algorithm a forecast is scaled by (0.5 scales a forecast by at most 2).
	OOMCalcWorkingSetRatio float64 `gorm:"not null;default:1" json:"oom_calc_working_set_ratio" column_setting:"false"`
	OOMCalcLimitRatio      float64 `gorm:"not null;default:1" json:"oom_calc_limit_ratio" column_setting:"false"`
	OOMCalcHistoryRatio    float64 `gorm:"not null;default:1" json:"oom_calc_history_ratio" column_setting:"false"`
	FloorRatio             float64 `gorm:"not null;default:0" json:"floor_ratio" column_setting:"false"`
	// FloorCPUFactor and FloorMemoryFactor are the coefficients of the floors MinCPUMilli and MinMemoryBytes: the floor a recommendation is held to is the floor the person set times the
	// coefficient (1000m x 0.5 = 500m), so a Pod that needs much at its start can keep a high floor on paper and still be given less. 0 = not set = 1. The floor the person set is never
	// changed by a recommendation or by applying one: the effective floor is worked out from it every time (see FloorCPUMilli).
	FloorCPUFactor    float64 `gorm:"not null;default:0" json:"floor_cpu_factor" column_setting:"false"`
	FloorMemoryFactor float64 `gorm:"not null;default:0" json:"floor_memory_factor" column_setting:"false"`
	// RecP90Target, RecP95Target and RecP99Target are the coefficients of the recommended Requests of the resource dashboard for this module: the share of the Requests the
	// percentile is wanted to take at the recommended Requests (0.8 divides the use by 0.8); 0 follows the system setting (System settings > Resource analysis and
	// recommendation). RecCPURequestHeadroom and RecMemoryRequestHeadroom are the margin added over the largest of the three needs (0.1 = 10%, 0 = none), each for its own
	// resource; RecCPULimitFactor and RecMemoryLimitFactor the multiple of the P99 use the recommended Limits is (1.2 = P99 x 1.2), each for its own resource (0 follows the system setting).
	RecP90Target             float64 `gorm:"not null;default:0" json:"rec_p90_target" column_setting:"false"`
	RecP95Target             float64 `gorm:"not null;default:0" json:"rec_p95_target" column_setting:"false"`
	RecP99Target             float64 `gorm:"not null;default:0" json:"rec_p99_target" column_setting:"false"`
	RecCPURequestHeadroom    float64 `gorm:"not null;default:0" json:"rec_cpu_request_headroom" column_setting:"false"`
	RecMemoryRequestHeadroom float64 `gorm:"not null;default:0" json:"rec_memory_request_headroom" column_setting:"false"`
	RecCPULimitFactor        float64 `gorm:"not null;default:0" json:"rec_cpu_limit_factor" column_setting:"false"`
	RecMemoryLimitFactor     float64 `gorm:"not null;default:0" json:"rec_memory_limit_factor" column_setting:"false"`
	// RecLimitGuard is the share of the Limits the P99 use of all the Pods together may take at the recommended replicas (0 follows the system setting).
	RecLimitGuard float64 `gorm:"not null;default:0" json:"rec_limit_guard" column_setting:"false"`
	RecProtection string  `gorm:"type:text" json:"rec_protection" column_setting:"false"`
	// RecSustainMinutes is how long the use is held before a percentile is taken for the recommended Requests and replicas (0 follows the system setting; see overprovision.Sustained).
	RecSustainMinutes int     `gorm:"not null;default:0" json:"rec_sustain_minutes" column_setting:"false"`
	MaxShortfall      float64 `gorm:"not null;default:0.5" json:"max_shortfall" column_setting:"false"`

	// Dynamic replica solving. ReplicaMode "" or "fixed" keeps the original formula and ignores the fields below.
	ReplicaMode           string  `gorm:"type:varchar(16);not null;default:'fixed'" json:"replica_mode" column_setting:"false"`
	CapacityMode          string  `gorm:"type:varchar(16);not null;default:'manual'" json:"capacity_mode" column_setting:"false"`
	PodCPURequestMilli    int64   `gorm:"not null;default:0" json:"pod_cpu_request_milli" column_setting:"false"`
	PodMemoryRequestBytes int64   `gorm:"not null;default:0" json:"pod_memory_request_bytes" column_setting:"false"`
	TargetUtilization     float64 `gorm:"not null;default:0" json:"target_utilization" column_setting:"false"`

	Timezone string `gorm:"type:varchar(64);not null;default:'Asia/Shanghai'" json:"timezone" column_setting:"false"` // IANA zone of weekly fixed periods; UTC+8 unless set

	// AutoRegistered is set on a module the platform made from a workload that carried the registration label. Such a module is made switched off, and cannot be switched on
	// until what it needs is there (see EnableBlockers); a module somebody made by hand is not held to that.
	AutoRegistered bool `gorm:"not null;default:false" json:"auto_registered" column_setting:"true"`
	// EnableBlockers is what an auto-registered module still lacks before it may be switched on (not stored: filled when the module is read).
	EnableBlockers []string `gorm:"-" json:"enable_blockers"`

	// Sources are the metric sources of the module (loaded with it, not a column).
	Sources []*MetricSource `gorm:"-" json:"sources"`
}

// The things an auto-registered module has to have before it is switched on.
const (
	BlockerMaxReplicas = "max_replicas"
	BlockerReplicaSpan = "replica_bounds"
	BlockerSources     = "metric_sources"
)

// BlockerText says a blocker in words (the codes are for the page, which says them in its own language).
func BlockerText(code string) string {
	switch code {
	case BlockerMaxReplicas:
		return "the maximum of replicas is not set"
	case BlockerReplicaSpan:
		return "the minimum of replicas is above the maximum"
	case BlockerSources:
		return "no CPU or memory metric source is on"
	}
	return code
}

// JoinBlockers is the blockers as one sentence.
func JoinBlockers(codes []string) string {
	words := make([]string, len(codes))
	for i, c := range codes {
		words[i] = BlockerText(c)
	}
	return strings.Join(words, "; ")
}

// MissingToEnable is what an auto-registered module lacks before it may be switched on, as the codes above; empty when it may be, and always empty for a module made by hand.
// A new module has none of it: nobody can know the largest replica count a workload may have, or which metrics of it are read, so the platform does not guess them. The
// maximum of replicas must be given (a workload with 0 would be clamped to nothing) and must not be below the minimum; and at least one source of CPU or memory has to be on,
// or nothing can be collected or forecast. The sources have to be loaded on the module.
func (m *ForecastModule) MissingToEnable() []string {
	out := []string{}
	if !m.AutoRegistered {
		return out
	}
	if m.HasReplicas() {
		if m.MaxReplicas < 1 {
			out = append(out, BlockerMaxReplicas)
		} else if m.MinReplicas > m.MaxReplicas {
			out = append(out, BlockerReplicaSpan)
		}
	}
	has := false
	for _, s := range m.Sources {
		if s != nil && s.Enabled && (s.Kind == "cpu" || s.Kind == "memory") {
			has = true
		}
	}
	if !has {
		out = append(out, BlockerSources)
	}
	return out
}

func (ForecastModule) TableName() string { return "forecast_module" }

// The strategies of a module: each decides the replicas by its own rule and ranks above the forecast and the recommendation mode. At most one is on.
const (
	StrategyPeriods  = "periods"
	StrategyTriggers = "triggers"
	StrategyFixed    = "fixed_replicas"
)

// EnabledStrategies lists the strategies that are switched on, in the order they win when a stored module has more than one on (a fixed count, the periods, the triggers).
func (m *ForecastModule) EnabledStrategies() []string {
	var out []string
	if m.FixedReplicasEnabled {
		out = append(out, StrategyFixed)
	}
	if m.PeriodsEnabled {
		out = append(out, StrategyPeriods)
	}
	if m.TriggersEnabled {
		out = append(out, StrategyTriggers)
	}
	return out
}

// ActiveStrategy is the strategy that decides the replicas of the module, "" when none is on. A module saved through the API has at most one on; when a stored one has more,
// the first of EnabledStrategies counts.
func (m *ForecastModule) ActiveStrategy() string {
	if on := m.EnabledStrategies(); len(on) > 0 {
		return on[0]
	}
	return ""
}

// The decision modes a module runs in: one strategy, the forecast, the recommendation mode (the fixed formula), or none (the module only collects and keeps its default configuration).
const (
	ModeStrategyPrefix = "strategy:"
	DecisionModeNone   = "none"
	DecisionModeAlgo   = "algorithm"
	DecisionModeRule   = "recommend"
)

// DecisionMode says what decides the module now: "strategy:<name>", "algorithm", "recommend" or "none".
func (m *ForecastModule) DecisionMode() string {
	switch {
	case m.ActiveStrategy() != "":
		return ModeStrategyPrefix + m.ActiveStrategy()
	case m.DecisionSource == DecisionRule:
		return DecisionModeRule
	case m.PredictEnabled && m.PredictMode != PredictNone:
		return DecisionModeAlgo
	}
	return DecisionModeNone
}

// ValidateDecisionMode checks that the modes do not overlap: at most one strategy is on, and the forecast and the recommendation mode are on only while none is. A module
// follows the recommendation mode when its decision source is "rule" and the forecast when the prediction is switched on and its decision source is "algorithm".
func (m *ForecastModule) ValidateDecisionMode() error {
	on := m.EnabledStrategies()
	if len(on) > 1 {
		return fmt.Errorf("only one of the time period, metric trigger and fixed replicas strategies may be on (on now: %s)", strings.Join(on, ", "))
	}
	if len(on) == 1 {
		switch {
		case m.DecisionSource == DecisionRule:
			return fmt.Errorf("the recommendation mode can be on only while the time period, metric trigger and fixed replicas strategies are all off (%s is on)", on[0])
		case m.PredictEnabled && m.PredictMode != PredictNone:
			return fmt.Errorf("the forecast can be on only while the time period, metric trigger and fixed replicas strategies are all off (%s is on)", on[0])
		}
	}
	if m.FixedReplicasEnabled && m.FixedReplicas <= 0 {
		return fmt.Errorf("the fixed replicas strategy needs a replica count above 0")
	}
	return nil
}

// Predicts reports whether the module forecasts at all: the prediction is switched on, its mode is not "none", and no strategy or the recommendation mode takes the decision.
func (m *ForecastModule) Predicts() bool {
	return m.PredictEnabled && m.PredictMode != PredictNone && m.ActiveStrategy() == "" && m.DecisionSource != DecisionRule
}

// The percentiles the recommendation mode of a module can rest on by itself (empty: MAX, the largest of the three).
const (
	CaliberP90 = "P90"
	CaliberP95 = "P95"
	CaliberP99 = "P99"
)

// The sources a module can follow.
const (
	DecisionAlgorithm = "algorithm"
	DecisionRule      = "rule"
)

// FollowsRule says the module follows the fixed formula of the resource analysis, not the forecasts.
func (m *ForecastModule) FollowsRule() bool {
	return m.DecisionSource == DecisionRule && m.ActiveStrategy() == ""
}

// ActiveFixedReplicas is the replica count the module keeps whatever the forecast says: the fixed count when the switch is on and a count is set, else 0 (the fixed count
// takes no part, and every other source of the replicas works as it does for a module that has none).
func (m *ForecastModule) ActiveFixedReplicas() int {
	if m.ActiveStrategy() == StrategyFixed && m.FixedReplicas > 0 {
		return m.FixedReplicas
	}
	return 0
}

// CapacityReserve is the capacity reserve coefficient: the share of the capacity (of a Pod, of a request) the load may take, in (0, 1]; a recommendation is the need divided
// by it, so 0.8 leaves a fifth free. An unset (0) coefficient is 1: nothing is held back.
func (m *ForecastModule) CapacityReserve() float64 {
	if m.TargetUtilization > 0 && m.TargetUtilization <= 1 {
		return m.TargetUtilization
	}
	return 1
}

// ShortfallCap is the largest peak shortfall a forecast is scaled by (default 0.5) and MaxUncertainty the scale that goes with it, s / (1 - s).
func (m *ForecastModule) ShortfallCap() float64 {
	if m.MaxShortfall > 0 && m.MaxShortfall < 1 {
		return m.MaxShortfall
	}
	return DefaultMaxShortfall
}

// MaxUncertainty is the most a forecast is scaled by, as a share of itself: the shortfall cap s gives s / (1 - s) (0.5 gives 1: twice the forecast).
func (m *ForecastModule) MaxUncertainty() float64 {
	s := m.ShortfallCap()
	return s / (1 - s)
}

// DefaultMaxShortfall is the peak shortfall cap of a module that sets none.
const DefaultMaxShortfall = 0.5

// OOMScoreWeight is the share of the memory score one OOM kill takes away: 0 unless the OOM weight is switched on.
func (m *ForecastModule) OOMScoreWeight() float64 {
	if !m.OOMWeightEnabled {
		return 0
	}
	if m.OOMWeight > 0 {
		return m.OOMWeight
	}
	return DefaultOOMWeight
}

// Data is the module as the owner of its metrics and history, for the steps that need no algorithm.
func (m *ForecastModule) Data() *AlgorithmRun { return NewRun(m, &AlgorithmConfig{}) }

// HasReplicas reports whether the workload kind has a replica count the platform may set.
func (m *ForecastModule) HasReplicas() bool { return m.WorkloadKind != KindDaemonSet }

// Validate checks the module's own consistency and fills defaults.
func (m *ForecastModule) Validate() error {
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		return fmt.Errorf("name is required")
	}
	switch m.Mode {
	case "":
		m.Mode = ModeObserve
	case ModeObserve, ModeRecommend, ModeAdmission, ModeAuto:
	default:
		return fmt.Errorf("unsupported mode %q", m.Mode)
	}
	m.Namespace, m.Workload = strings.TrimSpace(m.Namespace), strings.TrimSpace(m.Workload)
	m.Service, m.Container = strings.TrimSpace(m.Service), strings.TrimSpace(m.Container)
	if m.Namespace == "" || m.Workload == "" {
		return fmt.Errorf("namespace and workload name are required")
	}
	if m.WorkloadKind == "" {
		m.WorkloadKind = KindDeployment
	}
	known := false
	for _, k := range WorkloadKinds {
		known = known || k == m.WorkloadKind
	}
	if !known {
		return fmt.Errorf("workload_kind must be one of %v", WorkloadKinds)
	}
	if m.LookbackHours == 0 {
		m.LookbackHours = 720
	}
	if m.LookbackHours < 1 || m.LookbackHours > 24*180 {
		return fmt.Errorf("lookback_hours must be between 1 and %d", 24*180)
	}
	if m.HorizonMinutes == 0 {
		m.HorizonMinutes = 15
	}
	if m.HorizonMinutes < 1 || m.HorizonMinutes > 24*60 {
		return fmt.Errorf("horizon_minutes must be between 1 and 1440")
	}
	if m.StepSeconds != 0 && (m.StepSeconds < MinStepSeconds || m.StepSeconds > MaxDatasetStepSeconds) {
		return fmt.Errorf("step_seconds must be 0 (the step of each source) or between %d and %d", MinStepSeconds, MaxDatasetStepSeconds)
	}
	for name, ratio := range map[string]float64{"limit_cpu_ratio": m.LimitCPURatio, "limit_memory_ratio": m.LimitMemoryRatio} {
		if ratio != 0 && (ratio < 1 || ratio > 10) {
			return fmt.Errorf("%s must be 0 (leave the limit alone) or between 1 and 10", name)
		}
	}
	for name, v := range map[string]int{"scale_up_max_step": m.ScaleUpMaxStep, "scale_down_max_step": m.ScaleDownMaxStep} {
		if v < 0 || v > 1000 {
			return fmt.Errorf("%s must be between 0 and 1000", name)
		}
	}
	for name, v := range map[string]int{"scale_up_cooldown_seconds": m.ScaleUpCooldownSeconds, "scale_down_cooldown_seconds": m.ScaleDownCooldownSeconds} {
		if v < 0 || v > 86400 {
			return fmt.Errorf("%s must be between 0 and 86400", name)
		}
	}
	if m.RecCoveragePercent != 0 && (m.RecCoveragePercent < 5 || m.RecCoveragePercent > 99) {
		return fmt.Errorf("rec_coverage_percent must be 0 (the platform's share) or between 5 and 99")
	}
	if m.RecWindowMinutes < 0 || m.RecWindowMinutes > 30*24*60 {
		return fmt.Errorf("rec_window_minutes must be 0 (the platform's period) or between 1 and %d", 30*24*60)
	}
	if m.ResourceClass != "" && !oneOf(m.ResourceClass, ResourceClasses) {
		return fmt.Errorf("resource_class must be empty or one of %s", strings.Join(ResourceClasses, ", "))
	}
	if m.MinPoints < 0 || m.MinPoints > 100000 {
		return fmt.Errorf("min_points must be between 0 and 100000")
	}
	if m.WindowSteps < 0 || m.WindowSteps > 1000000 {
		return fmt.Errorf("window_steps must be between 0 and 1000000")
	}
	if m.WindowSteps > 0 && m.WindowSteps < m.MinPoints {
		return fmt.Errorf("window_steps (%d) is shorter than min_points (%d): the window could never hold the minimum data", m.WindowSteps, m.MinPoints)
	}
	if m.RunIntervalMinutes < 0 || m.RunIntervalMinutes > 30*24*60 {
		return fmt.Errorf("run_interval_minutes must be between 0 and %d", 30*24*60)
	}
	if m.StepSeconds > 0 {
		step := time.Duration(m.StepSeconds) * time.Second
		if time.Duration(m.LookbackHours)*time.Hour < time.Duration(max(m.MinPoints, 1))*step {
			return fmt.Errorf("lookback_hours (%d) is shorter than min_points x step (%d x %ds): the history range cannot hold the minimum data", m.LookbackHours, max(m.MinPoints, 1), m.StepSeconds)
		}
		if time.Duration(m.HorizonMinutes)*time.Minute < step {
			return fmt.Errorf("horizon_minutes (%d) is shorter than one step (%ds): the forecast would be empty", m.HorizonMinutes, m.StepSeconds)
		}
		if m.RunIntervalMinutes > 0 && time.Duration(m.RunIntervalMinutes)*time.Minute < step {
			return fmt.Errorf("run_interval_minutes (%d) is shorter than one step (%ds): there would be no new data between two runs", m.RunIntervalMinutes, m.StepSeconds)
		}
	}
	// the limit is in steps, so the time it covers follows the step: 10000 steps are about 3.5 days at 30 seconds
	if m.MaxFillSteps < 0 || m.MaxFillSteps > 10000 {
		return fmt.Errorf("max_fill_steps must be between 0 and 10000")
	}
	if m.FallbackMinHistoryRatio == 0 {
		m.FallbackMinHistoryRatio = 0.8
	}
	if m.FallbackMinHistoryRatio < 0.05 || m.FallbackMinHistoryRatio > 1 {
		return fmt.Errorf("fallback_min_history_ratio must be between 0.05 and 1")
	}
	if m.MaxMissingRatio == 0 {
		m.MaxMissingRatio = 0.3
	}
	if m.MaxMissingRatio < 0.01 || m.MaxMissingRatio > 0.9 {
		return fmt.Errorf("max_missing_ratio must be between 0.01 and 0.9")
	}
	if m.TTLSeconds == 0 {
		m.TTLSeconds = 900
	}
	if m.TTLSeconds < 30 || m.TTLSeconds > 24*3600 {
		return fmt.Errorf("ttl_seconds must be between 30 and 86400")
	}
	if m.HeadroomRatio == 0 {
		m.HeadroomRatio = 1
	}
	if m.HeadroomRatio < 1 || m.HeadroomRatio > 10 {
		return fmt.Errorf("headroom_ratio must be between 1 and 10")
	}
	if m.PodCapacityRPS < 0 {
		return fmt.Errorf("pod_capacity_rps must not be negative")
	}
	switch m.ReplicaMode {
	case "":
		m.ReplicaMode = ReplicaModeFixed
	case ReplicaModeFixed, ReplicaModeDynamic:
	default:
		return fmt.Errorf("replica_mode must be fixed or dynamic")
	}
	switch m.CapacityMode {
	case "":
		m.CapacityMode = CapacityModeManual
	case CapacityModeManual:
	case CapacityModeEstimate:
		m.CapacityMode = CapacityModeManual // the capacity of a Pod is the entered one; a history estimate is a reference and decides nothing
	default:
		return fmt.Errorf("capacity_mode must be manual")
	}
	if m.PodCPURequestMilli < 0 || m.PodMemoryRequestBytes < 0 {
		return fmt.Errorf("pod requests must not be negative")
	}
	if m.TargetUtilization < 0 || m.TargetUtilization > 1 {
		return fmt.Errorf("target_utilization (the capacity reserve coefficient) must be between 0 and 1")
	}
	for name, v := range map[string]*float64{"oom_calc_working_set_ratio": &m.OOMCalcWorkingSetRatio, "oom_calc_limit_ratio": &m.OOMCalcLimitRatio, "oom_calc_history_ratio": &m.OOMCalcHistoryRatio} {
		if *v == 0 {
			*v = 1
		}
		if *v < 0.1 || *v > 5 {
			return fmt.Errorf("%s must be between 0.1 and 5", name)
		}
	}
	for name, v := range map[string]float64{"rec_p90_target": m.RecP90Target, "rec_p95_target": m.RecP95Target, "rec_p99_target": m.RecP99Target} {
		if v != 0 && (v < 0.1 || v > 3) {
			return fmt.Errorf("%s must be 0 (follow the system setting) or between 0.1 and 3", name)
		}
	}
	switch m.RecCaliber {
	case "", CaliberP90, CaliberP95, CaliberP99:
	case "MAX", "max":
		m.RecCaliber = ""
	default:
		return fmt.Errorf("rec_caliber must be empty (MAX, the largest of P90, P95 and P99), %s, %s or %s", CaliberP90, CaliberP95, CaliberP99)
	}
	if err := timing.GuardDefaults().Override(m.RecProtection); err != nil {
		return err
	}
	if m.RecSustainMinutes < 0 || m.RecSustainMinutes > 720 {
		return fmt.Errorf("rec_sustain_minutes must be between 0 (follow the system setting) and 720")
	}
	if m.RecLimitGuard != 0 && (m.RecLimitGuard < 0.3 || m.RecLimitGuard > 1) {
		return fmt.Errorf("rec_limit_guard must be 0 (follow the system setting) or between 0.3 and 1")
	}
	for name, v := range map[string]float64{"rec_cpu_request_headroom": m.RecCPURequestHeadroom, "rec_memory_request_headroom": m.RecMemoryRequestHeadroom} {
		if v < 0 || v > 3 {
			return fmt.Errorf("%s must be between 0 and 3", name)
		}
	}
	// the Limits is a multiple of the P99 use (1.2 = P99 x 1.2), so a figure under 1 would put it under the use itself
	for name, v := range map[string]float64{"rec_cpu_limit_factor": m.RecCPULimitFactor, "rec_memory_limit_factor": m.RecMemoryLimitFactor} {
		if v != 0 && (v < 1 || v > 5) {
			return fmt.Errorf("%s must be 0 (follow the system setting) or between 1 and 5", name)
		}
	}
	if m.FloorRatio < 0 || m.FloorRatio > 1 {
		return fmt.Errorf("floor_ratio must be between 0 and 1 (0 = off)")
	}
	if m.MaxShortfall == 0 {
		m.MaxShortfall = DefaultMaxShortfall
	}
	if m.MaxShortfall < 0.05 || m.MaxShortfall > 0.9 {
		return fmt.Errorf("max_shortfall must be between 0.05 and 0.9")
	}
	switch m.PredictMode {
	case "":
		m.PredictMode = PredictDynamic
	case PredictNone, PredictFixed, PredictDynamic:
	default:
		return fmt.Errorf("predict_mode must be one of %v", PredictModes)
	}
	m.PredictAlgorithm = strings.TrimSpace(m.PredictAlgorithm)
	if m.PredictMode == PredictFixed && m.PredictAlgorithm == "" && m.PredictEnabled {
		return fmt.Errorf("predict_algorithm is required when the prediction mode is fixed")
	}
	if m.PredictMode != PredictFixed {
		m.PredictAlgorithm = ""
	}
	if m.OOMWeight == 0 {
		m.OOMWeight = DefaultOOMWeight
	}
	if m.OOMWeight < 0 || m.OOMWeight > 1 {
		return fmt.Errorf("oom_weight must be between 0 and 1")
	}
	if m.OOMLookbackDays == 0 {
		m.OOMLookbackDays = 14
	}
	if m.OOMLookbackDays < 1 || m.OOMLookbackDays > 180 {
		return fmt.Errorf("oom_lookback_days must be between 1 and 180")
	}
	if m.OOMMemoryUplift == 0 {
		m.OOMMemoryUplift = 1.2
	}
	if m.OOMMemoryUplift < 1 || m.OOMMemoryUplift > 3 {
		return fmt.Errorf("oom_memory_uplift must be between 1 and 3")
	}
	if m.JVMHeapPressure < 0 || m.JVMHeapPressure > 1 {
		return fmt.Errorf("jvm_heap_pressure must be between 0 and 1 (0 disables the rule)")
	}
	if m.RecoverCycles == 0 {
		m.RecoverCycles = 2
	}
	if m.RecoverCycles < 1 || m.RecoverCycles > 20 {
		return fmt.Errorf("recover_cycles must be between 1 and 20")
	}
	if m.MinScore < 0 || m.MinScore > 100 {
		return fmt.Errorf("min_score must be between 0 and 100")
	}
	if m.MinGPU < 0 || m.MaxGPU < 0 || m.FallbackGPU < 0 || (m.MaxGPU > 0 && m.MinGPU > m.MaxGPU) {
		return fmt.Errorf("invalid gpu bounds")
	}
	if m.Timezone == "" {
		m.Timezone = DefaultTimezone
	}
	if _, err := time.LoadLocation(m.Timezone); err != nil {
		return fmt.Errorf("unknown timezone %q", m.Timezone)
	}
	for name, v := range map[string]int64{
		"min_cpu_milli": m.MinCPUMilli, "max_cpu_milli": m.MaxCPUMilli, "min_memory_bytes": m.MinMemoryBytes,
		"max_memory_bytes": m.MaxMemoryBytes, "fallback_cpu_milli": m.FallbackCPUMilli, "fallback_memory_bytes": m.FallbackMemoryBytes,
		"min_replicas": int64(m.MinReplicas), "max_replicas": int64(m.MaxReplicas), "fallback_replicas": int64(m.FallbackReplicas), "fixed_replicas": int64(m.FixedReplicas),
	} {
		if v < 0 {
			return fmt.Errorf("%s must not be negative", name)
		}
	}
	for name, v := range map[string]float64{"floor_cpu_factor": m.FloorCPUFactor, "floor_memory_factor": m.FloorMemoryFactor} {
		if v != 0 && (v < MinFloorFactor || v > 1) {
			return fmt.Errorf("%s must be 0 (not set, the floor as it is) or between %g and 1", name, MinFloorFactor)
		}
	}
	// the floor a recommendation is held to (the floor set times its coefficient) must fit under the cap
	if m.MaxCPUMilli > 0 && m.FloorCPUMilli() > m.MaxCPUMilli {
		return fmt.Errorf("min_cpu_milli exceeds max_cpu_milli (the effective floor is %d m after floor_cpu_factor)", m.FloorCPUMilli())
	}
	if m.MaxMemoryBytes > 0 && m.FloorMemoryBytes() > m.MaxMemoryBytes {
		return fmt.Errorf("min_memory_bytes exceeds max_memory_bytes (the effective floor is %d bytes after floor_memory_factor)", m.FloorMemoryBytes())
	}
	if m.MaxReplicas > 0 && m.MinReplicas > m.MaxReplicas {
		return fmt.Errorf("min_replicas exceeds max_replicas")
	}
	if m.DecisionSource != "" && m.DecisionSource != DecisionAlgorithm && m.DecisionSource != DecisionRule {
		return fmt.Errorf("decision_source must be %q or %q", DecisionAlgorithm, DecisionRule)
	}
	return m.ValidateDecisionMode()
}

// MinFloorFactor is the least a floor coefficient may be.
const MinFloorFactor = 0.05

// scaleFloor is a floor the person set times its coefficient (0 = not set = 1), rounded up so that the effective floor is never below the figure the coefficient asks for; a floor of 0
// (not set) stays 0.
func scaleFloor(floor int64, factor float64) int64 {
	if floor <= 0 {
		return 0
	}
	if factor <= 0 {
		return floor
	}
	return max(int64(math.Ceil(float64(floor)*factor)), 1)
}

// FloorCPUMilli and FloorMemoryBytes are the effective floors: the floor the person set (MinCPUMilli, MinMemoryBytes) times its coefficient. They are worked out from the floor as it is
// entered, every time they are asked for, and never written back: a recommendation or an application of one cannot lower the floor, however often it is made.
func (m *ForecastModule) FloorCPUMilli() int64 { return scaleFloor(m.MinCPUMilli, m.FloorCPUFactor) }

func (m *ForecastModule) FloorMemoryBytes() int64 {
	return scaleFloor(m.MinMemoryBytes, m.FloorMemoryFactor)
}

// BoundResource holds a recommended Requests to the floor and the cap: MIN(MAX(recommended, floor), cap). A floor or a cap of 0 is not set; a floor above the cap (the module validation
// refuses it) gives the cap. Every place that gives or accepts a recommended CPU or memory figure of a module uses it, so what is recommended, applied and written on a Pod is held to the
// same limits.
func BoundResource(recommended, floor, cap int64) int64 {
	if floor > 0 && recommended < floor {
		recommended = floor
	}
	if cap > 0 && recommended > cap {
		recommended = cap
	}
	return recommended
}

// BoundCPUMilli and BoundMemoryBytes hold a recommendation to the effective floor and the cap of the module.
func (m *ForecastModule) BoundCPUMilli(recommended int64) int64 {
	return BoundResource(recommended, m.FloorCPUMilli(), m.MaxCPUMilli)
}

func (m *ForecastModule) BoundMemoryBytes(recommended int64) int64 {
	return BoundResource(recommended, m.FloorMemoryBytes(), m.MaxMemoryBytes)
}

// ModulePeriod is an administrator fixed-value window (see decision.FixedPeriod).
type ModulePeriod struct {
	ID        uint      `gorm:"primaryKey" json:"id" column_setting:"true"`
	CreatedAt time.Time `json:"created_at" column_setting:"false"`
	UpdatedAt time.Time `json:"updated_at" column_setting:"false"`

	ModuleID    uint       `gorm:"not null;uniqueIndex:idx_module_period,priority:1" json:"module_id" column_setting:"true"`
	Name        string     `gorm:"type:varchar(100);not null;uniqueIndex:idx_module_period,priority:2" json:"name" column_setting:"true"`
	Enabled     bool       `gorm:"not null" json:"enabled" column_setting:"true"`
	Priority    int        `gorm:"not null;default:0" json:"priority" column_setting:"true"`
	Weekdays    int        `gorm:"not null;default:0" json:"weekdays" column_setting:"true"` // bit n = time.Weekday(n)
	StartMinute int        `gorm:"not null;default:0" json:"start_minute" column_setting:"true"`
	EndMinute   int        `gorm:"not null;default:0" json:"end_minute" column_setting:"true"`
	AbsStart    *time.Time `json:"abs_start" column_setting:"true"`
	AbsEnd      *time.Time `json:"abs_end" column_setting:"true"`
	CPUMilli    int64      `gorm:"not null;default:0" json:"cpu_milli" column_setting:"true"`
	MemoryBytes int64      `gorm:"not null;default:0" json:"memory_bytes" column_setting:"true"`
	Replicas    int        `gorm:"not null;default:0" json:"replicas" column_setting:"true"`
	// ReplicaMode is how Replicas acts: fixed (the count is that number), min (at least that number) or max (at most that number).
	ReplicaMode string `gorm:"type:varchar(8);not null;default:'fixed'" json:"replica_mode" column_setting:"true"`
	Remark      string `gorm:"type:varchar(255)" json:"remark" column_setting:"false"`
}

func (ModulePeriod) TableName() string { return "module_period" }

// MetricSeries identifies the stored history of one metric source of one algorithm instance.
type MetricSeries struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`

	ModuleID    uint   `gorm:"not null;uniqueIndex:idx_metric_series,priority:1" json:"module_id"`
	Metric      string `gorm:"type:varchar(20);not null;uniqueIndex:idx_metric_series,priority:2" json:"metric"`
	MappingID   uint   `gorm:"not null" json:"mapping_id"`
	StepSeconds int    `gorm:"not null" json:"step_seconds"`
	// Shape is the scale, precision and aggregation the stored samples were made with (MetricSource.Shape).
	Shape string `gorm:"type:varchar(40);not null;default:''" json:"shape"`
}

func (MetricSeries) TableName() string { return "metric_series" }

// MetricSample is one stored point. The primary key makes re-collecting a window idempotent. Times are UTC unix
// seconds; values are finite (NaN samples are counted by the quality report and not stored).
type MetricSample struct {
	SeriesID uint    `gorm:"primaryKey;autoIncrement:false" json:"series_id"`
	TS       int64   `gorm:"primaryKey;autoIncrement:false" json:"ts"`
	Value    float64 `gorm:"not null" json:"value"`
}

func (MetricSample) TableName() string { return "metric_sample" }

// Prediction is one forecast point. It is never overwritten: a new run adds rows. QuantilePermille 500 is the
// point forecast.
//
// idx_prediction_target serves the reads by target time (the history chart, the scoring of a window): the module and the metric, then the range of
// target times, then the algorithm and the time the forecast was made, so the newest forecast of each target is found in the index without
// reading every forecast ever made for the module. Without it a read of a month of a module scans all of its forecasts, which are millions.
type Prediction struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`

	ModuleID         uint      `gorm:"not null;uniqueIndex:idx_prediction,priority:1;index:idx_prediction_target,priority:1" json:"module_id"`
	Metric           string    `gorm:"type:varchar(20);not null;uniqueIndex:idx_prediction,priority:2;index:idx_prediction_target,priority:2" json:"metric"`
	PredictionTime   time.Time `gorm:"not null;uniqueIndex:idx_prediction,priority:3;index:idx_prediction_target,priority:5" json:"prediction_time"`
	TargetTime       time.Time `gorm:"not null;uniqueIndex:idx_prediction,priority:4;index:idx_prediction_target,priority:3" json:"target_time"`
	AlgorithmID      string    `gorm:"type:varchar(40);not null;uniqueIndex:idx_prediction,priority:5;index:idx_prediction_target,priority:4" json:"algorithm_id"`
	ModelVersion     string    `gorm:"type:varchar(64);not null;uniqueIndex:idx_prediction,priority:6" json:"model_version"`
	QuantilePermille int       `gorm:"not null;default:500;uniqueIndex:idx_prediction,priority:7;index:idx_prediction_target,priority:6" json:"quantile_permille"`
	Value            float64   `gorm:"not null" json:"value"`
	Unit             string    `gorm:"type:varchar(20);not null" json:"unit"`
}

func (Prediction) TableName() string { return "forecast_prediction" }

// BacktestRun records one rolling-origin comparison with the baseline and the promotion verdict.
type BacktestRun struct {
	ID        uint      `gorm:"primaryKey" json:"id" column_setting:"true"`
	CreatedAt time.Time `gorm:"index" json:"created_at" column_setting:"true"`

	ModuleID     uint      `gorm:"not null;index:idx_backtest_lookup,priority:1" json:"module_id" column_setting:"true"`
	Metric       string    `gorm:"type:varchar(20);not null;index:idx_backtest_lookup,priority:2" json:"metric" column_setting:"true"`
	AlgorithmID  string    `gorm:"type:varchar(40);not null;index:idx_backtest_lookup,priority:3" json:"algorithm_id" column_setting:"true"`
	ModelVersion string    `gorm:"type:varchar(64);not null" json:"model_version" column_setting:"false"`
	Params       string    `gorm:"type:text" json:"params" column_setting:"false"`
	BaselineID   string    `gorm:"type:varchar(40)" json:"baseline_id" column_setting:"true"`
	WindowStart  time.Time `json:"window_start" column_setting:"false"`
	WindowEnd    time.Time `json:"window_end" column_setting:"false"`
	StepSeconds  int       `gorm:"not null" json:"step_seconds" column_setting:"false"`
	HorizonSteps int       `gorm:"not null" json:"horizon_steps" column_setting:"false"`
	Cutoffs      int       `gorm:"not null" json:"cutoffs" column_setting:"false"`
	Metrics      string    `gorm:"type:text" json:"metrics" column_setting:"false"`          // JSON backtest.Result
	BaselineRes  string    `gorm:"type:text" json:"baseline_metrics" column_setting:"false"` // JSON backtest.Result
	Promoted     bool      `gorm:"not null" json:"promoted" column_setting:"true"`
	Reason       string    `gorm:"type:varchar(512)" json:"reason" column_setting:"true"`
}

func (BacktestRun) TableName() string { return "backtest_run" }

// Recommendation is an immutable, versioned snapshot of what a module should run with. The decision is stored
// with the inputs it was made from, so it can be replayed and explained.
type Recommendation struct {
	ID        uint      `gorm:"primaryKey;index:idx_recommendation_module_id,priority:2;index:idx_recommendation_degraded_id,priority:2;index:idx_recommendation_oom_id,priority:2" json:"id" column_setting:"true"`
	CreatedAt time.Time `gorm:"index" json:"created_at" column_setting:"true"`

	ModuleID uint `gorm:"not null;uniqueIndex:idx_recommendation_version,priority:1;index:idx_recommendation_module_id,priority:1" json:"module_id" column_setting:"true"`
	Version  int  `gorm:"not null;uniqueIndex:idx_recommendation_version,priority:2" json:"version" column_setting:"true"`
	// VersionLabel is the version as it is read: the day and the place in the day (see VersionLabelAfter).
	VersionLabel string    `gorm:"type:varchar(24);not null;default:''" json:"version_label" column_setting:"true"`
	Mode         string    `gorm:"type:varchar(16);not null" json:"mode" column_setting:"true"`
	ValidUntil   time.Time `gorm:"index" json:"valid_until" column_setting:"true"`

	CPUSet         bool   `gorm:"not null" json:"cpu_set" column_setting:"false"`
	CPUMilli       int64  `gorm:"not null;default:0" json:"cpu_milli" column_setting:"true"`
	CPUSource      string `gorm:"type:varchar(20)" json:"cpu_source" column_setting:"true"`
	MemorySet      bool   `gorm:"not null" json:"memory_set" column_setting:"false"`
	MemoryBytes    int64  `gorm:"not null;default:0" json:"memory_bytes" column_setting:"true"`
	MemorySource   string `gorm:"type:varchar(20)" json:"memory_source" column_setting:"true"`
	ReplicasSet    bool   `gorm:"not null" json:"replicas_set" column_setting:"false"`
	Replicas       int    `gorm:"not null;default:0" json:"replicas" column_setting:"true"`
	ReplicasSource string `gorm:"type:varchar(20)" json:"replicas_source" column_setting:"true"`
	GPUSet         bool   `gorm:"not null;default:false" json:"gpu_set" column_setting:"false"`
	GPU            int    `gorm:"not null;default:0" json:"gpu" column_setting:"true"`
	GPUSource      string `gorm:"type:varchar(20)" json:"gpu_source" column_setting:"true"`
	// Algorithm and Score are the instance whose forecast decided the recommendation and its score; empty when the
	// recommendation did not come from a forecast.
	Algorithm string  `gorm:"type:varchar(40)" json:"algorithm" column_setting:"true"`
	Score     float64 `gorm:"not null;default:0" json:"score" column_setting:"true"`
	// EffectiveMaxReplicas is the replica ceiling in force: the maximum of the module (kept so a snapshot says which ceiling it was held to).
	EffectiveMaxReplicas int `gorm:"not null;default:0" json:"effective_max_replicas" column_setting:"false"`

	Detail string `gorm:"type:text" json:"detail" column_setting:"false"` // JSON: per-field reasons and the inputs used
	// Degraded is true when at least one field came from the fallback chain (module fallback or the original value)
	// because the forecast could not be used; DegradeReasons is a JSON object of field -> reason code. OOMFloor is
	// true when the OOM protection raised the memory value.
	Degraded       bool   `gorm:"not null;default:false;index;index:idx_recommendation_degraded_id,priority:1" json:"degraded" column_setting:"true"`
	DegradeReasons string `gorm:"type:text" json:"degrade_reasons" column_setting:"false"`
	OOMFloor       bool   `gorm:"not null;default:false;index:idx_recommendation_oom_id,priority:1" json:"oom_floor" column_setting:"true"`
	// ResourceVersion is the version of the Pod resource spec (CPU and memory) the snapshot carries: it changes only when the
	// spec does, so every snapshot between two changes has the same one. ResourceChangedAt is when it last changed; ResourceHeld
	// is true when this snapshot kept the spec in force although the forecast computed another value.
	ResourceVersion   int        `gorm:"not null;default:0" json:"resource_version" column_setting:"true"`
	ResourceChangedAt *time.Time `json:"resource_changed_at" column_setting:"false"`
	ResourceHeld      bool       `gorm:"not null;default:false" json:"resource_held" column_setting:"true"`
	// Snapshot marks the recommendations that are kept as history: the first, every one whose outcome differs from the one before
	// it (replicas, resource spec, algorithm, degradation, mode) and one an hour at least. The others are the same answer
	// repeated every cycle: they keep the current recommendation valid and are dropped soon after. SnapshotReason says why.
	Snapshot       bool   `gorm:"not null;default:false;index" json:"snapshot" column_setting:"true"`
	SnapshotReason string `gorm:"type:varchar(200)" json:"snapshot_reason" column_setting:"false"`
	// Urgent says the replicas came from the load measured now because the forecast was behind it: the operator acts at once, without
	// the cooldown or the step limit of a scale-up.
	Urgent bool `gorm:"not null;default:false" json:"urgent" column_setting:"false"`
	// RuleDecisionID is the calculation of the fixed formula this recommendation took its replicas or Pod spec from (0 = none): the way from a calculation to what the operator did with it.
	RuleDecisionID uint `gorm:"not null;default:0;index" json:"rule_decision_id" column_setting:"false"`
	// RuleCaliber and RuleCycleAt are the basis of that calculation and the cycle it was last confirmed in.
	RuleCaliber string     `gorm:"type:varchar(4);not null;default:''" json:"rule_caliber" column_setting:"false"`
	RuleCycleAt *time.Time `json:"rule_cycle_at" column_setting:"false"`
	// DecisionMode is what decided the module when the recommendation was made (see ForecastModule.DecisionMode).
	DecisionMode string `gorm:"type:varchar(32);not null;default:''" json:"decision_mode" column_setting:"true"`
	// Advisory marks a recommendation nobody may act on (the recommendation mode with no figures it can stand behind); AdvisoryKind says which case it is (see
	// forecastsvc.RuleStatus: pending, uncertain, no_data, stale or unreadable) and AdvisoryReason why. The operator and admission refuse it.
	Advisory       bool   `gorm:"not null;default:false" json:"advisory" column_setting:"false"`
	AdvisoryKind   string `gorm:"type:varchar(12);not null;default:''" json:"advisory_kind" column_setting:"false"`
	AdvisoryReason string `gorm:"type:varchar(400);not null;default:''" json:"advisory_reason" column_setting:"false"`
	// NodePoolID and NodePool are the node pool recommended for the Pod of this recommendation (0 and empty = none: the module does not use pools, or no pool fits).
	NodePoolID uint   `gorm:"not null;default:0" json:"node_pool_id" column_setting:"false"`
	NodePool   string `gorm:"type:varchar(100);not null;default:''" json:"node_pool" column_setting:"true"`
}

func (Recommendation) TableName() string { return "recommendation" }

func init() { RegisterModel(&PredictionEvaluation{}) }

// PredictionEvaluation scores one finished prediction run against the actuals that arrived afterwards. The
// prediction rows are never touched: the evaluation is a separate, append-only fact.
type PredictionEvaluation struct {
	ID        uint      `gorm:"primaryKey;index:idx_prediction_eval_time,priority:2" json:"id" column_setting:"true"`
	CreatedAt time.Time `gorm:"index" json:"created_at" column_setting:"true"`

	ModuleID         uint      `gorm:"not null;uniqueIndex:idx_prediction_eval,priority:1;index:idx_prediction_eval_lookup,priority:1;index:idx_prediction_eval_module_time,priority:1" json:"module_id" column_setting:"true"`
	Metric           string    `gorm:"type:varchar(20);not null;uniqueIndex:idx_prediction_eval,priority:2;index:idx_prediction_eval_lookup,priority:2" json:"metric" column_setting:"true"`
	AlgorithmID      string    `gorm:"type:varchar(40);not null;uniqueIndex:idx_prediction_eval,priority:3;index:idx_prediction_eval_lookup,priority:3" json:"algorithm_id" column_setting:"true"`
	ModelVersion     string    `gorm:"type:varchar(64);not null;uniqueIndex:idx_prediction_eval,priority:4" json:"model_version" column_setting:"false"`
	PredictionTime   time.Time `gorm:"not null;uniqueIndex:idx_prediction_eval,priority:5;index:idx_prediction_eval_lookup,priority:4;index:idx_prediction_eval_time,priority:1;index:idx_prediction_eval_module_time,priority:2" json:"prediction_time" column_setting:"true"`
	QuantilePermille int       `gorm:"not null;default:500" json:"quantile_permille" column_setting:"false"`
	Points           int       `gorm:"not null" json:"points" column_setting:"true"`    // forecast steps that had an actual
	Expected         int       `gorm:"not null" json:"expected" column_setting:"false"` // forecast steps in the run
	MAE              float64   `gorm:"not null" json:"mae" column_setting:"true"`
	RMSE             float64   `gorm:"not null" json:"rmse" column_setting:"false"`
	WAPE             float64   `gorm:"not null" json:"wape" column_setting:"true"`
	Bias             float64   `gorm:"not null" json:"bias" column_setting:"false"`      // mean(prediction - actual), positive = over-prediction
	PeakUnder        float64   `gorm:"not null" json:"peak_under" column_setting:"true"` // relative shortfall of the predicted peak
	Coverage         float64   `gorm:"not null" json:"coverage" column_setting:"false"`  // share of actuals at or below the forecast
}

func (PredictionEvaluation) TableName() string { return "prediction_evaluation" }

func init() { RegisterModel(&ScalingExecution{}) }

// Scaling execution results reported by the operator.
const (
	ExecApplied  = "applied"
	ExecObserved = "observed"
	ExecHeld     = "held"
	ExecConflict = "conflict"
	ExecError    = "error"
)

// ScalingExecutions are the operator's reports: what it read, decided and did for a workload. They are the
// audit trail that lets a decision be traced to the replicas that actually ran.
type ScalingExecution struct {
	ID        uint      `gorm:"primaryKey;index:idx_scaling_execution_module_order,priority:2;index:idx_scaling_execution_result_id,priority:2" json:"id" column_setting:"true"`
	CreatedAt time.Time `gorm:"index" json:"created_at" column_setting:"true"`

	ModuleID        uint   `gorm:"not null;index;index:idx_scaling_execution_module_order,priority:1" json:"module_id" column_setting:"true"`
	Namespace       string `gorm:"type:varchar(253);not null" json:"namespace" column_setting:"true"`
	Scaler          string `gorm:"type:varchar(253);not null" json:"scaler" column_setting:"true"`
	TargetKind      string `gorm:"type:varchar(32);not null" json:"target_kind" column_setting:"true"`
	TargetName      string `gorm:"type:varchar(253);not null" json:"target_name" column_setting:"true"`
	Current         int    `gorm:"not null" json:"current" column_setting:"true"`
	Ready           int    `gorm:"not null" json:"ready" column_setting:"true"`
	Desired         int    `gorm:"not null" json:"desired" column_setting:"true"`
	Action          string `gorm:"type:varchar(16);not null" json:"action" column_setting:"true"`
	Result          string `gorm:"type:varchar(16);not null;index;index:idx_scaling_execution_result_id,priority:1" json:"result" column_setting:"true"`
	Reason          string `gorm:"type:varchar(512)" json:"reason" column_setting:"true"`
	DecisionVersion int64  `gorm:"not null;default:0" json:"decision_version" column_setting:"false"`
	// RecordID is the id the operator gave the action when it took it, unique across the platform: a report that is sent again (the
	// answer was lost, or the platform was away and the operator kept it) is stored once. Rows written before this field existed have
	// none. CreatedAt is when the operator acted; ReportedAt is when the platform heard of it, later by the length of an outage.
	RecordID   *string    `gorm:"type:varchar(64);uniqueIndex" json:"record_id" column_setting:"true"`
	ReportedAt *time.Time `json:"reported_at" column_setting:"false"`
	// DecisionSource is what the replicas followed (decision, cache, fallback or frozen), DegradeState the state of the module in an
	// outage of the platform (normal, cached, holding, degraded, recovering) and Operator the Pod that acted.
	DecisionSource string `gorm:"type:varchar(16)" json:"decision_source" column_setting:"false"`
	DegradeState   string `gorm:"type:varchar(16)" json:"degrade_state" column_setting:"false"`
	Operator       string `gorm:"type:varchar(253)" json:"operator" column_setting:"false"`
	// DecisionLabel is the decision version of the recommendation acted on, as it is read.
	DecisionLabel string `gorm:"type:varchar(24);not null;default:''" json:"decision_label" column_setting:"false"`
	// Source is who changed the replicas: the platform's operator, or a HorizontalPodAutoscaler of the cluster. The HPA fields are filled for the latter: its name, the
	// bounds it holds the workload to, the replicas the workload had when it decided and the metrics it decided on (current against target).
	Source      string `gorm:"type:varchar(12);not null;default:'operator';index" json:"source" column_setting:"true"`
	HPAName     string `gorm:"column:hpa_name;type:varchar(253);not null;default:''" json:"hpa_name" column_setting:"false"`
	HPAMin      int    `gorm:"column:hpa_min;not null;default:0" json:"hpa_min" column_setting:"false"`
	HPAMax      int    `gorm:"column:hpa_max;not null;default:0" json:"hpa_max" column_setting:"false"`
	HPAReplicas int    `gorm:"column:hpa_replicas;not null;default:0" json:"hpa_replicas" column_setting:"false"`
	HPAMetrics  string `gorm:"column:hpa_metrics;type:varchar(512);not null;default:''" json:"hpa_metrics" column_setting:"false"`
}

func (ScalingExecution) TableName() string { return "scaling_execution" }

// Who changed the replicas of a scaling record.
const (
	ScalingSourceOperator = "operator"
	ScalingSourceHPA      = "hpa"
)
