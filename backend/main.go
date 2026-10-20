
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/api/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Halo dari backend Go Gin!",
		})
	})

	err := router.Run(":8080")
	if err != nil {
		panic(err)
	}
}
