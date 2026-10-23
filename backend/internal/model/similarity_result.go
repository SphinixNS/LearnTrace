package model

import "time"

type SimilarityResult struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	AnswerIDA int64     `gorm:"column:answer_id_a;not null"`
	AnswerIDB int64     `gorm:"column:answer_id_b;not null;index:idx_similarityresult_answer_id_b"`
	Score     float64   `gorm:"column:score;type:decimal(5,4);not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`

	AnswerA Answer `gorm:"foreignKey:AnswerIDA;references:ID"`
	AnswerB Answer `gorm:"foreignKey:AnswerIDB;references:ID"`
}

func (SimilarityResult) TableName() string {
	return "SimilarityResult"
}
