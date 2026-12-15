package config

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pratamaze/scalable-search-engine/internal/infrastructure/database"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// OpenPool delegates native PostgreSQL connection setup to infrastructure.
// OpenDatabase remains available while the repositories and tests are ported.
func OpenPool(ctx context.Context, config DatabaseConfig) (*pgxpool.Pool, func() error, error) {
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

// NewPoolReadinessCheck checks PostgreSQL availability through the native pool.
func NewPoolReadinessCheck(pool *pgxpool.Pool) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := pool.Ping(ctx); err != nil {
			return fmt.Errorf("ping database: %w", err)
		}
		return nil
	}
}

// OpenDatabase opens PostgreSQL, validates the connection, and configures its pool.
func OpenDatabase(ctx context.Context, config DatabaseConfig) (*gorm.DB, func() error, error) {
	db, err := gorm.Open(postgres.Open(config.URL), &gorm.Config{})
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("get database handle: %w", err)
	}

	sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(config.ConnMaxLifetime)

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, nil, fmt.Errorf("ping database: %w", err)
	}

	return db, sqlDB.Close, nil
}

// NewReadinessCheck returns a check that only depends on PostgreSQL availability.
func NewReadinessCheck(db *gorm.DB) func(context.Context) error {
	return func(ctx context.Context) error {
		sqlDB, err := db.DB()
		if err != nil {
			return fmt.Errorf("get database handle: %w", err)
		}
		if err := sqlDB.PingContext(ctx); err != nil {
			return fmt.Errorf("ping database: %w", err)
		}
		return nil
	}
}
