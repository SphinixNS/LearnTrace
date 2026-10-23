package handler

import (
	"net/http"

	"backend/internal/response"

	"github.com/gin-gonic/gin"
)

// Ping adalah handler untuk endpoint GET /ping
func Ping(c *gin.Context) {
	response.Success(c, http.StatusOK, "pong", gin.H{
		"status": "ok",
	})
}
