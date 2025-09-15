package service

import (
	"codestash/internal/core/domain"
	"codestash/internal/models"
)

// FavoriteService интерфейс для работы с избранными сниппетами
type FavoriteService interface {
	AddFavorite(userID, snippetID uint) error
	RemoveFavorite(userID, snippetID uint) error
	GetUserFavorites(userID uint) ([]models.Snippet, error)
	IsFavorite(userID, snippetID uint) (bool, error)
}

// favoriteService реализация FavoriteService
type favoriteService struct {
	favoriteRepo domain.FavoriteRepository
}

// NewFavoriteService создает новый экземпляр favoriteService
func NewFavoriteService(favoriteRepo domain.FavoriteRepository) FavoriteService {
	return &favoriteService{favoriteRepo: favoriteRepo}
}

// AddFavorite добавляет сниппет в избранное пользователя
func (s *favoriteService) AddFavorite(userID, snippetID uint) error {
	return s.favoriteRepo.AddFavorite(userID, snippetID)
}

// RemoveFavorite удаляет сниппет из избранного пользователя
func (s *favoriteService) RemoveFavorite(userID, snippetID uint) error {
	return s.favoriteRepo.RemoveFavorite(userID, snippetID)
}

// GetUserFavorites получает все избранные сниппеты пользователя
func (s *favoriteService) GetUserFavorites(userID uint) ([]models.Snippet, error) {
	return s.favoriteRepo.GetUserFavorites(userID)
}

// IsFavorite проверяет, находится ли сниппет в избранном у пользователя
func (s *favoriteService) IsFavorite(userID, snippetID uint) (bool, error) {
	return s.favoriteRepo.IsFavorite(userID, snippetID)
}
