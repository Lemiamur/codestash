package api

import (
	_ "codestash/backend/data" // Используется для типов, возвращаемых из сервиса
	"codestash/backend/domain"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	service *domain.Service
}

func NewHandlers(s *domain.Service) *Handlers {
	return &Handlers{service: s}
}

// --- Auth ---
func (h *Handlers) Register(c *gin.Context) {
	var payload domain.RegisterPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.RegisterUser(payload); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Username or email already exists"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
}

func (h *Handlers) Login(c *gin.Context) {
	var payload domain.LoginPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, role, err := h.service.LoginUser(payload)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, domain.LoginResponse{Token: token, Role: role})
}

// --- Snippets (Public) ---
func (h *Handlers) GetPublicSnippets(c *gin.Context) {
	snippets, err := h.service.GetPublicSnippets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch snippets"})
		return
	}
	c.JSON(http.StatusOK, snippets)
}

func (h *Handlers) GetSnippetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid snippet ID"})
		return
	}
	snippet, err := h.service.GetSnippetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Snippet not found"})
		return
	}
	c.JSON(http.StatusOK, snippet)
}

func (h *Handlers) SearchSnippets(c *gin.Context) {
	query := c.Query("query")
	language := c.Query("language")
	tag := c.Query("tag")

	snippets, err := h.service.SearchSnippets(query, language, tag)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search snippets"})
		return
	}
	c.JSON(http.StatusOK, snippets)
}

// --- Snippets (Authenticated) ---
func (h *Handlers) CreateSnippet(c *gin.Context) {
	userID := c.GetUint("userID")
	var payload domain.SnippetPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ИЗМЕНЕНИЕ: Упрощенная логика. GORM сам заполнит ID в `snippet` объекте.
	snippet, err := h.service.CreateSnippet(payload, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create snippet"})
		return
	}

	// Сразу возвращаем созданный сниппет.
	c.JSON(http.StatusCreated, snippet)
}

func (h *Handlers) UpdateSnippet(c *gin.Context) {
	snippetID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid snippet ID"})
		return
	}
	userID := c.GetUint("userID")
	userRole := c.GetString("userRole")

	var payload domain.SnippetPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedSnippet, err := h.service.UpdateSnippet(uint(snippetID), payload, userID, userRole)
	if err != nil {
		if err.Error() == "forbidden" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update snippet"})
		return
	}
	c.JSON(http.StatusOK, updatedSnippet)
}

func (h *Handlers) DeleteSnippet(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid snippet ID"})
		return
	}
	userID := c.GetUint("userID")
	userRole := c.GetString("userRole")

	if err := h.service.DeleteSnippet(uint(id), userID, userRole); err != nil {
		if err.Error() == "forbidden" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Snippet deleted successfully"})
}

// --- Profile ---
func (h *Handlers) GetProfile(c *gin.Context) {
	userID := c.GetUint("userID")
	user, err := h.service.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, domain.UserProfile{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
	})
}

func (h *Handlers) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("userID")
	var payload domain.UpdateUserPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.service.UpdateUser(userID, payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handlers) GetUserSnippets(c *gin.Context) {
	userID := c.GetUint("userID")
	snippets, err := h.service.GetUserSnippets(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch user snippets"})
		return
	}
	c.JSON(http.StatusOK, snippets)
}

// --- Collection ("Избранное") ---
func (h *Handlers) GetCollection(c *gin.Context) {
	userID := c.GetUint("userID")
	collection, err := h.service.GetUserCollection(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not get collection"})
		return
	}
	c.JSON(http.StatusOK, collection)
}

func (h *Handlers) AddToCollection(c *gin.Context) {
	userID := c.GetUint("userID")
	snippetID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid snippet ID"})
		return
	}
	if err := h.service.AddToCollection(userID, uint(snippetID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add to collection"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Added to collection"})
}

func (h *Handlers) RemoveFromCollection(c *gin.Context) {
	userID := c.GetUint("userID")
	snippetID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid snippet ID"})
		return
	}
	if err := h.service.RemoveFromCollection(userID, uint(snippetID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove from collection"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Removed from collection"})
}

// --- Admin Handlers ---
func (h *Handlers) GetAllUsers(c *gin.Context) {
	users, err := h.service.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch users"})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *Handlers) AdminDeleteUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	if err := h.service.DeleteUser(uint(userID)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}

func (h *Handlers) GetAllSnippetsForAdmin(c *gin.Context) {
	snippets, err := h.service.GetAllSnippetsForAdmin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch snippets"})
		return
	}
	c.JSON(http.StatusOK, snippets)
}

// --- Tag Handlers ---
func (h *Handlers) GetTags(c *gin.Context) {
	tags, err := h.service.GetTags()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch tags"})
		return
	}
	c.JSON(http.StatusOK, tags)
}

// --- Owner Handlers ---
func (h *Handlers) GetOwnerAnalytics(c *gin.Context) {
	stats, err := h.service.GetOwnerAnalytics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch stats"})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (h *Handlers) OwnerUpdateUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var payload domain.UpdateUserAdminPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.UpdateUserByOwner(uint(userID), payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// --- Support Engineer Handlers (заглушки) ---
func (h *Handlers) GetSystemLogs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"logs": "Log functionality is not implemented yet."})
}

func (h *Handlers) TriggerBackup(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Backup functionality is not implemented yet."})
}

func (h *Handlers) GetSystemMetrics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"metrics": "Metrics functionality is not implemented yet."})
}
