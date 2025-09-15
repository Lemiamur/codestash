package repository

import (
	"codestash/internal/core/domain"
	"codestash/internal/models"

	"gorm.io/gorm"
)

type FavoriteRepository interface {
	domain.FavoriteRepository
}

type favoriteRepository struct {
	db *gorm.DB
}

func NewFavoriteRepository(db *gorm.DB) FavoriteRepository {
	return &favoriteRepository{db: db}
}

func (r *favoriteRepository) AddFavorite(userID, snippetID uint) error {
	favorite := models.UserFavorite{
		UserID:    userID,
		SnippetID: snippetID,
	}
	return r.db.Create(&favorite).Error
}

func (r *favoriteRepository) RemoveFavorite(userID, snippetID uint) error {
	return r.db.Where("user_id = ? AND snippet_id = ?", userID, snippetID).
		Delete(&models.UserFavorite{}).Error
}

func (r *favoriteRepository) GetUserFavorites(userID uint) ([]models.Snippet, error) {
	var snippets []models.Snippet
	if err := r.db.Joins("JOIN user_favorites ON user_favorites.snippet_id = snippets.snippet_id").
		Where("user_favorites.user_id = ?", userID).
		Preload("User").
		Find(&snippets).Error; err != nil {
		return nil, err
	}
	return snippets, nil
}

func (r *favoriteRepository) IsFavorite(userID, snippetID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&models.UserFavorite{}).
		Where("user_id = ? AND snippet_id = ?", userID, snippetID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
