package service

import (
	"errors"
	"time"

	"backend/internal/model"
	"backend/internal/pkg/jwt"
	"backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrAccountInactive    = errors.New("akun Anda dinonaktifkan, silakan hubungi administrator")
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

// AuthService mendefinisikan kontrak layanan autentikasi.
type AuthService interface {
	Login(req LoginRequest) (*LoginResponse, error)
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

	// 3. Terbitkan token JWT
	token, err := jwt.GenerateToken(user.ID, user.Email, user.Role, s.jwtSecret, s.tokenDuration)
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
