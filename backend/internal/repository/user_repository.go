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
	FindAll(filters UserFilters) ([]model.User, int64, error)
	FindByID(id int64) (*model.User, error)
	Update(user *model.User) error
}

type UserFilters struct {
	Search string
	Role   string
	Status *bool // pointer to distinguish between nil, true, false
	Limit  int
	Offset int
}

type gormUserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &gormUserRepository{db: db}
}

func (r *gormUserRepository) FindByID(id int64) (*model.User, error) {
	var user model.User
	err := r.db.
		Preload("Admin").
		Preload("Teacher").
		Preload("Student").
		First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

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

func (r *gormUserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *gormUserRepository) FindAll(filters UserFilters) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := r.db.Model(&model.User{}).
		Preload("Admin").
		Preload("Teacher").
		Preload("Student").
		Preload("Teacher.TeacherSubjects.Subject").
		Preload("Student.ClassStudents.Class")

	if filters.Search != "" {
		s := "%" + filters.Search + "%"
		// Search by email or name in related profile tables
		query = query.Where("email LIKE ? OR id IN (SELECT user_id FROM Admin WHERE name LIKE ?) OR id IN (SELECT user_id FROM Teacher WHERE name LIKE ?) OR id IN (SELECT user_id FROM Student WHERE name LIKE ?)", s, s, s, s)
	}

	if filters.Role != "" {
		query = query.Where("role = ?", filters.Role)
	}

	if filters.Status != nil {
		query = query.Where("is_active = ?", *filters.Status)
	}

	// Count total for pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if filters.Limit > 0 {
		query = query.Limit(filters.Limit)
	}
	if filters.Offset > 0 {
		query = query.Offset(filters.Offset)
	}

	err := query.Order("created_at DESC").Find(&users).Error
	return users, total, err
}
