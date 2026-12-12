package converter

import (
	"github.com/pratamaze/scalable-search-engine/internal/entity"
	"github.com/pratamaze/scalable-search-engine/internal/model"
)

// ToArticle converts a domain article to its delivery model.
func ToArticle(article entity.Article) model.Article {
	return model.Article{
		ID:        article.ID,
		AuthorID:  article.AuthorID,
		Title:     article.Title,
		Content:   article.Content,
		CreatedAt: article.CreatedAt,
		UpdatedAt: article.UpdatedAt,
	}
}

// ToNewArticle converts create input to a new domain article.
func ToNewArticle(input model.CreateArticleInput) entity.Article {
	return entity.Article{
		AuthorID: input.AuthorID,
		Title:    input.Title,
		Content:  input.Content,
	}
}

// ToUpdatedArticle converts update input to a domain article with id.
func ToUpdatedArticle(id int64, input model.UpdateArticleInput) entity.Article {
	return entity.Article{
		ID:      id,
		Title:   input.Title,
		Content: input.Content,
	}
}
