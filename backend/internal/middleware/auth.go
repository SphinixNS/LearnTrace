package middleware

import (
	"errors"
	"net/http"
	"strings"

	"backend/internal/pkg/jwt"
	"backend/internal/response"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserID    = "user_id"
	ContextUserEmail = "user_email"
	ContextUserRole  = "user_role"
	ContextClaims    = "user_claims"
)

// Authenticate memeriksa keberadaan dan validitas token JWT pada header Authorization.
//
// Parameter authStateChecker opsional dipakai untuk memeriksa is_active dan
// password hash terbaru ke database pada setiap permintaan. Tanpa checker
// (misalnya di test middleware), hanya token yang diperiksa.
//
// Pemeriksaan password hash membuat semua token lama langsung tidak berlaku
// setelah password direset admin atau diubah pemilik akun.
func Authenticate(secretKey string, authStateChecker ...func(userID int64) (bool, string, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			response.AbortWithError(c, http.StatusUnauthorized, "Akses ditolak: token autentikasi tidak ditemukan", "MISSING_TOKEN")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.AbortWithError(c, http.StatusUnauthorized, "Akses ditolak: format token harus 'Bearer <token>'", "INVALID_TOKEN_FORMAT")
			return
		}

		tokenString := strings.TrimSpace(parts[1])
		claims, err := jwt.ValidateToken(tokenString, secretKey)
		if err != nil {
			if errors.Is(err, jwt.ErrExpiredToken) {
				response.AbortWithError(c, http.StatusUnauthorized, "Akses ditolak: token autentikasi sudah kedaluwarsa", "TOKEN_EXPIRED")
				return
			}
			response.AbortWithError(c, http.StatusUnauthorized, "Akses ditolak: token autentikasi tidak valid", "INVALID_TOKEN")
			return
		}

		if len(authStateChecker) > 0 && authStateChecker[0] != nil {
			isActive, passwordHash, err := authStateChecker[0](claims.UserID)
			if err != nil {
				response.AbortWithError(c, http.StatusInternalServerError, "Gagal memeriksa status akun", "INTERNAL_SERVER_ERROR")
				return
			}
			if !isActive {
				response.AbortWithError(c, http.StatusForbidden, "Akun Anda dinonaktifkan, silakan hubungi administrator", "ACCOUNT_INACTIVE")
				return
			}
			if claims.SessionKey == "" || claims.SessionKey != jwt.PasswordFingerprint(passwordHash) {
				response.AbortWithError(c, http.StatusUnauthorized, "Sesi sudah tidak berlaku, silakan login lagi", "SESSION_REVOKED")
				return
			}
		}

		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextUserEmail, claims.Email)
		c.Set(ContextUserRole, claims.Role)
		c.Set(ContextClaims, claims)

		c.Next()
	}
}
