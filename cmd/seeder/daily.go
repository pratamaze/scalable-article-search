package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func runDaily(args []string) {
	flags := flag.NewFlagSet("daily", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	rows := flags.Int("rows", 200000, "number of articles to generate")
	seedValue := flags.Int64("seed", 1, "random seed")
	flags.Usage = func() {
		_, _ = fmt.Fprintln(flags.Output(), "Usage: seeder daily [--rows N] [--seed N]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		os.Exit(2)
	}
	if *rows <= 0 {
		_, _ = fmt.Fprintln(os.Stderr, "--rows must be greater than zero")
		os.Exit(2)
	}

	ctx := context.Background()
	pool, err := connect(ctx)
	if err != nil {
		slog.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	set, err := loadAuthorSet(ctx, pool)
	if err != nil {
		slog.Error("load authors", "error", err)
		os.Exit(1)
	}
	picker, err := newAuthorPicker(set)
	if err != nil {
		slog.Error("create author picker", "error", err)
		os.Exit(1)
	}

	r := rand.New(rand.NewSource(*seedValue))
	end := time.Now()
	start := end.Add(-24 * time.Hour)
	if err := insertArticles(ctx, pool, *rows, func() articleRow {
		return generateArticle(r, picker, start, end)
	}); err != nil {
		slog.Error("insert daily articles", "error", err)
		os.Exit(1)
	}
}

func loadAuthorSet(ctx context.Context, pool *pgxpool.Pool) (AuthorSet, error) {
	rows, err := pool.Query(ctx, "SELECT id, name FROM authors")
	if err != nil {
		return AuthorSet{}, fmt.Errorf("query authors: %w", err)
	}
	defer rows.Close()

	set := AuthorSet{}
	count := 0
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return AuthorSet{}, fmt.Errorf("scan author: %w", err)
		}
		count++
		if name == syndicationName {
			set.SyndicationID = id
		} else {
			set.OtherIDs = append(set.OtherIDs, id)
		}
	}
	if err := rows.Err(); err != nil {
		return AuthorSet{}, fmt.Errorf("iterate authors: %w", err)
	}
	if count == 0 {
		return AuthorSet{}, fmt.Errorf("authors table is empty")
	}
	if set.SyndicationID == 0 {
		return AuthorSet{}, fmt.Errorf("syndication author is missing")
	}

	return set, nil
}
