package router_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/handler"
	"backend/internal/model"
	"backend/internal/pkg/jwt"
	"backend/internal/repository"
	"backend/internal/response"
	"backend/internal/router"
	"backend/internal/seeder"
	"backend/internal/service"
	"github.com/gin-gonic/gin"
	driver "github.com/go-sql-driver/mysql"
	migrateconfig "github.com/laijunbin/go-migrate/config"
	migrateinterfaces "github.com/laijunbin/go-migrate/pkg/interfaces"
	"gorm.io/gorm"
)

// TestAdminEndpoints_RoleGuard menguji bahwa seluruh endpoint /api/v1/admin/*
// dilindungi dengan middleware Authenticate dan RequireRoles("admin").
// Guru dan siswa wajib mendapat 403 FORBIDDEN, request tanpa token mendapat 401,
// dan token dengan password lama mendapat 401 SESSION_REVOKED.
func TestAdminEndpoints_RoleGuard(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const secret = "test-secret-key-32-bytes-long!!"
	const validHash = "$2a$10$validPasswordHashDummyVal"
	const oldHash = "$2a$10$oldPasswordHashDummyValue"

	cfg := &config.Config{
		JWTSecret:      secret,
		AllowedOrigins: "*",
	}

	// Mock checker untuk GetAuthState
	authStateChecker := func(userID int64) (bool, string, error) {
		switch userID {
		case 1: // Admin aktif
			return true, validHash, nil
		case 2: // Guru aktif
			return true, validHash, nil
		case 3: // Siswa aktif
			return true, validHash, nil
		case 4: // Akun nonaktif
			return false, validHash, nil
		default:
			return false, "", repository.ErrUserNotFound
		}
	}

	// Dummy admin service & handler yang mengembalikan respons 200 jika lolos middleware
	dummyAdminRepo := &dummyAdminUserRepo{}
	adminUserSvc := service.NewAdminUserService(dummyAdminRepo)
	adminUserHandler := handler.NewAdminUserHandler(adminUserSvc)
	dummySubjectRepo := &dummyAdminSubjectRepo{}
	adminSubjectSvc := service.NewAdminSubjectService(dummySubjectRepo)
	adminSubjectHandler := handler.NewAdminSubjectHandler(adminSubjectSvc)

	r := router.NewWithHandlers(cfg, nil, adminUserHandler, adminSubjectHandler, authStateChecker)

	adminToken, err := jwt.GenerateToken(1, "admin@test.com", "admin", jwt.PasswordFingerprint(validHash), secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat adminToken: %v", err)
	}
	teacherToken, err := jwt.GenerateToken(2, "guru@test.com", "teacher", jwt.PasswordFingerprint(validHash), secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat teacherToken: %v", err)
	}
	studentToken, err := jwt.GenerateToken(3, "siswa@test.com", "student", jwt.PasswordFingerprint(validHash), secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat studentToken: %v", err)
	}
	inactiveToken, err := jwt.GenerateToken(4, "inactive@test.com", "admin", jwt.PasswordFingerprint(validHash), secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat inactiveToken: %v", err)
	}
	revokedToken, err := jwt.GenerateToken(1, "admin@test.com", "admin", jwt.PasswordFingerprint(oldHash), secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat revokedToken: %v", err)
	}

	adminEndpoints := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/admin/users"},
		{http.MethodGet, "/api/v1/admin/user-options"},
		{http.MethodGet, "/api/v1/admin/users/1"},
		{http.MethodPost, "/api/v1/admin/users"},
		{http.MethodPut, "/api/v1/admin/users/1"},
		{http.MethodPatch, "/api/v1/admin/users/1/status"},
		{http.MethodPost, "/api/v1/admin/users/1/reset-password"},
		{http.MethodGet, "/api/v1/admin/users/1/subject-change"},
		{http.MethodPost, "/api/v1/admin/users/1/subject-change"},
		{http.MethodGet, "/api/v1/admin/subjects"},
		{http.MethodPost, "/api/v1/admin/subjects"},
		{http.MethodGet, "/api/v1/admin/subjects/1"},
		{http.MethodPut, "/api/v1/admin/subjects/1"},
		{http.MethodDelete, "/api/v1/admin/subjects/1"},
		{http.MethodGet, "/api/v1/admin/teachers/options"},
		{http.MethodGet, "/api/v1/admin/class-subjects"},
		{http.MethodPost, "/api/v1/admin/class-subjects"},
		{http.MethodDelete, "/api/v1/admin/class-subjects/1"},
	}

	for _, ep := range adminEndpoints {
		t.Run(ep.method+" "+ep.path+" tanpa token ditolak 401", func(t *testing.T) {
			req, _ := http.NewRequest(ep.method, ep.path, strings.NewReader(`{}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("ekspektasi 401, didapat %d", w.Code)
			}
			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != "MISSING_TOKEN" {
				t.Errorf("ekspektasi error MISSING_TOKEN, didapat %s", resp.Error)
			}
		})

		t.Run(ep.method+" "+ep.path+" role teacher ditolak 403 FORBIDDEN", func(t *testing.T) {
			req, _ := http.NewRequest(ep.method, ep.path, strings.NewReader(`{}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+teacherToken)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusForbidden {
				t.Fatalf("ekspektasi 403, didapat %d. Body: %s", w.Code, w.Body.String())
			}
			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != "FORBIDDEN" {
				t.Errorf("ekspektasi error FORBIDDEN, didapat %s", resp.Error)
			}
		})

		t.Run(ep.method+" "+ep.path+" role student ditolak 403 FORBIDDEN", func(t *testing.T) {
			req, _ := http.NewRequest(ep.method, ep.path, strings.NewReader(`{}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+studentToken)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusForbidden {
				t.Fatalf("ekspektasi 403, didapat %d. Body: %s", w.Code, w.Body.String())
			}
			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != "FORBIDDEN" {
				t.Errorf("ekspektasi error FORBIDDEN, didapat %s", resp.Error)
			}
		})

		t.Run(ep.method+" "+ep.path+" akun nonaktif ditolak 403 ACCOUNT_INACTIVE", func(t *testing.T) {
			req, _ := http.NewRequest(ep.method, ep.path, strings.NewReader(`{}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+inactiveToken)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusForbidden {
				t.Fatalf("ekspektasi 403, didapat %d", w.Code)
			}
			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != "ACCOUNT_INACTIVE" {
				t.Errorf("ekspektasi error ACCOUNT_INACTIVE, didapat %s", resp.Error)
			}
		})

		t.Run(ep.method+" "+ep.path+" token basi ditolak 401 SESSION_REVOKED", func(t *testing.T) {
			req, _ := http.NewRequest(ep.method, ep.path, strings.NewReader(`{}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+revokedToken)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("ekspektasi 401, didapat %d", w.Code)
			}
			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != "SESSION_REVOKED" {
				t.Errorf("ekspektasi error SESSION_REVOKED, didapat %s", resp.Error)
			}
		})
	}

	t.Run("GET /api/v1/admin/users dengan adminToken lolos middleware", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("ekspektasi 200 untuk admin, didapat %d. Body: %s", w.Code, w.Body.String())
		}
	})
}

// TestEndToEnd_AdminCreateUser_Login_ChangePassword_Flow menguji alur nyata:
// 1. Admin login mendapatkan token
// 2. Admin membuat akun siswa baru
// 3. Siswa baru login memakai password awal (must_change_password = true)
// 4. Siswa mengakses profil berhasil
// 5. Siswa mencoba akses admin ditolak 403 FORBIDDEN
// 6. Siswa ganti password berhasil (must_change_password = false)
// 7. Token lama siswa langsung ditolak 401 SESSION_REVOKED
// 8. Siswa login lagi memakai password baru
// 9. Token baru siswa aktif dan dapat dipakai
func TestEndToEnd_AdminCreateUser_Login_ChangePassword_Flow(t *testing.T) {
	db := setupRouterIntegrationDB(t)
	if err := seeder.Run(db); err != nil {
		t.Fatalf("seeder gagal: %v", err)
	}

	cfg := &config.Config{
		JWTSecret:      "e2e-integration-secret-32-bytes!!",
		AllowedOrigins: "*",
	}

	r := router.New(cfg, db)

	// Step 1: Admin login
	adminLoginBody := `{"email":"admin@learntrace.test","password":"Admin123!"}`
	req1, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(adminLoginBody))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("login admin gagal: status %d, body: %s", w1.Code, w1.Body.String())
	}
	var loginResp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w1.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("gagal parse respons login: %v", err)
	}
	adminToken := loginResp.Data.Token
	if adminToken == "" {
		t.Fatal("adminToken kosong")
	}

	// Step 2: Admin buat akun siswa baru
	createStudentBody := `{
		"name": "Budi Siswa E2E",
		"email": "budi.e2e@learntrace.test",
		"password": "PasswordAwal123",
		"role": "student",
		"class_id": 1
	}`
	req2, _ := http.NewRequest(http.MethodPost, "/api/v1/admin/users", strings.NewReader(createStudentBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+adminToken)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusCreated {
		t.Fatalf("admin buat siswa gagal: status %d, body: %s", w2.Code, w2.Body.String())
	}

	// Step 3: Siswa baru login memakai password awal
	studentLoginBody := `{"email":"budi.e2e@learntrace.test","password":"PasswordAwal123"}`
	req3, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(studentLoginBody))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("siswa baru login gagal: status %d, body: %s", w3.Code, w3.Body.String())
	}
	var studentLoginResp struct {
		Data struct {
			Token              string `json:"token"`
			MustChangePassword bool   `json:"must_change_password"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w3.Body.Bytes(), &studentLoginResp); err != nil {
		t.Fatalf("gagal parse respons login siswa: %v", err)
	}
	studentTokenOld := studentLoginResp.Data.Token
	if !studentLoginResp.Data.MustChangePassword {
		t.Errorf("siswa baru harus memiliki must_change_password = true")
	}

	// Step 4: Siswa mengakses GET /api/v1/auth/me berhasil
	req4, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req4.Header.Set("Authorization", "Bearer "+studentTokenOld)
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != http.StatusOK {
		t.Fatalf("siswa buka auth me gagal: status %d, body: %s", w4.Code, w4.Body.String())
	}

	// Step 5: Siswa mencoba mengakses endpoint admin ditolak 403 FORBIDDEN
	req5, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	req5.Header.Set("Authorization", "Bearer "+studentTokenOld)
	w5 := httptest.NewRecorder()
	r.ServeHTTP(w5, req5)
	if w5.Code != http.StatusForbidden {
		t.Fatalf("siswa harus ditolak 403 saat akses admin, didapat %d", w5.Code)
	}
	var resp5 response.Response
	_ = json.Unmarshal(w5.Body.Bytes(), &resp5)
	if resp5.Error != "FORBIDDEN" {
		t.Errorf("ekspektasi FORBIDDEN, didapat %s", resp5.Error)
	}

	// Step 6: Siswa mengganti password
	changePasswordBody := `{
		"old_password": "PasswordAwal123",
		"new_password": "PasswordBaru456!",
		"new_password_confirmation": "PasswordBaru456!"
	}`
	req6, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/change-password", strings.NewReader(changePasswordBody))
	req6.Header.Set("Content-Type", "application/json")
	req6.Header.Set("Authorization", "Bearer "+studentTokenOld)
	w6 := httptest.NewRecorder()
	r.ServeHTTP(w6, req6)
	if w6.Code != http.StatusOK {
		t.Fatalf("ganti password gagal: status %d, body: %s", w6.Code, w6.Body.String())
	}

	// Step 7: Token lama siswa seketika ditolak 401 SESSION_REVOKED
	req7, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req7.Header.Set("Authorization", "Bearer "+studentTokenOld)
	w7 := httptest.NewRecorder()
	r.ServeHTTP(w7, req7)
	if w7.Code != http.StatusUnauthorized {
		t.Fatalf("token lama harus ditolak 401, didapat %d. Body: %s", w7.Code, w7.Body.String())
	}
	var resp7 response.Response
	_ = json.Unmarshal(w7.Body.Bytes(), &resp7)
	if resp7.Error != "SESSION_REVOKED" {
		t.Errorf("ekspektasi SESSION_REVOKED, didapat %s", resp7.Error)
	}

	// Step 8: Siswa login kembali memakai password baru
	studentLoginNewBody := `{"email":"budi.e2e@learntrace.test","password":"PasswordBaru456!"}`
	req8, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(studentLoginNewBody))
	req8.Header.Set("Content-Type", "application/json")
	w8 := httptest.NewRecorder()
	r.ServeHTTP(w8, req8)
	if w8.Code != http.StatusOK {
		t.Fatalf("siswa login dengan password baru gagal: status %d, body: %s", w8.Code, w8.Body.String())
	}
	var studentLoginNewResp struct {
		Data struct {
			Token              string `json:"token"`
			MustChangePassword bool   `json:"must_change_password"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w8.Body.Bytes(), &studentLoginNewResp)
	if studentLoginNewResp.Data.MustChangePassword {
		t.Errorf("setelah ganti password, must_change_password harus false")
	}

	// Step 9: Token baru dapat membuka GET /api/v1/auth/me
	req9, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req9.Header.Set("Authorization", "Bearer "+studentLoginNewResp.Data.Token)
	w9 := httptest.NewRecorder()
	r.ServeHTTP(w9, req9)
	if w9.Code != http.StatusOK {
		t.Fatalf("token baru gagal buka auth me: status %d, body: %s", w9.Code, w9.Body.String())
	}
}

type dummyAdminUserRepo struct{}

func (d *dummyAdminUserRepo) ListClasses() ([]model.Class, error)     { return nil, nil }
func (d *dummyAdminUserRepo) ListSubjects() ([]model.Subject, error)   { return nil, nil }
func (d *dummyAdminUserRepo) ListUsers(f repository.AdminUserFilter) ([]model.User, error) {
	return []model.User{}, nil
}
func (d *dummyAdminUserRepo) CountUsers(f repository.AdminUserFilter) (int64, error) {
	return 0, nil
}
func (d *dummyAdminUserRepo) FindUserByID(id int64) (*model.User, error) {
	return nil, repository.ErrUserNotFound
}
func (d *dummyAdminUserRepo) EmailExists(email string) (bool, error) { return false, nil }
func (d *dummyAdminUserRepo) EmailExistsExcept(email string, excludeUserID int64) (bool, error) {
	return false, nil
}
func (d *dummyAdminUserRepo) ClassExists(id int64) (bool, error)   { return true, nil }
func (d *dummyAdminUserRepo) SubjectExists(id int64) (bool, error) { return true, nil }
func (d *dummyAdminUserRepo) CreateUser(data repository.NewUserData) (*model.User, error) {
	return nil, nil
}
func (d *dummyAdminUserRepo) UpdateUser(id int64, data repository.UpdateUserData) (*model.User, error) {
	return nil, nil
}
func (d *dummyAdminUserRepo) UpdateUserStatus(id int64, isActive bool) (*model.User, error) {
	return nil, nil
}
func (d *dummyAdminUserRepo) ResetUserPassword(id int64, passwordHash string) error {
	return nil
}
func (d *dummyAdminUserRepo) GetTeacherSubjectChangeImpact(teacherID int64) (*repository.TeacherSubjectChangeImpact, error) {
	return nil, repository.ErrTeacherSubjectNotFound
}
func (d *dummyAdminUserRepo) ListReplacementTeachers(subjectID, excludeTeacherID int64) ([]model.Teacher, error) {
	return nil, nil
}
func (d *dummyAdminUserRepo) ChangeTeacherSubject(teacherID, subjectID int64, handovers []repository.SubjectHandover) error {
	return nil
}

type dummyAdminSubjectRepo struct{}

func (d *dummyAdminSubjectRepo) ListSubjects(filter repository.SubjectFilter) ([]repository.SubjectItem, int64, error) {
	return []repository.SubjectItem{}, 0, nil
}
func (d *dummyAdminSubjectRepo) GetSubjectByID(id int64) (*repository.SubjectDetail, error) {
	return &repository.SubjectDetail{ID: id, Name: "Subject", Teachers: []repository.SubjectTeacherItem{}}, nil
}
func (d *dummyAdminSubjectRepo) FindSubjectByName(name string) (*model.Subject, error) {
	return nil, nil
}
func (d *dummyAdminSubjectRepo) CreateSubject(name string) (*repository.SubjectItem, error) {
	return &repository.SubjectItem{ID: 1, Name: name}, nil
}
func (d *dummyAdminSubjectRepo) UpdateSubject(id int64, name string) (*repository.SubjectItem, error) {
	return &repository.SubjectItem{ID: id, Name: name}, nil
}
func (d *dummyAdminSubjectRepo) DeleteSubject(id int64) error {
	return nil
}
func (d *dummyAdminSubjectRepo) ListTeacherOptions() ([]repository.TeacherOptionItem, error) {
	return []repository.TeacherOptionItem{}, nil
}
func (d *dummyAdminSubjectRepo) ListClassSubjects(filter repository.ClassSubjectFilter) ([]repository.ClassSubjectItem, int64, error) {
	return []repository.ClassSubjectItem{}, 0, nil
}
func (d *dummyAdminSubjectRepo) CreateClassSubject(classID, subjectID, teacherID int64) (*repository.ClassSubjectItem, error) {
	return &repository.ClassSubjectItem{ID: 1, ClassID: classID, SubjectID: subjectID, TeacherID: teacherID}, nil
}
func (d *dummyAdminSubjectRepo) DeleteClassSubject(id int64) error {
	return nil
}

func setupRouterIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()

	serverDSN := os.Getenv("TEST_MYSQL_DSN")
	if serverDSN == "" {
		t.Skip("TEST_MYSQL_DSN tidak diisi; test integrasi router dilewati")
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

	dbName := fmt.Sprintf("learntrace_router_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE DATABASE `" + dbName + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		admin.Close()
		t.Fatalf("gagal membuat database uji: %v", err)
	}

	host, port, err := net.SplitHostPort(dsnConfig.Addr)
	if err != nil {
		admin.Close()
		t.Fatalf("alamat MySQL pada TEST_MYSQL_DSN tidak valid: %v", err)
	}

	cfg := &config.Config{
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
			if s, ok := err.(migrateinterfaces.Seeder); ok && s.Error() == "" {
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
