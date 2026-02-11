package database

import (
	"context"

	"github.com/chituenguyen/blog-service-api/internal/config"
	"github.com/redis/go-redis/v9"
)

// NewRedis creates a new Redis client.
// The caller is responsible for calling client.Close() when done.
func NewRedis(ctx context.Context, cfg *config.Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Ping to verify connection
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return client, nil
}
