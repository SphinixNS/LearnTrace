package service

import (
	"errors"
	"sort"
	"time"
	"unicode/utf8"

	"backend/internal/model"
	"backend/internal/pkg/jwt"
	"backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrAccountInactive    = errors.New("akun Anda dinonaktifkan, silakan hubungi administrator")
	ErrUnauthenticated    = errors.New("sesi tidak valid, silakan login lagi")
	ErrInvalidOldPassword = errors.New("password lama salah")
	ErrPasswordMismatch   = errors.New("konfirmasi password baru tidak sama")
)

// LoginRequest menyimpan data input untuk proses login.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// UserDTO adalah representasi data pengguna yang aman dikembalikan ke klien.
type UserDTO struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
	Name  string `json:"name"`
}

// LoginResponse adalah respons yang dikembalikan setelah berhasil login.
type LoginResponse struct {
	Token              string  `json:"token"`
	MustChangePassword bool    `json:"must_change_password"`
	User               UserDTO `json:"user"`
}

// ClassSummary adalah satu kelas yang diajar guru.
type ClassSummary struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// MeResponse adalah isi data GET /api/v1/auth/me.
//
// ClassID/ClassName hanya terisi untuk siswa, SubjectID/SubjectName dan
// Classes hanya terisi untuk guru. Field yang tidak relevan dikirim null/[]
// supaya bentuk JSON-nya selalu sama.
type MeResponse struct {
	ID                 int64          `json:"id"`
	Name               string         `json:"name"`
	Email              string         `json:"email"`
	Role               string         `json:"role"`
	IsActive           bool           `json:"is_active"`
	MustChangePassword bool           `json:"must_change_password"`
	ClassID            *int64         `json:"class_id"`
	ClassName          *string        `json:"class_name"`
	SubjectID          *int64         `json:"subject_id"`
	SubjectName        *string        `json:"subject_name"`
	Classes            []ClassSummary `json:"classes"`
}

// ChangePasswordRequest adalah body POST /api/v1/auth/change-password.
type ChangePasswordRequest struct {
	OldPassword             string `json:"old_password"`
	NewPassword             string `json:"new_password"`
	NewPasswordConfirmation string `json:"new_password_confirmation"`
}

// ChangePasswordResponse menandakan kewajiban ganti password sudah selesai.
type ChangePasswordResponse struct {
	MustChangePassword bool `json:"must_change_password"`
}

// AuthService mendefinisikan kontrak layanan autentikasi.
type AuthService interface {
	Login(req LoginRequest) (*LoginResponse, error)
	Me(userID int64) (*MeResponse, error)
	ChangePassword(userID int64, req ChangePasswordRequest) (*ChangePasswordResponse, error)
}

type authService struct {
	userRepo      repository.UserRepository
	jwtSecret     string
	tokenDuration time.Duration
}

// NewAuthService membuat instance baru AuthService.
func NewAuthService(userRepo repository.UserRepository, jwtSecret string, tokenDuration time.Duration) AuthService {
	if tokenDuration <= 0 {
		tokenDuration = 24 * time.Hour
	}
	return &authService{
		userRepo:      userRepo,
		jwtSecret:     jwtSecret,
		tokenDuration: tokenDuration,
	}
}

// Login memvalidasi kredensial pengguna, memeriksa status aktif, dan menerbitkan token JWT.
func (s *authService) Login(req LoginRequest) (*LoginResponse, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// 1. Cocokkan password hash dengan bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// 2. Tolak akun nonaktif
	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	// 3. Terbitkan token JWT dengan sidik jari password saat ini.
	token, err := jwt.GenerateToken(user.ID, user.Email, user.Role, jwt.PasswordFingerprint(user.PasswordHash), s.jwtSecret, s.tokenDuration)
	if err != nil {
		return nil, err
	}

	userName := resolveUserName(user)

	return &LoginResponse{
		Token:              token,
		MustChangePassword: user.MustChangePassword,
		User: UserDTO{
			ID:    user.ID,
			Email: user.Email,
			Role:  user.Role,
			Name:  userName,
		},
	}, nil
}

// Me mengambil data diri pengguna yang sedang login dari database.
func (s *authService) Me(userID int64) (*MeResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUnauthenticated
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	result := &MeResponse{
		ID:                 user.ID,
		Name:               resolveUserName(user),
		Email:              user.Email,
		Role:               user.Role,
		IsActive:           user.IsActive,
		MustChangePassword: user.MustChangePassword,
		Classes:            []ClassSummary{},
	}

	switch user.Role {
	case "student":
		if user.Student != nil && len(user.Student.ClassStudents) > 0 {
			class := user.Student.ClassStudents[0].Class
			result.ClassID = &class.ID
			result.ClassName = &class.Name
		}

	case "teacher":
		if user.Teacher != nil {
			if len(user.Teacher.TeacherSubjects) > 0 {
				subject := user.Teacher.TeacherSubjects[0].Subject
				result.SubjectID = &subject.ID
				result.SubjectName = &subject.Name
			}

			seen := make(map[int64]bool)
			for _, classSubject := range user.Teacher.ClassSubjects {
				if seen[classSubject.ClassID] {
					continue
				}
				seen[classSubject.ClassID] = true
				result.Classes = append(result.Classes, ClassSummary{
					ID:   classSubject.ClassID,
					Name: classSubject.Class.Name,
				})
			}
			sort.Slice(result.Classes, func(i, j int) bool {
				return result.Classes[i].Name < result.Classes[j].Name
			})
		}
	}

	return result, nil
}

// ChangePassword memverifikasi password lama lalu menyimpan password baru
// dalam bentuk hash. Semua token lama otomatis tidak berlaku karena sidik jari
// password di token tidak lagi cocok dengan hash baru; pengguna perlu login lagi.
func (s *authService) ChangePassword(userID int64, req ChangePasswordRequest) (*ChangePasswordResponse, error) {
	if req.NewPassword != req.NewPasswordConfirmation {
		return nil, ErrPasswordMismatch
	}
	if utf8.RuneCountInString(req.NewPassword) < minPasswordLength {
		return nil, ErrPasswordTooShort
	}
	if len(req.NewPassword) > maxPasswordBytes {
		return nil, ErrPasswordTooLong
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUnauthenticated
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return nil, ErrInvalidOldPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if err := s.userRepo.UpdatePasswordHash(user.ID, string(hash)); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUnauthenticated
		}
		return nil, err
	}

	return &ChangePasswordResponse{MustChangePassword: false}, nil
}

func resolveUserName(u *model.User) string {
	switch u.Role {
	case "admin":
		if u.Admin != nil {
			return u.Admin.Name
		}
	case "teacher":
		if u.Teacher != nil {
			return u.Teacher.Name
		}
	case "student":
		if u.Student != nil {
			return u.Student.Name
		}
	}
	return u.Email
}
