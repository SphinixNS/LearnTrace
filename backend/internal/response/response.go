package response

import (
	"github.com/gin-gonic/gin"
)

// Response adalah format standar respons API untuk keseragaman seluruh respons.
type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

// Success mengirimkan respons JSON sukses dengan format seragam.
func Success(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error mengirimkan respons JSON error dengan format seragam.
func Error(c *gin.Context, statusCode int, message string, errDetail ...any) {
	var detail any
	if len(errDetail) > 0 {
		detail = errDetail[0]
	}

	c.JSON(statusCode, Response{
		Success: false,
		Message: message,
		Error:   detail,
	})
}

// AbortWithError mengirimkan respons JSON error dan menghentikan rantai handler Gin berikutnya.
func AbortWithError(c *gin.Context, statusCode int, message string, errDetail ...any) {
	var detail any
	if len(errDetail) > 0 {
		detail = errDetail[0]
	}

	c.AbortWithStatusJSON(statusCode, Response{
		Success: false,
		Message: message,
		Error:   detail,
	})
}
