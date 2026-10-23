package model

import (
	"time"

	"gorm.io/gorm"
)

type Assignment struct {
	ID                 int64          `gorm:"column:id;primaryKey;autoIncrement"`
	ClassSubjectID     int64          `gorm:"column:class_subject_id;not null;index:idx_assignment_class_subject_id"`
	CreatedBy          int64          `gorm:"column:created_by;not null;index:idx_assignment_created_by"`
	Title              string         `gorm:"column:title;size:200;not null"`
	Instructions       *string        `gorm:"column:instructions;type:text"`
	DueAt              time.Time      `gorm:"column:due_at;not null"`
	TimeLimitMinutes   *int           `gorm:"column:time_limit_minutes"`
	Status             string         `gorm:"column:status;size:20;not null;default:draft"` // draft | published | closed
	SimilarityHigh     float64        `gorm:"column:similarity_high;type:decimal(5,2);not null;default:90.00"`
	SimilarityMedium   float64        `gorm:"column:similarity_medium;type:decimal(5,2);not null;default:80.00"`
	PasteHigh          float64        `gorm:"column:paste_high;type:decimal(5,2);not null;default:70.00"`
	PasteMedium        float64        `gorm:"column:paste_medium;type:decimal(5,2);not null;default:30.00"`
	AIReferenceEnabled bool           `gorm:"column:ai_reference_enabled;type:tinyint;not null;default:1"`
	PublishedAt        *time.Time     `gorm:"column:published_at"`
	CreatedAt          time.Time      `gorm:"column:created_at;not null"`
	UpdatedAt          time.Time      `gorm:"column:updated_at;not null"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;index"`

	ClassSubject ClassSubject `gorm:"foreignKey:ClassSubjectID;references:ID"`
	Creator      Teacher      `gorm:"foreignKey:CreatedBy;references:ID"`
	Questions    []Question   `gorm:"foreignKey:AssignmentID;references:ID"`
	Submissions  []Submission `gorm:"foreignKey:AssignmentID;references:ID"`
}

func (Assignment) TableName() string {
	return "Assignment"
}
