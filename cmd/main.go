package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"codestash/configs"
	"codestash/internal/app"
	"codestash/internal/handlers"
	"codestash/internal/middleware"
	"codestash/internal/repository"
	"codestash/internal/service"
	"codestash/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// --- Инициализация ---
	config, err := configs.LoadConfig()
	if err != nil {
		log.Fatalf("Не удалось загрузить конфигурацию: %v", err)
	}

	logger, err := utils.InitLogger()
	if err != nil {
		log.Fatalf("Не удалось инициализировать логгер: %v", err)
	}
	defer logger.Sync()

	db, err := app.InitDatabase(config)
	if err != nil {
		logger.Fatal("Не удалось инициализировать базу данных", zap.Error(err))
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// --- Зависимости ---
	jwtUtil := utils.NewJWTUtil(config.JWTSecret)

	// Репозитории
	userRepo := repository.NewUserRepository(db)
	snippetRepo := repository.NewSnippetRepository(db)
	tagRepo := repository.NewTagRepository(db)
	favoriteRepo := repository.NewFavoriteRepository(db)

	// Сервисы
	userService := service.NewUserService(userRepo)
	snippetService := service.NewSnippetService(snippetRepo)
	tagService := service.NewTagService(tagRepo)
	favoriteService := service.NewFavoriteService(favoriteRepo)

	// Обработчики
	userHandlers := handlers.NewUserHandlers(userService, jwtUtil, logger)
	snippetHandlers := handlers.NewSnippetHandlers(snippetService, logger)
	tagHandlers := handlers.NewTagHandlers(tagService, logger)
	favoriteHandlers := handlers.NewFavoriteHandlers(favoriteService, logger)

	// --- Настройка сервера ---
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// Настройка CORS
	allowedOrigins := "*"
	if config.AllowedOrigins != "" {
		allowedOrigins = config.AllowedOrigins
	}
	r.Use(middleware.CORSMiddleware(allowedOrigins))

	setupRoutes(r, userHandlers, snippetHandlers, tagHandlers, favoriteHandlers, jwtUtil)

	srv := &http.Server{
		Addr:    ":" + config.ServerPort,
		Handler: r,
	}

	// --- Запуск и Graceful Shutdown ---
	go func() {
		logger.Info("Сервер запускается", zap.String("port", config.ServerPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Ошибка при запуске сервера", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Сервер останавливается...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Ошибка при остановке сервера", zap.Error(err))
	}

	logger.Info("Сервер остановлен")
}

func setupRoutes(r *gin.Engine, userHandlers *handlers.UserHandlers, snippetHandlers *handlers.SnippetHandlers, tagHandlers *handlers.TagHandlers, favoriteHandlers *handlers.FavoriteHandlers, jwtUtil utils.JWTUtil) {
	api := r.Group("/api/v1")

	// Публичные маршруты
	auth := api.Group("/auth")
	auth.Use(middleware.RateLimiterMiddleware())
	{
		auth.POST("/register", userHandlers.RegisterHandler)
		auth.POST("/login", userHandlers.LoginHandler)
	}

	// Защищенные маршруты
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(jwtUtil))
	{
		// Пользователи
		protected.GET("/profile", userHandlers.ProfileHandler)
		protected.PUT("/profile", userHandlers.UpdateProfileHandler)

		// Сниппеты
		protected.POST("/snippets", snippetHandlers.CreateSnippetHandler)
		protected.GET("/snippets", snippetHandlers.GetAllSnippetsHandler)
		protected.GET("/snippets/:id", snippetHandlers.GetSnippetByIDHandler)
		protected.PUT("/snippets/:id", snippetHandlers.UpdateSnippetHandler)
		protected.DELETE("/snippets/:id", snippetHandlers.DeleteSnippetHandler)
		protected.GET("/search", snippetHandlers.SearchSnippetsHandler)

		// Теги
		protected.POST("/tags", tagHandlers.CreateTagHandler)
		protected.GET("/tags", tagHandlers.GetAllTagsHandler)
		protected.GET("/tags/:id", tagHandlers.GetTagByIDHandler)
		protected.PUT("/tags/:id", tagHandlers.UpdateTagHandler)
		protected.DELETE("/tags/:id", tagHandlers.DeleteTagHandler)

		// Избранное
		protected.POST("/favorites/:snippet_id", favoriteHandlers.AddFavoriteHandler)
		protected.DELETE("/favorites/:snippet_id", favoriteHandlers.RemoveFavoriteHandler)
		protected.GET("/favorites", favoriteHandlers.GetUserFavoritesHandler)
	}
}
