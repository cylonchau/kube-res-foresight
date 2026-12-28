package rdb

import (
	"context"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
	"gorm.io/gorm/clause"
	"strconv"
	"strings"
	"time"
)

func (d *SysConfigDAO) GuardSettings(ctx context.Context) (timing.GuardSettings, error) {
	out := timing.GuardDefaults()
	if d == nil {
		return out, nil
	}
	var rows []model.SysConfig
	var keys []string
	for _, p := range timing.GuardParams {
		keys = append(keys, p.Key)
	}
	if err := d.db.WithContext(ctx).Select("config_key", "config_value").Where("config_key IN ?", keys).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		n, err := strconv.Atoi(strings.TrimSpace(r.ConfigValue))
		if err == nil {
			// Corrupt stored values keep their safe defaults, especially mode (off).
			_ = out.Set(strings.TrimPrefix(r.ConfigKey, timing.GuardPrefix), n)
		}
	}
	return out, nil
}
func (d *RuleDecisionDAO) GuardLatest(ctx context.Context, id uint) (string, error) {
	var rows []model.ReplicaGuardSample
	err := d.db.WithContext(ctx).Where("module_id = ?", id).Order("at DESC").Limit(1).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return "", err
	}
	return rows[0].Evidence, nil
}
func (d *RuleDecisionDAO) GuardSave(ctx context.Context, row *model.ReplicaGuardSample) (bool, error) {
	r := d.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(row)
	return r.RowsAffected == 1, r.Error
}
func (d *RuleDecisionDAO) GuardPrune(ctx context.Context, before time.Time) error {
	return d.db.WithContext(ctx).Where("at < ?", before).Delete(&model.ReplicaGuardSample{}).Error
}
