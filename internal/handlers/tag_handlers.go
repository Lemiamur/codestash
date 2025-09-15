package handlers

import (
	"net/http"
	"strconv"

	"codestash/internal/service"
	"codestash/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type TagHandlers struct {
	tagService service.TagService
	logger     *zap.Logger
}

func NewTagHandlers(tagService service.TagService, logger *zap.Logger) *TagHandlers {
	return &TagHandlers{
		tagService: tagService,
		logger:     logger,
	}
}

func (h *TagHandlers) CreateTagHandler(c *gin.Context) {
	var input struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.LogError(h.logger, "Ошибка валидации входных данных при создании тега", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tag, err := h.tagService.CreateTag(input.Name)
	if err != nil {
		utils.LogError(h.logger, "Ошибка создания тега", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Тег успешно создан", zap.Uint("tag_id", tag.TagID))
	c.JSON(http.StatusCreated, tag)
}

func (h *TagHandlers) GetTagByIDHandler(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		utils.LogError(h.logger, "Неверный формат ID при получении тега", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат ID"})
		return
	}

	tag, err := h.tagService.GetTagByID(uint(id))
	if err != nil {
		utils.LogError(h.logger, "Ошибка получения тега по ID", err, zap.Uint("tag_id", uint(id)))
		c.JSON(http.StatusNotFound, gin.H{"error": "Тег не найден"})
		return
	}

	utils.LogDebug(h.logger, "Тег успешно получен", zap.Uint("tag_id", tag.TagID))
	c.JSON(http.StatusOK, tag)
}

func (h *TagHandlers) GetTagByNameHandler(c *gin.Context) {
	name := c.Param("name")
	tag, err := h.tagService.GetTagByName(name)
	if err != nil {
		utils.LogError(h.logger, "Ошибка получения тега по имени", err, zap.String("tag_name", name))
		c.JSON(http.StatusNotFound, gin.H{"error": "Тег не найден"})
		return
	}

	utils.LogDebug(h.logger, "Тег успешно получен по имени", zap.String("tag_name", name))
	c.JSON(http.StatusOK, tag)
}

func (h *TagHandlers) GetAllTagsHandler(c *gin.Context) {
	tags, err := h.tagService.GetAllTags()
	if err != nil {
		utils.LogError(h.logger, "Ошибка получения всех тегов", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.LogDebug(h.logger, "Все теги успешно получены", zap.Int("count", len(tags)))
	c.JSON(http.StatusOK, tags)
}

func (h *TagHandlers) UpdateTagHandler(c *gin.Context) {
	tagIDParam := c.Param("id")
	tagID, err := strconv.Atoi(tagIDParam)
	if err != nil {
		utils.LogError(h.logger, "Неверный формат ID тега при обновлении", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат ID"})
		return
	}

	var input struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.LogError(h.logger, "Ошибка валидации входных данных при обновлении тега", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tag, err := h.tagService.UpdateTag(uint(tagID), input.Name)
	if err != nil {
		utils.LogError(h.logger, "Ошибка обновления тега", err, zap.Uint("tag_id", uint(tagID)))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Тег успешно обновлен", zap.Uint("tag_id", tag.TagID))
	c.JSON(http.StatusOK, tag)
}

func (h *TagHandlers) DeleteTagHandler(c *gin.Context) {
	tagIDParam := c.Param("id")
	tagID, err := strconv.Atoi(tagIDParam)
	if err != nil {
		utils.LogError(h.logger, "Неверный формат ID тега при удалении", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат ID"})
		return
	}

	if err := h.tagService.DeleteTag(uint(tagID)); err != nil {
		utils.LogError(h.logger, "Ошибка удаления тега", err, zap.Uint("tag_id", uint(tagID)))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Тег успешно удален", zap.Uint("tag_id", uint(tagID)))
	c.JSON(http.StatusOK, gin.H{"message": "Тег успешно удален"})
}
