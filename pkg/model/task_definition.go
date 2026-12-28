package model

import (
	"gorm.io/gorm"
	"time"
)

func init() {
	RegisterModel(&TaskDefinition{})
}

// TaskDefinition defines the scheduling rules for background jobs
type TaskDefinition struct {
	ID        uint           `gorm:"primaryKey" json:"id" column_setting:"true"`
	CreatedAt time.Time      `json:"created_at" column_setting:"false"`
	UpdatedAt time.Time      `json:"updated_at" column_setting:"false"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-" column_setting:"false"`

	TaskType                 string  `gorm:"type:varchar(50);uniqueIndex;not null" json:"task_type" column_setting:"true"` // e.g., notify, cleanup
	Description              string  `gorm:"type:varchar(255)" json:"description" column_setting:"true"`
	CronExpr                 string  `gorm:"type:varchar(100);not null" json:"cron_expr" column_setting:"true"` // ms/sec/min/hour/day/month/week, e.g. */100 * * * * * *
	Enabled                  bool    `gorm:"default:true" json:"enabled" column_setting:"true"`
	Params                   string  `gorm:"type:text" json:"params" column_setting:"true"` // task-specific JSON params
	MaxRetry                 int     `gorm:"not null;default:3" json:"max_retry" column_setting:"false"`
	RetryForever             bool    `gorm:"not null;default:false" json:"retry_forever" column_setting:"false"`
	RetryInitialSeconds      int     `gorm:"not null;default:60" json:"retry_initial_seconds" column_setting:"false"`
	RetryBackoffFactor       float64 `gorm:"not null;default:2" json:"retry_backoff_factor" column_setting:"false"`
	RetryMaxSeconds          int     `gorm:"not null;default:3600" json:"retry_max_seconds" column_setting:"false"`
	ExecutionIntervalSeconds int     `gorm:"not null;default:0" json:"execution_interval_seconds" column_setting:"false"`
	WatchIntervalSeconds     int     `gorm:"not null;default:0" json:"watch_interval_seconds" column_setting:"false"`

	LastRunTime *time.Time `json:"-" column_setting:"false"`
	NextRunTime *time.Time `gorm:"index" json:"-" column_setting:"false"`

	// Virtual display fields
	LastRunDisplay string `gorm:"-" json:"last_run_time" column_setting:"true"`
	NextRunDisplay string `gorm:"-" json:"next_run_time" column_setting:"true"`
}

// AfterFind GORM Hook: Format run times for display
func (td *TaskDefinition) AfterFind(tx *gorm.DB) (err error) {
	if td.LastRunTime != nil {
		td.LastRunDisplay = td.LastRunTime.Format("2006-01-02 15:04:05.000")
	} else {
		td.LastRunDisplay = "-"
	}

	if td.NextRunTime != nil {
		td.NextRunDisplay = td.NextRunTime.Format("2006-01-02 15:04:05.000")
	} else {
		td.NextRunDisplay = "-"
	}
	return nil
}

func (TaskDefinition) TableName() string {
	return "task_definition"
}

// DefaultScheduledTasks is shared by explicit upgrades and the read-only task
// catalog. Each call returns new rows because GORM assigns IDs while seeding.
func DefaultScheduledTasks() []TaskDefinition {
	return []TaskDefinition{
		{TaskType: "ai.schedule", Description: "Queue the AI scheduled tasks that are due (the tasks are made in the chat or in AI configuration)", CronExpr: "@every 1m", Enabled: true},
		{TaskType: "forecast.run", Description: "Collect history, predict and recommend for every enabled module", CronExpr: "@every 5m", Enabled: true},
		{TaskType: "ldap.sync", Description: "Disable accounts the LDAP directory disabled or removed", CronExpr: "@every 1h", Enabled: true},
		{TaskType: "forecast.score", Description: "Score and rank the algorithm instances of every module", CronExpr: "@every 6h", Enabled: true},
		{TaskType: "forecast.evaluate", Description: "Score finished predictions against the actuals collected since", CronExpr: "@every 1h", Enabled: true},
		{TaskType: "forecast.backtest", Description: "Backtest every enabled algorithm against the baselines", CronExpr: "@every 6h", Enabled: true},
		{TaskType: "forecast.overprovision", Description: "Analyse what the Pods of every enabled module request against what they used, over seven windows", CronExpr: "@every 6h", Enabled: true},
		{TaskType: "forecast.replica_guard", Description: "Recommendation mode: evaluate short-window and emergency replica protection", CronExpr: "@every 1m", Enabled: true},
		{TaskType: "forecast.rule", Description: "Resource Assessment: calculate the fixed formula of the resource analysis (P90, P95, P99 of the real use) for the modules that follow it, and for the others when the last one is old", CronExpr: "@every 10m", Enabled: true},
		{TaskType: "cluster.fill_usage", Description: "Ask Prometheus for the usage of a node, Pod, workload or HPA before, at and after each change the operator reported, once the time after it has passed", CronExpr: "@every 1m", Enabled: true},
		{TaskType: "cluster.prune", Description: "Delete the cluster events that are past their retention (system parameter cluster.retention_days, 3 days unless changed)", CronExpr: "@every 1h", Enabled: true},
		{TaskType: "inventory.prune", Description: "Delete the cluster snapshots and the workload configuration history that are past their retention", CronExpr: "@every 24h", Enabled: true},
	}
}
