package handlers

import (
	"errors"
	"net/http"

	"codestash/internal/service"
	"codestash/internal/dto"
	"codestash/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type UserHandlers struct {
	userService service.UserService
	jwtUtil     utils.JWTUtil
	logger      *zap.Logger
}

func NewUserHandlers(userService service.UserService, jwtUtil utils.JWTUtil, logger *zap.Logger) *UserHandlers {
	return &UserHandlers{
		userService: userService,
		jwtUtil:     jwtUtil,
		logger:      logger,
	}
}

func (h *UserHandlers) RegisterHandler(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.LogError(h.logger, "Ошибка валидации данных при регистрации", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.Register(req.Username, req.Email, req.Password); err != nil {
		utils.LogError(h.logger, "Ошибка регистрации пользователя", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Пользователь успешно зарегистрирован", zap.String("username", req.Username))
	c.JSON(http.StatusCreated, gin.H{"message": "Пользователь успешно зарегистрирован"})
}

func (h *UserHandlers) LoginHandler(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.LogError(h.logger, "Ошибка валидации данных при входе", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.userService.Login(req.Username, req.Password)
	if err != nil {
		utils.LogError(h.logger, "Ошибка аутентификации пользователя", err, zap.String("username", req.Username))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверное имя пользователя или пароль"})
		return
	}

	token, err := h.jwtUtil.GenerateJWT(user.UserID)
	if err != nil {
		utils.LogError(h.logger, "Ошибка генерации JWT токена", err, zap.Uint("user_id", user.UserID))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сгенерировать токен"})
		return
	}

	utils.LogInfo(h.logger, "Пользователь успешно вошел в систему", zap.Uint("user_id", user.UserID))
	c.JSON(http.StatusOK, dto.LoginResponse{
		Token: token,
		User: dto.UserResponse{
			UserID:   user.UserID,
			Username: user.Username,
			Email:    user.Email,
			Role:     user.Role,
		},
	})
}

func (h *UserHandlers) ProfileHandler(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		utils.LogError(h.logger, "Не удалось получить ID пользователя", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	user, err := h.userService.GetProfile(userID)
	if err != nil {
		utils.LogError(h.logger, "Ошибка получения профиля пользователя", err, zap.Uint("user_id", userID))
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	utils.LogDebug(h.logger, "Профиль пользователя успешно получен", zap.Uint("user_id", userID))
	c.JSON(http.StatusOK, dto.UserResponse{
		UserID:   user.UserID,
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
	})
}

func (h *UserHandlers) UpdateProfileHandler(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		utils.LogError(h.logger, "Не удалось получить ID пользователя", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Пользователь не авторизован"})
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.LogError(h.logger, "Ошибка валидации данных при обновлении профиля", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.UpdateProfile(userID, req.Username, req.Email); err != nil {
		utils.LogError(h.logger, "Ошибка обновления профиля пользователя", err, zap.Uint("user_id", userID))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.LogInfo(h.logger, "Профиль пользователя успешно обновлен", zap.Uint("user_id", userID))
	c.JSON(http.StatusOK, gin.H{"message": "Профиль успешно обновлен"})
}

func getUserIDFromContext(c *gin.Context) (uint, error) {
	val, exists := c.Get("userID")
	if !exists {
		return 0, errors.New("ключ userID не найден в контексте")
	}
	userID, ok := val.(uint)
	if !ok {
		return 0, errors.New("не удалось привести userID к типу uint")
	}
	return userID, nil
}
