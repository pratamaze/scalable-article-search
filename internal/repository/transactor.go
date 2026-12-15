package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type txKey struct{}

// PGXTransactor manages native transactions and joins nested calls.
type PGXTransactor struct {
	db *pgxpool.Pool
}

// NewPGXTransactor creates a native PostgreSQL transactor.
func NewPGXTransactor(db *pgxpool.Pool) *PGXTransactor {
	return &PGXTransactor{db: db}
}

// WithinTx runs fn in a transaction, or joins an existing transaction.
func (t *PGXTransactor) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return pgx.BeginFunc(ctx, t.db, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// PGXConnection is the SQL execution surface shared by pools and transactions.
type PGXConnection interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// PGXConn returns the active native transaction, or db when there is none.
func PGXConn(ctx context.Context, db *pgxpool.Pool) PGXConnection {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return db
}

// Transactor manages database transactions and joins nested calls.
type Transactor struct {
	db *gorm.DB
}

// NewTransactor creates a database transactor.
func NewTransactor(db *gorm.DB) *Transactor {
	return &Transactor{db: db}
}

// WithinTx runs fn in a transaction, or joins an existing transaction.
func (t *Transactor) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}

	return t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// Conn returns the active transaction, or db when there is none.
func Conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return db.WithContext(ctx)
}
