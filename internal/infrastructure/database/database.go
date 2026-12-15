// Package database initializes PostgreSQL connections for the application.
package database

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config contains the PostgreSQL connection and pool settings.
type Config struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// Open opens a native pgx pool and verifies PostgreSQL is reachable.
func Open(ctx context.Context, settings Config) (*pgxpool.Pool, error) {
	if settings.MaxOpenConns < 1 || settings.MaxOpenConns > math.MaxInt32 {
		return nil, fmt.Errorf("max open connections must be between 1 and %d", math.MaxInt32)
	}
	if settings.MaxIdleConns < 0 || settings.MaxIdleConns > settings.MaxOpenConns {
		return nil, fmt.Errorf("max idle connections must be between 0 and max open connections")
	}
	config, err := pgxpool.ParseConfig(settings.URL)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}
	config.MaxConns = int32(settings.MaxOpenConns)
	config.MinConns = 0
	config.MaxConnLifetime = settings.ConnMaxLifetime
	if config.MaxConnLifetime <= 0 {
		// database/sql treats a nonpositive lifetime as unlimited.
		config.MaxConnLifetime = time.Duration(math.MaxInt64)
	}
	config.MaxConnLifetimeJitter = 0
	// The previous pool did not expire connections based on idle time.
	config.MaxConnIdleTime = time.Duration(math.MaxInt64)
	var pool *pgxpool.Pool
	config.AfterRelease = func(_ *pgx.Conn) bool {
		// pgx has no MaxIdleConns setting. Retire surplus connections on release.
		return pool.Stat().IdleConns() < int32(settings.MaxIdleConns)
	}
	pool, err = pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}
