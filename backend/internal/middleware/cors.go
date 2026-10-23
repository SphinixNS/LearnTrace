package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS menyediakan middleware untuk mengatur aturan Cross-Origin Resource Sharing.
func CORS(allowedOriginsStr string) gin.HandlerFunc {
	origins := parseAllowedOrigins(allowedOriginsStr)

	return func(c *gin.Context) {
		reqOrigin := c.GetHeader("Origin")

		if isOriginAllowed(reqOrigin, origins) {
			c.Header("Access-Control-Allow-Origin", reqOrigin)
		} else if len(origins) == 0 || (len(origins) == 1 && origins[0] == "*") {
			c.Header("Access-Control-Allow-Origin", "*")
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Origin, X-Requested-With")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func parseAllowedOrigins(originsStr string) []string {
	if strings.TrimSpace(originsStr) == "" {
		return []string{"*"}
	}

	parts := strings.Split(originsStr, ",")
	var result []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func isOriginAllowed(reqOrigin string, allowedOrigins []string) bool {
	if reqOrigin == "" {
		return false
	}
	for _, origin := range allowedOrigins {
		if origin == "*" || strings.EqualFold(origin, reqOrigin) {
			return true
		}
	}
	return false
}
