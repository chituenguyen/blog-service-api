package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Health returns a handler that responds with a hello-world message.
func Health() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hello-world",
		})
	}
}
