package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/model"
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

func (m *mockUserRepoForHandler) FindAll(filters repository.UserFilters) ([]model.User, int64, error) {
	var list []model.User
	for _, u := range m.users {
		list = append(list, *u)
	}
	return list, int64(len(list)), nil
}

func (m *mockUserRepoForHandler) FindByID(id int64) (*model.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, repository.ErrUserNotFound
}

func (m *mockUserRepoForHandler) Update(user *model.User) error {
	m.users[user.Email] = user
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

	return router.NewWithHandler(cfg, authHandler, nil, nil, nil), mockRepo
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
