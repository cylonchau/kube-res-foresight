package migration

import (
	"math"

	"gorm.io/gorm"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

const evaluationJudgingMarker = "upgrade.evaluation_cpu_per_pod"

// rejudgeEvaluations judges the CPU of the stored evaluations the way they are judged now (see evaluate of forecastsvc): the recommended CPU of a Pod against the use of all the
// Pods that ran. Earlier releases counted the recommended CPU times the recommended replicas, which are two ways to the same end, so the capacity held against the use was
// larger than either way gives. Every figure needed is in the row; where the spare had been cut off at zero, the P95 of one Pod stands for the usual use. It runs once and
// returns how many evaluations changed.
func rejudgeEvaluations(db *gorm.DB) (int64, error) {
	if !db.Migrator().HasTable(&model.RecommendationEvaluation{}) {
		return 0, nil
	}
	if run, err := firstRun(db, evaluationJudgingMarker); err != nil || !run {
		return 0, err
	}
	var changed int64
	var batch []model.RecommendationEvaluation
	err := db.Where("cpu_checked = ? AND replicas > ? AND cpu_total_p99 > ? AND cpu_milli > ?", true, 0, 0, 0).FindInBatches(&batch, versionLabelBatch, func(tx *gorm.DB, _ int) error {
		for _, e := range batch {
			if e.ActualReplicas == e.Replicas {
				continue
			}
			pod := float64(e.CPUMilli) / 1000
			used, spare := e.CPUP99/pod, math.Max(0, 1-e.CPUP95/pod)
			if e.ActualReplicas > 0 {
				used = e.CPUTotalP99 / (pod * float64(e.ActualReplicas))
				if e.CPUSpare > 0 {
					spare = math.Max(0, 1-(1-e.CPUSpare)*float64(e.Replicas)/float64(e.ActualReplicas))
				}
			}
			covered := used <= 1+1e-9
			if err := db.Model(&model.RecommendationEvaluation{}).Where("id = ?", e.ID).Updates(map[string]any{
				"cpu_used": used, "cpu_spare": spare, "cpu_covered": covered, "covered": covered && (!e.MemoryChecked || e.MemoryCovered),
			}).Error; err != nil {
				return err
			}
			changed++
		}
		return nil
	}).Error
	return changed, err
}
