package repository_test

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	appconfig "backend/internal/config"
	"backend/internal/database"
	"backend/internal/middleware"
	"backend/internal/model"
	"backend/internal/pkg/jwt"
	"backend/internal/repository"
	"backend/internal/response"

	"github.com/gin-gonic/gin"
	driver "github.com/go-sql-driver/mysql"
	migrateconfig "github.com/laijunbin/go-migrate/config"
	migrateinterfaces "github.com/laijunbin/go-migrate/pkg/interfaces"
	"gorm.io/gorm"
)

// Test repository ini memakai MySQL sungguhan karena yang diuji adalah
// transaksi dan foreign key komposit, bukan logika mock.
//
// Jalankan dengan server MySQL kosong (nama database akan dibuat otomatis):
//
//	TEST_MYSQL_DSN="root:@tcp(127.0.0.1:3306)/" go test -count=1 ./internal/repository
//
// Tanpa TEST_MYSQL_DSN, test dilewati supaya `go test ./...` tetap bisa jalan
// di mesin yang tidak punya MySQL.
func TestChangeTeacherSubject_Integration(t *testing.T) {
	t.Run("serah terima dan lepas kelas kosong", func(t *testing.T) {
		db := newIntegrationDB(t)
		f := seedSubjectChangeFixture(t, db)
		repo := repository.NewAdminUserRepository(db)

		before := findTeacherSubject(t, db, f.teacher1.ID)
		err := repo.ChangeTeacherSubject(f.teacher1.ID, f.newSubject.ID, []repository.SubjectHandover{
			{ClassSubjectID: f.classSubjectA.ID, ReplacementTeacherID: f.teacher2.ID},
			{ClassSubjectID: f.classSubjectB.ID, ReplacementTeacherID: f.teacher2.ID},
		})
		if err != nil {
			t.Fatalf("ChangeTeacherSubject harus berhasil: %v", err)
		}

		after := findTeacherSubject(t, db, f.teacher1.ID)
		if after.ID != before.ID {
			t.Errorf("baris TeacherSubject harus dipertahankan, ID berubah dari %d ke %d", before.ID, after.ID)
		}
		if after.SubjectID != f.newSubject.ID {
			t.Errorf("mapel guru harus berubah ke %d, didapat %d", f.newSubject.ID, after.SubjectID)
		}

		for _, link := range []model.ClassSubject{f.classSubjectA, f.classSubjectB} {
			var moved model.ClassSubject
			if err := db.First(&moved, link.ID).Error; err != nil {
				t.Fatalf("ClassSubject %d harus tetap ada: %v", link.ID, err)
			}
			if moved.TeacherID != f.teacher2.ID || moved.SubjectID != f.oldSubject.ID {
				t.Errorf("ClassSubject %d harus pindah ke guru %d dengan mapel lama, didapat guru %d mapel %d",
					link.ID, f.teacher2.ID, moved.TeacherID, moved.SubjectID)
			}
		}

		var emptyLinkCount int64
		if err := db.Model(&model.ClassSubject{}).Where("id = ?", f.classSubjectC.ID).Count(&emptyLinkCount).Error; err != nil {
			t.Fatalf("gagal menghitung ClassSubject kosong: %v", err)
		}
		if emptyLinkCount != 0 {
			t.Error("ClassSubject tanpa tugas harus dilepas")
		}

		var assignment model.Assignment
		if err := db.First(&assignment, f.assignmentA.ID).Error; err != nil {
			t.Fatalf("tugas harus tetap ada: %v", err)
		}
		if assignment.ClassSubjectID != f.classSubjectA.ID || assignment.CreatedBy != f.teacher1.ID {
			t.Errorf("tugas harus tetap menunjuk ClassSubject lama dan created_by guru lama, didapat %+v", assignment)
		}
	})

	t.Run("rollback saat kelas bertugas belum diserahterimakan", func(t *testing.T) {
		db := newIntegrationDB(t)
		f := seedSubjectChangeFixture(t, db)
		repo := repository.NewAdminUserRepository(db)

		err := repo.ChangeTeacherSubject(f.teacher1.ID, f.newSubject.ID, []repository.SubjectHandover{
			{ClassSubjectID: f.classSubjectA.ID, ReplacementTeacherID: f.teacher2.ID},
		})
		if !errors.Is(err, repository.ErrSubjectChangeHandoverRequired) {
			t.Fatalf("ekspektasi ErrSubjectChangeHandoverRequired, didapat %v", err)
		}

		assertSubjectChangeRolledBack(t, db, f)
	})

	t.Run("rollback saat guru pengganti tidak memegang mapel lama", func(t *testing.T) {
		db := newIntegrationDB(t)
		f := seedSubjectChangeFixture(t, db)
		repo := repository.NewAdminUserRepository(db)

		err := repo.ChangeTeacherSubject(f.teacher1.ID, f.newSubject.ID, []repository.SubjectHandover{
			{ClassSubjectID: f.classSubjectA.ID, ReplacementTeacherID: f.teacher3.ID},
		})
		if !errors.Is(err, repository.ErrReplacementTeacherInvalid) {
			t.Fatalf("ekspektasi ErrReplacementTeacherInvalid, didapat %v", err)
		}

		assertSubjectChangeRolledBack(t, db, f)
	})

	t.Run("pratinjau dampak dan guru pengganti", func(t *testing.T) {
		db := newIntegrationDB(t)
		f := seedSubjectChangeFixture(t, db)
		repo := repository.NewAdminUserRepository(db)

		impact, err := repo.GetTeacherSubjectChangeImpact(f.teacher1.ID)
		if err != nil {
			t.Fatalf("GetTeacherSubjectChangeImpact gagal: %v", err)
		}
		if impact.SubjectID != f.oldSubject.ID || impact.TeacherName != "Guru Satu" {
			t.Errorf("dampak mapel lama tidak sesuai: %+v", impact)
		}
		if len(impact.Classes) != 3 {
			t.Fatalf("ekspektasi 3 kelas terdampak, didapat %d", len(impact.Classes))
		}

		counts := make(map[int64]int64, len(impact.Classes))
		for _, class := range impact.Classes {
			counts[class.ClassSubjectID] = class.AssignmentCount
		}
		if counts[f.classSubjectA.ID] != 1 || counts[f.classSubjectB.ID] != 1 || counts[f.classSubjectC.ID] != 0 {
			t.Errorf("jumlah tugas per kelas tidak sesuai: %+v", counts)
		}

		replacements, err := repo.ListReplacementTeachers(f.oldSubject.ID, f.teacher1.ID)
		if err != nil {
			t.Fatalf("ListReplacementTeachers gagal: %v", err)
		}
		if len(replacements) != 1 || replacements[0].ID != f.teacher2.ID {
			t.Errorf("hanya guru 2 yang memegang mapel lama yang boleh menjadi pengganti, didapat %+v", replacements)
		}
	})
}

func TestPasswordResetRevokesSession_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	userRepo := repository.NewUserRepository(db)
	adminRepo := repository.NewAdminUserRepository(db)

	const oldHash = "hash-password-lama"
	const newHash = "hash-password-baru"
	user := model.User{
		Email:        "revoke@repo.test",
		PasswordHash: oldHash,
		Role:         "teacher",
		IsActive:     true,
	}
	mustCreate(t, db, &user)

	const secret = "secret-integration-revoke"
	oldToken, err := jwt.GenerateToken(user.ID, user.Email, user.Role, jwt.PasswordFingerprint(oldHash), secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token lama: %v", err)
	}

	if err := adminRepo.ResetUserPassword(user.ID, newHash); err != nil {
		t.Fatalf("ResetUserPassword gagal: %v", err)
	}

	isActive, storedHash, err := userRepo.GetAuthState(user.ID)
	if err != nil {
		t.Fatalf("GetAuthState gagal: %v", err)
	}
	if !isActive || storedHash != newHash {
		t.Errorf("state akun harus aktif dengan hash baru, didapat aktif=%v hash=%q", isActive, storedHash)
	}

	gin.SetMode(gin.TestMode)
	app := gin.New()
	app.Use(middleware.Authenticate(secret, userRepo.GetAuthState))
	app.GET("/protected", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	assertTokenStatus := func(t *testing.T, token string, wantStatus int, wantError string) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)

		if w.Code != wantStatus {
			t.Fatalf("ekspektasi HTTP %d, didapat %d. Body: %s", wantStatus, w.Code, w.Body.String())
		}
		if wantError == "" {
			return
		}
		var body response.Response
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("gagal membaca respons: %v", err)
		}
		if body.Error != wantError {
			t.Errorf("ekspektasi error %s, didapat %v", wantError, body.Error)
		}
	}

	assertTokenStatus(t, oldToken, http.StatusUnauthorized, "SESSION_REVOKED")

	newToken, err := jwt.GenerateToken(user.ID, user.Email, user.Role, jwt.PasswordFingerprint(newHash), secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token baru: %v", err)
	}
	assertTokenStatus(t, newToken, http.StatusOK, "")
}

func TestAdminUserRepository_CRUD_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	repo := repository.NewAdminUserRepository(db)

	classA := model.Class{Name: "Kelas CRUD A"}
	classB := model.Class{Name: "Kelas CRUD B"}
	subjectA := model.Subject{Name: "Mapel CRUD A"}
	mustCreate(t, db, &classA)
	mustCreate(t, db, &classB)
	mustCreate(t, db, &subjectA)

	t.Run("CreateUser siswa dan guru berhasil", func(t *testing.T) {
		studentUser, err := repo.CreateUser(repository.NewUserData{
			Name:               "Siswa CRUD",
			Email:              "siswa.crud@repo.test",
			PasswordHash:       "hash-siswa",
			Role:               "student",
			IsActive:           true,
			MustChangePassword: true,
			ClassID:            classA.ID,
		})
		if err != nil {
			t.Fatalf("CreateUser siswa gagal: %v", err)
		}
		if studentUser.ID == 0 || studentUser.Role != "student" {
			t.Errorf("ID siswa tidak valid: %+v", studentUser)
		}
		if studentUser.Student == nil || studentUser.Student.Name != "Siswa CRUD" {
			t.Errorf("Profil student tidak terbentuk: %+v", studentUser.Student)
		}

		teacherUser, err := repo.CreateUser(repository.NewUserData{
			Name:               "Guru CRUD",
			Email:              "guru.crud@repo.test",
			PasswordHash:       "hash-guru",
			Role:               "teacher",
			IsActive:           true,
			MustChangePassword: true,
			SubjectID:          subjectA.ID,
		})
		if err != nil {
			t.Fatalf("CreateUser guru gagal: %v", err)
		}
		if teacherUser.ID == 0 || teacherUser.Role != "teacher" {
			t.Errorf("ID guru tidak valid: %+v", teacherUser)
		}
		if teacherUser.Teacher == nil || teacherUser.Teacher.Name != "Guru CRUD" {
			t.Errorf("Profil teacher tidak terbentuk: %+v", teacherUser.Teacher)
		}

		_, err = repo.CreateUser(repository.NewUserData{
			Name:         "Siswa Dobel",
			Email:        "siswa.crud@repo.test",
			PasswordHash: "hash-siswa-2",
			Role:         "student",
			ClassID:      classA.ID,
		})
		if !errors.Is(err, repository.ErrDuplicateEmail) {
			t.Errorf("ekspektasi ErrDuplicateEmail untuk email ganda, didapat %v", err)
		}
	})

	t.Run("FindUserByID mengambil data relasi dengan benar", func(t *testing.T) {
		student, err := repo.CreateUser(repository.NewUserData{
			Name:         "Siswa Find",
			Email:        "siswa.find@repo.test",
			PasswordHash: "hash",
			Role:         "student",
			ClassID:      classA.ID,
		})
		if err != nil {
			t.Fatalf("CreateUser gagal: %v", err)
		}

		found, err := repo.FindUserByID(student.ID)
		if err != nil {
			t.Fatalf("FindUserByID gagal: %v", err)
		}
		if found.Email != student.Email || found.Student == nil || len(found.Student.ClassStudents) == 0 {
			t.Fatalf("relasi class student tidak termuat: %+v", found)
		}
		if found.Student.ClassStudents[0].Class.ID != classA.ID {
			t.Errorf("ekspektasi class ID %d, didapat %d", classA.ID, found.Student.ClassStudents[0].Class.ID)
		}

		_, err = repo.FindUserByID(999999)
		if !errors.Is(err, repository.ErrUserNotFound) {
			t.Errorf("ekspektasi ErrUserNotFound untuk ID asing, didapat %v", err)
		}
	})

	t.Run("UpdateUser mengubah data profil dan memindahkan kelas", func(t *testing.T) {
		student, err := repo.CreateUser(repository.NewUserData{
			Name:         "Siswa Pindah",
			Email:        "siswa.pindah@repo.test",
			PasswordHash: "hash",
			Role:         "student",
			ClassID:      classA.ID,
		})
		if err != nil {
			t.Fatalf("CreateUser gagal: %v", err)
		}

		updated, err := repo.UpdateUser(student.ID, repository.UpdateUserData{
			Name:    "Siswa Pindah Baru",
			Email:   "siswa.pindah.baru@repo.test",
			Role:    "student",
			ClassID: classB.ID,
		})
		if err != nil {
			t.Fatalf("UpdateUser gagal: %v", err)
		}
		if updated.Email != "siswa.pindah.baru@repo.test" || updated.Student.Name != "Siswa Pindah Baru" {
			t.Errorf("data terupdate tidak sesuai: %+v", updated)
		}

		var classStudent model.ClassStudent
		if err := db.Where("student_id = ?", student.Student.ID).First(&classStudent).Error; err != nil {
			t.Fatalf("gagal membaca ClassStudent: %v", err)
		}
		if classStudent.ClassID != classB.ID {
			t.Errorf("ekspektasi ClassID %d setelah pindah, didapat %d", classB.ID, classStudent.ClassID)
		}
	})

	t.Run("UpdateUserStatus menonaktifkan dan mengaktifkan kembali", func(t *testing.T) {
		user, err := repo.CreateUser(repository.NewUserData{
			Name:         "Siswa Status",
			Email:        "siswa.status@repo.test",
			PasswordHash: "hash",
			Role:         "student",
			IsActive:     true,
			ClassID:      classA.ID,
		})
		if err != nil {
			t.Fatalf("CreateUser gagal: %v", err)
		}

		updated, err := repo.UpdateUserStatus(user.ID, false)
		if err != nil {
			t.Fatalf("UpdateUserStatus(false) gagal: %v", err)
		}
		if updated.IsActive {
			t.Errorf("ekspektasi is_active = false")
		}

		updated, err = repo.UpdateUserStatus(user.ID, true)
		if err != nil {
			t.Fatalf("UpdateUserStatus(true) gagal: %v", err)
		}
		if !updated.IsActive {
			t.Errorf("ekspektasi is_active = true")
		}
	})

	t.Run("ListUsers dan CountUsers dengan filter dan escaping search wildcard", func(t *testing.T) {
		_, err := repo.CreateUser(repository.NewUserData{
			Name:         "User 100% Hebat",
			Email:        "user.persen@repo.test",
			PasswordHash: "hash",
			Role:         "student",
			IsActive:     true,
			ClassID:      classA.ID,
		})
		if err != nil {
			t.Fatalf("CreateUser gagal: %v", err)
		}

		persenCount, err := repo.CountUsers(repository.AdminUserFilter{
			Search: "%",
		})
		if err != nil {
			t.Fatalf("CountUsers(Search: '%%') gagal: %v", err)
		}
		if persenCount != 1 {
			t.Errorf("pencarian literal '%%' harusnya hanya menghasilkan 1 baris, didapat %d", persenCount)
		}

		teacherCount, err := repo.CountUsers(repository.AdminUserFilter{
			Role: "teacher",
		})
		if err != nil {
			t.Fatalf("CountUsers(Role: 'teacher') gagal: %v", err)
		}
		if teacherCount < 1 {
			t.Errorf("ekspektasi minimal 1 guru, didapat %d", teacherCount)
		}

		items, err := repo.ListUsers(repository.AdminUserFilter{
			Limit:  2,
			Offset: 0,
		})
		if err != nil {
			t.Fatalf("ListUsers gagal: %v", err)
		}
		if len(items) > 2 {
			t.Errorf("ekspektasi maksimal 2 item sesuai limit, didapat %d", len(items))
		}
	})
}

type subjectChangeFixture struct {
	teacher1, teacher2, teacher3 model.Teacher
	oldSubject, newSubject       model.Subject
	classSubjectA                model.ClassSubject
	classSubjectB                model.ClassSubject
	classSubjectC                model.ClassSubject
	assignmentA, assignmentB     model.Assignment
}

func seedSubjectChangeFixture(t *testing.T, db *gorm.DB) subjectChangeFixture {
	t.Helper()

	teacher1 := createTeacher(t, db, "guru1@repo.test", "Guru Satu")
	teacher2 := createTeacher(t, db, "guru2@repo.test", "Guru Dua")
	teacher3 := createTeacher(t, db, "guru3@repo.test", "Guru Tiga")

	oldSubject := model.Subject{Name: "Mapel Lama"}
	newSubject := model.Subject{Name: "Mapel Baru"}
	mustCreate(t, db, &oldSubject)
	mustCreate(t, db, &newSubject)

	mustCreate(t, db, &model.TeacherSubject{TeacherID: teacher1.ID, SubjectID: oldSubject.ID})
	mustCreate(t, db, &model.TeacherSubject{TeacherID: teacher2.ID, SubjectID: oldSubject.ID})

	classA := model.Class{Name: "Kelas A"}
	classB := model.Class{Name: "Kelas B"}
	classC := model.Class{Name: "Kelas C"}
	mustCreate(t, db, &classA)
	mustCreate(t, db, &classB)
	mustCreate(t, db, &classC)

	classSubjectA := model.ClassSubject{ClassID: classA.ID, SubjectID: oldSubject.ID, TeacherID: teacher1.ID}
	classSubjectB := model.ClassSubject{ClassID: classB.ID, SubjectID: oldSubject.ID, TeacherID: teacher1.ID}
	classSubjectC := model.ClassSubject{ClassID: classC.ID, SubjectID: oldSubject.ID, TeacherID: teacher1.ID}
	mustCreate(t, db, &classSubjectA)
	mustCreate(t, db, &classSubjectB)
	mustCreate(t, db, &classSubjectC)

	dueAt := time.Now().Add(24 * time.Hour)
	assignmentA := model.Assignment{ClassSubjectID: classSubjectA.ID, CreatedBy: teacher1.ID, Title: "Tugas A", DueAt: dueAt, Status: "draft"}
	assignmentB := model.Assignment{ClassSubjectID: classSubjectB.ID, CreatedBy: teacher1.ID, Title: "Tugas B", DueAt: dueAt, Status: "draft"}
	mustCreate(t, db, &assignmentA)
	mustCreate(t, db, &assignmentB)

	return subjectChangeFixture{
		teacher1: teacher1, teacher2: teacher2, teacher3: teacher3,
		oldSubject: oldSubject, newSubject: newSubject,
		classSubjectA: classSubjectA, classSubjectB: classSubjectB, classSubjectC: classSubjectC,
		assignmentA: assignmentA, assignmentB: assignmentB,
	}
}

func assertSubjectChangeRolledBack(t *testing.T, db *gorm.DB, f subjectChangeFixture) {
	t.Helper()

	link := findTeacherSubject(t, db, f.teacher1.ID)
	if link.SubjectID != f.oldSubject.ID {
		t.Errorf("mapel guru harus tetap %d setelah rollback, didapat %d", f.oldSubject.ID, link.SubjectID)
	}

	for _, expected := range []model.ClassSubject{f.classSubjectA, f.classSubjectB, f.classSubjectC} {
		var actual model.ClassSubject
		if err := db.First(&actual, expected.ID).Error; err != nil {
			t.Fatalf("ClassSubject %d harus tetap ada setelah rollback: %v", expected.ID, err)
		}
		if actual.TeacherID != f.teacher1.ID {
			t.Errorf("ClassSubject %d harus tetap milik guru 1 setelah rollback, didapat %d", expected.ID, actual.TeacherID)
		}
	}
}

func createTeacher(t *testing.T, db *gorm.DB, email, name string) model.Teacher {
	t.Helper()

	user := model.User{
		Email:        email,
		PasswordHash: "hash-tidak-dipakai",
		Role:         "teacher",
		IsActive:     true,
	}
	mustCreate(t, db, &user)

	teacher := model.Teacher{UserID: user.ID, Name: name}
	mustCreate(t, db, &teacher)
	return teacher
}

func findTeacherSubject(t *testing.T, db *gorm.DB, teacherID int64) model.TeacherSubject {
	t.Helper()

	var link model.TeacherSubject
	if err := db.Where("teacher_id = ?", teacherID).First(&link).Error; err != nil {
		t.Fatalf("TeacherSubject guru %d tidak ditemukan: %v", teacherID, err)
	}
	return link
}

func mustCreate(t *testing.T, db *gorm.DB, value any) {
	t.Helper()
	if err := db.Create(value).Error; err != nil {
		t.Fatalf("gagal membuat data uji %T: %v", value, err)
	}
}

func newIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()

	serverDSN := os.Getenv("TEST_MYSQL_DSN")
	if serverDSN == "" {
		t.Skip("TEST_MYSQL_DSN tidak diisi; test integrasi repository dilewati")
	}

	dsnConfig, err := driver.ParseDSN(serverDSN)
	if err != nil {
		t.Fatalf("TEST_MYSQL_DSN tidak valid: %v", err)
	}
	dsnConfig.DBName = ""

	admin, err := sql.Open("mysql", dsnConfig.FormatDSN())
	if err != nil {
		t.Fatalf("gagal membuka koneksi MySQL: %v", err)
	}
	if err := admin.Ping(); err != nil {
		admin.Close()
		t.Fatalf("MySQL tidak bisa dihubungi: %v", err)
	}

	dbName := fmt.Sprintf("learntrace_repo_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE DATABASE `" + dbName + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		admin.Close()
		t.Fatalf("gagal membuat database uji: %v", err)
	}

	host, port, err := net.SplitHostPort(dsnConfig.Addr)
	if err != nil {
		admin.Close()
		t.Fatalf("alamat MySQL pada TEST_MYSQL_DSN tidak valid: %v", err)
	}

	cfg := &appconfig.Config{
		AppEnv:     "development",
		DBHost:     host,
		DBPort:     port,
		DBUser:     dsnConfig.User,
		DBPassword: dsnConfig.Passwd,
		DBName:     dbName,
	}
	if err := database.Configure(cfg); err != nil {
		admin.Close()
		t.Fatalf("gagal menyiapkan migrasi: %v", err)
	}

	db := database.Connect(cfg)
	if err := migrateconfig.Migrator.CreateTable(); err != nil {
		t.Fatalf("gagal membuat tabel migrasi: %v", err)
	}
	for _, migration := range migrateconfig.Migrations {
		if err := migration.Up(); err != nil {
			if seeder, ok := err.(migrateinterfaces.Seeder); ok && seeder.Error() == "" {
				continue
			}
			t.Fatalf("migrasi %T gagal: %v", migration, err)
		}
	}

	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.Close()
		}
		if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + dbName + "`"); err != nil {
			t.Logf("gagal menghapus database uji %s: %v", dbName, err)
		}
		admin.Close()
	})

	return db
}
