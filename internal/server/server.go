package server

import (
	"github.com/chituenguyen/blog-service-api/internal/handler"
	"github.com/gin-gonic/gin"
)

// NewServer creates a new Gin engine with default middleware.
func NewServer() *gin.Engine {
	router := gin.Default()
	return router
}

// SetupRoutes registers all application routes.
func SetupRoutes(r *gin.Engine) {
	r.GET("/health", handler.Health())
}
