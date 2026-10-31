package repository

import (
	"errors"

	"backend/internal/model"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// ErrDuplicateEmail dikembalikan CreateUser saat database menolak email yang
// sudah dipakai. Service menerjemahkannya menjadi EMAIL_ALREADY_USED.
var ErrDuplicateEmail = errors.New("email sudah dipakai akun lain")

// ErrTeacherSubjectInUse dikembalikan UpdateUser saat mapel guru tidak bisa
// diganti karena guru masih tertaut ke kelas lewat mapel lama (ClassSubject).
// Baris ClassSubject mereferensikan pasangan (teacher_id, subject_id), jadi
// mapel harus dilepas dari kelas terlebih dahulu.
var ErrTeacherSubjectInUse = errors.New("guru sudah terhubung ke kelas lewat mapel lama")

// mysqlDuplicateEntry adalah kode error MySQL/MariaDB untuk pelanggaran
// UNIQUE (misalnya email ganda).
const mysqlDuplicateEntry = 1062

// NewUserData adalah data akun yang sudah divalidasi service dan siap disimpan.
// ClassID hanya dipakai untuk role student, SubjectID hanya untuk teacher.
type NewUserData struct {
	Name               string
	Email              string
	PasswordHash       string
	Role               string // "teacher" | "student"
	IsActive           bool
	MustChangePassword bool
	ClassID            int64
	SubjectID          int64
}

// UpdateUserData adalah data yang boleh diubah lewat PUT /admin/users/:id.
// Role dan password tidak ada di sini: peran tidak boleh berubah dan password
// hanya diubah lewat endpoint reset-password.
type UpdateUserData struct {
	Name      string
	Email     string
	Role      string // dibaca dari data lama, bukan dari request
	ClassID   int64
	SubjectID int64
}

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
	EmailExists(email string) (bool, error)
	EmailExistsExcept(email string, excludeUserID int64) (bool, error)
	ClassExists(id int64) (bool, error)
	SubjectExists(id int64) (bool, error)
	CreateUser(data NewUserData) (*model.User, error)
	UpdateUser(id int64, data UpdateUserData) (*model.User, error)
	UpdateUserStatus(id int64, isActive bool) (*model.User, error)
	ResetUserPassword(id int64, passwordHash string) error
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

// EmailExists memeriksa apakah email sudah dipakai akun mana pun (termasuk
// admin). Pemeriksaan ini hanya untuk pesan error yang ramah; pengaman
// terakhirnya tetap UNIQUE index di database.
func (r *gormAdminUserRepository) EmailExists(email string) (bool, error) {
	var count int64
	err := r.db.Model(&model.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

// EmailExistsExcept memeriksa email milik akun lain. Dipakai saat mengubah
// pengguna: email milik dirinya sendiri tentu saja tidak dianggap bentrok.
func (r *gormAdminUserRepository) EmailExistsExcept(email string, excludeUserID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.User{}).
		Where("email = ? AND id <> ?", email, excludeUserID).
		Count(&count).Error
	return count > 0, err
}

// ClassExists memeriksa apakah ID kelas benar-benar ada.
func (r *gormAdminUserRepository) ClassExists(id int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.Class{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// SubjectExists memeriksa apakah ID mata pelajaran benar-benar ada.
func (r *gormAdminUserRepository) SubjectExists(id int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.Subject{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// CreateUser menyimpan akun baru beserta profil dan kelas/mapel-nya.
//
// Ketiga tabel ditulis dalam satu transaksi: kalau pembuatan profil atau
// penautan kelas/mapel gagal, akun di tabel User ikut dibatalkan. Tanpa
// transaksi akan ada akun "yatim" yang bisa login tapi tidak punya nama/kelas.
func (r *gormAdminUserRepository) CreateUser(data NewUserData) (*model.User, error) {
	var created model.User

	err := r.db.Transaction(func(tx *gorm.DB) error {
		user := model.User{
			Email:              data.Email,
			PasswordHash:       data.PasswordHash,
			Role:               data.Role,
			IsActive:           data.IsActive,
			MustChangePassword: data.MustChangePassword,
		}
		if err := tx.Create(&user).Error; err != nil {
			if isDuplicateEntry(err) {
				return ErrDuplicateEmail
			}
			return err
		}

		switch data.Role {
		case "student":
			student := model.Student{UserID: user.ID, Name: data.Name}
			if err := tx.Create(&student).Error; err != nil {
				return err
			}
			link := model.ClassStudent{ClassID: data.ClassID, StudentID: student.ID}
			if err := tx.Create(&link).Error; err != nil {
				return err
			}

		case "teacher":
			teacher := model.Teacher{UserID: user.ID, Name: data.Name}
			if err := tx.Create(&teacher).Error; err != nil {
				return err
			}
			link := model.TeacherSubject{TeacherID: teacher.ID, SubjectID: data.SubjectID}
			if err := tx.Create(&link).Error; err != nil {
				return err
			}
		}

		created = user
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Ambil ulang dengan relasi supaya respons sudah berisi class_name /
	// subject_name, sama seperti endpoint daftar dan detail.
	return r.FindUserByID(created.ID)
}

// UpdateUser menyimpan perubahan akun guru/siswa.
//
// Peran tidak diubah. Kelas/mapel diperlakukan sebagai "pindah": baris
// ClassStudent/TeacherSubject milik pengguna diperbarui, bukan ditambah, supaya
// UNIQUE index (satu siswa satu kelas) tetap terjaga.
func (r *gormAdminUserRepository) UpdateUser(id int64, data UpdateUserData) (*model.User, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.User{}).
			Where("id = ?", id).
			Update("email", data.Email).Error; err != nil {
			if isDuplicateEntry(err) {
				return ErrDuplicateEmail
			}
			return err
		}

		switch data.Role {
		case "student":
			var student model.Student
			if err := tx.Where("user_id = ?", id).First(&student).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrUserNotFound
				}
				return err
			}

			if err := tx.Model(&model.Student{}).
				Where("id = ?", student.ID).
				Update("name", data.Name).Error; err != nil {
				return err
			}

			return upsertClassStudent(tx, student.ID, data.ClassID)

		case "teacher":
			var teacher model.Teacher
			if err := tx.Where("user_id = ?", id).First(&teacher).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrUserNotFound
				}
				return err
			}

			if err := tx.Model(&model.Teacher{}).
				Where("id = ?", teacher.ID).
				Update("name", data.Name).Error; err != nil {
				return err
			}

			return upsertTeacherSubject(tx, teacher.ID, data.SubjectID)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return r.FindUserByID(id)
}

// UpdateUserStatus mengubah is_active saja. Akun tidak pernah dihapus, hanya
// dinonaktifkan, supaya nilai dan riwayat pengerjaannya tetap ada.
func (r *gormAdminUserRepository) UpdateUserStatus(id int64, isActive bool) (*model.User, error) {
	if err := r.db.Model(&model.User{}).
		Where("id = ?", id).
		Update("is_active", isActive).Error; err != nil {
		return nil, err
	}

	return r.FindUserByID(id)
}

// ResetUserPassword mengganti password_hash dan memaksa pengguna mengganti
// password saat login berikutnya (must_change_password = true).
func (r *gormAdminUserRepository) ResetUserPassword(id int64, passwordHash string) error {
	result := r.db.Model(&model.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"password_hash":        passwordHash,
			"must_change_password": true,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

// upsertClassStudent memindahkan siswa ke kelas yang dipilih. Kalau baris
// keanggotaan belum ada (data lama tidak lengkap), baris baru dibuat.
func upsertClassStudent(tx *gorm.DB, studentID, classID int64) error {
	var link model.ClassStudent
	err := tx.Where("student_id = ?", studentID).First(&link).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tx.Create(&model.ClassStudent{ClassID: classID, StudentID: studentID}).Error
	}
	if err != nil {
		return err
	}
	if link.ClassID == classID {
		return nil
	}

	return tx.Model(&model.ClassStudent{}).
		Where("id = ?", link.ID).
		Update("class_id", classID).Error
}

// upsertTeacherSubject mengganti mapel guru. Sama seperti kelas, baris lama
// diperbarui supaya UNIQUE index teacher_id tidak dilanggar.
func upsertTeacherSubject(tx *gorm.DB, teacherID, subjectID int64) error {
	var link model.TeacherSubject
	err := tx.Where("teacher_id = ?", teacherID).First(&link).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tx.Create(&model.TeacherSubject{TeacherID: teacherID, SubjectID: subjectID}).Error
	}
	if err != nil {
		return err
	}
	if link.SubjectID == subjectID {
		return nil
	}

	// ClassSubject memakai foreign key komposit (teacher_id, subject_id) ke
	// TeacherSubject. Selama guru masih tertaut ke kelas, mapelnya tidak bisa
	// diganti tanpa melanggar FK. Minta admin melepas tautan kelas dulu.
	var count int64
	if err := tx.Model(&model.ClassSubject{}).
		Where("teacher_id = ?", teacherID).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrTeacherSubjectInUse
	}

	return tx.Model(&model.TeacherSubject{}).
		Where("id = ?", link.ID).
		Update("subject_id", subjectID).Error
}

// isDuplicateEntry mendeteksi pelanggaran UNIQUE dari driver MySQL.
//
// gorm.Config belum memakai TranslateError, jadi error yang datang masih
// *mysql.MySQLError dengan nomor 1062.
func isDuplicateEntry(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry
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
