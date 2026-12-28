package model

import "time"

func init() { RegisterModel(&ReplicaGuardSample{}) }

// ReplicaGuardSample is immutable evidence, including shadow runs. The timestamp is the evaluation slot, not delivery time.
type ReplicaGuardSample struct {
	ID       uint      `gorm:"primaryKey"`
	ModuleID uint      `gorm:"uniqueIndex:idx_guard_slot;not null"`
	At       time.Time `gorm:"uniqueIndex:idx_guard_slot;index;not null"`
	Evidence string    `gorm:"type:text;not null"`
}

func (ReplicaGuardSample) TableName() string { return "replica_guard_sample" }
