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

// The stored evaluations are judged by the recommended CPU of a Pod against what the Pods that ran used, once.
func TestStoredEvaluationsAreJudgedByThePodsThatRanOnce(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.RecommendationEvaluation{}, &model.SystemMarker{}, &model.SysConfig{}))
	at := time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)
	// 2 cores a Pod and 9 Pods recommended, 5 ran and used 12 cores together (P99) and 11 (P95): 18 cores had been counted, 10 are what the 5 would have had
	row := &model.RecommendationEvaluation{ModuleID: 1, ComputedAt: at, Caliber: "P95", CPUMilli: 2000, Replicas: 9, ActualReplicas: 5,
		CPUP95: 2.2, CPUP99: 2.4, CPUTotalP99: 12, CPUChecked: true, CPUCovered: true, CPUUsed: 12.0 / 18, CPUSpare: 1 - 11.0/18, MemoryChecked: true, MemoryCovered: true, Covered: true}
	same := &model.RecommendationEvaluation{ModuleID: 1, ComputedAt: at, Caliber: "P99", CPUMilli: 2000, Replicas: 5, ActualReplicas: 5,
		CPUTotalP99: 8, CPUChecked: true, CPUCovered: true, CPUUsed: 0.8, CPUSpare: 0.3, Covered: true}
	require.NoError(t, db.Create(row).Error)
	require.NoError(t, db.Create(same).Error)

	n, err := rejudgeEvaluations(db)
	require.NoError(t, err)
	assert.EqualValues(t, 1, n)
	var got model.RecommendationEvaluation
	require.NoError(t, db.First(&got, row.ID).Error)
	assert.InDelta(t, 1.2, got.CPUUsed, 1e-9)
	assert.Zero(t, got.CPUSpare)
	assert.False(t, got.CPUCovered)
	assert.False(t, got.Covered)
	var kept model.RecommendationEvaluation
	require.NoError(t, db.First(&kept, same.ID).Error)
	assert.InDelta(t, 0.8, kept.CPUUsed, 1e-9)

	n, err = rejudgeEvaluations(db)
	require.NoError(t, err)
	assert.Zero(t, n)
}
