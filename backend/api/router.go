package api

import (
	"strings"

	"github.com/gin-gonic/gin"
)

func NewRouter(h *Handlers) *gin.Engine {
	router := gin.Default()

	api := router.Group("/api")
	{
		// --- Публичные роуты ---
		auth := api.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
		}
		api.GET("/snippets", h.GetPublicSnippets)
		api.GET("/snippets/search", h.SearchSnippets) // Новый роут для поиска
		api.GET("/snippets/:id", h.GetSnippetByID)
		api.GET("/tags", h.GetTags)

		// --- Роуты для аутентифицированных пользователей ---
		authed := api.Group("/")
		authed.Use(AuthMiddleware(h.service))
		{
			// Профиль (для всех залогиненных)
			profile := authed.Group("/profile")
			{
				profile.GET("", h.GetProfile)
				profile.PUT("", h.UpdateProfile)
				profile.GET("/snippets", h.GetUserSnippets)
			}

			// Сниппеты (для всех залогиненных)
			snippets := authed.Group("/snippets")
			{
				snippets.POST("", h.CreateSnippet)
				snippets.PUT("/:id", h.UpdateSnippet) // Новый роут для редактирования
				snippets.DELETE("/:id", h.DeleteSnippet)
			}

			// Коллекция ("Избранное", для всех залогиненных)
			collection := authed.Group("/collection")
			{
				collection.GET("", h.GetCollection)
				collection.POST("/:id", h.AddToCollection)
				collection.DELETE("/:id", h.RemoveFromCollection)
			}

			// --- Роуты для ролей ---

			// Администратор
			admin := authed.Group("/admin")
			admin.Use(RoleMiddleware("admin"))
			{
				admin.GET("/users", h.GetAllUsers)
				admin.DELETE("/users/:id", h.AdminDeleteUser)
				admin.GET("/snippets", h.GetAllSnippetsForAdmin)
				// Редактирование и удаление любого сниппета уже покрыто PUT/DELETE /api/snippets/:id с проверкой роли в хендлере
			}

			// Инженер тех. поддержки
			support := authed.Group("/support")
			support.Use(RoleMiddleware("support_engineer"))
			{
				support.GET("/logs", h.GetSystemLogs)
				support.POST("/backup", h.TriggerBackup)
				support.GET("/metrics", h.GetSystemMetrics)
			}

			// Владелец
			owner := authed.Group("/owner")
			owner.Use(RoleMiddleware("owner"))
			{
				owner.GET("/analytics", h.GetOwnerAnalytics)
				owner.PUT("/users/:id", h.OwnerUpdateUser) // Управление ролями
			}
		}
	}

	router.Static("/static", "./web/static")

	router.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.JSON(404, gin.H{"error": "API endpoint not found"})
			return
		}
		c.File("./web/index.html")
	})

	return router
}
