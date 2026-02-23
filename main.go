package main

import (
	"fmt"
	"log"
	"os"

	"github.com/openclaw/blog-service-api/routes"
)

func main() {
	// Get port from environment variable, default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Setup routes
	router := routes.SetupRoutes()

	// Start server
	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting blog-service-api on %s", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
