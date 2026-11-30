package rdb

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// tombstoneFor is the tombstone of a module that was registered by itself; nil for a module somebody made by hand.
func tombstoneFor(m *model.ForecastModule) *model.RegistrationTombstone {
	if !m.AutoRegistered {
		return nil
	}
	return &model.RegistrationTombstone{Cluster: m.Cluster, Namespace: m.Namespace, WorkloadKind: m.WorkloadKind, Workload: m.Workload, ModuleName: m.Name}
}

// writeTombstone remembers the deletion of a module that was registered by itself, in the transaction that deletes it. A database that has no such table yet (it was not migrated) is
// left as it was: the deletion is not refused for it.
func writeTombstone(tx *gorm.DB, m *model.ForecastModule) error {
	t := tombstoneFor(m)
	if t == nil || !tx.Migrator().HasTable(&model.RegistrationTombstone{}) {
		return nil
	}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(t).Error
}

// Tombstoned says whether the workload was registered by itself and deleted by a person, and no module has been made for it since.
func (dao *ModuleDAO) Tombstoned(ctx context.Context, cluster, namespace, kind, workload string) (bool, error) {
	if !dao.db.Migrator().HasTable(&model.RegistrationTombstone{}) {
		return false, nil
	}
	var n int64
	err := dao.db.WithContext(ctx).Model(&model.RegistrationTombstone{}).
		Where("cluster = ? AND namespace = ? AND workload_kind = ? AND workload = ?", cluster, namespace, kind, workload).Count(&n).Error
	return n > 0, err
}

// forgetTombstone drops the memory of a deleted self-registered module of the workload of a module a person is making: the workload is managed again, and if that module is
// deleted as one that registered itself it is remembered anew.
func forgetTombstone(tx *gorm.DB, m *model.ForecastModule) error {
	if m.AutoRegistered || !tx.Migrator().HasTable(&model.RegistrationTombstone{}) {
		return nil
	}
	return tx.Where("cluster = ? AND namespace = ? AND workload_kind = ? AND workload = ?", m.Cluster, m.Namespace, m.WorkloadKind, m.Workload).
		Delete(&model.RegistrationTombstone{}).Error
}
