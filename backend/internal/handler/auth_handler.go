package handler

import (
	"errors"
	"net/http"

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
