package model

import "time"

type TeacherSubject struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TeacherID int64     `gorm:"column:teacher_id;not null;uniqueIndex:uq_teachersubject_teacher_id"`
	SubjectID int64     `gorm:"column:subject_id;not null;index:idx_teachersubject_subject_id"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`

	Teacher Teacher `gorm:"foreignKey:TeacherID;references:ID"`
	Subject Subject `gorm:"foreignKey:SubjectID;references:ID"`
}

func (TeacherSubject) TableName() string {
	return "teachersubject"
}
