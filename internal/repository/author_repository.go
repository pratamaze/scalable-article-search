package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pratamaze/scalable-search-engine/internal/apperror"
	"github.com/pratamaze/scalable-search-engine/internal/entity"
	"gorm.io/gorm"
)

// PGXAuthorRepository reads authors using native pgx and explicit SQL.
type PGXAuthorRepository struct {
	db *pgxpool.Pool
}

// NewPGXAuthorRepository creates a PostgreSQL author repository.
func NewPGXAuthorRepository(db *pgxpool.Pool) *PGXAuthorRepository {
	return &PGXAuthorRepository{db: db}
}

// GetByID returns an author by id.
func (r *PGXAuthorRepository) GetByID(ctx context.Context, id int64) (entity.Author, error) {
	var record authorRecord
	err := PGXConn(ctx, r.db).QueryRow(ctx,
		`SELECT id, name, created_at FROM authors WHERE id = $1`, id).
		Scan(&record.ID, &record.Name, &record.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Author{}, apperror.New(apperror.NotFound, fmt.Errorf("author %d", id))
		}
		return entity.Author{}, apperror.New(apperror.Internal, fmt.Errorf("get author %d: %w", id, err))
	}
	return toAuthorEntity(record), nil
}

// AuthorRepository reads authors from PostgreSQL.
type AuthorRepository struct {
	db *gorm.DB
}

// NewAuthorRepository creates an author repository.
func NewAuthorRepository(db *gorm.DB) *AuthorRepository {
	return &AuthorRepository{db: db}
}

// GetByID returns an author by id.
func (r *AuthorRepository) GetByID(ctx context.Context, id int64) (entity.Author, error) {
	var record authorRecord
	if err := Conn(ctx, r.db).First(&record, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Author{}, apperror.New(apperror.NotFound, fmt.Errorf("author %d", id))
		}
		return entity.Author{}, apperror.New(apperror.Internal, fmt.Errorf("get author %d: %w", id, err))
	}

	return toAuthorEntity(record), nil
}
