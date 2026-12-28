package migration

import (
	"context"
	"fmt"
	"github.com/cylonchau/kube-res-foresight/pkg/app/utils"
	"github.com/cylonchau/kube-res-foresight/pkg/assistant"
	"github.com/cylonchau/kube-res-foresight/pkg/clustersvc"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/forecastsvc"
	"github.com/cylonchau/kube-res-foresight/pkg/inventorysvc"
	"github.com/cylonchau/kube-res-foresight/pkg/ldapauth"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/notify/email"
	"github.com/cylonchau/kube-res-foresight/pkg/resourcequery"
	"github.com/cylonchau/kube-res-foresight/pkg/store"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
	"gorm.io/gorm"
	"sort"
	"strconv"
	"strings"
)

type permissionSeed struct {
	permission model.Permission
	parentCode string
}

func Migrate(driver string) error {
	// modules that exist before the prediction switch does keep predicting as they did: the switch is off only for the modules made
	// after it, so an upgrade stops nothing
	predictSwitchIsNew := false
	if model.DB != nil {
		if err := prepareForecastSchema(model.DB); err != nil {
			return err
		}
		predictSwitchIsNew = predictSwitchMissing(model.DB)
	}
	if err := autoMigrateSchema(store.GetInstance(), model.Models...); err != nil {
		return err
	}
	if model.DB == nil {
		return nil
	}
	if predictSwitchIsNew {
		if err := keepPredictionOfExistingModules(model.DB); err != nil {
			return err
		}
	}
	if err := normalizeSQLiteTimes(model.DB); err != nil {
		return err
	}
	if err := seedUserContacts(model.DB); err != nil {
		return err
	}
	if _, err := rdb.MoveMarkers(context.Background(), model.DB); err != nil {
		return err
	}
	if err := convertLegacyForecast(model.DB); err != nil {
		return err
	}
	if err := ensureAlgorithmConfigs(model.DB); err != nil {
		return err
	}
	// the new menus exist before the retired ones are removed, so their grants can be carried over
	if err := seedPlatformPermissions(); err != nil {
		return err
	}
	if err := migrateMenuGrants(model.DB); err != nil {
		return err
	}
	if err := grantNewPages(model.DB); err != nil {
		return err
	}
	if err := splitRecommendationMenus(model.DB); err != nil {
		return err
	}
	if err := removeOrphanForecastData(model.DB); err != nil {
		return err
	}
	if err := removeRetiredAlgorithms(model.DB); err != nil {
		return err
	}
	removedDemo, err := retireDemo(model.DB)
	if err != nil {
		return err
	}
	for _, what := range removedDemo {
		fmt.Printf("upgrade: removed the retired demo: %s\n", what)
	}
	if n, err := retireScaleAdmissions(model.DB); err != nil {
		return err
	} else if n > 0 {
		fmt.Printf("upgrade: removed %d admission records of scaling or replaced Pods (they are not admissions)\n", n)
	}
	if said, err := retireAssistantParameters(model.DB); err != nil {
		return err
	} else if said != "" {
		fmt.Printf("upgrade: %s\n", said)
	}
	if err := repairBrokenRemarks(model.DB); err != nil {
		return err
	}
	if n, err := labelDecisionVersions(model.DB); err != nil {
		return err
	} else if n > 0 {
		fmt.Printf("upgrade: %d recommendations have a decision version of the day they were made now\n", n)
	}
	if n, err := rejudgeEvaluations(model.DB); err != nil {
		return err
	} else if n > 0 {
		fmt.Printf("upgrade: %d evaluations of the recommendation mode judge the CPU by the Pods that ran now\n", n)
	}
	if n, err := renameGeneralNodePools(model.DB); err != nil {
		return err
	} else if n > 0 {
		fmt.Printf("upgrade: %d general node pools are balanced node pools now; a pool that is switched off stays off until it is switched on\n", n)
	}
	if _, err := rdb.NewPredictionDAO(model.DB).BackfillSnapshots(context.Background()); err != nil {
		return err
	}
	if err := migrateLDAPToSystemParameters(model.DB); err != nil {
		return err
	}
	if n, err := purgeDeletedUsers(model.DB); err != nil {
		return err
	} else if n > 0 {
		fmt.Printf("upgrade: removed %d users that were only marked deleted\n", n)
	}
	if err := cleanupRetiredModules(model.DB); err != nil {
		return err
	}
	// a module is unique by cluster, namespace, kind and workload now: the same workload name can be in two clusters. This changes an index, so it is part of the
	// migration and not of the defaults that a running platform reads again
	if err := upgradeModuleWorkloadIndex(); err != nil {
		return err
	}
	// and its name is unique within its cluster, not across them
	if err := upgradeModuleNameIndex(); err != nil {
		return err
	}
	if err := seedPlatformPermissions(); err != nil {
		return err
	}
	if err := ensureForecastTasks(); err != nil {
		return err
	}
	if err := seedDefaultUsers(); err != nil {
		return err
	}
	if err := EnsureDefaultConfigs(); err != nil {
		return err
	}
	// the forecast table, the biggest, is partitioned by day on PostgreSQL; a conversion that fails leaves it as it was and the platform works on it
	if err := partitionPredictions(model.DB); err != nil {
		fmt.Printf("upgrade: %v\n  the forecast table stays an ordinary table\n", err)
	}
	return nil
}
func Upgrade(driver string) error { return Migrate(driver) }

// purgeDeletedUsers removes the users an earlier version only marked as deleted, with what was theirs: deleting a user removes it from the database now.
func purgeDeletedUsers(db *gorm.DB) (int, error) {
	var count int64
	if err := db.Unscoped().Model(&model.User{}).Where("deleted_at IS NOT NULL").Count(&count).Error; err != nil || count == 0 {
		return 0, err
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		return rdb.PurgeUsers(tx, func(q *gorm.DB) *gorm.DB { return q.Where("deleted_at IS NOT NULL") })
	})
	return int(count), err
}

// predictSwitchMissing reports whether the modules of the database were made before the prediction switch existed.
func predictSwitchMissing(db *gorm.DB) bool {
	return db.Migrator().HasTable("forecast_module") && !db.Migrator().HasColumn("forecast_module", "predict_enabled")
}

// keepPredictionOfExistingModules turns the prediction on for the modules that were enabled when the switch was added, in the dynamic mode
// they ran in: the switch is off only for the modules made after it, so an upgrade stops nothing.
func keepPredictionOfExistingModules(db *gorm.DB) error {
	if err := db.Exec("UPDATE forecast_module SET predict_enabled = enabled, predict_mode = ?", model.PredictDynamic).Error; err != nil {
		return fmt.Errorf("keep the prediction of the existing modules on: %w", err)
	}
	return nil
}

func autoMigrateSchema(s store.Store, models ...interface{}) error {
	if model.DB == nil {
		return s.AutoMigrate(models...)
	}
	schemaConfig := *model.DB.Config
	schemaConfig.DisableForeignKeyConstraintWhenMigrating = true
	schemaDB := model.DB.Session(&gorm.Session{NewDB: true})
	schemaDB.Config = &schemaConfig
	if err := schemaDB.AutoMigrate(models...); err != nil {
		return err
	}
	return model.DB.AutoMigrate(models...)
}
func seedPlatformPermissions() error {
	if model.DB == nil {
		return nil
	}
	seeds := []permissionSeed{
		{permission: model.Permission{Name: "User Center", Code: "user-center", Type: "MENU", FeRoute: "/user-center", FeComponent: "view.user-center", Sort: 1, Visible: false, Status: true}},
		{permission: model.Permission{Name: "Dashboard", Code: "dashboard", Type: "MENU", FeRoute: "/dashboard", FeComponent: "view.dashboard", Icon: "carbon:home", Sort: 2, Visible: true, Status: true, BeApis: `["GET /api/v1/dashboard"]`}},
		{permission: model.Permission{Name: "AI Configuration", Code: "ai-config", Type: "DIRECTORY", FeRoute: "/ai-config", FeComponent: "layout.base", Icon: "carbon:bot", Sort: 56, Visible: true, Status: true}},
		{permission: model.Permission{Name: "AI Chat", Code: "ai-config_chat", Type: "MENU", FeRoute: "/ai-config/chat", FeComponent: "view.ai-config_chat", Icon: "carbon:chat", Sort: 0, Visible: true, Status: true,
			BeApis: `["GET /api/v1/assistant/status","POST /api/v1/assistant/chat","POST /api/v1/assistant/skill","GET /api/v1/assistant/export","POST /api/v1/assistant/chat/async","POST /api/v1/assistant/mail-me","GET /api/v1/assistant/async","GET /api/v1/assistant/async/*","POST /api/v1/assistant/async","POST /api/v1/assistant/async/*","GET /api/v1/assistant/conversations","GET /api/v1/assistant/conversations/*","POST /api/v1/assistant/conversations","POST /api/v1/assistant/conversations/*","PUT /api/v1/assistant/conversations","PUT /api/v1/assistant/conversations/*","DELETE /api/v1/assistant/conversations","DELETE /api/v1/assistant/conversations/*"]`}, parentCode: "ai-config"},
		{permission: model.Permission{Name: "AI Audit", Code: "ai-config_audit", Type: "MENU", FeRoute: "/ai-config/audit", FeComponent: "view.ai-config_audit", Icon: "carbon:report", Sort: 4, Visible: true, Status: true,
			BeApis: `["GET /api/v1/assistant/audit","GET /api/v1/assistant/audit/*"]`}, parentCode: "ai-config"},
		{permission: model.Permission{Name: "LLM Management", Code: "ai-config_llm", Type: "MENU", FeRoute: "/ai-config/llm", FeComponent: "view.ai-config_llm", Icon: "carbon:machine-learning-model", Sort: 1, Visible: true, Status: true,
			BeApis: `["GET /api/v1/assistant/connections","GET /api/v1/assistant/connections/*","POST /api/v1/assistant/connections","POST /api/v1/assistant/connections/*","PUT /api/v1/assistant/connections","PUT /api/v1/assistant/connections/*","DELETE /api/v1/assistant/connections","DELETE /api/v1/assistant/connections/*"]`}, parentCode: "ai-config"},
		{permission: model.Permission{Name: "AI Scheduled Tasks", Code: "ai-config_task", Type: "MENU", FeRoute: "/ai-config/task", FeComponent: "view.ai-config_task", Icon: "carbon:calendar", Sort: 3, Visible: true, Status: true,
			BeApis: `["GET /api/v1/assistant/tasks","GET /api/v1/assistant/tasks/*","POST /api/v1/assistant/tasks","POST /api/v1/assistant/tasks/*","PUT /api/v1/assistant/tasks","PUT /api/v1/assistant/tasks/*","DELETE /api/v1/assistant/tasks","DELETE /api/v1/assistant/tasks/*","POST /api/v1/overprovision/ai-advice/*"]`}, parentCode: "ai-config"},
		{permission: model.Permission{Name: "Skill Management", Code: "ai-config_skill", Type: "MENU", FeRoute: "/ai-config/skill", FeComponent: "view.ai-config_skill", Icon: "carbon:flow", Sort: 2, Visible: true, Status: true,
			BeApis: `["GET /api/v1/assistant/skills","GET /api/v1/assistant/skills/*","POST /api/v1/assistant/skills","POST /api/v1/assistant/skills/*","PUT /api/v1/assistant/skills","PUT /api/v1/assistant/skills/*","DELETE /api/v1/assistant/skills","DELETE /api/v1/assistant/skills/*","GET /api/v1/assistant/connection-options"]`}, parentCode: "ai-config"},
		{permission: model.Permission{Name: "AI Assistant Chat", Code: "assistant:chat", Type: "BUTTON", Status: true,
			BeApis: `["GET /api/v1/assistant/status","POST /api/v1/assistant/chat","POST /api/v1/assistant/skill","GET /api/v1/assistant/export","POST /api/v1/assistant/chat/async","POST /api/v1/assistant/mail-me","GET /api/v1/assistant/async","GET /api/v1/assistant/async/*","POST /api/v1/assistant/async","POST /api/v1/assistant/async/*","GET /api/v1/assistant/conversations","GET /api/v1/assistant/conversations/*","POST /api/v1/assistant/conversations","POST /api/v1/assistant/conversations/*","PUT /api/v1/assistant/conversations","PUT /api/v1/assistant/conversations/*","DELETE /api/v1/assistant/conversations","DELETE /api/v1/assistant/conversations/*"]`}},
		{permission: model.Permission{Name: "Authorization", Code: "authorization", Type: "DIRECTORY", FeRoute: "/authorization", FeComponent: "layout.base", Icon: "carbon:user-role", Sort: 60, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Users", Code: "authorization_user", Type: "MENU", FeRoute: "/authorization/user", FeComponent: "view.authorization_user", Icon: "carbon:user", Sort: 1, Visible: true, Status: true}, parentCode: "authorization"},
		{permission: model.Permission{Name: "Roles", Code: "authorization_role", Type: "MENU", FeRoute: "/authorization/role", FeComponent: "view.authorization_role", Icon: "carbon:group", Sort: 2, Visible: true, Status: true}, parentCode: "authorization"},
		{permission: model.Permission{Name: "Menus", Code: "authorization_menu", Type: "MENU", FeRoute: "/authorization/menu", FeComponent: "view.authorization_menu", Icon: "carbon:menu", Sort: 3, Visible: true, Status: true}, parentCode: "authorization"},
		{permission: model.Permission{Name: "Data Access", Code: "datasource", Type: "DIRECTORY", FeRoute: "/datasource", FeComponent: "layout.base", Icon: "carbon:data-base", Sort: 20, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Data Source Connections", Code: "datasource_connections", Type: "MENU", FeRoute: "/datasource/connections", FeComponent: "view.datasource_connections", Icon: "carbon:connect", Sort: 1, Visible: true, Status: true}, parentCode: "datasource"},
		{permission: model.Permission{Name: "Clusters", Code: "datasource_clusters", Type: "MENU", FeRoute: "/datasource/clusters", FeComponent: "view.datasource_clusters", Icon: "carbon:kubernetes", Sort: 3, Visible: true, Status: true}, parentCode: "datasource"},
		{permission: model.Permission{Name: "Metric Templates", Code: "datasource_metric-mappings", Type: "MENU", FeRoute: "/datasource/metric-mappings", FeComponent: "view.datasource_metric-mappings", Icon: "carbon:data-structured", Sort: 2, Visible: true, Status: true}, parentCode: "datasource"},
		{permission: model.Permission{Name: "Resource Analysis", Code: "resource-analysis", Type: "DIRECTORY", FeRoute: "/resource-analysis", FeComponent: "layout.base", Icon: "carbon:chart-multitype", Sort: 23, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Node Pool Management", Code: "node-pool", Type: "DIRECTORY", FeRoute: "/node-pool", FeComponent: "layout.base", Icon: "carbon:iot-connect", Sort: 29, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Node Pool Configuration", Code: "node-pool_pools", Type: "MENU", FeRoute: "/node-pool/pools", FeComponent: "view.node-pool_pools", Icon: "carbon:iot-connect", Sort: 1, Visible: true, Status: true}, parentCode: "node-pool"},
		{permission: model.Permission{Name: "Module Management", Code: "forecast-modules", Type: "DIRECTORY", FeRoute: "/forecast-modules", FeComponent: "layout.base", Icon: "carbon:cube", Sort: 24, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Module List", Code: "forecast-modules_modules", Type: "MENU", FeRoute: "/forecast-modules/modules", FeComponent: "view.forecast-modules_modules", Icon: "carbon:cube", Sort: 1, Visible: true, Status: true}, parentCode: "forecast-modules"},
		{permission: model.Permission{Name: "Forecast Management", Code: "forecast", Type: "DIRECTORY", FeRoute: "/forecast", FeComponent: "layout.base", Icon: "carbon:forecast-lightning", Sort: 25, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Algorithm Management", Code: "forecast_algorithms", Type: "MENU", FeRoute: "/forecast/algorithms", FeComponent: "view.forecast_algorithms", Icon: "carbon:model-alt", Sort: 1, Visible: true, Status: true}, parentCode: "forecast"},
		{permission: model.Permission{Name: "Model Management", Code: "forecast_models", Type: "MENU", FeRoute: "/forecast/models", FeComponent: "view.forecast_models", Icon: "carbon:machine-learning-model", Sort: 2, Visible: true, Status: true}, parentCode: "forecast"},
		{permission: model.Permission{Name: "Algorithm Scores", Code: "forecast_score-records", Type: "MENU", FeRoute: "/forecast/score-records", FeComponent: "view.forecast_score-records", Icon: "carbon:report", Sort: 3, Visible: true, Status: true}, parentCode: "forecast"},
		{permission: model.Permission{Name: "Current Ranking", Code: "forecast_ranking", Type: "MENU", FeRoute: "/forecast/ranking", FeComponent: "view.forecast_ranking", Icon: "carbon:trophy", Sort: 4, Visible: true, Status: true}, parentCode: "forecast"},
		{permission: model.Permission{Name: "Forecast Mode", Code: "forecast-results", Type: "DIRECTORY", FeRoute: "/forecast-results", FeComponent: "layout.base", Icon: "carbon:chart-evaluation", Sort: 26, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Forecast Effect Report", Code: "forecast-results_effect", Type: "MENU", FeRoute: "/forecast-results/effect", FeComponent: "view.forecast-results_effect", Icon: "carbon:report-data", Sort: 1, Visible: true, Status: true}, parentCode: "forecast-results"},
		{permission: model.Permission{Name: "Actual Evaluation Records", Code: "forecast-results_evaluations", Type: "MENU", FeRoute: "/forecast-results/evaluations", FeComponent: "view.forecast-results_evaluations", Icon: "carbon:chart-evaluation", Sort: 2, Visible: true, Status: true}, parentCode: "forecast-results"},
		{permission: model.Permission{Name: "Algorithm Leaderboard", Code: "forecast-results_leaderboard", Type: "MENU", FeRoute: "/forecast-results/leaderboard", FeComponent: "view.forecast-results_leaderboard", Icon: "carbon:trophy", Sort: 3, Visible: true, Status: true}, parentCode: "forecast-results"},
		{permission: model.Permission{Name: "Recommendation Mode", Code: "recommendation-mode", Type: "DIRECTORY", FeRoute: "/recommendation-mode", FeComponent: "layout.base", Icon: "carbon:calculator", Sort: 27, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Recommendation Effect Report", Code: "recommendation-mode_effect", Type: "MENU", FeRoute: "/recommendation-mode/effect", FeComponent: "view.recommendation-mode_effect", Icon: "carbon:report-data", Sort: 1, Visible: true, Status: true}, parentCode: "recommendation-mode"},
		{permission: model.Permission{Name: "Recommendation Evaluation Records", Code: "recommendation-mode_evaluations", Type: "MENU", FeRoute: "/recommendation-mode/evaluations", FeComponent: "view.recommendation-mode_evaluations", Icon: "carbon:chart-evaluation", Sort: 2, Visible: true, Status: true}, parentCode: "recommendation-mode"},
		{permission: model.Permission{Name: "Recommendation Task Runs", Code: "recommendation-mode_runs", Type: "MENU", FeRoute: "/recommendation-mode/runs", FeComponent: "view.recommendation-mode_runs", Icon: "carbon:analytics", Sort: 3, Visible: true, Status: true}, parentCode: "recommendation-mode"},
		{permission: model.Permission{Name: "Resource Dashboard", Code: "resource-analysis_overprovision", Type: "MENU", FeRoute: "/resource-analysis/overprovision", FeComponent: "view.resource-analysis_overprovision", Icon: "carbon:chart-multitype", Sort: 5, Visible: true, Status: true}, parentCode: "resource-analysis"},
		{permission: model.Permission{Name: "Resource Dashboard Detail", Code: "resource-analysis_overprovision-detail", Type: "MENU", FeRoute: "/resource-analysis/overprovision-detail", FeComponent: "view.resource-analysis_overprovision-detail", Icon: "carbon:chart-multitype", Sort: 5, Visible: false, Status: true}, parentCode: "resource-analysis"},
		{permission: model.Permission{Name: "Resource Changes and Cost", Code: "resource-analysis_resource-impact", Type: "MENU", FeRoute: "/resource-analysis/resource-impact", FeComponent: "view.resource-analysis_resource-impact", Icon: "carbon:chart-evaluation", Sort: 7, Visible: true, Status: true}, parentCode: "resource-analysis"},
		{permission: model.Permission{Name: "Cluster Dashboard", Code: "resource-analysis_cluster-dashboard", Type: "MENU", FeRoute: "/resource-analysis/cluster-dashboard", FeComponent: "view.resource-analysis_cluster-dashboard", Icon: "carbon:kubernetes", Sort: 6, Visible: true, Status: true}, parentCode: "resource-analysis"},
		{permission: model.Permission{Name: "Algorithm Run Status", Code: "forecast-results_algorithm-runs", Type: "MENU", FeRoute: "/forecast-results/algorithm-runs", FeComponent: "view.forecast-results_algorithm-runs", Icon: "carbon:analytics", Sort: 4, Visible: true, Status: true}, parentCode: "forecast-results"},
		{permission: model.Permission{Name: "Recommendations and Execution", Code: "forecast-actions", Type: "DIRECTORY", FeRoute: "/forecast-actions", FeComponent: "layout.base", Icon: "carbon:recommend", Sort: 28, Visible: true, Status: true}},
		{permission: model.Permission{Name: "History Data", Code: "forecast-actions_history", Type: "MENU", FeRoute: "/forecast-actions/history", FeComponent: "view.forecast-actions_history", Icon: "carbon:chart-line", Sort: 1, Visible: true, Status: true}, parentCode: "forecast-actions"},
		{permission: model.Permission{Name: "Resource Recommendations", Code: "forecast-actions_recommendations", Type: "MENU", FeRoute: "/forecast-actions/recommendations", FeComponent: "view.forecast-actions_recommendations", Icon: "carbon:recommend", Sort: 2, Visible: true, Status: true}, parentCode: "forecast-actions"},
		{permission: model.Permission{Name: "Scaling Execution Records", Code: "forecast-actions_executions", Type: "MENU", FeRoute: "/forecast-actions/executions", FeComponent: "view.forecast-actions_executions", Icon: "carbon:scales", Sort: 3, Visible: true, Status: true}, parentCode: "forecast-actions"},
		{permission: model.Permission{Name: "Degradation and Rollback Records", Code: "forecast-actions_fallbacks", Type: "MENU", FeRoute: "/forecast-actions/fallbacks", FeComponent: "view.forecast-actions_fallbacks", Icon: "carbon:warning-alt", Sort: 5, Visible: true, Status: true}, parentCode: "forecast-actions"},
		{permission: model.Permission{Name: "Admission Decisions", Code: "forecast-actions_admissions", Type: "MENU", FeRoute: "/forecast-actions/admissions", FeComponent: "view.forecast-actions_admissions", Icon: "carbon:application-web", Sort: 4, Visible: true, Status: true}, parentCode: "forecast-actions"},
		{permission: model.Permission{Name: "Monitoring Metrics", Code: "monitoring", Type: "DIRECTORY", FeRoute: "/monitoring", FeComponent: "layout.base", Icon: "carbon:dashboard", Sort: 30, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Metrics Dataset", Code: "monitoring_datasets", Type: "MENU", FeRoute: "/monitoring/datasets", FeComponent: "view.monitoring_datasets", Icon: "carbon:data-vis-4", Sort: 1, Visible: true, Status: true}, parentCode: "monitoring"},
		{permission: model.Permission{Name: "Metric Curves", Code: "monitoring_curves", Type: "MENU", FeRoute: "/monitoring/curves", FeComponent: "view.monitoring_curves", Icon: "carbon:chart-line-smooth", Sort: 3, Visible: true, Status: true}, parentCode: "monitoring"},
		{permission: model.Permission{Name: "Tasks", Code: "task-center", Type: "DIRECTORY", FeRoute: "/task-center", FeComponent: "layout.base", Icon: "carbon:task", Sort: 40, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Definitions", Code: "task-center_definition", Type: "MENU", FeRoute: "/task-center/definition", FeComponent: "view.task-center_definition", Icon: "carbon:task-settings", Sort: 1, Visible: true, Status: true}, parentCode: "task-center"},
		{permission: model.Permission{Name: "Execution Log", Code: "task-center_audit", Type: "MENU", FeRoute: "/task-center/audit", FeComponent: "view.task-center_audit", Icon: "carbon:document", Sort: 2, Visible: true, Status: true}, parentCode: "task-center"},
		{permission: model.Permission{Name: "System", Code: "system", Type: "DIRECTORY", FeRoute: "/system", FeComponent: "layout.base", Icon: "carbon:settings", Sort: 50, Visible: true, Status: true}},
		{permission: model.Permission{Name: "Settings", Code: "system_config", Type: "MENU", FeRoute: "/system/config", FeComponent: "view.system_config", Icon: "carbon:settings-adjust", Sort: 1, Visible: true, Status: true}, parentCode: "system"},
		{permission: model.Permission{Name: "Database Diagnostics", Code: "system_diagnostics", Type: "MENU", FeRoute: "/system/diagnostics", FeComponent: "view.system_diagnostics", Icon: "carbon:activity", Sort: 5, Visible: true, Status: true,
			BeApis: `["GET /api/v1/diagnostics/*"]`}, parentCode: "system"},
		{permission: model.Permission{Name: "Operation Logs", Code: "system_operation-log", Type: "MENU", FeRoute: "/system/operation-log", FeComponent: "view.system_operation-log", Icon: "carbon:catalog", Sort: 2, Visible: true, Status: true}, parentCode: "system"},
		{permission: model.Permission{Name: "Login Logs", Code: "system_login-log", Type: "MENU", FeRoute: "/system/login-log", FeComponent: "view.system_login-log", Icon: "carbon:user-activity", Sort: 4, Visible: true, Status: true}, parentCode: "system"},
		{permission: model.Permission{Name: "API Credentials", Code: "system_secret-keys", Type: "MENU", FeRoute: "/system/secret-keys", FeComponent: "view.system_secret-keys", Icon: "carbon:password", Sort: 3, Visible: true, Status: true}, parentCode: "system"},
		{permission: model.Permission{Name: "Admission Recommendations (read)", Code: "forecast:admission:read", Type: "BUTTON", BeApis: `["GET /api/v1/admission/recommendations"]`, Status: true}},
		{permission: model.Permission{Name: "Operator Decisions (read, report)", Code: "forecast:operator:use", Type: "BUTTON", BeApis: `["GET /api/v1/operator/modules","GET /api/v1/operator/settings","GET /api/v1/operator/decisions","POST /api/v1/operator/reports","GET /api/v1/operator/inventory-targets","POST /api/v1/operator/inventory","GET /api/v1/operator/cluster-settings","POST /api/v1/operator/events","POST /api/v1/operator/changes"]`, Status: true}},
		{permission: model.Permission{Name: "Metric Query Test (read)", Code: "forecast:query:test", Type: "BUTTON", BeApis: `["POST /api/v1/metric-queries/test"]`, Status: true}},
		{permission: model.Permission{Name: "Read APIs", Code: "sys:all:read", Type: "BUTTON", BeApis: `["GET /api/v1/*"]`, Status: true}},
		{permission: model.Permission{Name: "Write APIs", Code: "sys:all:write", Type: "BUTTON", BeApis: `["POST /api/v1/*","PUT /api/v1/*","DELETE /api/v1/*"]`, Status: true}},
	}
	seeds = append(seeds, pageButtons()...)
	ids := make(map[string]uint)
	for i := range seeds {
		seed := &seeds[i]
		if seed.parentCode != "" {
			seed.permission.ParentID = ids[seed.parentCode]
		}
		// a row an earlier release soft-deleted still holds the code: bring it back instead of inserting a second one
		if err := model.DB.Unscoped().Model(&model.Permission{}).Where("code = ? AND deleted_at IS NOT NULL", seed.permission.Code).
			Update("deleted_at", nil).Error; err != nil {
			return err
		}
		var current model.Permission
		if err := model.DB.Where("code = ?", seed.permission.Code).Assign(seed.permission).FirstOrCreate(&current).Error; err != nil {
			return err
		}
		// Visible has a database default of true, so GORM substitutes true for
		// the zero-value false while inserting a new hidden route. Persist the
		// seed's intended visibility explicitly for both fresh and upgraded DBs.
		if err := model.DB.Model(&current).UpdateColumn("visible", seed.permission.Visible).Error; err != nil {
			return err
		}
		current.Visible = seed.permission.Visible
		// Assign skips zero values, so a menu that moved to the top level (parent 0) or to another parent would keep
		// its old parent in an upgraded database; the seed is the truth.
		if err := model.DB.Model(&current).UpdateColumn("parent_id", seed.permission.ParentID).Error; err != nil {
			return err
		}
		current.ParentID = seed.permission.ParentID
		ids[current.Code] = current.ID
	}

	if err := applyMenuAPIs(model.DB); err != nil {
		return err
	}
	var role model.Role
	if err := model.DB.Where("code = ?", "ADMIN").FirstOrCreate(&role, model.Role{Name: "Administrator", Code: "ADMIN", Status: true}).Error; err != nil {
		return err
	}
	var permissions []model.Permission
	if err := model.DB.Find(&permissions).Error; err != nil {
		return err
	}
	if err := model.DB.Model(&role).Association("Permissions").Replace(permissions); err != nil {
		return err
	}
	if err := seedBusinessRole(model.DB); err != nil {
		return err
	}
	return upgradeBusinessRole(model.DB)
}
func seedDefaultUsers() error {
	if model.DB == nil {
		return nil
	}
	var role model.Role
	if err := model.DB.Where("code = ?", "ADMIN").First(&role).Error; err != nil {
		return err
	}
	var user model.User
	err := model.DB.Where("username = ?", "admin").First(&user).Error
	if err == gorm.ErrRecordNotFound {
		hash, hashErr := utils.HashPassword("123456")
		if hashErr != nil {
			return hashErr
		}
		user = model.User{Username: "admin", PasswordHash: hash, NickName: "Administrator", Status: true, Roles: []model.Role{role}}
		return model.DB.Create(&user).Error
	}
	if err != nil {
		return err
	}
	return model.DB.Model(&user).Association("Roles").Replace([]model.Role{role})
}
func EnsureDefaultConfigs() error {
	if model.DB == nil {
		return nil
	}
	configs := []model.SysConfig{
		{ConfigKey: "sys.auth.access_token_minutes", ConfigValue: "30", ConfigName: "Access Token Lifetime Minutes", Remark: "How long an access token lasts after sign-in; the web console renews it with the refresh token before it runs out."},
		{ConfigKey: "sys.auth.refresh_token_days", ConfigValue: "30", ConfigName: "Refresh Token Lifetime Days", Remark: "A sign-in whose token was not renewed for this many days ends and has to be made again."},
		{ConfigKey: "forecast.allow_admission_mode", ConfigValue: "false", ConfigName: "Allow Admission Mode", Remark: "Set to true only after the Kyverno policy has been verified in the target cluster. Until then modules cannot be put in admission mode."},
		{ConfigKey: "forecast.allow_auto_mode", ConfigValue: "false", ConfigName: "Allow Auto Mode", Remark: "Set to true only after kube-res-foresight-operator has been verified to scale and recover in the target cluster. Until then modules cannot be put in auto mode."},
		{ConfigKey: "forecast.resource_change_ratio", ConfigValue: "20", ConfigName: "Pod Resource Change Percent", Remark: "The Pod CPU and memory spec (requests) stays as it is until the forecast differs from it by more than this percent; a smaller difference does not rewrite it. Replicas are not affected: they follow the forecast every cycle."},
		{ConfigKey: "forecast.snapshot_max_per_module", ConfigValue: "200", ConfigName: "Snapshots Kept Per Module", Remark: "How many recommendation snapshots (the first, every change and one an hour at least) a module keeps; the oldest beyond it are deleted. The current recommendation is never deleted."},
		{ConfigKey: "forecast.decision_max_age_seconds", ConfigValue: "60", ConfigName: "Operator Decision Maximum Age (seconds)", Remark: "How old the recommendation the operator reads may be. When the stored one is older, the platform collects the new samples, forecasts and decides again before it answers, so the replicas follow the load of now and not the load of the last scheduled run. 0 turns this off and the operator reads what the scheduled task stored."},
		{ConfigKey: "forecast.lead_pod_ready_seconds", ConfigValue: "60", ConfigName: "Scale-ahead Pod Ready Seconds", Remark: "How many seconds a Pod takes from the scale-up until it is Ready (image pull, start, probes). It decides how far ahead of the load the replicas are asked for, until enough scale-ups of the module were measured; then the measured P90 is used instead."},
		{ConfigKey: "forecast.lead_node_provision_seconds", ConfigValue: "0", ConfigName: "Scale-ahead Node Provision Seconds", Remark: "How many seconds the cluster takes to add a node when new Pods do not fit (cluster autoscaler). Added to the Pod ready seconds while the module has too few measured scale-ups; 0 when nodes are always available."},
		{ConfigKey: "forecast.consensus_up_quantile", ConfigValue: "0.75", ConfigName: "Scale-up Consensus Quantile", Remark: "The replica counts of the algorithms are brought to one with a credibility-weighted quantile, 0.5 to 1. For a scale-up, the count that this share of the trust covers: higher asks for capacity sooner, lower follows the majority."},
		{ConfigKey: "forecast.consensus_down_quantile", ConfigValue: "0.9", ConfigName: "Scale-down Consensus Quantile", Remark: "Like the scale-up quantile, for a decline: a scale-down needs this share of the trust to agree that fewer replicas are enough over the whole horizon, and the load measured now to fit in them."},
		{ConfigKey: "forecast.emergency_scale_up", ConfigValue: "true", ConfigName: "Emergency Scale-up On Live Load", Remark: "When the load measured now needs more replicas than the forecast gave and the replicas in force, the platform raises the count to what the load needs and marks the decision urgent, so the operator acts at once without the cooldown or the step limit. false: the forecast alone decides."},
		{ConfigKey: "forecast.lead_cover_factor", ConfigValue: "2", ConfigName: "Forecast Reach As Multiple Of The Lead", Remark: "How many times the lead (the time from a scale-up decision until the new replicas take load: Pod ready time, decision wait and a margin for lateness) the forecasts have to reach ahead. A module whose forecast period is shorter is forecast that far anyway, so the load a scale-up has to meet is in sight. 1 ends the forecast where the lead ends; 1 to 6."},
		{ConfigKey: "forecast.short_term_recent_minutes", ConfigValue: "5", ConfigName: "Short-Term Correction: Recent Minutes", Remark: "The newest minutes compared with what an algorithm that remembers long (seasonal profile, historical percentile, seasonal naive, MSTL, Holt-Winters, peak envelope) would have forecast for them. A rise it did not see is added to its forecast and fades. 0 turns the correction off (at least three steps are used). Changing it changes the model version of those algorithms, so they are backtested again before they are followed."},
		{ConfigKey: "forecast.short_term_trigger", ConfigValue: "0.15", ConfigName: "Short-Term Correction: Trigger", Remark: "The share of the recent load the gap to the long-period forecast has to exceed before it is corrected (a gap inside twice the noise of the quiet stretch before is never corrected). 0.01 to 5."},
		{ConfigKey: "forecast.short_term_fade_minutes", ConfigValue: "30", ConfigName: "Short-Term Correction: Fade Minutes", Remark: "The half-life, in minutes, of the correction along the forecast: a burst fades back into the shape of the day. 1 to 1440."},
		{ConfigKey: "forecast.short_term_down_share", ConfigValue: "0", ConfigName: "Short-Term Correction: Share Of A Fall Followed", Remark: "The share of a fall below the long-period forecast that is followed. 0 never lowers the forecast (an algorithm that forecasts high on purpose, a percentile or an envelope, stays high); 1 follows fully."},
		{ConfigKey: "forecast.history_retention_days", ConfigValue: "0", ConfigName: "History Retention Days", Remark: "How many days the forecast history is kept: predictions, trainings, backtests, measured evaluations, recommendations, the operator's reports, admission records and scale-up records. The hourly task deletes what is older. 0 keeps the built-in periods (the forecasts follow forecast.prediction_retention_days, 30 days; 30 days for trainings, reports and records; 180 days for backtests, evaluations and recommendations). When it is set and shorter than the forecast retention it holds for the forecasts too. Snapshots and algorithm evaluations are capped by their own parameters. Not below 7 days if the dynamic replica uncertainty should rest on a month of evaluations."},
		{ConfigKey: "forecast.evaluation_max_per_module", ConfigValue: "20000", ConfigName: "Measured Evaluations Kept Per Module", Remark: "How many measured evaluations (a finished forecast compared with the load that came) a module keeps, the newest ones. The hourly task deletes the older ones, so the evaluation pages stay light. At least 100."},
		{ConfigKey: "forecast.score_max_per_module", ConfigValue: "300", ConfigName: "Algorithm Evaluations Kept Per Module", Remark: "How many algorithm evaluations (one evaluation scores every algorithm of the module at one time) a module keeps in the score records; the oldest beyond it are deleted automatically, for example 30 or 300."},
		{ConfigKey: "forecast.resource_hold_hours", ConfigValue: "24", ConfigName: "Pod Resource Hold Hours", Remark: "A decrease of the Pod CPU and memory spec waits until the spec has stood this many hours; an increase, a fixed period, a bypass and the OOM protection act at once."},
		{ConfigKey: "sys.auth.login_failure_threshold", ConfigValue: "3", ConfigName: "Login Failures Before Captcha", Remark: "Failed logins within the window after which the account and address must solve a captcha (1-100)."},
		{ConfigKey: "sys.auth.login_failure_window_minutes", ConfigValue: "15", ConfigName: "Login Failure Window Minutes", Remark: "How long failures count towards the captcha threshold (1-1440)."},
		{ConfigKey: "sys.login_log.retention_days", ConfigValue: "90", ConfigName: "Login Log Retention Days", Remark: "Login history older than this is deleted by the server every hour."},
		{ConfigKey: "sys.operation_log.retention_days", ConfigValue: "90", ConfigName: "Operation Log Retention Days", Remark: "Operation logs older than this are deleted by the server on a schedule."},
		{ConfigKey: "ui.table.default_visible_columns", ConfigValue: "5", ConfigName: "Default Visible Table Columns", Remark: "How many columns a list shows when it is first opened; structural and statistic columns do not count. A choice a user saved in the column settings wins."},
	}
	// the time limits of the platform and of the operator: parameters, not numbers in the code (see package timing)
	for _, p := range timing.All() {
		configs = append(configs, model.SysConfig{ConfigKey: p.Key, ConfigValue: strconv.Itoa(p.Default), ConfigName: p.Name, Remark: p.Remark})
	}
	configs = append(configs, ldapauth.DefaultConfigs()...)            // LDAP login is an ordinary system parameter group, off by default
	configs = append(configs, email.DefaultConfigs()...)               // the e-mail channel of the notifications: empty until an administrator sets the SMTP server
	configs = append(configs, assistant.DefaultConfigs()...)           // the switch of the AI assistant: off until an administrator turns it on
	configs = append(configs, inventorysvc.DefaultConfigs()...)        // the cluster name and the addresses of Grafana and of the platform
	configs = append(configs, forecastsvc.ResourceDefaultConfigs()...) // where the Requests and Limits of the resource dashboard come from, and in which order
	configs = append(configs, clustersvc.DefaultConfigs()...)          // the Cluster Agent: whether events are collected, which are not sent, the rules that read them
	configs = append(configs, resourcequery.Configs()...)              // the PromQL the resource pages and the Grafana dashboard share, at its defaults
	for i := range configs {
		words := configs[i].Remark
		if err := model.DB.Where("config_key = ?", configs[i].ConfigKey).FirstOrCreate(&configs[i]).Error; err != nil {
			return err
		}
		// a row an earlier version stored without a remark gets one; a remark that is there stays
		if words != "" && configs[i].Remark == "" {
			if err := model.DB.Model(&model.SysConfig{}).Where("config_key = ?", configs[i].ConfigKey).Update("remark", words).Error; err != nil {
				return err
			}
		}
	}
	// the cluster that existed before clusters were registered: the default one, named as the system parameter says; the modules, the keys and the data written before
	// name none and belong to it
	if err := ensureDefaultCluster(); err != nil {
		return err
	}
	// the margins and the mildest grade of the first rules of the recommendation are replaced by the bands of the second (one rule, one place to set it)
	if err := model.DB.Unscoped().Where("config_key IN ?", retiredAnalysisKeys).Delete(&model.SysConfig{}).Error; err != nil {
		return err
	}
	// the period of the analysis changed its meaning: it is what the recommendation is worked out over, so a row of an older version says so too
	if err := model.DB.Model(&model.SysConfig{}).Where("config_key = ?", timing.OPBaselineDays.Key).
		Updates(map[string]any{"config_name": timing.OPBaselineDays.Name, "remark": timing.OPBaselineDays.Remark}).Error; err != nil {
		return err
	}
	// the two upgrades below change what the module rows hold, so each runs once: the marker row says it did (a figure an administrator sets afterwards is theirs)
	first, err := firstRun(model.DB, capacityReserveMarker)
	if err != nil {
		return err
	}
	if first {
		if err := resetHiddenCapacityReserve(); err != nil {
			return err
		}
	}
	if err := splitLimitHeadroom(); err != nil {
		return err
	}
	if err := switchOnExistingFixedReplicas(); err != nil {
		return err
	}
	if err := retireHardMaximum(); err != nil {
		return err
	}
	return normalizeDecisionModes()
}

// hardMaximumMarker names the mark that says the hard maximum of the modules was folded into their maximum.
const hardMaximumMarker = "migration.hard_maximum_folded"

// retireHardMaximum folds the retired second maximum into the one there is. A module that could expand its ceiling ("dynamic") up to a hard maximum had been allowed that many
// replicas, so its maximum becomes the hard maximum, once; a module with a fixed ceiling keeps its maximum, whatever its old hard maximum said. The columns stay in the table,
// unread.
func retireHardMaximum() error {
	db := model.DB
	if !db.Migrator().HasTable("forecast_module") || !db.Migrator().HasColumn("forecast_module", "hard_max_replicas") || !db.Migrator().HasColumn("forecast_module", "max_replicas_mode") {
		return nil
	}
	if first, err := firstRun(db, hardMaximumMarker); err != nil || !first {
		return err
	}
	moved := db.Exec("UPDATE forecast_module SET max_replicas = hard_max_replicas WHERE max_replicas_mode = 'dynamic' AND hard_max_replicas > max_replicas")
	if moved.Error != nil {
		return moved.Error
	}
	if moved.RowsAffected > 0 {
		fmt.Printf("upgrade: %d modules had a hard maximum above their maximum: it is their maximum now (the expansion of the ceiling is retired)\n", moved.RowsAffected)
	}
	return nil
}

// decisionModeMarker names the mark that says the decision modes of the modules were made exclusive.
const decisionModeMarker = "migration.decision_modes_exclusive"

// normalizeDecisionModes gives the modules the decision modes they have now, once: a time period strategy, a metric trigger strategy and a fixed replicas strategy, each with its switch, of which
// at most one is on, and the forecast and the recommendation mode that are on only while none of them is. A module that had enabled periods or triggers gets the switch of that strategy on; when it
// had more than one the fixed count wins, then the periods, then the triggers; a module with a strategy on has its forecast and its recommendation mode off, because the strategy outranks them. A
// module that was in bypass is switched off (the bypass is retired: a module that does nothing is a module that is off). The marker row keeps this from running again, so what an administrator sets
// afterwards stays.
func normalizeDecisionModes() error {
	db := model.DB
	if !db.Migrator().HasTable(&model.ForecastModule{}) || !db.Migrator().HasColumn(&model.ForecastModule{}, "periods_enabled") {
		return nil
	}
	if first, err := firstRun(db, decisionModeMarker); err != nil || !first {
		return err
	}
	modules := func() *gorm.DB { return db.Model(&model.ForecastModule{}) }
	if db.Migrator().HasColumn(&model.ForecastModule{}, "bypass") {
		off := modules().Where("bypass = ?", true).Updates(map[string]any{"enabled": false, "bypass": false, "bypass_reason": ""})
		if off.Error != nil {
			return off.Error
		}
		if off.RowsAffected > 0 {
			fmt.Printf("upgrade: %d modules were in bypass: they are switched off now (the bypass is retired)\n", off.RowsAffected)
		}
	}
	if db.Migrator().HasTable(&model.ModulePeriod{}) {
		if err := modules().Where("id IN (?)", db.Model(&model.ModulePeriod{}).Select("module_id").Where("enabled = ?", true)).Update("periods_enabled", true).Error; err != nil {
			return err
		}
	}
	if db.Migrator().HasTable(&model.ModuleTrigger{}) {
		if err := modules().Where("id IN (?)", db.Model(&model.ModuleTrigger{}).Select("module_id").Where("enabled = ?", true)).Update("triggers_enabled", true).Error; err != nil {
			return err
		}
	}
	// a fixed count with no count is no strategy; the fixed count wins over the periods, the periods over the triggers
	steps := []struct {
		where  string
		values map[string]any
	}{
		{"fixed_replicas_enabled = ? AND fixed_replicas <= 0", map[string]any{"fixed_replicas_enabled": false}},
		{"fixed_replicas_enabled = ?", map[string]any{"periods_enabled": false, "triggers_enabled": false}},
		{"periods_enabled = ?", map[string]any{"triggers_enabled": false}},
	}
	for _, st := range steps {
		if err := modules().Where(st.where, true).Updates(st.values).Error; err != nil {
			return err
		}
	}
	taken := modules().Where("fixed_replicas_enabled = ? OR periods_enabled = ? OR triggers_enabled = ?", true, true, true).
		Where("predict_enabled = ? OR decision_source = ?", true, model.DecisionRule).
		Updates(map[string]any{"predict_enabled": false, "decision_source": model.DecisionAlgorithm})
	if taken.Error != nil {
		return taken.Error
	}
	if taken.RowsAffected > 0 {
		fmt.Printf("upgrade: %d modules had a strategy on beside the forecast or the recommendation mode: the strategy decides, the forecast and the recommendation mode are off now\n", taken.RowsAffected)
	}
	return nil
}

// fixedSwitchMarker names the mark that says the fixed replicas of the modules that had one were switched on.
const fixedSwitchMarker = "migration.fixed_replicas_switch"

// switchOnExistingFixedReplicas gives the fixed replicas a switch of their own. A module that had a fixed count before the switch existed kept its replicas at it, so the
// switch of such a module is turned on, once: the marker row says it was done, and a switch an administrator turns off afterwards stays off.
func switchOnExistingFixedReplicas() error {
	db := model.DB
	if !db.Migrator().HasTable(&model.ForecastModule{}) {
		return nil
	}
	if first, err := firstRun(db, fixedSwitchMarker); err != nil || !first {
		return err
	}
	return db.Model(&model.ForecastModule{}).Where("fixed_replicas > ?", 0).Update("fixed_replicas_enabled", true).Error
}

// capacityReserveMarker names the mark that says the hidden capacity reserve was cleared.
const capacityReserveMarker = "migration.capacity_reserve_cleared"

// limitFactorMarker names the mark that says the Limits margins were turned into coefficients.
const limitFactorMarker = "migration.limit_margin_to_factor"

// splitLimitHeadroom turns the Limits margin of a module (the share added over the P99 use: 0.3 = +30%) into the coefficient it is now (the multiple of the P99 use: 1.3), one
// for the CPU and one for the memory, and does the same for the system parameter. A margin written in two forms earlier (rec_limit_headroom, one for both resources) goes
// the same way. Each old column is emptied once its figure has moved, and a marker row keeps the system parameter from being turned twice.
func splitLimitHeadroom() error {
	db := model.DB
	if db.Migrator().HasTable("forecast_module") {
		for _, c := range []struct{ old, cpu, memory string }{
			{"rec_limit_headroom", "rec_cpu_limit_factor", "rec_memory_limit_factor"},
		} {
			if db.Migrator().HasColumn("forecast_module", c.old) {
				if err := db.Exec("UPDATE forecast_module SET " + c.cpu + " = 1 + " + c.old + " WHERE " + c.old + " > 0 AND " + c.cpu + " = 0").Error; err != nil {
					return err
				}
				if err := db.Exec("UPDATE forecast_module SET " + c.memory + " = 1 + " + c.old + " WHERE " + c.old + " > 0 AND " + c.memory + " = 0").Error; err != nil {
					return err
				}
				if err := db.Exec("UPDATE forecast_module SET " + c.old + " = 0 WHERE " + c.old + " > 0").Error; err != nil {
					return err
				}
			}
		}
		for _, c := range []struct{ old, factor string }{
			{"rec_cpu_limit_headroom", "rec_cpu_limit_factor"},
			{"rec_memory_limit_headroom", "rec_memory_limit_factor"},
		} {
			if db.Migrator().HasColumn("forecast_module", c.old) {
				if err := db.Exec("UPDATE forecast_module SET " + c.factor + " = 1 + " + c.old + " WHERE " + c.old + " > 0 AND " + c.factor + " = 0").Error; err != nil {
					return err
				}
				if err := db.Exec("UPDATE forecast_module SET " + c.old + " = 0 WHERE " + c.old + " > 0").Error; err != nil {
					return err
				}
			}
		}
	}
	// the system parameter: the old row held the margin in percent (20 = +20%), the new one the multiple in percent (120 = x1.2); a value an administrator set is kept
	if first, err := firstRun(db, limitFactorMarker); err != nil || !first {
		return err
	}
	var old model.SysConfig
	if err := db.Where("config_key = ?", "analysis.rec_limit_headroom_percent").Limit(1).Find(&old).Error; err != nil {
		return err
	}
	if old.ConfigKey == "" {
		return nil
	}
	if margin, err := strconv.ParseFloat(strings.TrimSpace(old.ConfigValue), 64); err == nil && margin >= 0 {
		factor := model.SysConfig{ConfigKey: "analysis.rec_limit_factor_percent", ConfigValue: strconv.FormatFloat(100+margin, 'f', -1, 64), ConfigName: "Recommendation Limits Coefficient (percent of the P99 use)",
			Remark: "Moved from the Limits margin of the system settings."}
		if err := db.Where("config_key = ?", factor.ConfigKey).Assign(map[string]any{"config_value": factor.ConfigValue}).FirstOrCreate(&factor).Error; err != nil {
			return err
		}
	}
	return db.Unscoped().Where("config_key = ?", old.ConfigKey).Delete(&model.SysConfig{}).Error
}

// resetHiddenCapacityReserve clears the 0.7 the module form wrote into the capacity reserve coefficient (target_utilization) of every module it saved, although the
// field was shown only for the dynamic replicas: the CPU and memory recommendation is now divided by that coefficient, and a figure nobody saw must not shrink the
// recommendation of a module that never used it. A module with dynamic replicas chose its figure where it was shown, and keeps it.
func resetHiddenCapacityReserve() error {
	if !model.DB.Migrator().HasTable(&model.ForecastModule{}) {
		return nil // a database that has no modules yet has nothing to clear
	}
	return model.DB.Model(&model.ForecastModule{}).Where("target_utilization = ? AND replica_mode <> ?", 0.7, model.ReplicaModeDynamic).
		Update("target_utilization", 0).Error
}

// retiredAnalysisKeys are the system parameters of the first rules of the recommendation (a margin over P95, a margin over P99 and a factor over the highest use,
// and the share of the mildest grade): the bands of the second rules (analysis.rec_*) take their place.
var retiredAnalysisKeys = []string{"analysis.cpu_margin_percent", "analysis.memory_margin_percent", "analysis.memory_peak_percent", "analysis.grade_mild_percent", "analysis.rec_min_replicas", "analysis.rec_max_scale_in_percent", "analysis.node_memory_heavy_gib_per_core"}

// retiredWorkflowTables are the tables of the removed workflow engine and Telegram integration. Tables whose
// name starts with "telegram" are retired as well, which also covers the GORM default names of the binding tables.
var retiredWorkflowTables = []string{"bot_command_def", "notify_template", "workflow_def", "workflow_instance", "workflow_pending_reply"}

// RetiredTable is one table the upgrade removes, with the rows it held, printed before the removal.
type RetiredTable struct {
	Name string
	Rows int64
}

// retiredInventory lists the retired tables that exist in the database, so an administrator sees what the
// explicit upgrade is about to drop before it happens.
func retiredInventory(db *gorm.DB, tables []string) ([]RetiredTable, error) {
	existing, err := db.Migrator().GetTables()
	if err != nil {
		return nil, err
	}
	retired := make(map[string]bool, len(tables))
	for _, name := range tables {
		retired[name] = true
	}
	inventory := []RetiredTable{}
	for _, name := range existing {
		if !retired[name] && !strings.HasPrefix(name, "telegram") {
			continue
		}
		var rows int64
		if err := db.Table(name).Count(&rows).Error; err != nil {
			return nil, fmt.Errorf("count retired table %s: %w", name, err)
		}
		inventory = append(inventory, RetiredTable{Name: name, Rows: rows})
	}
	sort.Slice(inventory, func(i, j int) bool { return inventory[i].Name < inventory[j].Name })
	return inventory, nil
}

// cleanupRetiredModules is opt-in through --migration / --upgrade. It never runs on ordinary startup.
func cleanupRetiredModules(db *gorm.DB) error {
	tables := []string{"chain_address_label", "chain_cluster_member", "chain_entity", "chain_label_claim", "chain_label_source", "chain_monitor", "chain_node", "chain_token_transfer", "coin", "collector_checkpoint", "collector_endpoint", "collector_provider", "collector_task", "decision_output", "decision_run", "decision_state_history", "depth_latest", "depth_raw", "depth_snapshot", "depth_wall", "exchange_fee_rate", "exchange_flow_cursor", "exchange_flow_hour", "exchange_market", "exchange_position", "exchange_position_event", "exchange_position_hour", "exchange_position_raw", "exchange_watch", "grid_run", "indicator_signal", "indicator_value", "kill_switch_audit", "market_derivatives", "market_derivatives_history", "market_funding_rate", "market_kline", "market_kline_official", "market_liquidation", "market_order_book", "market_order_flow", "market_source", "market_ticker_snapshot", "onchain_risk_event", "onchain_risk_rule", "pm_backfill", "pm_mapping", "pm_market", "pm_resolved", "pm_snapshot", "pm_window", "risk_assessment", "risk_incident", "risk_plan", "risk_setting", "risk_venue_setting", "scanner_address_cursor", "scanner_block_checkpoint", "scanner_chain_state", "sentiment_hour", "signal", "signal_asset_state", "signal_composite", "signal_holding", "signal_regime_log", "signal_weight", "signal_weight_log", "skill", "skill_version", "strategy_lot", "strategy_plan_state", "strategy_skill_binding", "trade_alert_rule", "trade_decision", "trade_fill", "trade_intent", "trade_order", "trade_position", "trade_route_config", "trade_route_evaluation", "trade_strategy", "trading_account"}
	tables = append(tables, retiredForecastTables...)
	tables = append(tables, retiredWorkflowTables...)
	tables = append(tables, legacyLDAPTables...)
	inventory, err := retiredInventory(db, tables)
	if err != nil {
		return err
	}
	// the whole inventory is printed before anything is dropped, so the operator can see what is about to go
	if len(inventory) > 0 {
		fmt.Printf("upgrade: %d retired tables will be dropped:\n", len(inventory))
		for _, table := range inventory {
			fmt.Printf("upgrade:   %s (%d rows)\n", table.Name, table.Rows)
		}
	}
	for _, table := range inventory {
		if err := db.Migrator().DropTable(table.Name); err != nil {
			return fmt.Errorf("remove retired table %s: %w", table.Name, err)
		}
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var permissions []model.Permission
		if err := tx.Find(&permissions).Error; err != nil {
			return err
		}
		removed := make(map[uint]bool)
		for _, p := range permissions {
			if (p.Type != "BUTTON" && !model.IsPlatformRoute(p.Code)) || model.IsRetiredPermission(p.Code) {
				removed[p.ID] = true
			}
		}
		for changed := true; changed; {
			changed = false
			for _, p := range permissions {
				if removed[p.ParentID] && !removed[p.ID] {
					removed[p.ID] = true
					changed = true
				}
			}
		}
		for _, p := range permissions {
			if removed[p.ID] {
				if err := tx.Exec("DELETE FROM sys_role_permissions WHERE permission_id = ?", p.ID).Error; err != nil {
					return err
				}
				// hard delete: a soft-deleted row keeps its unique code, and a menu that comes back (a retired code reused
				// by a later release) could then not be seeded
				if err := tx.Unscoped().Delete(&p).Error; err != nil {
					return err
				}
			}
		}
		retiredTasks := []string{"strategy.historical.replay", "market.hourly.aggregation", "scanner.label.import", "sentiment.tally", "signal.composite"}
		if err := tx.Where("task_type IN ?", retiredTasks).Delete(&model.TaskDefinition{}).Error; err != nil {
			return err
		}
		if err := tx.Where("job_type IN ?", retiredTasks).Delete(&model.Job{}).Error; err != nil {
			return err
		}
		return tx.Where("config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ? OR config_key LIKE ?", "sys.market.%", "telegram.%", "depth.%", "scanner.%", "signal.%", "sentiment.%", "llm.%", "skills.%", "hyperliquid.%", "binance_copy.%", "okx_copy.%", "trade.%").Delete(&model.SysConfig{}).Error
	})
}

// ensureForecastTasks seeds the scheduled forecasting jobs. They do nothing while no module is enabled, and an
// administrator can change or disable their schedule in the task center; existing rows are never overwritten.
func ensureForecastTasks() error {
	if model.DB == nil {
		return nil
	}
	defaults := []model.TaskDefinition{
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
	for i := range defaults {
		if err := model.DB.Where("task_type = ?", defaults[i].TaskType).FirstOrCreate(&defaults[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

// ensureDefaultCluster makes the default cluster the first time (named by the system parameter cluster.name, which is what the operator of a platform with one cluster
// always reported under) and leaves one that exists as it is. The rows written before clusters were registered name none, and belong to it.
func ensureDefaultCluster() error {
	if model.DB == nil || !model.DB.Migrator().HasTable(&model.Cluster{}) {
		return nil
	}
	name := inventorysvc.DefaultCluster
	var cfg model.SysConfig
	if err := model.DB.Where("config_key = ?", inventorysvc.KeyClusterName).First(&cfg).Error; err == nil && strings.TrimSpace(cfg.ConfigValue) != "" {
		name = strings.TrimSpace(cfg.ConfigValue)
	}
	_, err := rdb.NewClusterDAO(model.DB).EnsureDefault(context.Background(), name)
	return err
}

// moduleClusterIndexMarker says the unique index of the modules was made again with the cluster in it.
const moduleClusterIndexMarker = "upgrade.module_cluster_index"

// upgradeModuleWorkloadIndex makes the unique index of the workload of a module again, with the cluster as its first column, once: AutoMigrate does not change an index that
// exists under the same name, so a database made before clusters were registered would go on refusing the same workload name in a second cluster. The marker is written
// after the work, so an interrupted upgrade does it again.
func upgradeModuleWorkloadIndex() error {
	if model.DB == nil || !model.DB.Migrator().HasTable(&model.ForecastModule{}) {
		return nil
	}
	var done int64
	if err := model.DB.Model(&model.SysConfig{}).Where("config_key = ?", moduleClusterIndexMarker).Count(&done).Error; err != nil || done > 0 {
		return err
	}
	m := model.DB.Migrator()
	if m.HasIndex(&model.ForecastModule{}, "idx_module_workload") {
		if err := m.DropIndex(&model.ForecastModule{}, "idx_module_workload"); err != nil {
			return err
		}
	}
	if err := m.CreateIndex(&model.ForecastModule{}, "idx_module_workload"); err != nil {
		return err
	}
	marker := model.SysConfig{ConfigKey: moduleClusterIndexMarker, ConfigValue: "done", ConfigName: "Upgrade Marker: Module Workload Index With Cluster",
		Remark: "Written when the unique index of the workload of a module was made again with the cluster in it, so the same workload can be a module in two clusters. Do not delete it."}
	return model.DB.Create(&marker).Error
}

// oldModuleNameIndex is the unique index on the name of a module alone, as it was made before the name was unique within its cluster (idx_module_cluster_name).
const oldModuleNameIndex = "idx_forecast_module_name"

// upgradeModuleNameIndex drops the unique index on the name of a module alone, so the same name can be a module in two clusters (the index of the cluster and the name is made by the
// schema migration from the model). AutoMigrate never drops an index, and a database made before keeps refusing the name. Nothing is lost: the new index is the narrower rule.
func upgradeModuleNameIndex() error {
	if model.DB == nil || !model.DB.Migrator().HasTable(&model.ForecastModule{}) {
		return nil
	}
	m := model.DB.Migrator()
	if !m.HasIndex(&model.ForecastModule{}, oldModuleNameIndex) {
		return nil
	}
	return m.DropIndex(&model.ForecastModule{}, oldModuleNameIndex)
}
