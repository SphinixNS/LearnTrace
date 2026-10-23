package model

import "time"

type ClassStudent struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ClassID   int64     `gorm:"column:class_id;not null;index:idx_classstudent_class_id"`
	StudentID int64     `gorm:"column:student_id;not null;uniqueIndex:uq_classstudent_student_id"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`

	Class   Class   `gorm:"foreignKey:ClassID;references:ID"`
	Student Student `gorm:"foreignKey:StudentID;references:ID"`
}

func (ClassStudent) TableName() string {
	return "ClassStudent"
}
