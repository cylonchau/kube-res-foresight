package tasks

import (
	"github.com/cylonchau/kube-res-foresight/pkg/clustersvc"
	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/forecastsvc"
	"github.com/cylonchau/kube-res-foresight/pkg/inventorysvc"
	"github.com/cylonchau/kube-res-foresight/pkg/job"
	"github.com/cylonchau/kube-res-foresight/pkg/job/tasks/forecasttask"
	"github.com/cylonchau/kube-res-foresight/pkg/job/tasks/ldaptask"
	"github.com/cylonchau/kube-res-foresight/pkg/ldapauth"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// registerForecast registers the forecasting jobs: one for the regular collect/predict/recommend pass and one,
// scheduled far less often, for the costlier backtests.
func registerForecast() {
	modules := rdb.NewModuleDAO(model.DB)
	service := forecastsvc.New(modules, rdb.NewMetricMappingDAO(model.DB), rdb.NewDatasourceDAO(model.DB),
		rdb.NewSampleDAO(model.DB), rdb.NewPredictionDAO(model.DB))
	job.Register(&forecasttask.Run{Modules: modules, Service: service})
	job.Register(&forecasttask.Backtest{Modules: modules, Service: service})
	job.Register(&forecasttask.Score{Modules: modules, Service: service})
	job.Register(&forecasttask.Evaluate{Modules: modules, Service: service})
	job.Register(&forecasttask.Overprovision{Service: service})
	job.Register(&forecasttask.Rule{Service: service})
	job.Register(&forecasttask.ReplicaGuard{Service: service})
	job.Register(&forecasttask.InventoryPrune{Service: &inventorysvc.Service{DAO: rdb.NewInventoryDAO(model.DB), Modules: modules, Config: rdb.NewSysConfigDAO(model.DB)}})
	job.Register(&forecasttask.ClusterUsage{Service: &clustersvc.Service{DAO: rdb.NewClusterDAO(model.DB), Config: rdb.NewSysConfigDAO(model.DB)}, Source: forecastsvc.ClusterUsage{Service: service}})
	job.Register(&forecasttask.ClusterPrune{Service: &clustersvc.Service{DAO: rdb.NewClusterDAO(model.DB), Config: rdb.NewSysConfigDAO(model.DB)}})
}

// registerLDAP registers the directory sync job.
func registerLDAP() {
	service := &ldapauth.Service{DB: model.DB, Dir: ldapauth.Client{}, RevokeSessions: rdb.NewRefreshTokenSessionDAO(model.DB).RevokeUser}
	job.Register(&ldaptask.Sync{Service: service})
}
