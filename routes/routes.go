package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/openclaw/blog-service-api/handlers"
)

// SetupRoutes configures all API routes for the application
// Returns a configured Gin engine with all routes registered
func SetupRoutes() *gin.Engine {
	router := gin.Default()

	// API v1 routes group
	api := router.Group("/api")
	{
		api.GET("/hello", handlers.Hello)
	}

	return router
}
