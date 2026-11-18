package model

import (
	"encoding/json"
	"time"
)

type ActivityEvent struct {
	ID             int64           `gorm:"column:id;primaryKey;autoIncrement"`
	SubmissionID   int64           `gorm:"column:submission_id;not null"`
	AnswerID       *int64          `gorm:"column:answer_id;index:idx_activityevent_answer_id"`
	Seq            int             `gorm:"column:seq;not null"`
	Type           string          `gorm:"column:type;size:40;not null"`
	ClientOffsetMs int             `gorm:"column:client_offset_ms;not null"`
	Payload        json.RawMessage `gorm:"column:payload;type:json"`
	CreatedAt      time.Time       `gorm:"column:created_at;type:datetime(3);not null"`

	Submission Submission `gorm:"foreignKey:SubmissionID;references:ID"`
	Answer     *Answer    `gorm:"foreignKey:AnswerID;references:ID"`
}

func (ActivityEvent) TableName() string {
	return "activityevent"
}
