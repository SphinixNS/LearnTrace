package service_test

import (
	"errors"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/pkg/jwt"
	"backend/internal/repository"
	"backend/internal/service"

	"golang.org/x/crypto/bcrypt"
)

// mockUserRepository adalah mock untuk pengujian service autentikasi tanpa database nyata.
type mockUserRepository struct {
	users map[string]*model.User
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users: make(map[string]*model.User),
	}
}

func (m *mockUserRepository) FindByEmail(email string) (*model.User, error) {
	user, exists := m.users[email]
	if !exists {
		return nil, repository.ErrUserNotFound
	}
	return user, nil
}

func (m *mockUserRepository) FindAll(filters repository.UserFilters) ([]model.User, int64, error) {
	var list []model.User
	for _, u := range m.users {
		list = append(list, *u)
	}
	return list, int64(len(list)), nil
}

func (m *mockUserRepository) FindByID(id int64) (*model.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, repository.ErrUserNotFound
}

func (m *mockUserRepository) Update(user *model.User) error {
	m.users[user.Email] = user
	return nil
}

func hashPassword(t *testing.T, password string) string {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Gagal hash password: %v", err)
	}
	return string(bytes)
}

func TestAuthService_Login_Success(t *testing.T) {
	mockRepo := newMockUserRepository()
	rawPassword := "Password123!"
	hashed := hashPassword(t, rawPassword)

	mockRepo.users["admin@test.com"] = &model.User{
		ID:                 1,
		Email:              "admin@test.com",
		PasswordHash:       hashed,
		Role:               "admin",
		IsActive:           true,
		MustChangePassword: true,
		Admin:              &model.Admin{Name: "Super Admin"},
	}

	secretKey := "test-secret-key-auth-service"
	authService := service.NewAuthService(mockRepo, secretKey, 1*time.Hour)

	resp, err := authService.Login(service.LoginRequest{
		Email:    "admin@test.com",
		Password: rawPassword,
	})

	if err != nil {
		t.Fatalf("Login harusnya berhasil, tetapi mendapat error: %v", err)
	}

	if resp.Token == "" {
		t.Fatal("Token tidak boleh kosong")
	}

	// Validasi token yang dihasilkan
	claims, err := jwt.ValidateToken(resp.Token, secretKey)
	if err != nil {
		t.Fatalf("Token tidak valid: %v", err)
	}
	if claims.UserID != 1 || claims.Email != "admin@test.com" || claims.Role != "admin" {
		t.Errorf("Isi claims tidak sesuai: %+v", claims)
	}

	// Validasi flag MustChangePassword
	if !resp.MustChangePassword {
		t.Errorf("Ekspektasi MustChangePassword bernilai true")
	}

	// Validasi data user
	if resp.User.Name != "Super Admin" {
		t.Errorf("Ekspektasi nama 'Super Admin', didapat '%s'", resp.User.Name)
	}
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	mockRepo := newMockUserRepository()
	mockRepo.users["guru@test.com"] = &model.User{
		ID:           2,
		Email:        "guru@test.com",
		PasswordHash: hashPassword(t, "PasswordBenar123!"),
		Role:         "teacher",
		IsActive:     true,
	}

	authService := service.NewAuthService(mockRepo, "secret", 1*time.Hour)

	_, err := authService.Login(service.LoginRequest{
		Email:    "guru@test.com",
		Password: "PasswordSalah999!",
	})

	if err == nil {
		t.Fatal("Seharusnya login ditolak jika password salah")
	}
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("Ekspektasi ErrInvalidCredentials, didapat %v", err)
	}
}

func TestAuthService_Login_EmailNotFound(t *testing.T) {
	mockRepo := newMockUserRepository()
	authService := service.NewAuthService(mockRepo, "secret", 1*time.Hour)

	_, err := authService.Login(service.LoginRequest{
		Email:    "tidakada@test.com",
		Password: "password",
	})

	if err == nil {
		t.Fatal("Seharusnya login ditolak jika email tidak terdaftar")
	}
	// Pesan harus generik untuk keamanan (tidak membocorkan apakah email terdaftar atau tidak)
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("Ekspektasi ErrInvalidCredentials, didapat %v", err)
	}
}

func TestAuthService_Login_InactiveAccount(t *testing.T) {
	mockRepo := newMockUserRepository()
	rawPassword := "Password123!"

	mockRepo.users["siswa@test.com"] = &model.User{
		ID:           3,
		Email:        "siswa@test.com",
		PasswordHash: hashPassword(t, rawPassword),
		Role:         "student",
		IsActive:     false, // Akun nonaktif
	}

	authService := service.NewAuthService(mockRepo, "secret", 1*time.Hour)

	_, err := authService.Login(service.LoginRequest{
		Email:    "siswa@test.com",
		Password: rawPassword,
	})

	if err == nil {
		t.Fatal("Seharusnya akun nonaktif tidak bisa login")
	}
	if !errors.Is(err, service.ErrAccountInactive) {
		t.Errorf("Ekspektasi ErrAccountInactive, didapat %v", err)
	}
}
