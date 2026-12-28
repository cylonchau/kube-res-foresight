package apis

import "time"

// ModuleListReq filters the module list.
type ModuleListReq struct {
	ListOptions
	Namespace string `form:"namespace" json:"namespace"`
	Mode      string `form:"mode" json:"mode"`
	// Cluster narrows to the modules of one cluster (its name); empty is every cluster.
	Cluster string `form:"cluster" json:"cluster"`
}

// ModuleCreateReq creates a module: a Kubernetes workload (namespace, kind and name) and the policy for applying
// recommendations to it. Zero values of the optional numbers mean "unset".
type ModuleCreateReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	// Cluster is the registered cluster the workload is in; empty is the default cluster.
	Cluster string `json:"cluster"`
	Enabled *bool  `json:"enabled"`
	Mode    string `json:"mode"`
	// The prediction of the module: off unless PredictEnabled is true; PredictMode is none, fixed (with PredictAlgorithm) or dynamic.
	PredictEnabled   *bool  `json:"predict_enabled"`
	PredictMode      string `json:"predict_mode"`
	PredictAlgorithm string `json:"predict_algorithm"`
	Namespace        string `json:"namespace" binding:"required"`
	WorkloadKind     string `json:"workload_kind"`
	Workload         string `json:"workload" binding:"required"`
	// Optional values of the {{service}} and {{container}} PromQL variables of the module's metric sources.
	Service   string `json:"service"`
	Container string `json:"container"`

	// What the module reads: the history window, the forecast period and the data quality limits (zero takes the default).
	LookbackHours            int     `json:"lookback_hours"`
	HorizonMinutes           int     `json:"horizon_minutes"`
	MaxFillSteps             int     `json:"max_fill_steps"`
	StepSeconds              int     `json:"step_seconds"`
	MinPoints                int     `json:"min_points"`
	ScaleUpMaxStep           int     `json:"scale_up_max_step"`
	ScaleDownMaxStep         int     `json:"scale_down_max_step"`
	ScaleUpCooldownSeconds   int     `json:"scale_up_cooldown_seconds"`
	ScaleDownCooldownSeconds int     `json:"scale_down_cooldown_seconds"`
	RecWindowMinutes         int     `json:"rec_window_minutes"`
	RecCoveragePercent       int     `json:"rec_coverage_percent"`
	ResourceClass            string  `json:"resource_class"`
	LimitCPURatio            float64 `json:"limit_cpu_ratio"`
	LimitMemoryRatio         float64 `json:"limit_memory_ratio"`
	WindowSteps              int     `json:"window_steps"`
	RunIntervalMinutes       int     `json:"run_interval_minutes"`
	FallbackMinHistoryRatio  float64 `json:"fallback_min_history_ratio"`
	MaxMissingRatio          float64 `json:"max_missing_ratio"`

	TTLSeconds int     `json:"ttl_seconds"`
	MinScore   float64 `json:"min_score"`

	MinCPUMilli         int64 `json:"min_cpu_milli"`
	MaxCPUMilli         int64 `json:"max_cpu_milli"`
	MinMemoryBytes      int64 `json:"min_memory_bytes"`
	MaxMemoryBytes      int64 `json:"max_memory_bytes"`
	MinReplicas         int   `json:"min_replicas"`
	MaxReplicas         int   `json:"max_replicas"`
	FallbackCPUMilli    int64 `json:"fallback_cpu_milli"`
	FallbackMemoryBytes int64 `json:"fallback_memory_bytes"`
	FallbackReplicas    int   `json:"fallback_replicas"`
	FixedReplicas       int   `json:"fixed_replicas"`
	// GPU bounds (whole cards) and the fallback.
	MinGPU      int `json:"min_gpu"`
	MaxGPU      int `json:"max_gpu"`
	FallbackGPU int `json:"fallback_gpu"`

	HeadroomRatio  float64 `json:"headroom_ratio"`
	PodCapacityRPS float64 `json:"pod_capacity_rps"`
	Timezone       string  `json:"timezone"`

	ReplicaMode           string  `json:"replica_mode"`
	CapacityMode          string  `json:"capacity_mode"`
	PodCPURequestMilli    int64   `json:"pod_cpu_request_milli"`
	PodMemoryRequestBytes int64   `json:"pod_memory_request_bytes"`
	TargetUtilization     float64 `json:"target_utilization"`

	// The coefficients of the calculation (zero takes the default: 1, 0 = off for the floor, 0.5 for the shortfall cap).
	OOMCalcWorkingSetRatio   float64 `json:"oom_calc_working_set_ratio"`
	OOMCalcLimitRatio        float64 `json:"oom_calc_limit_ratio"`
	OOMCalcHistoryRatio      float64 `json:"oom_calc_history_ratio"`
	FloorRatio               float64 `json:"floor_ratio"`
	FloorCPUFactor           float64 `json:"floor_cpu_factor"`
	FloorMemoryFactor        float64 `json:"floor_memory_factor"`
	MaxShortfall             float64 `json:"max_shortfall"`
	RecP90Target             float64 `json:"rec_p90_target"`
	RecP95Target             float64 `json:"rec_p95_target"`
	RecP99Target             float64 `json:"rec_p99_target"`
	RecLimitGuard            float64 `json:"rec_limit_guard"`
	RecProtection            string  `json:"rec_protection"`
	RecSustainMinutes        int     `json:"rec_sustain_minutes"`
	RecCPURequestHeadroom    float64 `json:"rec_cpu_request_headroom"`
	RecMemoryRequestHeadroom float64 `json:"rec_memory_request_headroom"`
	RecCPULimitFactor        float64 `json:"rec_cpu_limit_factor"`
	RecMemoryLimitFactor     float64 `json:"rec_memory_limit_factor"`

	// OOM protection and the JVM heap rule; zero takes the default except JVMHeapPressure, where an explicit 0
	// turns the rule off and absent takes 0.85.
	OOMLookbackDays int      `json:"oom_lookback_days"`
	OOMMemoryUplift float64  `json:"oom_memory_uplift"`
	JVMHeapPressure *float64 `json:"jvm_heap_pressure"`
	RecoverCycles   int      `json:"recover_cycles"`
	// OOMWeightEnabled lets the OOM kills lower the memory score of an algorithm by OOMWeight each; off, they enter no score.
	OOMWeightEnabled *bool    `json:"oom_weight_enabled"`
	OOMWeight        *float64 `json:"oom_weight"`
	// FixedReplicasEnabled switches FixedReplicas on: off, the fixed count is kept in the form but takes no part in the replicas.
	FixedReplicasEnabled *bool `json:"fixed_replicas_enabled"`
	// PeriodsEnabled and TriggersEnabled switch the time period strategy and the metric trigger strategy on; at most one of the three strategies is on (the forecast and the
	// recommendation mode are then off).
	PeriodsEnabled  *bool `json:"periods_enabled"`
	TriggersEnabled *bool `json:"triggers_enabled"`
	// RecCaliber is the basis of the recommendation mode: "" (MAX, the largest of P90, P95 and P99), "P90", "P95" or "P99".
	RecCaliber string `json:"rec_caliber"`
	// NodePoolEnabled makes the platform recommend a node pool for the Pod of the module (see model.NodePool).
	NodePoolEnabled *bool `json:"node_pool_enabled"`
	// DecisionSource is what the module follows: "algorithm" (the forecasts, the default) or "rule" (the fixed formula of the resource analysis).
	DecisionSource string `json:"decision_source"`

	// Optional metric sources created together with the module.
	Sources []SourceReq `json:"sources"`
}

// ModuleUpdateReq patches a module; absent fields are unchanged. Bypass is changed only through the control API.
type ModuleUpdateReq struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Cluster     *string `json:"cluster"`
	Enabled     *bool   `json:"enabled"`
	Mode        *string `json:"mode"`
	// See ModuleCreateReq.
	PredictEnabled   *bool   `json:"predict_enabled"`
	PredictMode      *string `json:"predict_mode"`
	PredictAlgorithm *string `json:"predict_algorithm"`
	Namespace        *string `json:"namespace"`
	WorkloadKind     *string `json:"workload_kind"`
	Workload         *string `json:"workload"`
	Service          *string `json:"service"`
	Container        *string `json:"container"`

	LookbackHours            *int     `json:"lookback_hours"`
	HorizonMinutes           *int     `json:"horizon_minutes"`
	MaxFillSteps             *int     `json:"max_fill_steps"`
	StepSeconds              *int     `json:"step_seconds"`
	MinPoints                *int     `json:"min_points"`
	ScaleUpMaxStep           *int     `json:"scale_up_max_step"`
	ScaleDownMaxStep         *int     `json:"scale_down_max_step"`
	ScaleUpCooldownSeconds   *int     `json:"scale_up_cooldown_seconds"`
	ScaleDownCooldownSeconds *int     `json:"scale_down_cooldown_seconds"`
	RecWindowMinutes         *int     `json:"rec_window_minutes"`
	RecCoveragePercent       *int     `json:"rec_coverage_percent"`
	ResourceClass            *string  `json:"resource_class"`
	LimitCPURatio            *float64 `json:"limit_cpu_ratio"`
	LimitMemoryRatio         *float64 `json:"limit_memory_ratio"`
	WindowSteps              *int     `json:"window_steps"`
	RunIntervalMinutes       *int     `json:"run_interval_minutes"`
	FallbackMinHistoryRatio  *float64 `json:"fallback_min_history_ratio"`
	MaxMissingRatio          *float64 `json:"max_missing_ratio"`

	TTLSeconds *int     `json:"ttl_seconds"`
	MinScore   *float64 `json:"min_score"`

	MinCPUMilli         *int64 `json:"min_cpu_milli"`
	MaxCPUMilli         *int64 `json:"max_cpu_milli"`
	MinMemoryBytes      *int64 `json:"min_memory_bytes"`
	MaxMemoryBytes      *int64 `json:"max_memory_bytes"`
	MinReplicas         *int   `json:"min_replicas"`
	MaxReplicas         *int   `json:"max_replicas"`
	FallbackCPUMilli    *int64 `json:"fallback_cpu_milli"`
	FallbackMemoryBytes *int64 `json:"fallback_memory_bytes"`
	FallbackReplicas    *int   `json:"fallback_replicas"`
	FixedReplicas       *int   `json:"fixed_replicas"`
	MinGPU              *int   `json:"min_gpu"`
	MaxGPU              *int   `json:"max_gpu"`
	FallbackGPU         *int   `json:"fallback_gpu"`

	HeadroomRatio  *float64 `json:"headroom_ratio"`
	PodCapacityRPS *float64 `json:"pod_capacity_rps"`
	Timezone       *string  `json:"timezone"`

	ReplicaMode           *string  `json:"replica_mode"`
	CapacityMode          *string  `json:"capacity_mode"`
	PodCPURequestMilli    *int64   `json:"pod_cpu_request_milli"`
	PodMemoryRequestBytes *int64   `json:"pod_memory_request_bytes"`
	TargetUtilization     *float64 `json:"target_utilization"`

	OOMCalcWorkingSetRatio   *float64 `json:"oom_calc_working_set_ratio"`
	OOMCalcLimitRatio        *float64 `json:"oom_calc_limit_ratio"`
	OOMCalcHistoryRatio      *float64 `json:"oom_calc_history_ratio"`
	FloorRatio               *float64 `json:"floor_ratio"`
	FloorCPUFactor           *float64 `json:"floor_cpu_factor"`
	FloorMemoryFactor        *float64 `json:"floor_memory_factor"`
	MaxShortfall             *float64 `json:"max_shortfall"`
	RecP90Target             *float64 `json:"rec_p90_target"`
	RecP95Target             *float64 `json:"rec_p95_target"`
	RecP99Target             *float64 `json:"rec_p99_target"`
	RecLimitGuard            *float64 `json:"rec_limit_guard"`
	RecProtection            *string  `json:"rec_protection"`
	RecSustainMinutes        *int     `json:"rec_sustain_minutes"`
	RecCPURequestHeadroom    *float64 `json:"rec_cpu_request_headroom"`
	RecMemoryRequestHeadroom *float64 `json:"rec_memory_request_headroom"`
	RecCPULimitFactor        *float64 `json:"rec_cpu_limit_factor"`
	RecMemoryLimitFactor     *float64 `json:"rec_memory_limit_factor"`

	OOMLookbackDays *int     `json:"oom_lookback_days"`
	OOMMemoryUplift *float64 `json:"oom_memory_uplift"`
	JVMHeapPressure *float64 `json:"jvm_heap_pressure"`
	RecoverCycles   *int     `json:"recover_cycles"`

	OOMWeightEnabled *bool    `json:"oom_weight_enabled"`
	OOMWeight        *float64 `json:"oom_weight"`

	FixedReplicasEnabled *bool   `json:"fixed_replicas_enabled"`
	PeriodsEnabled       *bool   `json:"periods_enabled"`
	TriggersEnabled      *bool   `json:"triggers_enabled"`
	NodePoolEnabled      *bool   `json:"node_pool_enabled"`
	RecCaliber           *string `json:"rec_caliber"`
	DecisionSource       *string `json:"decision_source"`
}

// AlgorithmListReq filters the algorithm list (the catalog with each algorithm's platform-wide setting).
type AlgorithmListReq struct {
	ListOptions
	Category string `form:"category" json:"category"`
	Enabled  string `form:"enabled" json:"enabled"`
	// Scope picks the part of the catalog: "algorithms" lists the algorithms, "models" the model services (the algorithms that call a
	// model served elsewhere), each managed on its own page; empty lists both, for a choice among everything that can forecast.
	Scope string `form:"scope" json:"scope"`
}

// AlgorithmUpdateReq changes the platform-wide setting of one algorithm; absent fields are unchanged. Params
// replaces the whole parameter set (a parameter left out takes its default).
type AlgorithmUpdateReq struct {
	// Formula, ParamSchema, MinSamples, Recursive and Category change a custom algorithm; a built-in one refuses them.
	Formula     *string         `json:"formula"`
	ParamSchema *[]ParamSpecReq `json:"param_schema"`
	MinSamples  *int            `json:"min_samples"`
	Recursive   *bool           `json:"recursive"`
	Category    *string         `json:"category"`

	Description *string        `json:"description"`
	Enabled     *bool          `json:"enabled"`
	Params      map[string]any `json:"params"`
	Weight      *float64       `json:"weight"`

	TrainBudgetSeconds    *int     `json:"train_budget_seconds"`
	PromoteMinPoints      *int     `json:"promote_min_points"`
	PromoteMinImprovement *float64 `json:"promote_min_improvement"`
	PromotePeakTolerance  *float64 `json:"promote_peak_tolerance"`
}

// SourceReq creates a metric source of a module. Kind and Resource are checked against each other; Resource
// defaults to the one the kind normally feeds.
type SourceReq struct {
	Name     string `json:"name" binding:"required"`
	Kind     string `json:"kind" binding:"required"`
	Resource string `json:"resource"`
	// MappingID is an existing metric mapping; Custom writes the PromQL here and creates the mapping with the source.
	MappingID   uint               `json:"mapping_id"`
	Custom      *SourceCustomQuery `json:"custom"`
	Priority    int                `json:"priority"`
	Weight      *float64           `json:"weight"`
	Stat        string             `json:"stat"`
	Basis       string             `json:"basis"`
	WindowHours int                `json:"window_hours"`
	Threshold   float64            `json:"threshold"`
	Enabled     *bool              `json:"enabled"`
	Remark      string             `json:"remark"`
	// How the values are shaped into the dataset (see model.MetricSource); zero values take the defaults.
	Scale       float64 `json:"scale"`
	Precision   *int    `json:"precision"`
	Aggregation string  `json:"aggregation"`
	Missing     string  `json:"missing"`
	// Purpose is dashboard (read by the resource dashboard from Prometheus), history (collected for the forecast) or both; empty takes the default of the kind.
	// Per is what the query answers: pod (one Pod) or total (all the replicas together); empty follows the level of the metric template.
	Purpose string `json:"purpose"`
	Per     string `json:"per"`
}

// SourceCustomQuery is a PromQL a user writes for a source. The mapping it creates is named after the source and
// measures the kind of the source (a custom metric keeps the unit given here).
type SourceCustomQuery struct {
	DatasourceID uint   `json:"datasource_id" binding:"required"`
	Query        string `json:"query" binding:"required"`
	Level        string `json:"level"`
	Unit         string `json:"unit"`
	StepSeconds  int    `json:"step_seconds"`
}

// SourceUpdateReq patches a source; its kind (and so its stored history) cannot change.
type SourceUpdateReq struct {
	Name      *string `json:"name"`
	Resource  *string `json:"resource"`
	MappingID *uint   `json:"mapping_id"`
	// Custom replaces the query of the source with a PromQL written here: a new mapping is made for it and the one the
	// source had is removed when it was written for this source alone. Give either mapping_id or custom.
	Custom      *SourceCustomQuery `json:"custom"`
	Priority    *int               `json:"priority"`
	Weight      *float64           `json:"weight"`
	Stat        *string            `json:"stat"`
	Basis       *string            `json:"basis"`
	WindowHours *int               `json:"window_hours"`
	Threshold   *float64           `json:"threshold"`
	Enabled     *bool              `json:"enabled"`
	Remark      *string            `json:"remark"`
	Scale       *float64           `json:"scale"`
	Precision   *int               `json:"precision"`
	Aggregation *string            `json:"aggregation"`
	Missing     *string            `json:"missing"`
	Purpose     *string            `json:"purpose"`
	Per         *string            `json:"per"`
}

// PeriodReq creates or replaces a fixed period (see decision.FixedPeriod). A weekly period uses Weekdays (a bit mask,
// bit n = time.Weekday(n)) with StartMinute and EndMinute; an absolute one uses AbsStart and AbsEnd.
type PeriodReq struct {
	Name        string     `json:"name" binding:"required"`
	Enabled     *bool      `json:"enabled"`
	Priority    int        `json:"priority"`
	Weekdays    int        `json:"weekdays"`
	StartMinute int        `json:"start_minute"`
	EndMinute   int        `json:"end_minute"`
	AbsStart    *time.Time `json:"abs_start"`
	AbsEnd      *time.Time `json:"abs_end"`
	CPUMilli    int64      `json:"cpu_milli"`
	MemoryBytes int64      `json:"memory_bytes"`
	Replicas    int        `json:"replicas"`
	// ReplicaMode is fixed (the count is Replicas; the default), min (at least Replicas) or max (at most Replicas).
	ReplicaMode string `json:"replica_mode"`
	Remark      string `json:"remark"`
}

// TriggerReq creates or replaces a metric trigger of a module (see model.ModuleTrigger): while the metric (a source key, or jvm_heap_pressure) stands on the wrong side of the
// threshold within the window, the replicas are raised, lowered or set.
type TriggerReq struct {
	Name          string  `json:"name" binding:"required"`
	Enabled       *bool   `json:"enabled"`
	Priority      int     `json:"priority"`
	Weight        float64 `json:"weight"`
	Metric        string  `json:"metric" binding:"required"`
	Stat          string  `json:"stat"`
	WindowMinutes int     `json:"window_minutes"`
	Operator      string  `json:"operator"`
	Threshold     float64 `json:"threshold"`
	Action        string  `json:"action"`
	Unit          string  `json:"unit"`
	Amount        float64 `json:"amount"`
	Weekdays      int     `json:"weekdays"`
	StartMinute   int     `json:"start_minute"`
	EndMinute     int     `json:"end_minute"`
	Remark        string  `json:"remark"`
}

// BacktestReq asks for a rolling backtest of one metric source.
type BacktestReq struct {
	Metric  string `json:"metric" binding:"required"`
	Cutoffs int    `json:"cutoffs"`
}

// AlgorithmCreateReq creates a custom algorithm: an id, a parameter schema and a formula over the history. The system
// compiles and dry-runs the formula before it is stored; it applies to every module once enabled, like any algorithm.
type AlgorithmCreateReq struct {
	ID          string `json:"id" binding:"required"`
	Category    string `json:"category"`
	Description string `json:"description"`
	// Formula makes a formula algorithm; Base instead derives a variant of a built-in algorithm (its parameter schema
	// is the base's, so none is sent). Exactly one of the two is given.
	Formula     string         `json:"formula"`
	Base        string         `json:"base"`
	ParamSchema []ParamSpecReq `json:"param_schema"`
	MinSamples  int            `json:"min_samples"`
	Recursive   bool           `json:"recursive"`
	Enabled     bool           `json:"enabled"`
	Params      map[string]any `json:"params"`
	Weight      *float64       `json:"weight"`
}

// ParamSpecReq is one parameter of a custom algorithm.
type ParamSpecReq struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Required    bool     `json:"required"`
	Default     any      `json:"default"`
	Min         *float64 `json:"min"`
	Max         *float64 `json:"max"`
	Unit        string   `json:"unit"`
	Description string   `json:"description"`
}

// FormulaCheckReq asks the system to compile a formula and forecast a synthetic series with it, without storing it.
type FormulaCheckReq struct {
	Formula     string         `json:"formula"`
	ParamSchema []ParamSpecReq `json:"param_schema"`
	MinSamples  int            `json:"min_samples"`
	Recursive   bool           `json:"recursive"`
	Params      map[string]any `json:"params"`
	Horizon     int            `json:"horizon"`
}
