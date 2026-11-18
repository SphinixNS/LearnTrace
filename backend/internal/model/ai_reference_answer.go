package model

import "time"

type AIReferenceAnswer struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement"`
	QuestionID   int64     `gorm:"column:question_id;not null"`
	Provider     string    `gorm:"column:provider;size:80;not null"`
	Model        string    `gorm:"column:model;size:120;not null"`
	Status       string    `gorm:"column:status;size:20;not null;default:success"` // success | failed
	Content      *string   `gorm:"column:content;type:text"`
	ErrorMessage *string   `gorm:"column:error_message;size:255"`
	CreatedAt    time.Time `gorm:"column:created_at;not null"`

	Question Question `gorm:"foreignKey:QuestionID;references:ID"`
}

func (AIReferenceAnswer) TableName() string {
	return "aireferenceanswer"
}
