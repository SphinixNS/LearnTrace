package model

import (
	"encoding/json"
	"time"
)

type AnalysisSummary struct {
	ID        int64           `gorm:"column:id;primaryKey;autoIncrement"`
	AnswerID  int64           `gorm:"column:answer_id;not null;uniqueIndex:uq_analysissummary_answer_id"`
	Level     string          `gorm:"column:level;size:20;not null"` // rendah | sedang | tinggi
	Summary   string          `gorm:"column:summary;type:text;not null"`
	Evidence  json.RawMessage `gorm:"column:evidence;type:text"`
	Source    string          `gorm:"column:source;size:20;not null"` // ai | template
	CreatedAt time.Time       `gorm:"column:created_at;not null"`
	UpdatedAt time.Time       `gorm:"column:updated_at;not null"`

	Answer Answer `gorm:"foreignKey:AnswerID;references:ID"`
}

func (AnalysisSummary) TableName() string {
	return "analysissummary"
}
