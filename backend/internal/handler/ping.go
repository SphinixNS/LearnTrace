package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Ping adalah handler untuk endpoint GET /ping
func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}
