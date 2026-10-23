package model

import (
	"time"

	"gorm.io/gorm"
)

type Subject struct {
	ID        int64          `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string         `gorm:"column:name;size:120;not null;uniqueIndex:uq_subject_name"`
	CreatedAt time.Time      `gorm:"column:created_at;not null"`
	UpdatedAt time.Time      `gorm:"column:updated_at;not null"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`

	TeacherSubjects []TeacherSubject `gorm:"foreignKey:SubjectID;references:ID"`
	ClassSubjects   []ClassSubject   `gorm:"foreignKey:SubjectID;references:ID"`
}

func (Subject) TableName() string {
	return "Subject"
}
