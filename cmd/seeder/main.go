package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "seed":
		seed(os.Args[2:])
	case "daily":
		runDaily(os.Args[2:])
	case "edit":
		runEdit(os.Args[2:])
	default:
		printUsage()
		os.Exit(2)
	}
}

func seed(args []string) {
	flags := flag.NewFlagSet("seed", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	rows := flags.Int("rows", 100000, "number of articles to generate")
	authors := flags.Int("authors", 5000, "number of authors to generate")
	seedValue := flags.Int64("seed", 42, "random seed")
	flags.Usage = func() {
		_, _ = fmt.Fprintln(flags.Output(), "Usage: seeder seed [--rows N] [--authors N] [--seed N]")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		os.Exit(2)
	}
	if *rows <= 0 || *authors <= 0 {
		_, _ = fmt.Fprintln(os.Stderr, "--rows and --authors must be greater than zero")
		os.Exit(2)
	}

	slog.Info("seeder configuration", "rows", *rows, "authors", *authors, "seed", *seedValue)

	ctx := context.Background()
	pool, err := connect(ctx)
	if err != nil {
		slog.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	r := rand.New(rand.NewSource(*seedValue))
	namePoolSize := *authors / 2
	if namePoolSize == 0 {
		namePoolSize = 1
	}
	namePool := buildNamePool(r, namePoolSize)
	set, err := insertAuthors(ctx, pool, r, *authors, namePool)
	if err != nil {
		slog.Error("insert authors", "error", err)
		os.Exit(1)
	}

	var distinctNames int
	if err := pool.QueryRow(ctx, "SELECT count(DISTINCT name) FROM authors").Scan(&distinctNames); err != nil {
		slog.Error("count distinct author names", "error", err)
		os.Exit(1)
	}
	slog.Info("authors inserted", "count", len(set.OtherIDs)+1, "distinct_names", distinctNames)

	picker, err := newAuthorPicker(set)
	if err != nil {
		slog.Error("create author picker", "error", err)
		os.Exit(1)
	}

	var hasArticles bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM articles)").Scan(&hasArticles); err != nil {
		slog.Error("check articles table", "error", err)
		os.Exit(1)
	}
	if hasArticles {
		slog.Error("insert articles", "error", "articles table is not empty")
		os.Exit(1)
	}

	end := time.Now()
	start := end.AddDate(0, 0, -250)
	if err := insertArticles(ctx, pool, *rows, func() articleRow {
		return generateArticle(r, picker, start, end)
	}); err != nil {
		slog.Error("insert articles", "error", err)
		os.Exit(1)
	}

	analyzeStartedAt := time.Now()
	if _, err := pool.Exec(ctx, "ANALYZE articles"); err != nil {
		slog.Error("analyze articles", "error", err)
		os.Exit(1)
	}
	slog.Info("articles analyzed", "duration", time.Since(analyzeStartedAt))
}

func printUsage() {
	_, _ = fmt.Fprintln(os.Stderr, "Usage: seeder <seed|daily|edit> [flags]")
}
