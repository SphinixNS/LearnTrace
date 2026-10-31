package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/model"
	"backend/internal/pkg/jwt"
	"backend/internal/repository"
	"backend/internal/response"
	"backend/internal/router"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepoForHandler struct {
	users map[string]*model.User
}

func (m *mockUserRepoForHandler) FindByEmail(email string) (*model.User, error) {
	if u, exists := m.users[email]; exists {
		return u, nil
	}
	return nil, repository.ErrUserNotFound
}

func (m *mockUserRepoForHandler) FindByID(id int64) (*model.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, repository.ErrUserNotFound
}

func (m *mockUserRepoForHandler) GetAuthState(id int64) (bool, string, error) {
	user, err := m.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return false, "", nil
		}
		return false, "", err
	}
	return user.IsActive, user.PasswordHash, nil
}

func (m *mockUserRepoForHandler) UpdatePasswordHash(id int64, passwordHash string) error {
	user, err := m.FindByID(id)
	if err != nil {
		return err
	}
	user.PasswordHash = passwordHash
	user.MustChangePassword = false
	return nil
}

func setupAuthHandlerTest() (*gin.Engine, *mockUserRepoForHandler) {
	gin.SetMode(gin.TestMode)
	mockRepo := &mockUserRepoForHandler{
		users: make(map[string]*model.User),
	}

	cfg := &config.Config{
		JWTSecret:      "test-secret-handler-jwt",
		AllowedOrigins: "*",
	}

	authService := service.NewAuthService(mockRepo, cfg.JWTSecret, 1*time.Hour)
	authHandler := handler.NewAuthHandler(authService)

	return router.NewWithHandler(cfg, authHandler), mockRepo
}

func hashPassword(t *testing.T, pass string) string {
	b, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Gagal hash password: %v", err)
	}
	return string(b)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	r, repo := setupAuthHandlerTest()
	pass := "Guru123!"

	repo.users["guru@learntrace.test"] = &model.User{
		ID:                 2,
		Email:              "guru@learntrace.test",
		PasswordHash:       hashPassword(t, pass),
		Role:               "teacher",
		IsActive:           true,
		MustChangePassword: true,
		Teacher:            &model.Teacher{Name: "Budi Santoso"},
	}

	body, _ := json.Marshal(service.LoginRequest{
		Email:    "guru@learntrace.test",
		Password: pass,
	})

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                  `json:"success"`
		Message string                `json:"message"`
		Data    service.LoginResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	if !resp.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if resp.Data.Token == "" {
		t.Errorf("Token tidak boleh kosong")
	}
	if !resp.Data.MustChangePassword {
		t.Errorf("Ekspektasi must_change_password=true")
	}
	if resp.Data.User.Email != "guru@learntrace.test" || resp.Data.User.Role != "teacher" {
		t.Errorf("Data user tidak sesuai: %+v", resp.Data.User)
	}
}

func TestAuthHandler_Login_WrongPassword(t *testing.T) {
	r, repo := setupAuthHandlerTest()
	repo.users["admin@learntrace.test"] = &model.User{
		ID:           1,
		Email:        "admin@learntrace.test",
		PasswordHash: hashPassword(t, "Benar123!"),
		Role:         "admin",
		IsActive:     true,
	}

	body, _ := json.Marshal(service.LoginRequest{
		Email:    "admin@learntrace.test",
		Password: "Salah123!",
	})

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Ekspektasi HTTP 401 Unauthorized, didapat %d", w.Code)
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Success {
		t.Errorf("Ekspektasi success=false")
	}
	if resp.Message != "Email atau password salah" {
		t.Errorf("Pesan error harus generik, didapat: %s", resp.Message)
	}
}

func TestAuthHandler_Login_InactiveAccount(t *testing.T) {
	r, repo := setupAuthHandlerTest()
	pass := "Siswa123!"
	repo.users["siswa@learntrace.test"] = &model.User{
		ID:           3,
		Email:        "siswa@learntrace.test",
		PasswordHash: hashPassword(t, pass),
		Role:         "student",
		IsActive:     false,
	}

	body, _ := json.Marshal(service.LoginRequest{
		Email:    "siswa@learntrace.test",
		Password: pass,
	})

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("Ekspektasi HTTP 403 Forbidden untuk akun nonaktif, didapat %d", w.Code)
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Success {
		t.Errorf("Ekspektasi success=false")
	}
	if resp.Error != "ACCOUNT_INACTIVE" {
		t.Errorf("Ekspektasi error code ACCOUNT_INACTIVE, didapat %v", resp.Error)
	}
}

func handlerToken(t *testing.T, userID int64, email, role string) string {
	t.Helper()
	token, err := jwt.GenerateToken(userID, email, role, "test-session", "test-secret-handler-jwt", time.Hour)
	if err != nil {
		t.Fatalf("Gagal membuat token: %v", err)
	}
	return token
}

func TestAuthHandler_Me_Success(t *testing.T) {
	r, repo := setupAuthHandlerTest()
	repo.users["guru@learntrace.test"] = &model.User{
		ID:       2,
		Email:    "guru@learntrace.test",
		Role:     "teacher",
		IsActive: true,
		Teacher: &model.Teacher{
			Name: "Budi Santoso",
			TeacherSubjects: []model.TeacherSubject{{
				SubjectID: 5,
				Subject:   model.Subject{ID: 5, Name: "Pemrograman Dasar"},
			}},
			ClassSubjects: []model.ClassSubject{{
				ClassID: 7,
				Class:   model.Class{ID: 7, Name: "Kelas A"},
			}},
		},
	}

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+handlerToken(t, 2, "guru@learntrace.test", "teacher"))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool               `json:"success"`
		Data    service.MeResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}
	if !resp.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if resp.Data.Name != "Budi Santoso" || resp.Data.SubjectName == nil || *resp.Data.SubjectName != "Pemrograman Dasar" {
		t.Errorf("Data guru tidak sesuai: %+v", resp.Data)
	}
	if len(resp.Data.Classes) != 1 || resp.Data.Classes[0].Name != "Kelas A" {
		t.Errorf("Daftar kelas guru tidak sesuai: %+v", resp.Data.Classes)
	}
	if bytes.Contains(w.Body.Bytes(), []byte("password_hash")) {
		t.Error("Respons tidak boleh memuat password_hash")
	}
}

func TestAuthHandler_Me_UnauthenticatedAndInactive(t *testing.T) {
	r, repo := setupAuthHandlerTest()

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Ekspektasi HTTP 401 tanpa token, didapat %d", w.Code)
	}

	repo.users["nonaktif@learntrace.test"] = &model.User{
		ID:       4,
		Email:    "nonaktif@learntrace.test",
		Role:     "student",
		IsActive: false,
	}
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+handlerToken(t, 4, "nonaktif@learntrace.test", "student"))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("Ekspektasi HTTP 403 untuk akun nonaktif, didapat %d. Body: %s", w.Code, w.Body.String())
	}
	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "ACCOUNT_INACTIVE" {
		t.Errorf("Ekspektasi error ACCOUNT_INACTIVE, didapat %v", resp.Error)
	}
}

func TestAuthHandler_ChangePassword_Success(t *testing.T) {
	r, repo := setupAuthHandlerTest()
	repo.users["siswa@learntrace.test"] = &model.User{
		ID:                 3,
		Email:              "siswa@learntrace.test",
		PasswordHash:       hashPassword(t, "Siswa123!"),
		Role:               "student",
		IsActive:           true,
		MustChangePassword: true,
	}

	body, _ := json.Marshal(service.ChangePasswordRequest{
		OldPassword:             "Siswa123!",
		NewPassword:             "SiswaBaru123!",
		NewPasswordConfirmation: "SiswaBaru123!",
	})
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/change-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+handlerToken(t, 3, "siswa@learntrace.test", "student"))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	user, _ := repo.FindByID(3)
	if user.MustChangePassword {
		t.Error("must_change_password harus menjadi false")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("SiswaBaru123!")) != nil {
		t.Error("Password baru harus tersimpan sebagai hash yang cocok")
	}
}

func TestAuthHandler_ChangePassword_Errors(t *testing.T) {
	r, repo := setupAuthHandlerTest()
	repo.users["siswa@learntrace.test"] = &model.User{
		ID:           3,
		Email:        "siswa@learntrace.test",
		PasswordHash: hashPassword(t, "Siswa123!"),
		Role:         "student",
		IsActive:     true,
	}
	token := handlerToken(t, 3, "siswa@learntrace.test", "student")

	tests := []struct {
		name       string
		body       service.ChangePasswordRequest
		wantStatus int
		wantError  string
	}{
		{
			name: "password lama salah",
			body: service.ChangePasswordRequest{
				OldPassword:             "Salah123!",
				NewPassword:             "SiswaBaru123!",
				NewPasswordConfirmation: "SiswaBaru123!",
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "INVALID_OLD_PASSWORD",
		},
		{
			name: "password baru terlalu pendek",
			body: service.ChangePasswordRequest{
				OldPassword:             "Siswa123!",
				NewPassword:             "Pendek",
				NewPasswordConfirmation: "Pendek",
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "PASSWORD_TOO_SHORT",
		},
		{
			name: "password baru terlalu panjang",
			body: service.ChangePasswordRequest{
				OldPassword:             "Siswa123!",
				NewPassword:             string(make([]byte, 73)),
				NewPasswordConfirmation: string(make([]byte, 73)),
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "PASSWORD_TOO_LONG",
		},
		{
			name: "konfirmasi tidak sama",
			body: service.ChangePasswordRequest{
				OldPassword:             "Siswa123!",
				NewPassword:             "SiswaBaru123!",
				NewPasswordConfirmation: "SiswaBeda123!",
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "PASSWORD_MISMATCH",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/change-password", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d. Body: %s", tt.wantStatus, w.Code, w.Body.String())
			}
			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != tt.wantError {
				t.Errorf("Ekspektasi error %s, didapat %v", tt.wantError, resp.Error)
			}
		})
	}
}

func TestAuthHandler_Login_ValidationErrors(t *testing.T) {
	r, _ := setupAuthHandlerTest()

	// Body kosong / bukan JSON valid
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader([]byte("{invalid-json}")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Ekspektasi HTTP 400 Bad Request, didapat %d", w.Code)
	}
}
