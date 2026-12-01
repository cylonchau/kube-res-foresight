package migration

import (
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// The upgrade gives the recommendations of earlier releases their decision version, day by day in the platform's time zone, and the records the label of what they acted on.
func TestTheUpgradeLabelsTheDecisionVersions(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Recommendation{}, &model.ScalingExecution{}, &model.AdmissionDecision{}))
	// 15:50 UTC on the 1st is 23:50 at UTC+8; 16:10 UTC is the 2nd
	times := []time.Time{time.Date(2026, 12, 1, 15, 40, 0, 0, time.UTC), time.Date(2026, 12, 1, 15, 50, 0, 0, time.UTC), time.Date(2026, 12, 1, 16, 10, 0, 0, time.UTC)}
	for i, at := range times {
		require.NoError(t, db.Create(&model.Recommendation{ModuleID: 7, Version: 40 + i, CreatedAt: at, Mode: model.ModeRecommend}).Error)
	}
	require.NoError(t, db.Create(&model.ScalingExecution{ModuleID: 7, Namespace: "n", Scaler: "s", TargetKind: "Deployment", TargetName: "a", Action: "ScaleUp", Result: model.ExecApplied, DecisionVersion: 41}).Error)
	require.NoError(t, db.Create(&model.AdmissionDecision{ModuleID: 7, Version: 42}).Error)

	n, err := labelDecisionVersions(db)
	require.NoError(t, err)
	assert.EqualValues(t, 3, n)
	var labels []string
	require.NoError(t, db.Model(&model.Recommendation{}).Order("version").Pluck("version_label", &labels).Error)
	assert.Equal(t, []string{"V20261201-001", "V20261201-002", "V20261202-001"}, labels)
	var execution model.ScalingExecution
	require.NoError(t, db.First(&execution).Error)
	assert.Equal(t, "V20261201-002", execution.DecisionLabel)
	var admission model.AdmissionDecision
	require.NoError(t, db.First(&admission).Error)
	assert.Equal(t, "V20261202-001", admission.VersionLabel)

	n, err = labelDecisionVersions(db)
	require.NoError(t, err)
	assert.Zero(t, n, "once")
	// a recommendation made after the upgrade goes on from the day's last
	assert.Equal(t, "V20261202-002", model.VersionLabelAfter(labels[2], times[2].Add(time.Hour)))
	assert.Equal(t, "V20261203-001", model.VersionLabelAfter(labels[2], times[2].Add(24*time.Hour)))
}
