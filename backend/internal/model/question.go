package model

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type Question struct {
	ID           int64           `gorm:"column:id;primaryKey;autoIncrement"`
	AssignmentID int64           `gorm:"column:assignment_id;not null"`
	OrderNo      int             `gorm:"column:order_no;not null"`
	Type         string          `gorm:"column:type;size:20;not null"` // essay | code | query | short
	Prompt       string          `gorm:"column:prompt;type:text;not null"`
	Language     *string         `gorm:"column:language;size:30"`
	Weight       float64         `gorm:"column:weight;type:decimal(5,2);not null"`
	AnswerKey    *string         `gorm:"column:answer_key;type:text"`
	AltKeywords  json.RawMessage `gorm:"column:alt_keywords;type:text"`
	CreatedAt    time.Time       `gorm:"column:created_at;not null"`
	UpdatedAt    time.Time       `gorm:"column:updated_at;not null"`
	DeletedAt    gorm.DeletedAt  `gorm:"column:deleted_at;index"`

	Assignment         Assignment          `gorm:"foreignKey:AssignmentID;references:ID"`
	Answers            []Answer            `gorm:"foreignKey:QuestionID;references:ID"`
	AIReferenceAnswers []AIReferenceAnswer `gorm:"foreignKey:QuestionID;references:ID"`
}

func (Question) TableName() string {
	return "Question"
}
