package converter

import (
	"github.com/pratamaze/scalable-search-engine/internal/entity"
	"github.com/pratamaze/scalable-search-engine/internal/model"
)

// ToAuthor converts a domain author to its delivery model.
func ToAuthor(author entity.Author) model.Author {
	return model.Author{
		ID:        author.ID,
		Name:      author.Name,
		CreatedAt: author.CreatedAt,
	}
}
