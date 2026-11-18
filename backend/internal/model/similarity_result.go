package model

import (
	"encoding/json"
	"time"
)

type SimilarityResult struct {
	ID             int64           `gorm:"column:id;primaryKey;autoIncrement"`
	AnswerIDA      int64           `gorm:"column:answer_id_a;not null"`
	AnswerIDB      int64           `gorm:"column:answer_id_b;not null;index:idx_similarityresult_answer_id_b"`
	QuestionID     int64           `gorm:"column:question_id;not null;index:idx_similarityresult_question_id"`
	Score          float64         `gorm:"column:score;type:decimal(5,4);not null"`
	Level          string          `gorm:"column:level;size:10;not null"`
	PasteIdentical bool            `gorm:"column:paste_identical;type:tinyint;not null;default:0"`
	MatchedParts   json.RawMessage `gorm:"column:matched_parts;type:json"`
	CreatedAt      time.Time       `gorm:"column:created_at;not null"`
	UpdatedAt      time.Time       `gorm:"column:updated_at;type:datetime(3);not null"`

	AnswerA Answer `gorm:"foreignKey:AnswerIDA;references:ID"`
	AnswerB Answer `gorm:"foreignKey:AnswerIDB;references:ID"`
}

func (SimilarityResult) TableName() string {
	return "similarityresult"
}
