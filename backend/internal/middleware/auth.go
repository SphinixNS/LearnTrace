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
	ContextUserID   = "user_id"
	ContextUserEmail = "user_email"
	ContextUserRole  = "user_role"
	ContextClaims    = "user_claims"
)

// Authenticate memeriksa keberadaan dan validitas token JWT pada header Authorization.
func Authenticate(secretKey string) gin.HandlerFunc {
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

		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextUserEmail, claims.Email)
		c.Set(ContextUserRole, claims.Role)
		c.Set(ContextClaims, claims)

		c.Next()
	}
}
