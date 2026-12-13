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

func runEdit(args []string) {
	flags := flag.NewFlagSet("edit", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	rows := flags.Int("rows", 1000, "number of articles to edit")
	seedValue := flags.Int64("seed", 1, "random seed")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: seeder edit [--rows N] [--seed N]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		os.Exit(2)
	}
	if *rows <= 0 {
		fmt.Fprintln(os.Stderr, "--rows must be greater than zero")
		os.Exit(2)
	}

	ctx := context.Background()
	pool, err := connect(ctx)
	if err != nil {
		slog.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	var minID, maxID *int64
	if err := pool.QueryRow(ctx, "SELECT min(id), max(id) FROM articles").Scan(&minID, &maxID); err != nil {
		slog.Error("read article ID range", "error", err)
		os.Exit(1)
	}
	if minID == nil || maxID == nil {
		slog.Error("read article ID range", "error", "articles table is empty")
		os.Exit(1)
	}

	r := rand.New(rand.NewSource(*seedValue))
	startedAt := time.Now()
	updated := 0
	for range *rows {
		id := *minID + r.Int63n(*maxID-*minID+1)
		mode := idOnly
		switch value := r.Intn(10); {
		case value < 4:
			mode = idOnly
		case value < 8:
			mode = enOnly
		default:
			mode = mixed
		}

		tag, err := pool.Exec(ctx, "UPDATE articles SET title = $2, body = $3, updated_at = now() WHERE id = $1", id, generateTitle(r, mode), generateBody(r, mode))
		if err != nil {
			slog.Error("update article", "error", err)
			os.Exit(1)
		}
		if tag.RowsAffected() > 0 {
			updated++
		}
	}

	duration := time.Since(startedAt)
	averageMilliseconds := 0.0
	if updated > 0 {
		averageMilliseconds = float64(duration) / float64(time.Millisecond) / float64(updated)
	}
	slog.Info("articles edited", "updated", updated, "duration", duration, "average_ms_per_update", averageMilliseconds)
}
