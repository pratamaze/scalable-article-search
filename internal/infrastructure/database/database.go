// Package database initializes PostgreSQL connections for the application.
package database

import "time"

// Config contains the PostgreSQL connection and pool settings.
type Config struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}
