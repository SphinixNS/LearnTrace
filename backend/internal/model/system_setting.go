package model

import "time"

type SystemSetting struct {
	Key       string    `gorm:"column:key;size:120;primaryKey"`
	Value     string    `gorm:"column:value;type:text;not null"`
	IsSecret  bool      `gorm:"column:is_secret;type:tinyint;not null;default:0"`
	UpdatedBy *int64    `gorm:"column:updated_by;index:idx_systemsetting_updated_by"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`

	UpdatedByAdmin *Admin `gorm:"foreignKey:UpdatedBy;references:ID"`
}

func (SystemSetting) TableName() string {
	return "systemsetting"
}
