package model

import "time"

// The recommendation mode keeps its own records, apart from the forecasts of the algorithms: what every cycle of the background calculation gave at each basis and how each cycle
// went. The forecast mode keeps predictions, backtests and evaluations of its own; neither reads the other's.

func init() {
	RegisterModel(&RecommendationResult{})
	RegisterModel(&RecommendationRun{})
}

// The bases a cycle is calculated at. CaliberMax is stored by its name here; on a module the same basis is "" (see ForecastModule.RecCaliber).
const CaliberMax = "MAX"

// ResultCalibers are the bases every cycle stores a result of, in the order they are shown.
var ResultCalibers = []string{CaliberP90, CaliberP95, CaliberP99, CaliberMax}

// CaliberName is the stored name of the basis of a module.
func CaliberName(recCaliber string) string {
	if recCaliber == "" {
		return CaliberMax
	}
	return recCaliber
}

// The resource classes of a module: which of the two the Pod is heavy in.
const (
	ResourceClassCPU    = "cpu"
	ResourceClassMemory = "memory"
)

// RecommendationResult is what one cycle gave for a module at one basis: the replicas and the CPU and memory of a Pod, the Limits beside them, the use they were worked out of and the
// stretch of time that use was read over. A cycle stores one row per basis; the row of the basis the module has chosen is Adopted, and is the one a decision is made of.
type RecommendationResult struct {
	ID uint `gorm:"primaryKey" json:"id"`
	// ComputedAt is the time of the cycle: the rows of one cycle of a module share it.
	ComputedAt time.Time `gorm:"not null;index;index:idx_rec_result_module,priority:2" json:"computed_at"`
	ModuleID   uint      `gorm:"not null;index:idx_rec_result_module,priority:1" json:"module_id"`
	Caliber    string    `gorm:"type:varchar(4);not null" json:"caliber"`
	Adopted    bool      `gorm:"not null;default:false" json:"adopted"`
	// RuleDecisionID is the calculation the decision takes (the adopted row only).
	RuleDecisionID uint `gorm:"not null;default:0;index" json:"rule_decision_id"`
	// Period is the statistics window ("7d"), from WindowFrom to WindowTo.
	Period     string    `gorm:"type:varchar(12);not null;default:''" json:"period"`
	WindowFrom time.Time `json:"window_from"`
	WindowTo   time.Time `json:"window_to"`

	CPUSet          bool  `gorm:"column:cpu_set;not null;default:false" json:"cpu_set"`
	CPUCurrentMilli int64 `gorm:"column:cpu_current_milli;not null;default:0" json:"cpu_current_milli"`
	CPUMilli        int64 `gorm:"column:cpu_milli;not null;default:0" json:"cpu_milli"`
	CPULimitMilli   int64 `gorm:"column:cpu_limit_milli;not null;default:0" json:"cpu_limit_milli"`
	// CPUUse and MemoryUse are the use of one Pod at the percentile of the basis (cores, bytes); 0 for MAX, which takes the largest need of the three.
	CPUUse             float64 `gorm:"column:cpu_use;not null;default:0" json:"cpu_use"`
	MemorySet          bool    `gorm:"not null;default:false" json:"memory_set"`
	MemoryCurrentBytes int64   `gorm:"not null;default:0" json:"memory_current_bytes"`
	MemoryBytes        int64   `gorm:"not null;default:0" json:"memory_bytes"`
	MemoryLimitBytes   int64   `gorm:"not null;default:0" json:"memory_limit_bytes"`
	MemoryUse          float64 `gorm:"not null;default:0" json:"memory_use"`
	ReplicasSet        bool    `gorm:"not null;default:false" json:"replicas_set"`
	CurrentReplicas    int     `gorm:"not null;default:0" json:"current_replicas"`
	Replicas           int     `gorm:"not null;default:0" json:"replicas"`
	// ResourceClass is the class of the module at the cycle (the one evaluation of the module, see forecastsvc.ModuleClass).
	ResourceClass string `gorm:"type:varchar(8);not null;default:''" json:"resource_class"`
	// Certain says a decision may be made of the row; Caution why not.
	Certain bool   `gorm:"not null;default:false" json:"certain"`
	Caution string `gorm:"type:varchar(120);not null;default:''" json:"caution"`
	Formula string `gorm:"type:varchar(1200);not null;default:''" json:"formula"`
}

func (RecommendationResult) TableName() string { return "recommendation_result" }

// The outcomes of a cycle of a module.
const (
	RunComputed  = "computed"
	RunUncertain = "uncertain"
	RunFailed    = "failed"
)

// RecommendationRun is how the calculation of one cycle went for one module.
type RecommendationRun struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	StartedAt  time.Time `gorm:"not null;index;index:idx_rec_run_module,priority:2" json:"started_at"`
	ModuleID   uint      `gorm:"not null;index:idx_rec_run_module,priority:1" json:"module_id"`
	DurationMs int64     `gorm:"not null;default:0" json:"duration_ms"`
	Status     string    `gorm:"type:varchar(12);not null;index" json:"status"`
	Caliber    string    `gorm:"type:varchar(4);not null;default:''" json:"caliber"`
	Period     string    `gorm:"type:varchar(12);not null;default:''" json:"period"`
	Message    string    `gorm:"type:varchar(400);not null;default:''" json:"message"`
}

func (RecommendationRun) TableName() string { return "recommendation_run" }
