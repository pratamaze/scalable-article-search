package config

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pratamaze/scalable-search-engine/internal/infrastructure/database"
)

// OpenDatabase delegates native PostgreSQL connection setup to infrastructure.
func OpenDatabase(ctx context.Context, config DatabaseConfig) (*pgxpool.Pool, func() error, error) {
	pool, err := database.Open(ctx, database.Config{
		URL:             config.URL,
		MaxOpenConns:    config.MaxOpenConns,
		MaxIdleConns:    config.MaxIdleConns,
		ConnMaxLifetime: config.ConnMaxLifetime,
	})
	if err != nil {
		return nil, nil, err
	}
	return pool, func() error { pool.Close(); return nil }, nil
}

// NewReadinessCheck checks PostgreSQL availability through the native pool.
func NewReadinessCheck(pool *pgxpool.Pool) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := pool.Ping(ctx); err != nil {
			return fmt.Errorf("ping database: %w", err)
		}
		return nil
	}
}
