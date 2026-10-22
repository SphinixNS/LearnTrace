package router

import (
	"backend/internal/handler"

	"github.com/gin-gonic/gin"
)

// New membuat dan mengembalikan instance router Gin yang sudah terpasang semua route.
func New() *gin.Engine {
	r := gin.Default()

	// Grup route untuk API versi 1 (nanti bisa ditambah /v2, dst.)
	api := r.Group("/api/v1")
	{
		api.GET("/ping", handler.Ping)
	}

	// Route di luar /api (misal health check)
	r.GET("/ping", handler.Ping)

	return r
}
