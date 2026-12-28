package migration

import (
	"encoding/json"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"gorm.io/gorm"
)

// The API routes a menu needs, and the business role.
//
// A role reaches an API only through a permission that lists it ("METHOD /path"). The pattern language is the one of the permission check
// (Casbin keyMatch2): ":id" stands for one path segment, "/*" for any path below, and a star that does not follow a slash means nothing, so
// "/api/v1/modules*" would match "/api/v1/modules" and not "/api/v1/modules/5". Every list here therefore names a collection as two entries,
// "/api/v1/x" and "/api/v1/x/*".

// both is a collection and everything below it, for the methods given.
func both(path string, methods ...string) []string {
	out := make([]string, 0, len(methods)*2)
	for _, m := range methods {
		out = append(out, m+" "+path, m+" "+path+"/*")
	}
	return out
}

func apiList(groups ...[]string) string {
	list := []string{}
	for _, g := range groups {
		list = append(list, g...)
	}
	raw, _ := json.Marshal(list)
	return string(raw)
}

func get(paths ...string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		out = append(out, "GET "+p)
	}
	return out
}

var (
	readMethods  = []string{"GET"}
	writeMethods = []string{"GET", "POST", "PUT", "DELETE"}
)

// chatAPIs is what the chat needs: asking (at once or in the background), the commands, the file of a status report, the user's own
// conversations (listed, read, renamed, deleted) and the background tasks of the questions. Every one of them is bound to the signed-in user in
// the handler, so granting them gives a user nothing of anybody else's.
func chatAPIs() []string {
	return apiList2(
		get("/api/v1/assistant/status", "/api/v1/assistant/export"),
		[]string{"POST /api/v1/assistant/chat", "POST /api/v1/assistant/skill", "POST /api/v1/assistant/chat/async", "POST /api/v1/assistant/mail-me"},
		both("/api/v1/assistant/conversations", writeMethods...),
		both("/api/v1/assistant/async", readMethods...),
		both("/api/v1/assistant/async", "POST"),
	)
}

func apiList2(groups ...[]string) []string {
	var out []string
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

// moduleSettingReads are the system parameters module management and the page of a module read to show what a module follows where it states no figure of its own: the
// coefficients of the analysis and the times of the operator's rules in an outage. Each is named, so a role that holds the menu reads these and no other parameter.
func moduleSettingReads() []string {
	keys := []string{"analysis.baseline_window_days", "analysis.grade_moderate_percent", "analysis.grade_severe_percent", "analysis.rec_limit_factor_percent", "analysis.rec_limit_guard_percent", "analysis.replica_scale_in_tolerance_percent",
		"analysis.rec_p90_high_percent", "analysis.rec_p90_low_percent", "analysis.rec_p90_target_percent", "analysis.rec_p95_high_percent", "analysis.rec_p95_low_percent",
		"analysis.rec_p95_target_percent", "analysis.rec_p99_high_percent", "analysis.rec_p99_low_percent", "analysis.rec_p99_target_percent", "analysis.rec_sustain_minutes",
		"analysis.guard_profile", "analysis.guard_mode", "analysis.guard_memory", "analysis.guard_step", "analysis.guard_fast", "analysis.guard_medium", "analysis.guard_slow", "analysis.guard_coverage", "analysis.guard_cpu_target", "analysis.guard_memory_target", "analysis.guard_cpu_alarm", "analysis.guard_memory_alarm", "analysis.guard_confirm", "analysis.guard_points", "analysis.guard_stable", "analysis.guard_short",
		"analysis.throttle_percent", "operator.decision_cache_ttl_seconds", "operator.degrade_cooldown_seconds", "operator.degrade_hold_seconds", "operator.recover_answers",
		"operator.recover_stable_seconds"}
	out := make([]string, len(keys))
	for i, key := range keys {
		out[i] = "GET /api/v1/configs/" + key
	}
	return out
}

// moduleReads are the reads every forecast page makes about modules.
func moduleReads() []string { return both("/api/v1/modules", readMethods...) }

// menuAPIs are the APIs of each menu of the forecasting pages and of the chat: a role that holds the menu can use the page.
var menuAPIs = map[string][]string{
	// the clusters page: the clusters, the access keys that can be bound to one, and the data sources it can read the usage of a cluster from
	"datasource_clusters": apiList2(both("/api/v1/clusters", writeMethods...), get("/api/v1/cluster-keys", "/api/v1/datasources/options")),
	"forecast-modules_modules": apiList2(
		both("/api/v1/modules", writeMethods...),
		get("/api/v1/datasources/options", "/api/v1/metrics/catalog", "/api/v1/dataset/catalog", "/api/v1/metric-presets", "/api/v1/clusters"),
		both("/api/v1/metric-mappings", readMethods...),
		both("/api/v1/forecast-metrics", readMethods...),
		both("/api/v1/algorithms", readMethods...),
		[]string{"POST /api/v1/metric-queries/test", "POST /api/v1/controls/*"},
		moduleSettingReads(),
	),
	// the history data of both ways of deciding
	"forecast-actions_history": apiList2(moduleReads(), get("/api/v1/predictions", "/api/v1/recommendation-mode/history"), both("/api/v1/forecast-metrics", readMethods...), both("/api/v1/algorithms", readMethods...)),
	"forecast-results_effect":  apiList2(moduleReads(), get("/api/v1/dataset/catalog")),
	"forecast-results_evaluations": apiList2(moduleReads(), get("/api/v1/evaluations", "/api/v1/backtests"),
		both("/api/v1/algorithms", readMethods...)),
	"forecast-results_leaderboard": apiList2(moduleReads(), both("/api/v1/algorithm-scores", readMethods...), both("/api/v1/algorithm-rankings", readMethods...),
		both("/api/v1/algorithms", readMethods...)),
	"resource-analysis_resource-impact": get("/api/v1/clusters", "/api/v1/overprovision/impact"),
	"resource-analysis_overprovision":   apiList2(moduleReads(), get("/api/v1/overprovision/resources", "/api/v1/overprovision/impact", "/api/v1/overprovision/ai-advice", "/api/v1/grafana/settings", "/api/v1/grafana/dashboard")),
	// the page of one module (the second level of the resource dashboard) and the cluster dashboard (its own page, with its own clusters)
	"resource-analysis_overprovision-detail": apiList2(moduleReads(), get("/api/v1/grafana/settings", "/api/v1/grafana/dashboard"), []string{"POST /api/v1/modules/:id/rule-decisions/run"},
		moduleSettingReads()),
	// the monitoring metrics are read: changing a metric of a module is a button of its own (see pageButtons)
	"monitoring_datasets": apiList2(moduleReads(), get("/api/v1/dataset/catalog"), both("/api/v1/metric-mappings", readMethods...)),
	"monitoring_curves":   apiList2(moduleReads()),
	"node-pool_pools":     apiList2(both("/api/v1/node-pools", writeMethods...), get("/api/v1/clusters")),
	// a directory holds no API of its own: these two were pages once and held theirs
	"node-pool": {},
	"resource-analysis_cluster-dashboard": apiList2(get("/api/v1/clusters", "/api/v1/overprovision/impact", "/api/v1/overprovision/cluster", "/api/v1/overprovision/clusters", "/api/v1/grafana/settings", "/api/v1/grafana/dashboard"),
		both("/api/v1/inventory", readMethods...)),
	"forecast-results_algorithm-runs":  apiList2(moduleReads(), both("/api/v1/training-runs", readMethods...), both("/api/v1/algorithms", readMethods...)),
	"recommendation-mode":              {},
	"recommendation-mode_effect":       apiList2(moduleReads(), get("/api/v1/recommendation-mode/effect")),
	"recommendation-mode_evaluations":  apiList2(moduleReads(), get("/api/v1/recommendation-mode/evaluations")),
	"recommendation-mode_runs":         apiList2(moduleReads(), get("/api/v1/recommendation-mode/modules", "/api/v1/recommendation-mode/runs")),
	"forecast-actions_recommendations": apiList2(moduleReads(), get("/api/v1/recommendations", "/api/v1/resource-analysis"), both("/api/v1/snapshots", readMethods...)),
	"forecast-actions_executions":      apiList2(moduleReads(), get("/api/v1/scaling-decisions", "/api/v1/scale-outcomes")),
	"forecast-actions_fallbacks":       apiList2(moduleReads(), get("/api/v1/fallbacks"), both("/api/v1/snapshots", readMethods...)),
	"forecast-actions_admissions":      apiList2(moduleReads(), get("/api/v1/admissions")),
	"ai-config_chat":                   chatAPIs(),
	"assistant:chat":                   chatAPIs(),
}

// applyMenuAPIs writes the APIs into the menus they belong to (the seed rows carry the menus, this carries what each one needs). It runs after
// the seed, so an upgraded database gets them too; a menu that does not exist is skipped.
func applyMenuAPIs(db *gorm.DB) error {
	for code, list := range menuAPIs {
		raw, err := json.Marshal(list)
		if err != nil {
			return err
		}
		if err := db.Model(&model.Permission{}).Where("code = ?", code).UpdateColumn("be_apis", string(raw)).Error; err != nil {
			return err
		}
	}
	return nil
}

// BusinessRoleCode is the code of the role for the people who use the forecasts and do not administer the platform.
const BusinessRoleCode = "BIZ"

// businessPermissions are what the business role holds by default: the resource analysis with its two dashboards and module management to work in; the forecast mode, the
// recommendation mode, the recommendations and execution and the monitoring metrics to read (none of their buttons that write is given); and the chat of the AI assistant
// (the directory it sits in, the page, and the button that lets it ask). Nothing of the system, the authorization, the data sources, the node pools, the algorithms, the task
// center, the AI configuration (models, skills, tasks, audit) or the diagnostics.
var businessPermissions = []string{
	"resource-analysis", "resource-analysis_resource-impact", "resource-analysis_overprovision", "resource-analysis_overprovision-detail", "resource-analysis_cluster-dashboard",
	"forecast-modules", "forecast-modules_modules",
	"forecast-results", "forecast-results_effect", "forecast-results_evaluations", "forecast-results_leaderboard", "forecast-results_algorithm-runs",
	"recommendation-mode", "recommendation-mode_effect", "recommendation-mode_evaluations", "recommendation-mode_runs",
	"forecast-actions", "forecast-actions_history", "forecast-actions_recommendations", "forecast-actions_executions", "forecast-actions_admissions", "forecast-actions_fallbacks",
	"monitoring", "monitoring_datasets", "monitoring_curves",
	"ai-config", "ai-config_chat", "assistant:chat",
}

const businessRoleRemark = "Resource analysis and module management; the forecast mode, the recommendation mode, recommendations and execution and the monitoring metrics read only; the chat of the AI assistant. Nothing of the system or the AI configuration."

// seedBusinessRole makes the business role the first time, with the permissions above. A role that exists is left as the administrator made it (see upgradeBusinessRole for the
// one time the defaults themselves changed).
func seedBusinessRole(db *gorm.DB) error {
	var existing int64
	if err := db.Model(&model.Role{}).Where("code = ?", BusinessRoleCode).Count(&existing).Error; err != nil || existing > 0 {
		return err
	}
	var permissions []model.Permission
	if err := db.Where("code IN ?", businessPermissions).Find(&permissions).Error; err != nil {
		return err
	}
	role := model.Role{Name: "Business", Code: BusinessRoleCode, Status: true, Remark: businessRoleRemark, Permissions: permissions}
	return db.Create(&role).Error
}

// businessDefaultsMark names the mark of the upgrade that gave the business role the present defaults.
const businessDefaultsMark = "migration.business_role_defaults_2"

// upgradeBusinessRole gives the business role of an existing database the present default permissions, once: the defaults were laid down anew, so what the role held before is
// replaced. What an administrator changes afterwards stays.
func upgradeBusinessRole(db *gorm.DB) error {
	first, err := firstRun(db, businessDefaultsMark)
	if err != nil || !first {
		return err
	}
	var role model.Role
	if err := db.Where("code = ?", BusinessRoleCode).Limit(1).Find(&role).Error; err != nil || role.ID == 0 {
		return err
	}
	var permissions []model.Permission
	if err := db.Where("code IN ?", businessPermissions).Find(&permissions).Error; err != nil {
		return err
	}
	if err := db.Model(&role).Association("Permissions").Replace(permissions); err != nil {
		return err
	}
	return db.Model(&model.Role{}).Where("id = ?", role.ID).Update("remark", businessRoleRemark).Error
}
