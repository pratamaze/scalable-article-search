// Package database initializes PostgreSQL connections for the application.
package database

import (
	"context"
	"fmt"
	"math"
	"sync"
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
	// pgx has no MaxIdleConns setting. Reserve idle slots before release so
	// concurrent releases cannot retain more idle connections than configured.
	var idleMu sync.Mutex
	idle := make(map[*pgx.Conn]struct{})
	forgetIdle := func(conn *pgx.Conn) {
		idleMu.Lock()
		delete(idle, conn)
		idleMu.Unlock()
	}
	config.BeforeAcquire = func(_ context.Context, conn *pgx.Conn) bool {
		forgetIdle(conn)
		return true
	}
	config.BeforeClose = forgetIdle
	config.AfterRelease = func(conn *pgx.Conn) bool {
		idleMu.Lock()
		defer idleMu.Unlock()
		if len(idle) >= settings.MaxIdleConns {
			return false
		}
		idle[conn] = struct{}{}
		return true
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}
