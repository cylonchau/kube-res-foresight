package router

import (
	"github.com/cylonchau/kube-res-foresight/pkg/app/middleware"
	"github.com/cylonchau/kube-res-foresight/pkg/assistant"
	"github.com/cylonchau/kube-res-foresight/pkg/clustersvc"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/forecastsvc"
	"github.com/cylonchau/kube-res-foresight/pkg/inventorysvc"
	"github.com/cylonchau/kube-res-foresight/pkg/job/tasks/aitask"
	"github.com/cylonchau/kube-res-foresight/pkg/job/tasks/asyncrun"
	"github.com/cylonchau/kube-res-foresight/pkg/ldapauth"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/modulecopy"
	"github.com/gin-gonic/gin"

	v1 "github.com/cylonchau/kube-res-foresight/pkg/app/server/api"
)

// RegisteredRouter composes the business-neutral platform APIs.
func RegisteredRouter(e *gin.Engine) {
	e.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })

	v1Group := e.Group("/api/v1")
	// a body that is not UTF-8 would be stored as unrecoverable garbage: refused before any handler reads it
	v1Group.Use(middleware.UTF8BodyMiddleware())

	ldapService := &ldapauth.Service{DB: model.DB, Dir: ldapauth.Client{}, RevokeSessions: rdb.NewRefreshTokenSessionDAO(model.DB).RevokeUser}
	authHandler := &v1.AuthRouter{
		UserDAO: rdb.NewUserDAO(model.DB), PermDAO: rdb.NewPermissionDAO(model.DB),
		ConfigDAO: rdb.NewSysConfigDAO(model.DB), RefreshDAO: rdb.NewRefreshTokenSessionDAO(model.DB),
		SecurityDAO: rdb.NewLoginSecurityDAO(model.DB), LoginAuditDAO: rdb.NewLoginAuditLogDAO(model.DB),
		LDAP: ldapService,
	}
	authPublicGroup := v1Group.Group("/auth")
	authPublicGroup.GET("/login/captcha", authHandler.LoginCaptcha)
	authPublicGroup.POST("/login", authHandler.Login)
	authPublicGroup.POST("/login/otp", authHandler.LoginOTP)
	authPublicGroup.POST("/refresh", authHandler.RefreshToken)
	authPublicGroup.POST("/logout", authHandler.Logout)

	v1Group.Use(middleware.JWTAuthMiddleware(rdb.NewRefreshTokenSessionDAO(model.DB), rdb.NewSecretKeyDAO(model.DB)))
	v1Group.Use(middleware.CasbinMiddleware(rdb.NewPermissionDAO(model.DB)))
	v1Group.Use(middleware.OperationLogMiddleware(rdb.NewOperationLogDAO(model.DB)))
	// Protected groups must be created after the middleware above. Gin route
	// groups snapshot their handler chain at creation time, so reusing either
	// public group here would leave protected routes without JWT context.
	authGroup := v1Group.Group("/auth")

	authGroup.GET("/info", authHandler.GetInfo)
	authGroup.GET("/get-routers", authHandler.GetRouters)
	authGroup.GET("/session-status", authHandler.SessionStatus)
	authGroup.POST("/otp/generate", authHandler.GenerateOTP)
	authGroup.POST("/otp/bind", authHandler.BindOTP)
	authGroup.POST("/otp/unbind", authHandler.UnbindOTP)
	authGroup.PUT("/password", authHandler.UpdatePassword)
	authGroup.PUT("/profile", authHandler.UpdateProfile)
	authGroup.PUT("/language", authHandler.UpdateLanguage)

	operationLogHandler := &v1.OperationLogRouter{DAO: rdb.NewOperationLogDAO(model.DB), Config: rdb.NewSysConfigDAO(model.DB)}
	v1Group.GET("/operation-logs", operationLogHandler.List)
	v1Group.DELETE("/operation-logs", operationLogHandler.Clear)
	loginLogHandler := &v1.LoginLogRouter{DAO: rdb.NewLoginAuditLogDAO(model.DB), Config: rdb.NewSysConfigDAO(model.DB)}
	v1Group.GET("/login-logs", loginLogHandler.List)

	userHandler := &v1.UserRouter{DAO: rdb.NewUserDAO(model.DB), RefreshDAO: rdb.NewRefreshTokenSessionDAO(model.DB), LoginAuditDAO: rdb.NewLoginAuditLogDAO(model.DB)}
	userGroup := v1Group.Group("/users")
	userGroup.GET("", userHandler.List)
	userGroup.POST("", userHandler.Create)
	userGroup.POST("/batch-delete", userHandler.BatchDelete)
	userGroup.PUT("/:id", userHandler.Update)
	userGroup.DELETE("/:id", userHandler.Delete)
	userGroup.POST("/otp/reset/:id", userHandler.ResetOTP)

	roleHandler := &v1.RoleRouter{DAO: rdb.NewRoleDAO(model.DB)}
	roleGroup := v1Group.Group("/roles")
	roleGroup.GET("", roleHandler.List)
	roleGroup.GET("/all", roleHandler.ListAll)
	roleGroup.POST("", roleHandler.Create)
	roleGroup.POST("/batch-delete", roleHandler.BatchDelete)
	roleGroup.PUT("/:id", roleHandler.Update)
	roleGroup.DELETE("/:id", roleHandler.Delete)

	permissionHandler := &v1.PermissionRouter{DAO: rdb.NewPermissionDAO(model.DB)}
	permissionGroup := v1Group.Group("/permissions")
	permissionGroup.GET("", permissionHandler.ListTree)
	permissionGroup.POST("", permissionHandler.Create)
	permissionGroup.PUT("/:id", permissionHandler.Update)
	permissionGroup.DELETE("/:id", permissionHandler.Delete)

	configHandler := &v1.ConfigRouter{DAO: rdb.NewSysConfigDAO(model.DB)}
	configGroup := v1Group.Group("/configs")
	configGroup.GET("", configHandler.List)
	configGroup.POST("/notify-email/test", configHandler.TestEmail)
	configGroup.GET("/:key", configHandler.Get)
	configGroup.PUT("/:key", configHandler.Update)

	secretHandler := &v1.SecretKeyRouter{DAO: rdb.NewSecretKeyDAO(model.DB), PermDAO: rdb.NewPermissionDAO(model.DB)}
	secretGroup := v1Group.Group("/secret-keys")
	secretGroup.GET("", secretHandler.List)
	secretGroup.POST("", secretHandler.Create)
	secretGroup.GET("/permission-options", secretHandler.PermissionOptions)
	secretGroup.GET("/:id", secretHandler.Get)
	secretGroup.PUT("/:id", secretHandler.Update)
	secretGroup.DELETE("/:id", secretHandler.Delete)

	columnHandler := &v1.ColumnConfigRouter{MetaDAO: &rdb.ColumnMetaDAO{}, ConfigDAO: rdb.NewUserColumnConfigDAO(model.DB), SysConfigDAO: rdb.NewSysConfigDAO(model.DB)}
	columnGroup := v1Group.Group("/columns")
	columnGroup.GET("/meta", columnHandler.GetMeta)
	columnGroup.GET("/config", columnHandler.GetConfig)
	columnGroup.POST("/config", columnHandler.UpdateConfig)

	routeHandler := &v1.RouteRouter{}
	routeGroup := v1Group.Group("/route")
	routeGroup.GET("/get-constant-routes", routeHandler.GetConstantRoutes)
	routeGroup.GET("/is-route-exist", routeHandler.IsRouteExist)
	routeGroup.GET("/get-user-routes", routeHandler.GetUserRoutes)

	datasourceHandler := &v1.DatasourceRouter{DAO: rdb.NewDatasourceDAO(model.DB)}
	datasourceGroup := v1Group.Group("/datasources")
	datasourceGroup.GET("", datasourceHandler.List)
	datasourceGroup.GET("/options", datasourceHandler.Options)
	datasourceGroup.POST("", datasourceHandler.Create)
	datasourceGroup.POST("/batch-delete", datasourceHandler.BatchDelete)
	datasourceGroup.GET("/:id", datasourceHandler.Get)
	datasourceGroup.PUT("/:id", datasourceHandler.Update)
	datasourceGroup.DELETE("/:id", datasourceHandler.Delete)
	datasourceGroup.POST("/:id/test", datasourceHandler.Test)

	nodePoolHandler := &v1.NodePoolRouter{DAO: rdb.NewNodePoolDAO(model.DB)}
	nodePoolGroup := v1Group.Group("/node-pools")
	nodePoolGroup.GET("", nodePoolHandler.List)
	nodePoolGroup.POST("", nodePoolHandler.Create)
	nodePoolGroup.POST("/batch-delete", nodePoolHandler.BatchDelete)
	nodePoolGroup.GET("/recommendations", nodePoolHandler.Recommendations)
	nodePoolGroup.GET("/:id", nodePoolHandler.Get)
	nodePoolGroup.PUT("/:id", nodePoolHandler.Update)
	nodePoolGroup.DELETE("/:id", nodePoolHandler.Delete)

	metricMappingHandler := &v1.MetricMappingRouter{DAO: rdb.NewMetricMappingDAO(model.DB)}
	v1Group.GET("/metrics/catalog", metricMappingHandler.Catalog)
	mappingGroup := v1Group.Group("/metric-mappings")
	mappingGroup.GET("", metricMappingHandler.List)
	mappingGroup.POST("", metricMappingHandler.Create)
	mappingGroup.POST("/batch-delete", metricMappingHandler.BatchDelete)
	mappingGroup.GET("/:id", metricMappingHandler.Get)
	mappingGroup.PUT("/:id", metricMappingHandler.Update)
	mappingGroup.DELETE("/:id", metricMappingHandler.Delete)

	forecastService := forecastsvc.New(rdb.NewModuleDAO(model.DB), rdb.NewMetricMappingDAO(model.DB), rdb.NewDatasourceDAO(model.DB),
		rdb.NewSampleDAO(model.DB), rdb.NewPredictionDAO(model.DB))
	nodePoolHandler.Modules, nodePoolHandler.Service = rdb.NewModuleDAO(model.DB), forecastService
	forecastHandler := &v1.ForecastRouter{Clusters: rdb.NewClusterDAO(model.DB), Modules: rdb.NewModuleDAO(model.DB), Configs: rdb.NewAlgorithmDAO(model.DB), Mappings: rdb.NewMetricMappingDAO(model.DB),
		Predictions: rdb.NewPredictionDAO(model.DB), Service: forecastService, Config: rdb.NewSysConfigDAO(model.DB),
		Async: &asyncrun.Queue{Tasks: rdb.NewAsyncTaskDAO(model.DB), Jobs: rdb.NewJobDAO(model.DB)}}
	centerHandler := &v1.AlgorithmCenterRouter{Modules: rdb.NewModuleDAO(model.DB), Algorithms: rdb.NewAlgorithmDAO(model.DB), Predictions: rdb.NewPredictionDAO(model.DB),
		Tasks: rdb.NewTaskDefinitionDAO(model.DB), Jobs: rdb.NewJobDAO(model.DB), RunStates: rdb.NewRunStateDAO(model.DB), Service: forecastService}
	presetHandler := &v1.PresetRouter{Datasources: rdb.NewDatasourceDAO(model.DB), Mappings: rdb.NewMetricMappingDAO(model.DB)}
	v1Group.GET("/metric-presets", presetHandler.List)
	v1Group.POST("/metric-presets/:id/apply", presetHandler.Apply)
	v1Group.GET("/algorithms", forecastHandler.Algorithms)
	v1Group.GET("/algorithms/:id", forecastHandler.GetAlgorithm)
	v1Group.POST("/algorithms", forecastHandler.CreateAlgorithm)
	v1Group.PUT("/algorithms/:id", forecastHandler.UpdateAlgorithm)
	v1Group.DELETE("/algorithms/:id", forecastHandler.DeleteAlgorithm)
	v1Group.POST("/algorithms/batch", forecastHandler.BatchAlgorithms)
	v1Group.POST("/algorithm-formulas/check", forecastHandler.FormulaCheck)
	v1Group.GET("/algorithm-formulas/functions", forecastHandler.FormulaFunctions)
	v1Group.GET("/algorithms/:id/schema", forecastHandler.AlgorithmSchema)
	v1Group.GET("/algorithms/:id/usage", centerHandler.Usage)
	v1Group.GET("/dataset/catalog", forecastHandler.DatasetCatalog)
	v1Group.GET("/algorithm-scores", centerHandler.ListScores)
	v1Group.GET("/algorithm-scores/latest", centerHandler.LatestScores)
	v1Group.GET("/algorithm-rankings/current", centerHandler.CurrentRankings)
	v1Group.GET("/algorithm-rankings/history", centerHandler.HistoryRankings)
	v1Group.GET("/admissions", centerHandler.ListAdmissions)
	// modules: Kubernetes workloads; every enabled algorithm applies to each of them
	moduleGroup := v1Group.Group("/modules")
	moduleGroup.GET("", forecastHandler.ListModules)
	moduleGroup.POST("", forecastHandler.CreateModule)
	moduleGroup.POST("/batch", forecastHandler.BatchModules)
	moduleGroup.POST("/batch-copy-config", forecastHandler.BatchCopyConfig)
	moduleGroup.GET("/:id", forecastHandler.GetModule)
	moduleGroup.PUT("/:id", forecastHandler.UpdateModule)
	moduleGroup.POST("/:id/copy-config", forecastHandler.CopyConfig)
	moduleGroup.DELETE("/:id", forecastHandler.DeleteModule)
	moduleGroup.GET("/:id/sources", forecastHandler.ListSources)
	moduleGroup.GET("/:id/requirements", forecastHandler.ModuleRequirements)
	moduleGroup.GET("/:id/metric-scores", centerHandler.MetricScores)
	moduleGroup.POST("/:id/sources", forecastHandler.CreateSource)
	moduleGroup.PUT("/:id/sources/:sid", forecastHandler.UpdateSource)
	moduleGroup.DELETE("/:id/sources/:sid", forecastHandler.DeleteSource)
	moduleGroup.GET("/:id/history", forecastHandler.ModuleHistory)
	moduleGroup.GET("/:id/compare", forecastHandler.ModuleCompare)
	moduleGroup.POST("/:id/collect", forecastHandler.ModuleCollect)
	moduleGroup.POST("/:id/predict", forecastHandler.ModulePredict)
	moduleGroup.GET("/:id/delay-report", forecastHandler.ModuleDelayReport)
	moduleGroup.GET("/:id/effect-report", forecastHandler.ModuleEffectReport)
	moduleGroup.GET("/:id/metric-catalog", forecastHandler.ModuleMetricCatalog)
	moduleGroup.GET("/:id/overprovision", forecastHandler.ModuleOverprovision)
	moduleGroup.GET("/:id/dispatch", forecastHandler.ModuleDispatch)
	moduleGroup.GET("/:id/rule-decisions", forecastHandler.ModuleRuleDecisions)
	moduleGroup.POST("/:id/rule-decisions/run", forecastHandler.ModuleRuleRun)
	moduleGroup.GET("/:id/overprovision/prometheus", forecastHandler.ModulePrometheusStats)
	moduleGroup.POST("/:id/change-preview", forecastHandler.ModuleChangePreview)
	moduleGroup.POST("/:id/change-preview/async", forecastHandler.ModuleChangePreviewAsync)
	moduleGroup.POST("/:id/run", forecastHandler.ModuleRun)
	moduleGroup.POST("/:id/steps/:step", forecastHandler.ModuleStepAsync)
	moduleGroup.POST("/:id/backtest", forecastHandler.ModuleBacktest)
	moduleGroup.GET("/:id/backtests", forecastHandler.ModuleBacktests)
	moduleGroup.POST("/:id/evaluate", forecastHandler.ModuleEvaluate)
	moduleGroup.GET("/:id/trace", centerHandler.Trace)
	moduleGroup.GET("/:id/overrides", forecastHandler.ListPeriods)
	moduleGroup.POST("/:id/overrides", forecastHandler.CreatePeriod)
	moduleGroup.PUT("/:id/overrides/:pid", forecastHandler.UpdatePeriod)
	moduleGroup.DELETE("/:id/overrides/:pid", forecastHandler.DeletePeriod)
	moduleGroup.GET("/:id/triggers", forecastHandler.ListTriggers)
	moduleGroup.POST("/:id/triggers", forecastHandler.CreateTrigger)
	moduleGroup.PUT("/:id/triggers/:tid", forecastHandler.UpdateTrigger)
	moduleGroup.DELETE("/:id/triggers/:tid", forecastHandler.DeleteTrigger)
	moduleGroup.POST("/:id/recommend", forecastHandler.Recommend)
	moduleGroup.GET("/:id/need", forecastHandler.ModuleNeed)
	moduleGroup.GET("/:id/state", forecastHandler.ModuleState)
	moduleGroup.GET("/:id/capacity", forecastHandler.ModuleCapacity)
	moduleGroup.POST("/:id/score", centerHandler.RunScore)
	moduleGroup.GET("/:id/ranking", centerHandler.Ranking)
	moduleGroup.GET("/:id/leaderboard", forecastHandler.Leaderboard)
	v1Group.GET("/forecast-metrics/catalog", forecastHandler.MetricCatalog)
	v1Group.GET("/forecast-metrics/query", forecastHandler.QueryMetrics)
	v1Group.POST("/metric-queries/test", forecastHandler.TestMetricQuery)
	v1Group.POST("/records/batch-delete", forecastHandler.BatchDeleteRecords)
	v1Group.GET("/evaluations", forecastHandler.ListEvaluations)
	v1Group.GET("/recommendations", forecastHandler.ListRecommendations)
	v1Group.GET("/resource-analysis", forecastHandler.ResourceAnalysis)
	v1Group.GET("/overprovision", forecastHandler.OverprovisionBoard)
	v1Group.GET("/overprovision/cluster", forecastHandler.OverprovisionCluster)
	v1Group.GET("/overprovision/clusters", forecastHandler.OverprovisionClusters)
	v1Group.GET("/overprovision/resources", forecastHandler.OverprovisionResources)
	v1Group.GET("/overprovision/impact", forecastHandler.OverprovisionImpact)
	v1Group.GET("/overprovision/advice", forecastHandler.OverprovisionAdvice)
	v1Group.POST("/overprovision/run", forecastHandler.OverprovisionRun)
	v1Group.GET("/snapshots", forecastHandler.ListSnapshots)
	v1Group.GET("/snapshots/:id", forecastHandler.GetSnapshot)
	v1Group.GET("/backtests", forecastHandler.SearchBacktests)
	v1Group.GET("/fallbacks", forecastHandler.ListFallbacks)
	v1Group.GET("/predictions", forecastHandler.ListPredictions)
	v1Group.GET("/training-runs", forecastHandler.ListTrainings)
	v1Group.GET("/training-runs/summary", forecastHandler.TrainingSummary)
	v1Group.GET("/training-runs/:id", forecastHandler.GetTraining)
	v1Group.GET("/training-runs/:id/data", forecastHandler.TrainingData)
	// the clusters operators report from (P12): an operator is for one cluster, named by --cluster and by the access key it uses
	clusterService := &clustersvc.Service{DAO: rdb.NewClusterDAO(model.DB), Config: rdb.NewSysConfigDAO(model.DB), Modules: rdb.NewModuleDAO(model.DB),
		Copier: &modulecopy.Copier{Modules: rdb.NewModuleDAO(model.DB), Mappings: rdb.NewMetricMappingDAO(model.DB)}, Executions: rdb.NewPredictionDAO(model.DB)}
	clusterGate := &v1.ClusterGate{Service: clusterService}
	clusterHandler := &v1.ClusterRouter{Service: clusterService, Datasources: rdb.NewDatasourceDAO(model.DB), Gate: clusterGate}
	v1Group.GET("/operator/cluster-settings", clusterHandler.OperatorSettings)
	v1Group.POST("/operator/events", clusterHandler.OperatorEvents)
	v1Group.POST("/operator/changes", clusterHandler.OperatorChanges)
	v1Group.POST("/operator/registrations", clusterHandler.OperatorRegistrations)
	v1Group.GET("/clusters", clusterHandler.List)
	v1Group.POST("/clusters", clusterHandler.Create)
	v1Group.GET("/cluster-keys", clusterHandler.Keys)
	v1Group.PUT("/clusters/:id", clusterHandler.Update)
	v1Group.DELETE("/clusters/:id", clusterHandler.Delete)
	v1Group.GET("/clusters/:id/events", clusterHandler.Events)
	v1Group.GET("/clusters/:id/changes", clusterHandler.Changes)
	v1Group.GET("/clusters/:id/changes/:change", clusterHandler.Change)
	runtimeHandler := &v1.RuntimeRouter{Modules: rdb.NewModuleDAO(model.DB), Predictions: rdb.NewPredictionDAO(model.DB), NodePools: rdb.NewNodePoolDAO(model.DB), Config: rdb.NewSysConfigDAO(model.DB), Fresh: forecastService, Gate: clusterGate}
	v1Group.GET("/operator/modules", runtimeHandler.OperatorModules)
	v1Group.GET("/operator/settings", runtimeHandler.OperatorSettings)
	v1Group.GET("/dashboard", forecastHandler.Dashboard)
	inventoryHandler := &v1.InventoryRouter{Service: &inventorysvc.Service{DAO: rdb.NewInventoryDAO(model.DB), Modules: rdb.NewModuleDAO(model.DB), Config: rdb.NewSysConfigDAO(model.DB)}, Forecast: forecastService, Gate: clusterGate}
	v1Group.GET("/operator/inventory-targets", inventoryHandler.Targets)
	v1Group.POST("/operator/inventory", inventoryHandler.Ingest)
	v1Group.GET("/inventory/nodes", inventoryHandler.Nodes)
	v1Group.GET("/inventory/nodes/trend", inventoryHandler.NodeTrend)
	v1Group.GET("/inventory/nodes/usage", inventoryHandler.NodeUsage)
	v1Group.GET("/inventory/workloads", inventoryHandler.Workloads)
	v1Group.GET("/modules/:id/inventory", inventoryHandler.ModuleInventory)
	grafanaHandler := &v1.GrafanaRouter{Inventory: inventoryHandler.Service, Forecast: forecastService}
	v1Group.GET("/grafana/settings", grafanaHandler.Settings)
	v1Group.GET("/grafana/dashboard", grafanaHandler.Dashboard)
	diagnosticsHandler := &v1.DiagnosticsRouter{Diagnostics: rdb.NewDiagnosticsDAO(model.DB), Config: rdb.NewSysConfigDAO(model.DB)}
	v1Group.GET("/diagnostics/database", diagnosticsHandler.Database)
	v1Group.GET("/diagnostics/requests", diagnosticsHandler.Requests)
	assistantHandler := &v1.AssistantRouter{Service: assistant.NewService(&assistant.Service{DB: model.DB, Forecast: forecastService, Modules: rdb.NewModuleDAO(model.DB),
		Predictions: rdb.NewPredictionDAO(model.DB), Config: configHandler.DAO, Connections: rdb.NewAssistantConnectionDAO(model.DB), SkillStore: rdb.NewAssistantSkillDAO(model.DB), Tasks: rdb.NewAssistantTaskDAO(model.DB), Conversations: rdb.NewAssistantConversationDAO(model.DB), Audits: rdb.NewAssistantAuditDAO(model.DB), AsyncTasks: rdb.NewAsyncTaskDAO(model.DB), Database: databaseDriver(), Authorizer: v1.AssistantAuthorizer{Permissions: rdb.NewPermissionDAO(model.DB)}}),
		Queue: &aitask.Queue{Jobs: rdb.NewJobDAO(model.DB)}, Clusters: clusterService,
		Async: &asyncrun.Queue{Tasks: rdb.NewAsyncTaskDAO(model.DB), Jobs: rdb.NewJobDAO(model.DB)}}
	// the assistant reads its settings through the DAO the settings page writes with: a change is seen at once, not after the cache of another DAO expires
	v1Group.GET("/assistant/status", assistantHandler.Status)
	v1Group.POST("/clusters/:id/changes/:change/diagnose", assistantHandler.DiagnoseChange)
	v1Group.POST("/assistant/mail-me", assistantHandler.MailToMe)
	v1Group.POST("/assistant/chat", assistantHandler.Chat)
	v1Group.POST("/assistant/skill", assistantHandler.RunSkill)
	v1Group.POST("/assistant/chat/async", assistantHandler.ChatAsync)
	v1Group.GET("/assistant/async", assistantHandler.ListAsync)
	v1Group.GET("/assistant/async/:id", assistantHandler.GetAsync)
	v1Group.GET("/assistant/async/:id/events", assistantHandler.AsyncEvents)
	v1Group.POST("/assistant/async/:id/cancel", assistantHandler.CancelAsync)
	v1Group.POST("/assistant/async/:id/retry", assistantHandler.RetryAsync)
	v1Group.GET("/assistant/audit", assistantHandler.ListAudits)
	v1Group.GET("/assistant/audit/:id", assistantHandler.GetAudit)
	v1Group.GET("/assistant/conversations", assistantHandler.ListConversations)
	v1Group.POST("/assistant/conversations", assistantHandler.CreateConversation)
	v1Group.POST("/assistant/conversations/batch-delete", assistantHandler.BatchDeleteConversations)
	v1Group.GET("/assistant/conversations/:id", assistantHandler.GetConversation)
	v1Group.PUT("/assistant/conversations/:id", assistantHandler.RenameConversation)
	v1Group.DELETE("/assistant/conversations/:id", assistantHandler.DeleteConversation)
	v1Group.GET("/assistant/connections", assistantHandler.ListConnections)
	v1Group.POST("/assistant/connections", assistantHandler.CreateConnection)
	v1Group.POST("/assistant/connections/test", assistantHandler.TestConnection)
	v1Group.GET("/assistant/connection-options", assistantHandler.ConnectionOptions)
	v1Group.GET("/overprovision/ai-advice", assistantHandler.AdviceState)
	v1Group.POST("/overprovision/ai-advice/enable", assistantHandler.AdviceEnable)
	v1Group.POST("/overprovision/ai-advice/run", assistantHandler.AdviceRun)
	v1Group.GET("/assistant/tasks", assistantHandler.ListTasks)
	v1Group.GET("/assistant/tasks/preview", assistantHandler.PreviewSchedule)
	v1Group.POST("/assistant/tasks", assistantHandler.CreateTask)
	v1Group.POST("/assistant/tasks/batch-delete", assistantHandler.BatchDeleteTasks)
	v1Group.PUT("/assistant/tasks/:id", assistantHandler.UpdateTask)
	v1Group.DELETE("/assistant/tasks/:id", assistantHandler.DeleteTask)
	v1Group.POST("/assistant/tasks/:id/run", assistantHandler.RunTaskNow)
	v1Group.GET("/assistant/tasks/:id/runs", assistantHandler.TaskRuns)
	v1Group.GET("/assistant/skills", assistantHandler.ListSkills)
	v1Group.POST("/assistant/skills", assistantHandler.CreateSkill)
	v1Group.POST("/assistant/skills/batch-delete", assistantHandler.BatchDeleteSkills)
	v1Group.PUT("/assistant/skills/:id", assistantHandler.UpdateSkill)
	v1Group.DELETE("/assistant/skills/:id", assistantHandler.DeleteSkill)
	v1Group.POST("/assistant/connections/batch-delete", assistantHandler.BatchDeleteConnections)
	v1Group.PUT("/assistant/connections/:id", assistantHandler.UpdateConnection)
	v1Group.DELETE("/assistant/connections/:id", assistantHandler.DeleteConnection)
	v1Group.GET("/assistant/export", assistantHandler.Export)
	v1Group.GET("/operator/decisions", runtimeHandler.Decision)
	v1Group.POST("/operator/reports", runtimeHandler.Report)
	v1Group.GET("/admission/recommendations", runtimeHandler.Admission)
	v1Group.GET("/scaling-decisions", runtimeHandler.ListExecutions)
	v1Group.GET("/scale-outcomes", runtimeHandler.ListScaleOutcomes)
	v1Group.GET("/rule-decisions", forecastHandler.RuleDecisions)
	// the pages of the recommendation mode read what that mode keeps of its own
	v1Group.GET("/recommendation-mode/modules", forecastHandler.RecommendationModules)
	v1Group.GET("/recommendation-mode/history", forecastHandler.RecommendationHistory)
	v1Group.GET("/recommendation-mode/effect", forecastHandler.RecommendationEffect)
	v1Group.GET("/recommendation-mode/evaluations", forecastHandler.RecommendationEvaluations)
	v1Group.POST("/recommendation-mode/evaluate", forecastHandler.RecommendationEvaluate)
	v1Group.GET("/recommendation-mode/runs", forecastHandler.RecommendationRuns)

	ldapHandler := &v1.LDAPRouter{Service: ldapService}
	configHandler.LDAP = ldapHandler
	ldapGroup := v1Group.Group("/ldap")
	ldapGroup.GET("/settings", ldapHandler.GetSettings)
	ldapGroup.PUT("/settings", ldapHandler.UpdateSettings)
	ldapGroup.POST("/test", ldapHandler.Test)
	ldapGroup.POST("/sync", ldapHandler.Sync)

	taskHandler := &v1.TaskRouter{DAO: rdb.NewTaskDefinitionDAO(model.DB), Config: rdb.NewSysConfigDAO(model.DB)}
	taskGroup := v1Group.Group("/tasks")
	taskGroup.GET("", taskHandler.List)
	taskGroup.PUT("/:id", taskHandler.Update)

	jobHandler := v1.NewJobRouter(rdb.NewJobDAO(model.DB))
	jobHandler.Config = rdb.NewSysConfigDAO(model.DB)
	jobGroup := v1Group.Group("/jobs")
	jobGroup.GET("", jobHandler.List)
	jobGroup.GET("/types", jobHandler.Types)
	jobGroup.POST("/reset", jobHandler.Reset)
	jobGroup.POST("/batch-reset", jobHandler.BatchReset)

	statsHandler := &v1.StatsRouter{DB: model.DB}
	v1Group.GET("/stats/stream", statsHandler.StreamStats)
}

// databaseDriver names the database in use (sqlite, mysql, postgres), "" before one is open.
func databaseDriver() string {
	if model.DB == nil || model.DB.Dialector == nil {
		return ""
	}
	return model.DB.Dialector.Name()
}
