package main

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const syndicationName = "Syndication Wire"

type AuthorSet struct {
	SyndicationID int64
	OtherIDs      []int64
}

func insertAuthors(ctx context.Context, pool *pgxpool.Pool, r *rand.Rand, count int, names []string) (AuthorSet, error) {
	var hasAuthors bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM authors)").Scan(&hasAuthors); err != nil {
		return AuthorSet{}, fmt.Errorf("check authors table: %w", err)
	}
	if hasAuthors {
		return AuthorSet{}, fmt.Errorf("authors table is not empty")
	}
	if len(names) == 0 && count > 1 {
		return AuthorSet{}, fmt.Errorf("name pool is empty")
	}

	rows := make([][]any, 0, 50000)
	for index := 0; index < count; index++ {
		name := syndicationName
		if index > 0 {
			name = names[r.Intn(len(names))]
		}
		rows = append(rows, []any{name})
		if len(rows) == 50000 || index == count-1 {
			if _, err := pool.CopyFrom(ctx, pgx.Identifier{"authors"}, []string{"name"}, pgx.CopyFromRows(rows)); err != nil {
				return AuthorSet{}, fmt.Errorf("copy authors: %w", err)
			}
			rows = rows[:0]
		}
	}

	databaseRows, err := pool.Query(ctx, "SELECT id, name FROM authors ORDER BY id")
	if err != nil {
		return AuthorSet{}, fmt.Errorf("read inserted authors: %w", err)
	}
	defer databaseRows.Close()

	set := AuthorSet{}
	for databaseRows.Next() {
		var id int64
		var name string
		if err := databaseRows.Scan(&id, &name); err != nil {
			return AuthorSet{}, fmt.Errorf("scan author: %w", err)
		}
		if name == syndicationName {
			set.SyndicationID = id
		} else {
			set.OtherIDs = append(set.OtherIDs, id)
		}
	}
	if err := databaseRows.Err(); err != nil {
		return AuthorSet{}, fmt.Errorf("iterate authors: %w", err)
	}
	if set.SyndicationID == 0 {
		return AuthorSet{}, fmt.Errorf("syndication author was not inserted")
	}

	return set, nil
}
