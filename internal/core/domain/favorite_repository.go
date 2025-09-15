package domain

import (
	"codestash/internal/models"
)

// FavoriteRepository defines the interface for favorite data operations
type FavoriteRepository interface {
	AddFavorite(userID, snippetID uint) error
	RemoveFavorite(userID, snippetID uint) error
	GetUserFavorites(userID uint) ([]models.Snippet, error)
	IsFavorite(userID, snippetID uint) (bool, error)
}