package migration

import (
	"gorm.io/gorm"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// versionLabelBatch is how many rows one transaction of the labelling changes.
const versionLabelBatch = 2000

// labelDecisionVersions gives the recommendations of earlier releases their decision version (the day and the place in the day, see model.VersionLabelAfter), and the
// scaling and admission records the label of the recommendation they acted on. It changes only rows without a label, so it is safe to repeat; it returns how many
// recommendations were labelled.
func labelDecisionVersions(db *gorm.DB) (int64, error) {
	if !db.Migrator().HasTable(&model.Recommendation{}) || !db.Migrator().HasColumn(&model.Recommendation{}, "version_label") {
		return 0, nil
	}
	var modules []uint
	if err := db.Model(&model.Recommendation{}).Where("version_label = ? OR version_label IS NULL", "").Distinct().Order("module_id").Pluck("module_id", &modules).Error; err != nil {
		return 0, err
	}
	var done int64
	for _, id := range modules {
		previous, after := "", 0
		for {
			var rows []model.Recommendation
			if err := db.Select("id", "version", "created_at", "version_label").Where("module_id = ? AND version > ?", id, after).Order("version ASC").
				Limit(versionLabelBatch).Find(&rows).Error; err != nil {
				return done, err
			}
			if len(rows) == 0 {
				break
			}
			err := db.Transaction(func(tx *gorm.DB) error {
				for _, row := range rows {
					if row.VersionLabel != "" {
						previous = row.VersionLabel
						continue
					}
					previous = model.VersionLabelAfter(previous, row.CreatedAt)
					if err := tx.Model(&model.Recommendation{}).Where("id = ?", row.ID).UpdateColumn("version_label", previous).Error; err != nil {
						return err
					}
					done++
				}
				return nil
			})
			if err != nil {
				return done, err
			}
			after = rows[len(rows)-1].Version
		}
	}
	// the records name the recommendation they acted on by its module and version
	for _, t := range []struct{ table, version, label string }{
		{"scaling_execution", "decision_version", "decision_label"},
		{"admission_decision", "version", "version_label"},
	} {
		if !db.Migrator().HasTable(t.table) || !db.Migrator().HasColumn(t.table, t.label) {
			continue
		}
		sql := "UPDATE " + t.table + " SET " + t.label + " = COALESCE((SELECT r.version_label FROM recommendation r WHERE r.module_id = " + t.table + ".module_id AND r.version = " +
			t.table + "." + t.version + "), '') WHERE " + t.version + " > 0 AND (" + t.label + " = '' OR " + t.label + " IS NULL)"
		if err := db.Exec(sql).Error; err != nil {
			return done, err
		}
	}
	return done, nil
}
