package model

import (
	"time"

	"gorm.io/gorm"
)

type Class struct {
	ID        int64          `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string         `gorm:"column:name;size:120;not null;uniqueIndex:uq_class_name"`
	CreatedAt time.Time      `gorm:"column:created_at;not null"`
	UpdatedAt time.Time      `gorm:"column:updated_at;not null"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`

	ClassStudents []ClassStudent `gorm:"foreignKey:ClassID;references:ID"`
	ClassSubjects []ClassSubject `gorm:"foreignKey:ClassID;references:ID"`
}

func (Class) TableName() string {
	return "Class"
}
