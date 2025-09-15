package domain

import (
	"codestash/internal/models"
)

// SnippetRepository defines the interface for snippet data operations
type SnippetRepository interface {
	Create(snippet *models.Snippet) error
	GetByID(id uint) (*models.Snippet, error)
	GetAll(pagination *models.Pagination) ([]models.Snippet, int64, error)
	GetByUserID(userID uint, pagination *models.Pagination) ([]models.Snippet, int64, error)
	Update(snippet *models.Snippet) error
	Delete(id uint) error
	Search(query string, pagination *models.Pagination) ([]models.Snippet, int64, error)
}