package model

import "time"

type Submission struct {
	ID              int64      `gorm:"column:id;primaryKey;autoIncrement"`
	AssignmentID    int64      `gorm:"column:assignment_id;not null;index:idx_submission_assignment_id"`
	StudentID       int64      `gorm:"column:student_id;not null;index:idx_submission_student_id"`
	Status          string     `gorm:"column:status;size:20;not null;default:not_started"` // not_started | in_progress | submitted | graded
	ConsentAt       *time.Time `gorm:"column:consent_at"`
	StartedAt       *time.Time `gorm:"column:started_at"`
	SubmittedAt     *time.Time `gorm:"column:submitted_at"`
	TotalScore      *float64   `gorm:"column:total_score;type:decimal(6,2)"`
	GeneralFeedback *string    `gorm:"column:general_feedback;type:text"`
	GradedAt        *time.Time `gorm:"column:graded_at"`
	GradedBy        *int64     `gorm:"column:graded_by;index:idx_submission_graded_by"`
	CreatedAt       time.Time  `gorm:"column:created_at;not null"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;not null"`

	Assignment     Assignment      `gorm:"foreignKey:AssignmentID;references:ID"`
	Student        Student         `gorm:"foreignKey:StudentID;references:ID"`
	Grader         *Teacher        `gorm:"foreignKey:GradedBy;references:ID"`
	Answers        []Answer        `gorm:"foreignKey:SubmissionID;references:ID"`
	ActivityEvents []ActivityEvent `gorm:"foreignKey:SubmissionID;references:ID"`
}

func (Submission) TableName() string {
	return "submission"
}
