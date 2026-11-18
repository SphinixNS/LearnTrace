package model

import (
	"encoding/json"
	"time"
)

type AuditLog struct {
	ID          int64           `gorm:"column:id;primaryKey;autoIncrement"`
	ActorUserID *int64          `gorm:"column:actor_user_id;index:idx_auditlog_actor_user_id"`
	ActorRole   *string         `gorm:"column:actor_role;size:20"` // admin | teacher | student
	Action      string          `gorm:"column:action;size:120;not null;index:idx_auditlog_action"`
	TargetType  *string         `gorm:"column:target_type;size:80"`
	TargetID    *int64          `gorm:"column:target_id"`
	Detail      json.RawMessage `gorm:"column:detail;type:text"`
	CreatedAt   time.Time       `gorm:"column:created_at;not null;index:idx_auditlog_created_at"`

	ActorUser *User `gorm:"foreignKey:ActorUserID;references:ID"`
}

func (AuditLog) TableName() string {
	return "auditlog"
}
