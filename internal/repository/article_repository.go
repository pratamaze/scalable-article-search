package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pratamaze/scalable-search-engine/internal/apperror"
	"github.com/pratamaze/scalable-search-engine/internal/entity"
)

// ArticleRepository persists articles using native pgx and explicit SQL.
type ArticleRepository struct {
	db *pgxpool.Pool
}

// NewArticleRepository creates a PostgreSQL article repository.
func NewArticleRepository(db *pgxpool.Pool) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// Create inserts an article and assigns its database fields.
func (r *ArticleRepository) Create(ctx context.Context, article *entity.Article) error {
	record := toArticleRecord(*article)
	now := time.Now().UTC()
	if record.CreatedAt.IsZero() {
		record.CreatedAt = now
	}
	if record.UpdatedAt.IsZero() {
		record.UpdatedAt = now
	}
	query := `INSERT INTO articles (author_id, title, body, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, author_id, title, body, created_at, updated_at`
	args := []any{record.AuthorID, record.Title, record.Content, record.CreatedAt, record.UpdatedAt}
	if record.ID != 0 {
		query = `INSERT INTO articles (author_id, title, body, created_at, updated_at, id)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, author_id, title, body, created_at, updated_at`
		args = append(args, record.ID)
	}
	record, err := scanArticle(Conn(ctx, r.db).QueryRow(ctx, query, args...))
	if err != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("create article: %w", err))
	}
	*article = toArticleEntity(record)
	return nil
}

// GetByID returns an article by id.
func (r *ArticleRepository) GetByID(ctx context.Context, id int64) (entity.Article, error) {
	record, err := scanArticle(Conn(ctx, r.db).QueryRow(ctx,
		`SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Article{}, apperror.New(apperror.NotFound, fmt.Errorf("article %d", id))
		}
		return entity.Article{}, apperror.New(apperror.Internal, fmt.Errorf("get article %d: %w", id, err))
	}
	return toArticleEntity(record), nil
}

// Update replaces mutable article fields and reports a missing article.
func (r *ArticleRepository) Update(ctx context.Context, article *entity.Article) error {
	if _, err := r.GetByID(ctx, article.ID); err != nil {
		return err
	}
	conn := Conn(ctx, r.db)
	result, err := conn.Exec(ctx,
		`UPDATE articles SET title = $1, body = $2, updated_at = $3 WHERE id = $4`,
		article.Title, article.Content, time.Now().UTC(), article.ID)
	if err != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("update article %d: %w", article.ID, err))
	}
	if result.RowsAffected() == 0 {
		return apperror.New(apperror.NotFound, fmt.Errorf("article %d", article.ID))
	}
	record, err := scanArticle(conn.QueryRow(ctx,
		`SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE id = $1`, article.ID))
	if err != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("read updated article %d: %w", article.ID, err))
	}
	*article = toArticleEntity(record)
	return nil
}
