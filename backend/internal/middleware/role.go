package middleware

import (
	"net/http"
	"strings"

	"backend/internal/response"

	"github.com/gin-gonic/gin"
)

// RequireRoles membatasi akses endpoint hanya untuk peran (role) tertentu (misal: admin, teacher, student).
func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get(ContextUserRole)
		if !exists {
			response.AbortWithError(c, http.StatusUnauthorized, "Sesi tidak valid atau belum terautentikasi", "UNAUTHENTICATED")
			return
		}

		userRole, ok := val.(string)
		if !ok || userRole == "" {
			response.AbortWithError(c, http.StatusUnauthorized, "Informasi peran pengguna tidak valid", "INVALID_ROLE")
			return
		}

		for _, role := range allowedRoles {
			if strings.EqualFold(role, userRole) {
				c.Next()
				return
			}
		}

		response.AbortWithError(c, http.StatusForbidden, "Akses ditolak: Anda tidak memiliki izin untuk mengakses rute ini", "FORBIDDEN")
	}
}
