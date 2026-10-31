package repository

import (
	"errors"

	"backend/internal/model"

	"gorm.io/gorm"
)

// AdminUserFilter menyaring daftar pengguna untuk halaman Admin.
// Nilai kosong berarti filter tersebut tidak dipakai.
type AdminUserFilter struct {
	Role   string // "teacher" | "student" | "" (semua peran)
	Search string // dicocokkan ke email dan nama profil (Admin/Teacher/Student)
	Status string // "active" | "inactive" | ""
	Offset int    // jumlah baris yang dilewati (dihitung dari Page)
	Limit  int    // jumlah baris yang diambil
}

// AdminUserRepository mendefinisikan kontrak operasi database untuk fitur
// kelola akun pengguna oleh admin (BE-02).
//
// Sengaja dipisah dari UserRepository supaya mock di tes BE-01 tidak ikut rusak.
// Method baru akan ditambahkan di sini seiring endpoint BE-02 dikerjakan.
type AdminUserRepository interface {
	ListClasses() ([]model.Class, error)
	ListSubjects() ([]model.Subject, error)
	ListUsers(filter AdminUserFilter) ([]model.User, error)
	CountUsers(filter AdminUserFilter) (int64, error)
	FindUserByID(id int64) (*model.User, error)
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

// ListUsers mengambil satu halaman daftar pengguna beserta profil dan
// kelas/mapel-nya. Relasi di-preload terpisah agar tidak terjadi duplikasi
// baris seperti kalau memakai JOIN biasa.
func (r *gormAdminUserRepository) ListUsers(filter AdminUserFilter) ([]model.User, error) {
	var users []model.User
	err := withUserRelations(r.userQuery(filter)).
		Order("`User`.id ASC").
		Offset(filter.Offset).
		Limit(filter.Limit).
		Find(&users).Error

	return users, err
}

// CountUsers menghitung total pengguna yang cocok dengan filter, tanpa
// memperhitungkan Offset/Limit. Dipakai untuk metadata paginasi.
func (r *gormAdminUserRepository) CountUsers(filter AdminUserFilter) (int64, error) {
	var total int64
	err := r.userQuery(filter).Count(&total).Error
	return total, err
}

// FindUserByID mengambil satu pengguna beserta profil dan kelas/mapel-nya.
// Mengembalikan ErrUserNotFound kalau ID tidak ada.
func (r *gormAdminUserRepository) FindUserByID(id int64) (*model.User, error) {
	var user model.User
	err := withUserRelations(r.db).
		Where("`User`.id = ?", id).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

// withUserRelations memasang semua relasi yang dibutuhkan daftar/detail
// pengguna. Diletakkan di satu tempat supaya ListUsers dan FindUserByID selalu
// mengambil relasi yang sama.
func withUserRelations(query *gorm.DB) *gorm.DB {
	return query.
		Preload("Admin").
		Preload("Teacher").
		Preload("Teacher.TeacherSubjects.Subject").
		Preload("Student").
		Preload("Student.ClassStudents.Class")
}

// userQuery membangun query dasar yang sama untuk CountUsers dan ListUsers.
//
// Dibuat sebagai fungsi (bukan variabel query yang dipakai ulang) karena GORM
// menyimpan state di dalam statement: query yang sudah dieksekusi Count tidak
// aman dipakai ulang untuk Find.
func (r *gormAdminUserRepository) userQuery(filter AdminUserFilter) *gorm.DB {
	// Halaman ini hanya mengelola akun guru dan siswa. Akun admin tidak ikut
	// ditampilkan supaya tidak bisa diubah/dinonaktifkan lewat halaman ini.
	query := r.db.Model(&model.User{}).
		Where("`User`.role IN ?", []string{"teacher", "student"})

	if filter.Role != "" {
		query = query.Where("`User`.role = ?", filter.Role)
	}

	switch filter.Status {
	case "active":
		query = query.Where("`User`.is_active = ?", true)
	case "inactive":
		query = query.Where("`User`.is_active = ?", false)
	}

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		// Nama tidak disimpan di tabel User (dipisah ke Admin/Teacher/Student),
		// jadi pencarian nama memakai EXISTS ke tabel profil. Cara ini dipilih
		// agar tidak perlu JOIN yang bisa menggandakan baris.
		query = query.Where(
			"`User`.email LIKE ? OR "+
				"EXISTS (SELECT 1 FROM `Student` s WHERE s.user_id = `User`.id AND s.name LIKE ?) OR "+
				"EXISTS (SELECT 1 FROM `Teacher` t WHERE t.user_id = `User`.id AND t.name LIKE ?) OR "+
				"EXISTS (SELECT 1 FROM `Admin` a WHERE a.user_id = `User`.id AND a.name LIKE ?)",
			like, like, like, like,
		)
	}

	return query
}
