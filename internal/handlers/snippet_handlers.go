package handlers

import (
	"net/http"
	"strconv"

	"codestash/internal/service"
	"codestash/internal/models"
	"codestash/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SnippetHandlers struct {
	snippetService service.SnippetService
	logger         *zap.Logger
}

func NewSnippetHandlers(snippetService service.SnippetService, logger *zap.Logger) *SnippetHandlers {
	return &SnippetHandlers{
		snippetService: snippetService,
		logger:         logger,
	}
}

func (h *SnippetHandlers) CreateSnippetHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.LogError(h.logger, "Пользователь не авторизован при создании сниппета", nil)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	id, ok := userID.(uint)
	if !ok {
		utils.LogError(h.logger, "Неверный формат userID при создании сниппета", nil)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Неверный формат userID"})
		return
	}

	var input struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		Code        string `json:"code" binding:"required"`
		Language    string `json:"language" binding:"required"`
		AccessLevel string `json:"access_level" binding:"required,oneof=private public"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.LogError(h.logger, "Ошибка валидации входных данных при создании сниппета", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	snippet, err := h.snippetService.CreateSnippet(id, input.Title, input.Description, input.Code, input.Language, input.AccessLevel)
	if err != nil {
		utils.LogError(h.logger, "Ошибка создания сниппета", err, zap.Uint("user_id", id))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Сниппет успешно создан", zap.Uint("user_id", id), zap.Uint("snippet_id", snippet.SnippetID))
	c.JSON(http.StatusCreated, snippet)
}

func (h *SnippetHandlers) GetSnippetByIDHandler(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		utils.LogError(h.logger, "Неверный формат ID при получении сниппета", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат ID"})
		return
	}

	snippet, err := h.snippetService.GetSnippetByID(uint(id))
	if err != nil {
		utils.LogError(h.logger, "Ошибка получения сниппета по ID", err, zap.Uint("snippet_id", uint(id)))
		c.JSON(http.StatusNotFound, gin.H{"error": "Сниппет не найден"})
		return
	}

	utils.LogDebug(h.logger, "Сниппет успешно получен", zap.Uint("snippet_id", snippet.SnippetID))
	c.JSON(http.StatusOK, snippet)
}

func (h *SnippetHandlers) GetAllSnippetsHandler(c *gin.Context) {
	// Parse pagination parameters
	var pagination models.Pagination
	if err := c.ShouldBindQuery(&pagination); err != nil {
		utils.LogError(h.logger, "Ошибка валидации параметров пагинации", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default values if not provided
	if pagination.Page <= 0 {
		pagination.Page = 1
	}
	if pagination.PageSize <= 0 {
		pagination.PageSize = 10
	}
	// Limit page size to prevent abuse
	if pagination.PageSize > 100 {
		pagination.PageSize = 100
	}

	result, err := h.snippetService.GetAllSnippets(&pagination)
	if err != nil {
		utils.LogError(h.logger, "Ошибка получения всех сниппетов", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.LogDebug(h.logger, "Все сниппеты успешно получены", zap.Int("count", len(result.Data.([]models.Snippet))))
	c.JSON(http.StatusOK, result)
}

func (h *SnippetHandlers) GetUserSnippetsHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.LogError(h.logger, "Пользователь не авторизован при получении своих сниппетов", nil)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	id, ok := userID.(uint)
	if !ok {
		utils.LogError(h.logger, "Неверный формат userID при получении своих сниппетов", nil)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Неверный формат userID"})
		return
	}

	// Parse pagination parameters
	var pagination models.Pagination
	if err := c.ShouldBindQuery(&pagination); err != nil {
		utils.LogError(h.logger, "Ошибка валидации параметров пагинации", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default values if not provided
	if pagination.Page <= 0 {
		pagination.Page = 1
	}
	if pagination.PageSize <= 0 {
		pagination.PageSize = 10
	}
	// Limit page size to prevent abuse
	if pagination.PageSize > 100 {
		pagination.PageSize = 100
	}

	result, err := h.snippetService.GetUserSnippets(id, &pagination)
	if err != nil {
		utils.LogError(h.logger, "Ошибка получения сниппетов пользователя", err, zap.Uint("user_id", id))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.LogDebug(h.logger, "Сниппеты пользователя успешно получены", zap.Uint("user_id", id), zap.Int("count", len(result.Data.([]models.Snippet))))
	c.JSON(http.StatusOK, result)
}

func (h *SnippetHandlers) UpdateSnippetHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.LogError(h.logger, "Пользователь не авторизован при обновлении сниппета", nil)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	id, ok := userID.(uint)
	if !ok {
		utils.LogError(h.logger, "Неверный формат userID при обновлении сниппета", nil)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Неверный формат userID"})
		return
	}

	snippetIDParam := c.Param("id")
	snippetID, err := strconv.Atoi(snippetIDParam)
	if err != nil {
		utils.LogError(h.logger, "Неверный формат ID сниппета при обновлении", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат ID"})
		return
	}

	var input struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		Code        string `json:"code" binding:"required"`
		Language    string `json:"language" binding:"required"`
		AccessLevel string `json:"access_level" binding:"required,oneof=private public"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.LogError(h.logger, "Ошибка валидации входных данных при обновлении сниппета", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existingSnippet, err := h.snippetService.GetSnippetByID(uint(snippetID))
	if err != nil {
		utils.LogError(h.logger, "Сниппет не найден при попытке обновления", err, zap.Uint("snippet_id", uint(snippetID)))
		c.JSON(http.StatusNotFound, gin.H{"error": "Сниппет не найден"})
		return
	}

	if existingSnippet.UserID != id {
		utils.LogError(h.logger, "Пользователь не является владельцем сниппета при попытке обновления", nil, zap.Uint("user_id", id), zap.Uint("snippet_id", uint(snippetID)))
		c.JSON(http.StatusForbidden, gin.H{"error": "Нет прав на редактирование этого сниппета"})
		return
	}

	snippet, err := h.snippetService.UpdateSnippet(uint(snippetID), input.Title, input.Description, input.Code, input.Language, input.AccessLevel)
	if err != nil {
		utils.LogError(h.logger, "Ошибка обновления сниппета", err, zap.Uint("snippet_id", uint(snippetID)))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Сниппет успешно обновлен", zap.Uint("snippet_id", snippet.SnippetID))
	c.JSON(http.StatusOK, snippet)
}

func (h *SnippetHandlers) DeleteSnippetHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.LogError(h.logger, "Пользователь не авторизован при удалении сниппета", nil)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	id, ok := userID.(uint)
	if !ok {
		utils.LogError(h.logger, "Неверный формат userID при удалении сниппета", nil)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Неверный формат userID"})
		return
	}

	snippetIDParam := c.Param("id")
	snippetID, err := strconv.Atoi(snippetIDParam)
	if err != nil {
		utils.LogError(h.logger, "Неверный формат ID сниппета при удалении", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат ID"})
		return
	}

	existingSnippet, err := h.snippetService.GetSnippetByID(uint(snippetID))
	if err != nil {
		utils.LogError(h.logger, "Сниппет не найден при попытке удаления", err, zap.Uint("snippet_id", uint(snippetID)))
		c.JSON(http.StatusNotFound, gin.H{"error": "Сниппет не найден"})
		return
	}

	if existingSnippet.UserID != id {
		utils.LogError(h.logger, "Пользователь не является владельцем сниппета при попытке удаления", nil, zap.Uint("user_id", id), zap.Uint("snippet_id", uint(snippetID)))
		c.JSON(http.StatusForbidden, gin.H{"error": "Нет прав на удаление этого сниппета"})
		return
	}

	if err := h.snippetService.DeleteSnippet(uint(snippetID)); err != nil {
		utils.LogError(h.logger, "Ошибка удаления сниппета", err, zap.Uint("snippet_id", uint(snippetID)))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Сниппет успешно удален", zap.Uint("snippet_id", uint(snippetID)))
	c.JSON(http.StatusOK, gin.H{"message": "Сниппет успешно удален"})
}

func (h *SnippetHandlers) SearchSnippetsHandler(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		utils.LogError(h.logger, "Пустой поисковый запрос", nil)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Поисковый запрос не может быть пустым"})
		return
	}

	// Parse pagination parameters
	var pagination models.Pagination
	if err := c.ShouldBindQuery(&pagination); err != nil {
		utils.LogError(h.logger, "Ошибка валидации параметров пагинации", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default values if not provided
	if pagination.Page <= 0 {
		pagination.Page = 1
	}
	if pagination.PageSize <= 0 {
		pagination.PageSize = 10
	}
	// Limit page size to prevent abuse
	if pagination.PageSize > 100 {
		pagination.PageSize = 100
	}

	result, err := h.snippetService.SearchSnippets(query, &pagination)
	if err != nil {
		utils.LogError(h.logger, "Ошибка поиска сниппетов", err, zap.String("query", query))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.LogDebug(h.logger, "Поиск сниппетов выполнен успешно", zap.String("query", query), zap.Int("count", len(result.Data.([]models.Snippet))))
	c.JSON(http.StatusOK, result)
}
