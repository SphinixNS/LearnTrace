package handler

import (
	"errors"
	"net/http"

	"backend/internal/middleware"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthHandler menangani request HTTP terkait proses autentikasi.
type AuthHandler struct {
	authService service.AuthService
}

// NewAuthHandler membuat instance baru AuthHandler.
func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login menangani permintaan autentikasi pengguna via POST /api/v1/auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format permintaan tidak valid: periksa email dan password Anda", err.Error())
		return
	}

	result, err := h.authService.Login(req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			response.Error(c, http.StatusUnauthorized, "Email atau password salah", "INVALID_CREDENTIALS")
			return
		}
		if errors.Is(err, service.ErrAccountInactive) {
			response.Error(c, http.StatusForbidden, "Akun Anda dinonaktifkan, silakan hubungi administrator", "ACCOUNT_INACTIVE")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Login berhasil", result)
}

// Me menangani GET /api/v1/auth/me untuk semua pengguna yang sudah login.
func (h *AuthHandler) Me(c *gin.Context) {
	rawUserID, exists := c.Get(middleware.ContextUserID)
	id, ok := rawUserID.(int64)
	if !exists || !ok {
		response.Error(c, http.StatusUnauthorized, "Sesi tidak valid, silakan login lagi", "UNAUTHENTICATED")
		return
	}

	result, err := h.authService.Me(id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUnauthenticated):
			response.Error(c, http.StatusUnauthorized, "Sesi tidak valid, silakan login lagi", "UNAUTHENTICATED")
		case errors.Is(err, service.ErrAccountInactive):
			response.Error(c, http.StatusForbidden, "Akun Anda dinonaktifkan, silakan hubungi administrator", "ACCOUNT_INACTIVE")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}

	response.Success(c, http.StatusOK, "Data diri berhasil diambil", result)
}

// ChangePassword menangani POST /api/v1/auth/change-password.
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	rawUserID, exists := c.Get(middleware.ContextUserID)
	id, ok := rawUserID.(int64)
	if !exists || !ok {
		response.Error(c, http.StatusUnauthorized, "Sesi tidak valid, silakan login lagi", "UNAUTHENTICATED")
		return
	}

	var req service.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format permintaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.authService.ChangePassword(id, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidOldPassword):
			response.Error(c, http.StatusBadRequest, "Password lama salah", "INVALID_OLD_PASSWORD")
		case errors.Is(err, service.ErrPasswordTooShort):
			response.Error(c, http.StatusBadRequest, "Password baru minimal 8 karakter", "PASSWORD_TOO_SHORT")
		case errors.Is(err, service.ErrPasswordTooLong):
			response.Error(c, http.StatusBadRequest, "Password baru maksimal 72 byte", "PASSWORD_TOO_LONG")
		case errors.Is(err, service.ErrPasswordMismatch):
			response.Error(c, http.StatusBadRequest, "Konfirmasi password baru tidak sama", "PASSWORD_MISMATCH")
		case errors.Is(err, service.ErrAccountInactive):
			response.Error(c, http.StatusForbidden, "Akun Anda dinonaktifkan, silakan hubungi administrator", "ACCOUNT_INACTIVE")
		case errors.Is(err, service.ErrUnauthenticated):
			response.Error(c, http.StatusUnauthorized, "Sesi tidak valid, silakan login lagi", "UNAUTHENTICATED")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}

	response.Success(c, http.StatusOK, "Password berhasil diubah", result)
}
