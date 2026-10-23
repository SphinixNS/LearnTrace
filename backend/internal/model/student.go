package model

import "time"

type Student struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID    int64     `gorm:"column:user_id;not null;uniqueIndex:uq_student_user_id"`
	Name      string    `gorm:"column:name;size:120;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`

	User          User           `gorm:"foreignKey:UserID;references:ID"`
	ClassStudents []ClassStudent `gorm:"foreignKey:StudentID;references:ID"`
	Submissions   []Submission   `gorm:"foreignKey:StudentID;references:ID"`
}

func (Student) TableName() string {
	return "Student"
}
