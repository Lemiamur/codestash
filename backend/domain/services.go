package domain

import (
	"codestash/backend/data"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo      *data.Repository
	jwtSecret []byte
}

func NewService(repo *data.Repository, jwtSecret string) *Service {
	return &Service{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *Service) GetJWTSecret() []byte {
	return s.jwtSecret
}

// --- Auth Service ---
func (s *Service) RegisterUser(payload RegisterPayload) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	userCount, err := s.repo.CountUsers()
	if err != nil {
		return err
	}

	// Первый пользователь - owner, второй - admin, остальные - user.
	role := "user"
	switch userCount {
	case 0:
		role = "owner"
	case 1:
		role = "admin"
	default:
		role = "user"
	}

	user := &data.User{
		Username: payload.Username,
		Email:    payload.Email,
		Password: string(hashedPassword),
		Role:     role,
	}

	return s.repo.CreateUser(user)
}

func (s *Service) LoginUser(payload LoginPayload) (string, string, error) {
	user, err := s.repo.GetUserByUsername(payload.Username)
	if err != nil {
		return "", "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(payload.Password)); err != nil {
		return "", "", errors.New("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  user.ID,
		"role": user.Role,
		"exp":  time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenString, err := token.SignedString(s.GetJWTSecret())
	if err != nil {
		return "", "", err
	}

	return tokenString, user.Role, nil
}

// --- Snippet Service ---
func (s *Service) CreateSnippet(payload SnippetPayload, userID uint) (*data.Snippet, error) {
	var tags []data.Tag
	for _, tagName := range payload.Tags {
		cleanTag := strings.TrimSpace(tagName)
		if cleanTag != "" {
			tags = append(tags, data.Tag{TagName: cleanTag})
		}
	}

	snippet := &data.Snippet{
		Title:       payload.Title,
		Description: payload.Description,
		Code:        payload.Code,
		Language:    payload.Language,
		IsPublic:    payload.IsPublic,
		UserID:      userID,
		Tags:        tags,
	}
	err := s.repo.CreateSnippet(snippet)
	return snippet, err
}

func (s *Service) UpdateSnippet(snippetID uint, payload SnippetPayload, userID uint, userRole string) (*data.Snippet, error) {
	snippet, err := s.repo.GetSnippetByID(snippetID)
	if err != nil {
		return nil, errors.New("snippet not found")
	}

	// Только владелец или админ/owner могут редактировать
	if snippet.UserID != userID && userRole != "admin" && userRole != "owner" {
		return nil, errors.New("forbidden: you can only edit your own snippets")
	}

	var tags []data.Tag
	for _, tagName := range payload.Tags {
		cleanTag := strings.TrimSpace(tagName)
		if cleanTag != "" {
			tags = append(tags, data.Tag{TagName: cleanTag})
		}
	}

	snippet.Title = payload.Title
	snippet.Description = payload.Description
	snippet.Code = payload.Code
	snippet.Language = payload.Language
	snippet.IsPublic = payload.IsPublic
	snippet.Tags = tags

	err = s.repo.UpdateSnippet(snippet)
	return snippet, err
}

func (s *Service) GetAllSnippetsForAdmin() ([]data.Snippet, error) {
	return s.repo.GetAllSnippets()
}

func (s *Service) GetPublicSnippets() ([]data.Snippet, error) {
	return s.repo.GetPublicSnippets()
}

func (s *Service) SearchSnippets(query, language, tag string) ([]data.Snippet, error) {
	return s.repo.SearchSnippets(query, language, tag)
}

func (s *Service) GetSnippetByID(id uint) (*data.Snippet, error) {
	return s.repo.GetSnippetByID(id)
}

func (s *Service) GetUserSnippets(userID uint) ([]data.Snippet, error) {
	return s.repo.GetUserSnippets(userID)
}

func (s *Service) DeleteSnippet(id uint, userID uint, role string) error {
	snippet, err := s.repo.GetSnippetByID(id)
	if err != nil {
		return errors.New("snippet not found")
	}

	if snippet.UserID != userID && role != "admin" && role != "owner" {
		return errors.New("forbidden")
	}

	return s.repo.DeleteSnippet(id)
}

// --- Collection Service ---
func (s *Service) GetUserCollection(userID uint) (*data.Collection, error) {
	return s.repo.GetOrCreateCollection(userID)
}

func (s *Service) AddToCollection(userID, snippetID uint) error {
	collection, err := s.repo.GetOrCreateCollection(userID)
	if err != nil {
		return err
	}
	return s.repo.AddSnippetToCollection(collection.ID, snippetID)
}

func (s *Service) RemoveFromCollection(userID, snippetID uint) error {
	collection, err := s.repo.GetOrCreateCollection(userID)
	if err != nil {
		return err
	}
	return s.repo.RemoveSnippetFromCollection(collection.ID, snippetID)
}

// --- User Service ---
func (s *Service) GetUserByID(userID uint) (*data.User, error) {
	return s.repo.GetUserByID(userID)
}

func (s *Service) UpdateUser(userID uint, payload UpdateUserPayload) (*data.User, error) {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	if payload.Username != "" {
		user.Username = payload.Username
	}
	if payload.Email != "" {
		user.Email = payload.Email
	}
	err = s.repo.UpdateUser(user)
	return user, err
}

// --- Admin Service ---
func (s *Service) GetAllUsers() ([]data.User, error) {
	return s.repo.GetAllUsers()
}

func (s *Service) DeleteUser(userID uint) error {
	// ИЗМЕНЕНИЕ: Защита от удаления owner
	userToDelete, err := s.repo.GetUserByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	if userToDelete.Role == "owner" {
		return errors.New("forbidden: cannot delete owner account")
	}

	return s.repo.DeleteUser(userID)
}

// --- Tag Service ---
func (s *Service) GetTags() ([]data.Tag, error) {
	return s.repo.GetAllTags()
}

// --- Owner Service ---
func (s *Service) GetOwnerAnalytics() (*OwnerAnalytics, error) {
	totalUsers, err := s.repo.CountUsers()
	if err != nil {
		return nil, err
	}
	totalSnippets, err := s.repo.CountSnippets()
	if err != nil {
		return nil, err
	}
	rawPopularTags, err := s.repo.GetPopularTags(10)
	if err != nil {
		return nil, err
	}
	rawActiveUsers, err := s.repo.GetMostActiveUsers(10)
	if err != nil {
		return nil, err
	}

	popularTags := make([]PopularTag, len(rawPopularTags))
	for i, t := range rawPopularTags {
		popularTags[i] = PopularTag{TagName: t.TagName, Count: t.Count}
	}
	activeUsers := make([]ActiveUser, len(rawActiveUsers))
	for i, u := range rawActiveUsers {
		activeUsers[i] = ActiveUser{Username: u.Username, SnippetCount: u.SnippetCount}
	}

	return &OwnerAnalytics{
		TotalUsers:      totalUsers,
		TotalSnippets:   totalSnippets,
		PopularTags:     popularTags,
		MostActiveUsers: activeUsers,
	}, nil
}

func (s *Service) UpdateUserByOwner(userID uint, payload UpdateUserAdminPayload) (*data.User, error) {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	if payload.Username != "" {
		user.Username = payload.Username
	}
	if payload.Email != "" {
		user.Email = payload.Email
	}
	if payload.Role != "" && (payload.Role == "user" || payload.Role == "admin") {
		user.Role = payload.Role
	}
	err = s.repo.UpdateUser(user)
	return user, err
}
