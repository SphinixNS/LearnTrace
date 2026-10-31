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

func (m *mockUserRepository) FindByID(id int64) (*model.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, repository.ErrUserNotFound
}

func (m *mockUserRepository) GetAuthState(id int64) (bool, string, error) {
	user, err := m.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return false, "", nil
		}
		return false, "", err
	}
	return user.IsActive, user.PasswordHash, nil
}

func (m *mockUserRepository) UpdatePasswordHash(id int64, passwordHash string) error {
	user, err := m.FindByID(id)
	if err != nil {
		return err
	}
	user.PasswordHash = passwordHash
	user.MustChangePassword = false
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
	if claims.SessionKey != jwt.PasswordFingerprint(hashed) {
		t.Errorf("SessionKey token harus memakai sidik jari password saat login")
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

func TestAuthService_Me_StudentAndTeacher(t *testing.T) {
	mockRepo := newMockUserRepository()
	classA := model.Class{ID: 7, Name: "Kelas A"}
	classB := model.Class{ID: 8, Name: "Kelas B"}

	mockRepo.users["siswa@test.com"] = &model.User{
		ID:       3,
		Email:    "siswa@test.com",
		Role:     "student",
		IsActive: true,
		Student: &model.Student{
			Name:          "Andi Pratama",
			ClassStudents: []model.ClassStudent{{ClassID: classA.ID, Class: classA}},
		},
	}
	mockRepo.users["guru@test.com"] = &model.User{
		ID:       2,
		Email:    "guru@test.com",
		Role:     "teacher",
		IsActive: true,
		Teacher: &model.Teacher{
			Name: "Budi Santoso",
			TeacherSubjects: []model.TeacherSubject{{
				SubjectID: 5,
				Subject:   model.Subject{ID: 5, Name: "Pemrograman Dasar"},
			}},
			// Sengaja tidak urut nama untuk memastikan hasil diurutkan service.
			ClassSubjects: []model.ClassSubject{
				{ClassID: classB.ID, Class: classB},
				{ClassID: classA.ID, Class: classA},
			},
		},
	}

	svc := service.NewAuthService(mockRepo, "secret", 1*time.Hour)

	student, err := svc.Me(3)
	if err != nil {
		t.Fatalf("Me siswa gagal: %v", err)
	}
	if student.Name != "Andi Pratama" || student.Role != "student" {
		t.Errorf("Data siswa tidak sesuai: %+v", student)
	}
	if student.ClassID == nil || *student.ClassID != 7 || student.ClassName == nil || *student.ClassName != "Kelas A" {
		t.Errorf("Kelas siswa tidak sesuai: %+v", student)
	}
	if student.SubjectID != nil || len(student.Classes) != 0 {
		t.Errorf("Siswa tidak boleh punya mapel/daftar kelas guru: %+v", student)
	}

	teacher, err := svc.Me(2)
	if err != nil {
		t.Fatalf("Me guru gagal: %v", err)
	}
	if teacher.SubjectID == nil || *teacher.SubjectID != 5 || teacher.SubjectName == nil || *teacher.SubjectName != "Pemrograman Dasar" {
		t.Errorf("Mapel guru tidak sesuai: %+v", teacher)
	}
	if len(teacher.Classes) != 2 || teacher.Classes[0].Name != "Kelas A" || teacher.Classes[1].Name != "Kelas B" {
		t.Errorf("Daftar kelas guru harus urut nama: %+v", teacher.Classes)
	}
	if teacher.ClassID != nil {
		t.Errorf("Guru tidak boleh punya class_id: %+v", teacher)
	}
}

func TestAuthService_Me_InactiveAndMissingUser(t *testing.T) {
	mockRepo := newMockUserRepository()
	mockRepo.users["nonaktif@test.com"] = &model.User{
		ID:       4,
		Email:    "nonaktif@test.com",
		Role:     "student",
		IsActive: false,
	}
	svc := service.NewAuthService(mockRepo, "secret", 1*time.Hour)

	if _, err := svc.Me(4); !errors.Is(err, service.ErrAccountInactive) {
		t.Errorf("Ekspektasi ErrAccountInactive, didapat %v", err)
	}
	if _, err := svc.Me(99); !errors.Is(err, service.ErrUnauthenticated) {
		t.Errorf("Ekspektasi ErrUnauthenticated, didapat %v", err)
	}
}

func TestAuthService_ChangePassword_Success(t *testing.T) {
	mockRepo := newMockUserRepository()
	mockRepo.users["guru@test.com"] = &model.User{
		ID:                 2,
		Email:              "guru@test.com",
		PasswordHash:       hashPassword(t, "PasswordLama123!"),
		Role:               "teacher",
		IsActive:           true,
		MustChangePassword: true,
	}
	svc := service.NewAuthService(mockRepo, "secret", 1*time.Hour)

	result, err := svc.ChangePassword(2, service.ChangePasswordRequest{
		OldPassword:             "PasswordLama123!",
		NewPassword:             "PasswordBaru123!",
		NewPasswordConfirmation: "PasswordBaru123!",
	})
	if err != nil {
		t.Fatalf("ChangePassword harus berhasil: %v", err)
	}
	if result.MustChangePassword {
		t.Error("must_change_password harus menjadi false")
	}

	user, _ := mockRepo.FindByID(2)
	if user.MustChangePassword {
		t.Error("flag must_change_password di database harus false")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("PasswordBaru123!")) != nil {
		t.Error("password baru harus tersimpan sebagai hash yang cocok")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("PasswordLama123!")) == nil {
		t.Error("password lama seharusnya tidak berlaku lagi")
	}

	if _, err := svc.Login(service.LoginRequest{Email: "guru@test.com", Password: "PasswordBaru123!"}); err != nil {
		t.Errorf("Login dengan password baru harus berhasil: %v", err)
	}
	if _, err := svc.Login(service.LoginRequest{Email: "guru@test.com", Password: "PasswordLama123!"}); !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("Login dengan password lama harus gagal, didapat %v", err)
	}
}

func TestAuthService_ChangePassword_Errors(t *testing.T) {
	newRepo := func() *mockUserRepository {
		repo := newMockUserRepository()
		repo.users["guru@test.com"] = &model.User{
			ID:           2,
			Email:        "guru@test.com",
			PasswordHash: hashPassword(t, "PasswordLama123!"),
			Role:         "teacher",
			IsActive:     true,
		}
		return repo
	}

	tests := []struct {
		name string
		req  service.ChangePasswordRequest
		want error
	}{
		{
			name: "password lama salah",
			req: service.ChangePasswordRequest{
				OldPassword:             "Salah123!",
				NewPassword:             "PasswordBaru123!",
				NewPasswordConfirmation: "PasswordBaru123!",
			},
			want: service.ErrInvalidOldPassword,
		},
		{
			name: "password baru terlalu pendek",
			req: service.ChangePasswordRequest{
				OldPassword:             "PasswordLama123!",
				NewPassword:             "Pendek",
				NewPasswordConfirmation: "Pendek",
			},
			want: service.ErrPasswordTooShort,
		},
		{
			name: "password baru terlalu panjang",
			req: service.ChangePasswordRequest{
				OldPassword:             "PasswordLama123!",
				NewPassword:             string(make([]byte, 73)),
				NewPasswordConfirmation: string(make([]byte, 73)),
			},
			want: service.ErrPasswordTooLong,
		},
		{
			name: "konfirmasi tidak sama",
			req: service.ChangePasswordRequest{
				OldPassword:             "PasswordLama123!",
				NewPassword:             "PasswordBaru123!",
				NewPasswordConfirmation: "PasswordBeda123!",
			},
			want: service.ErrPasswordMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewAuthService(newRepo(), "secret", 1*time.Hour)
			if _, err := svc.ChangePassword(2, tt.req); !errors.Is(err, tt.want) {
				t.Errorf("Ekspektasi %v, didapat %v", tt.want, err)
			}
		})
	}

	repo := newRepo()
	repo.users["guru@test.com"].IsActive = false
	svc := service.NewAuthService(repo, "secret", 1*time.Hour)
	_, err := svc.ChangePassword(2, service.ChangePasswordRequest{
		OldPassword:             "PasswordLama123!",
		NewPassword:             "PasswordBaru123!",
		NewPasswordConfirmation: "PasswordBaru123!",
	})
	if !errors.Is(err, service.ErrAccountInactive) {
		t.Errorf("Ekspektasi ErrAccountInactive, didapat %v", err)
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
