package migration

import (
	"gorm.io/gorm"

	"github.com/cylonchau/kube-res-foresight/pkg/dao/rdb"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// firstRun says whether a one-time step of the upgrade has not run yet on this database, and marks it as run. The mark is kept in system_marker. An older version wrote it among
// the system parameters, from where the next migration moves it (rdb.MoveMarkers): a mark in either place counts, so a step never runs a second time and what an administrator
// set after it stays.
func firstRun(db *gorm.DB, key string) (bool, error) {
	if db.Migrator().HasTable(&model.SysConfig{}) {
		var old int64
		if err := db.Unscoped().Model(&model.SysConfig{}).Where("config_key = ?", key).Count(&old).Error; err != nil || old > 0 {
			return false, err
		}
	}
	if !db.Migrator().HasTable(&model.SystemMarker{}) {
		if err := db.AutoMigrate(&model.SystemMarker{}); err != nil {
			return false, err
		}
	}
	if _, found, err := rdb.GetMarker(db, key); err != nil || found {
		return false, err
	}
	return true, rdb.SetMarker(db, key, "done")
}
