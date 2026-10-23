package repository

import (
	"errors"

	"backend/internal/model"

	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("pengguna tidak ditemukan")

// UserRepository mendefinisikan kontrak operasi database untuk entitas User.
type UserRepository interface {
	FindByEmail(email string) (*model.User, error)
}

type gormUserRepository struct {
	db *gorm.DB
}

// NewUserRepository membuat implementasi UserRepository berbasis GORM.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &gormUserRepository{db: db}
}

// FindByEmail mencari pengguna berdasarkan alamat email, lengkap dengan data profil peran.
func (r *gormUserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.
		Preload("Admin").
		Preload("Teacher").
		Preload("Student").
		Where("email = ?", email).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}
