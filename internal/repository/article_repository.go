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
	"gorm.io/gorm"
)

// PGXArticleRepository persists articles using native pgx and explicit SQL.
// The legacy repository remains until all callers have been ported.
type PGXArticleRepository struct {
	db *pgxpool.Pool
}

// NewPGXArticleRepository creates a PostgreSQL article repository.
func NewPGXArticleRepository(db *pgxpool.Pool) *PGXArticleRepository {
	return &PGXArticleRepository{db: db}
}

// Create inserts an article and assigns its database fields.
func (r *PGXArticleRepository) Create(ctx context.Context, article *entity.Article) error {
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
	record, err := scanArticle(PGXConn(ctx, r.db).QueryRow(ctx, query, args...))
	if err != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("create article: %w", err))
	}
	*article = toArticleEntity(record)
	return nil
}

// GetByID returns an article by id.
func (r *PGXArticleRepository) GetByID(ctx context.Context, id int64) (entity.Article, error) {
	record, err := scanArticle(PGXConn(ctx, r.db).QueryRow(ctx,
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
func (r *PGXArticleRepository) Update(ctx context.Context, article *entity.Article) error {
	if _, err := r.GetByID(ctx, article.ID); err != nil {
		return err
	}
	conn := PGXConn(ctx, r.db)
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

// ArticleRepository persists articles in PostgreSQL.
type ArticleRepository struct {
	db *gorm.DB
}

// NewArticleRepository creates an article repository.
func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// Create inserts article and assigns its database fields.
func (r *ArticleRepository) Create(ctx context.Context, article *entity.Article) error {
	record := toArticleRecord(*article)
	if err := Conn(ctx, r.db).Create(&record).Error; err != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("create article: %w", err))
	}

	*article = toArticleEntity(record)
	return nil
}

// GetByID returns an article by id.
func (r *ArticleRepository) GetByID(ctx context.Context, id int64) (entity.Article, error) {
	var record articleRecord
	if err := Conn(ctx, r.db).First(&record, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Article{}, apperror.New(apperror.NotFound, fmt.Errorf("article %d", id))
		}
		return entity.Article{}, apperror.New(apperror.Internal, fmt.Errorf("get article %d: %w", id, err))
	}

	return toArticleEntity(record), nil
}

// Update replaces mutable article fields and reports a missing article.
func (r *ArticleRepository) Update(ctx context.Context, article *entity.Article) error {
	var current articleRecord
	if err := Conn(ctx, r.db).First(&current, article.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.New(apperror.NotFound, fmt.Errorf("article %d", article.ID))
		}
		return apperror.New(apperror.Internal, fmt.Errorf("get article %d: %w", article.ID, err))
	}

	now := time.Now().UTC()
	result := Conn(ctx, r.db).Model(&articleRecord{}).Where("id = ?", article.ID).Updates(map[string]any{
		"title":      article.Title,
		"body":       article.Content,
		"updated_at": now,
	})
	if result.Error != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("update article %d: %w", article.ID, result.Error))
	}
	if result.RowsAffected == 0 {
		return apperror.New(apperror.NotFound, fmt.Errorf("article %d", article.ID))
	}

	var record articleRecord
	if err := Conn(ctx, r.db).First(&record, article.ID).Error; err != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("read updated article %d: %w", article.ID, err))
	}

	*article = toArticleEntity(record)
	return nil
}
