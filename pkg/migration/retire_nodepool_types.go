package migration

import (
	"gorm.io/gorm"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// retireNodePoolTypes switches off the pools of a type that is no more (general, GPU): they take no part until an administrator chooses CPU-intensive or memory-intensive for
// them. It returns how many were switched off; it is safe to repeat.
func retireNodePoolTypes(db *gorm.DB) (int64, error) {
	if !db.Migrator().HasTable(&model.NodePool{}) {
		return 0, nil
	}
	res := db.Model(&model.NodePool{}).Where("kind NOT IN ? AND enabled = ?", model.NodePoolKinds, true).Update("enabled", false)
	return res.RowsAffected, res.Error
}
