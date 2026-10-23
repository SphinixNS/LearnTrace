package model

import "time"

type User struct {
	ID                 int64     `gorm:"column:id;primaryKey;autoIncrement"`
	Email              string    `gorm:"column:email;size:180;not null;uniqueIndex:uq_user_email"`
	PasswordHash       string    `gorm:"column:password_hash;size:255;not null"`
	Role               string    `gorm:"column:role;size:20;not null;index:idx_user_role"` // admin | teacher | student
	IsActive           bool      `gorm:"column:is_active;type:tinyint;not null;default:1"`
	MustChangePassword bool      `gorm:"column:must_change_password;type:tinyint;not null;default:1"`
	CreatedAt          time.Time `gorm:"column:created_at;not null"`
	UpdatedAt          time.Time `gorm:"column:updated_at;not null"`

	Admin   *Admin   `gorm:"foreignKey:UserID;references:ID"`
	Teacher *Teacher `gorm:"foreignKey:UserID;references:ID"`
	Student *Student `gorm:"foreignKey:UserID;references:ID"`
}

func (User) TableName() string {
	return "User"
}
