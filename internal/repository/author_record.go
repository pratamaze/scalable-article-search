package repository

import (
	"time"

	"github.com/pratamaze/scalable-search-engine/internal/entity"
)

type authorRecord struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}

func toAuthorEntity(record authorRecord) entity.Author {
	return entity.Author{
		ID:        record.ID,
		Name:      record.Name,
		CreatedAt: record.CreatedAt,
	}
}
