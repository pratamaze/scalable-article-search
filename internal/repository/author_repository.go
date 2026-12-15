package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pratamaze/scalable-search-engine/internal/apperror"
	"github.com/pratamaze/scalable-search-engine/internal/entity"
)

// AuthorRepository reads authors using native pgx and explicit SQL.
type AuthorRepository struct {
	db *pgxpool.Pool
}

// NewAuthorRepository creates a PostgreSQL author repository.
func NewAuthorRepository(db *pgxpool.Pool) *AuthorRepository {
	return &AuthorRepository{db: db}
}

// GetByID returns an author by id.
func (r *AuthorRepository) GetByID(ctx context.Context, id int64) (entity.Author, error) {
	var record authorRecord
	err := Conn(ctx, r.db).QueryRow(ctx,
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
