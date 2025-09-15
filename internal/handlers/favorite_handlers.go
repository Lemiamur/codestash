package handlers

import (
	"net/http"
	"strconv"

	"codestash/internal/service"
	"codestash/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type FavoriteHandlers struct {
	favoriteService service.FavoriteService
	logger          *zap.Logger
}

func NewFavoriteHandlers(favoriteService service.FavoriteService, logger *zap.Logger) *FavoriteHandlers {
	return &FavoriteHandlers{
		favoriteService: favoriteService,
		logger:          logger,
	}
}

func (h *FavoriteHandlers) AddFavoriteHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.LogError(h.logger, "Пользователь не авторизован при добавлении в избранное", nil)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	id, ok := userID.(uint)
	if !ok {
		utils.LogError(h.logger, "Неверный формат userID при добавлении в избранное", nil)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Неверный формат userID"})
		return
	}

	snippetIDParam := c.Param("snippet_id")
	snippetID, err := strconv.Atoi(snippetIDParam)
	if err != nil {
		utils.LogError(h.logger, "Неверный формат ID сниппета при добавлении в избранное", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат ID сниппета"})
		return
	}

	if err := h.favoriteService.AddFavorite(id, uint(snippetID)); err != nil {
		utils.LogError(h.logger, "Ошибка добавления сниппета в избранное", err, zap.Uint("user_id", id), zap.Uint("snippet_id", uint(snippetID)))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Сниппет добавлен в избранное", zap.Uint("user_id", id), zap.Uint("snippet_id", uint(snippetID)))
	c.JSON(http.StatusOK, gin.H{"message": "Сниппет добавлен в избранное"})
}

func (h *FavoriteHandlers) RemoveFavoriteHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.LogError(h.logger, "Пользователь не авторизован при удалении из избранного", nil)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	id, ok := userID.(uint)
	if !ok {
		utils.LogError(h.logger, "Неверный формат userID при удалении из избранного", nil)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Неверный формат userID"})
		return
	}

	snippetIDParam := c.Param("snippet_id")
	snippetID, err := strconv.Atoi(snippetIDParam)
	if err != nil {
		utils.LogError(h.logger, "Неверный формат ID сниппета при удалении из избранного", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат ID сниппета"})
		return
	}

	if err := h.favoriteService.RemoveFavorite(id, uint(snippetID)); err != nil {
		utils.LogError(h.logger, "Ошибка удаления сниппета из избранного", err, zap.Uint("user_id", id), zap.Uint("snippet_id", uint(snippetID)))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Сниппет удален из избранного", zap.Uint("user_id", id), zap.Uint("snippet_id", uint(snippetID)))
	c.JSON(http.StatusOK, gin.H{"message": "Сниппет удален из избранного"})
}

func (h *FavoriteHandlers) GetUserFavoritesHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.LogError(h.logger, "Пользователь не авторизован при получении избранного", nil)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	id, ok := userID.(uint)
	if !ok {
		utils.LogError(h.logger, "Неверный формат userID при получении избранного", nil)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Неверный формат userID"})
		return
	}

	favorites, err := h.favoriteService.GetUserFavorites(id)
	if err != nil {
		utils.LogError(h.logger, "Ошибка получения избранных сниппетов пользователя", err, zap.Uint("user_id", id))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.LogDebug(h.logger, "Избранные сниппеты пользователя успешно получены", zap.Uint("user_id", id), zap.Int("count", len(favorites)))
	c.JSON(http.StatusOK, favorites)
}

func (h *FavoriteHandlers) IsFavoriteHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.LogError(h.logger, "Пользователь не авторизован при проверке избранного", nil)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	id, ok := userID.(uint)
	if !ok {
		utils.LogError(h.logger, "Неверный формат userID при проверке избранного", nil)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Неверный формат userID"})
		return
	}

	snippetIDParam := c.Param("snippet_id")
	snippetID, err := strconv.Atoi(snippetIDParam)
	if err != nil {
		utils.LogError(h.logger, "Неверный формат ID сниппета при проверке избранного", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат ID сниппета"})
		return
	}

	isFavorite, err := h.favoriteService.IsFavorite(id, uint(snippetID))
	if err != nil {
		utils.LogError(h.logger, "Ошибка проверки избранного", err, zap.Uint("user_id", id), zap.Uint("snippet_id", uint(snippetID)))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.LogDebug(h.logger, "Проверка избранного выполнена успешно", zap.Uint("user_id", id), zap.Uint("snippet_id", uint(snippetID)), zap.Bool("is_favorite", isFavorite))
	c.JSON(http.StatusOK, gin.H{"is_favorite": isFavorite})
}
