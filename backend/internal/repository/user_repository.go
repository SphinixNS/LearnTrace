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
	FindByID(id int64) (*model.User, error)
	GetAuthState(id int64) (isActive bool, passwordHash string, err error)
	UpdatePasswordHash(id int64, passwordHash string) error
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

// FindByID mengambil pengguna beserta profil, kelas siswa, dan mapel/kelas guru.
// Dipakai oleh GET /auth/me supaya data yang ditampilkan selalu dari database,
// bukan dari isi token.
func (r *gormUserRepository) FindByID(id int64) (*model.User, error) {
	var user model.User
	err := r.db.
		Preload("Admin").
		Preload("Teacher").
		Preload("Student").
		Preload("Student.ClassStudents.Class").
		Preload("Teacher.TeacherSubjects.Subject").
		Preload("Teacher.ClassSubjects.Class").
		Where("id = ?", id).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

// GetAuthState dipakai penjaga akses untuk memeriksa status akun dan password
// hash terbaru di setiap permintaan. Akun yang sudah tidak ada dianggap
// nonaktif. Password hash dipakai middleware untuk membandingkan sidik jari
// sesi di token; hash asli tidak dikirim ke klien.
func (r *gormUserRepository) GetAuthState(id int64) (bool, string, error) {
	var user model.User
	err := r.db.Select("id", "is_active", "password_hash").First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, "", nil
		}
		return false, "", err
	}
	return user.IsActive, user.PasswordHash, nil
}

// UpdatePasswordHash menyimpan password baru dalam bentuk hash dan menandai
// bahwa pengguna tidak lagi wajib mengganti password.
func (r *gormUserRepository) UpdatePasswordHash(id int64, passwordHash string) error {
	result := r.db.Model(&model.User{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"password_hash":        passwordHash,
			"must_change_password": false,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}
