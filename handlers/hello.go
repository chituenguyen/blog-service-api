package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// HelloResponse represents the structure of the hello endpoint response
type HelloResponse struct {
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
	Service   string `json:"service"`
}

// Hello handles GET requests to /api/hello
// Returns a JSON response with a greeting message, current timestamp, and service name
func Hello(c *gin.Context) {
	response := HelloResponse{
		Message:   "Hello, World!",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Service:   "blog-service-api",
	}

	c.JSON(http.StatusOK, response)
}
