package repository

import (
	"errors"
	"strings"

	"backend/internal/model"

	"gorm.io/gorm"
)

// AdminImportRepository menyediakan pencarian tambahan yang dibutuhkan impor
// CSV (BE-21). Sengaja dipisah dari AdminUserRepository supaya interface lama
// dan mock di tes yang sudah ada tidak ikut berubah.
type AdminImportRepository interface {
	FindStudentByEmail(email string) (*model.Student, error)
}

type gormAdminImportRepository struct {
	db *gorm.DB
}

// NewAdminImportRepository membuat implementasi AdminImportRepository berbasis GORM.
func NewAdminImportRepository(db *gorm.DB) AdminImportRepository {
	return &gormAdminImportRepository{db: db}
}

func (r *gormAdminImportRepository) FindStudentByEmail(email string) (*model.Student, error) {
	var student model.Student
	err := r.db.
		Joins("JOIN `user` ON `user`.id = `student`.user_id").
		Where("`user`.email = ? AND `user`.role = ?", strings.ToLower(strings.TrimSpace(email)), "student").
		First(&student).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentNotFound
		}
		return nil, err
	}
	return &student, nil
}
