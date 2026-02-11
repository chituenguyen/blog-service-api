package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chituenguyen/blog-service-api/internal/config"
	"github.com/chituenguyen/blog-service-api/internal/database"
	"github.com/chituenguyen/blog-service-api/internal/server"
)

func main() {
	// Load configuration
	cfg := config.Load()

	ctx := context.Background()

	// Initialize PostgreSQL connection
	pgPool, err := database.NewPostgres(ctx, cfg)
	if err != nil {
		log.Printf("Warning: Failed to connect to PostgreSQL: %v", err)
	} else {
		defer pgPool.Close()
		if err := pgPool.Ping(ctx); err != nil {
			log.Printf("Warning: PostgreSQL ping failed: %v", err)
		} else {
			log.Println("Connected to PostgreSQL")
		}
	}

	// Initialize Redis connection
	redisClient, err := database.NewRedis(ctx, cfg)
	if err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v", err)
	} else {
		defer redisClient.Close()
		log.Println("Connected to Redis")
	}

	// Create and configure server
	router := server.NewServer()
	server.SetupRoutes(router)

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Give outstanding requests 5 seconds to complete
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
