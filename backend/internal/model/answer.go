package model

import "time"

type Answer struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement"`
	SubmissionID int64     `gorm:"column:submission_id;not null"`
	QuestionID   int64     `gorm:"column:question_id;not null;index:idx_answer_question_id"`
	Content      *string   `gorm:"column:content;type:mediumtext"`
	Score        *float64  `gorm:"column:score;type:decimal(5,2)"`
	Feedback     *string   `gorm:"column:feedback;type:text"`
	AutoGraded   bool      `gorm:"column:auto_graded;type:tinyint;not null;default:0"`
	CreatedAt    time.Time `gorm:"column:created_at;not null"`
	UpdatedAt    time.Time `gorm:"column:updated_at;not null"`

	Submission         Submission         `gorm:"foreignKey:SubmissionID;references:ID"`
	Question           Question           `gorm:"foreignKey:QuestionID;references:ID"`
	ActivityEvents     []ActivityEvent    `gorm:"foreignKey:AnswerID;references:ID"`
	AnalysisSummary    *AnalysisSummary   `gorm:"foreignKey:AnswerID;references:ID"`
	SimilarityResultsA []SimilarityResult `gorm:"foreignKey:AnswerIDA;references:ID"`
	SimilarityResultsB []SimilarityResult `gorm:"foreignKey:AnswerIDB;references:ID"`
}

func (Answer) TableName() string {
	return "Answer"
}
