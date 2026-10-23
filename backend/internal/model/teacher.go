package model

import "time"

type Teacher struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID    int64     `gorm:"column:user_id;not null;uniqueIndex:uq_teacher_user_id"`
	Name      string    `gorm:"column:name;size:120;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`

	User               User             `gorm:"foreignKey:UserID;references:ID"`
	TeacherSubjects    []TeacherSubject `gorm:"foreignKey:TeacherID;references:ID"`
	ClassSubjects      []ClassSubject   `gorm:"foreignKey:TeacherID;references:ID"`
	CreatedAssignments []Assignment     `gorm:"foreignKey:CreatedBy;references:ID"`
	GradedSubmissions  []Submission     `gorm:"foreignKey:GradedBy;references:ID"`
}

func (Teacher) TableName() string {
	return "Teacher"
}
