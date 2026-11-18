package model

import "time"

type ClassSubject struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ClassID   int64     `gorm:"column:class_id;not null"`
	SubjectID int64     `gorm:"column:subject_id;not null"`
	TeacherID int64     `gorm:"column:teacher_id;not null;index:idx_classsubject_teacher_subject"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`

	Class       Class        `gorm:"foreignKey:ClassID;references:ID"`
	Subject     Subject      `gorm:"foreignKey:SubjectID;references:ID"`
	Teacher     Teacher      `gorm:"foreignKey:TeacherID;references:ID"`
	Assignments []Assignment `gorm:"foreignKey:ClassSubjectID;references:ID"`
}

func (ClassSubject) TableName() string {
	return "classsubject"
}
