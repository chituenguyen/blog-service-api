package database

import (
	"context"

	"github.com/chituenguyen/blog-service-api/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPostgres creates a new PostgreSQL connection pool.
// The caller is responsible for calling pool.Close() when done.
func NewPostgres(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, cfg.PostgresDSN())
	if err != nil {
		return nil, err
	}
	return pool, nil
}
