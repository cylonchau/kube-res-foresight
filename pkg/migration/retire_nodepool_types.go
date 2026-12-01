package migration

import (
	"gorm.io/gorm"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// renameGeneralNodePools makes the pools of the earlier "general" type balanced pools, which is what a general pool is. Whether a pool is switched on is left as it is. It returns
// how many were renamed; it is safe to repeat.
func renameGeneralNodePools(db *gorm.DB) (int64, error) {
	if !db.Migrator().HasTable(&model.NodePool{}) {
		return 0, nil
	}
	res := db.Model(&model.NodePool{}).Where("kind = ?", "general").Update("kind", model.ResourceClassBalanced)
	return res.RowsAffected, res.Error
}
