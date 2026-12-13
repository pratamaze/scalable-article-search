package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const articleBatchSize = 10000

func insertArticles(ctx context.Context, pool *pgxpool.Pool, total int, next func() articleRow) error {
	startedAt := time.Now()
	inserted := 0

	for inserted < total {
		batchSize := articleBatchSize
		if remaining := total - inserted; remaining < batchSize {
			batchSize = remaining
		}

		rows := make([][]any, 0, batchSize)
		for range batchSize {
			article := next()
			rows = append(rows, []any{
				article.AuthorID,
				article.Title,
				article.Body,
				article.CreatedAt,
				article.CreatedAt,
			})
		}

		if _, err := pool.CopyFrom(ctx, pgx.Identifier{"articles"}, []string{"author_id", "title", "body", "created_at", "updated_at"}, pgx.CopyFromRows(rows)); err != nil {
			return fmt.Errorf("copy articles: %w", err)
		}

		inserted += batchSize
		duration := time.Since(startedAt)
		rowsPerSecond := float64(inserted) / duration.Seconds()
		slog.Info("articles inserted", "completed", inserted, "percent", float64(inserted)*100/float64(total), "rows_per_second", rowsPerSecond, "duration", duration)
	}

	return nil
}
