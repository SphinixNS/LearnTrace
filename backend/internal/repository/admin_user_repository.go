package repository

import (
	"backend/internal/model"

	"gorm.io/gorm"
)

// AdminUserRepository mendefinisikan kontrak operasi database untuk fitur
// kelola akun pengguna oleh admin (BE-02).
//
// Sengaja dipisah dari UserRepository supaya mock di tes BE-01 tidak ikut rusak.
// Method baru akan ditambahkan di sini seiring endpoint BE-02 dikerjakan.
type AdminUserRepository interface {
	ListClasses() ([]model.Class, error)
	ListSubjects() ([]model.Subject, error)
}

type gormAdminUserRepository struct {
	db *gorm.DB
}

// NewAdminUserRepository membuat implementasi AdminUserRepository berbasis GORM.
func NewAdminUserRepository(db *gorm.DB) AdminUserRepository {
	return &gormAdminUserRepository{db: db}
}

// ListClasses mengambil semua kelas (id dan nama) untuk pilihan form, urut nama.
func (r *gormAdminUserRepository) ListClasses() ([]model.Class, error) {
	var classes []model.Class
	err := r.db.Select("id", "name").Order("name ASC").Find(&classes).Error
	return classes, err
}

// ListSubjects mengambil semua mata pelajaran (id dan nama) untuk pilihan form, urut nama.
func (r *gormAdminUserRepository) ListSubjects() ([]model.Subject, error) {
	var subjects []model.Subject
	err := r.db.Select("id", "name").Order("name ASC").Find(&subjects).Error
	return subjects, err
}
