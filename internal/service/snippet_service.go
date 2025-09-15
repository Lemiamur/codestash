package service

import (
	"codestash/internal/core/domain"
	"codestash/internal/models"
)

// SnippetService интерфейс для работы со сниппетами
type SnippetService interface {
	CreateSnippet(userID uint, title, description, code, language, accessLevel string) (*models.Snippet, error)
	GetSnippetByID(id uint) (*models.Snippet, error)
	GetAllSnippets(pagination *models.Pagination) (*models.PaginatedResult, error)
	GetUserSnippets(userID uint, pagination *models.Pagination) (*models.PaginatedResult, error)
	UpdateSnippet(id uint, title, description, code, language, accessLevel string) (*models.Snippet, error)
	DeleteSnippet(id uint) error
	SearchSnippets(query string, pagination *models.Pagination) (*models.PaginatedResult, error)
}

// snippetService реализация SnippetService
type snippetService struct {
	snippetRepo domain.SnippetRepository
}

// NewSnippetService создает новый экземпляр snippetService
func NewSnippetService(snippetRepo domain.SnippetRepository) SnippetService {
	return &snippetService{snippetRepo: snippetRepo}
}

// CreateSnippet создает новый сниппет
func (s *snippetService) CreateSnippet(userID uint, title, description, code, language, accessLevel string) (*models.Snippet, error) {
	snippet := &models.Snippet{
		UserID:      userID,
		Title:       title,
		Description: description,
		Code:        code,
		Language:    language,
		AccessLevel: accessLevel,
	}

	if err := s.snippetRepo.Create(snippet); err != nil {
		return nil, err
	}

	return snippet, nil
}

// GetSnippetByID получает сниппет по ID
func (s *snippetService) GetSnippetByID(id uint) (*models.Snippet, error) {
	return s.snippetRepo.GetByID(id)
}

// GetAllSnippets получает все сниппеты
func (s *snippetService) GetAllSnippets(pagination *models.Pagination) (*models.PaginatedResult, error) {
	snippets, total, err := s.snippetRepo.GetAll(pagination)
	if err != nil {
		return nil, err
	}

	// Calculate total pages
	totalPages := int((total + int64(pagination.PageSize) - 1) / int64(pagination.PageSize))

	return &models.PaginatedResult{
		Data:       snippets,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

// GetUserSnippets получает все сниппеты пользователя
func (s *snippetService) GetUserSnippets(userID uint, pagination *models.Pagination) (*models.PaginatedResult, error) {
	snippets, total, err := s.snippetRepo.GetByUserID(userID, pagination)
	if err != nil {
		return nil, err
	}

	// Calculate total pages
	totalPages := int((total + int64(pagination.PageSize) - 1) / int64(pagination.PageSize))

	return &models.PaginatedResult{
		Data:       snippets,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

// UpdateSnippet обновляет информацию о сниппете
func (s *snippetService) UpdateSnippet(id uint, title, description, code, language, accessLevel string) (*models.Snippet, error) {
	snippet, err := s.snippetRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	snippet.Title = title
	snippet.Description = description
	snippet.Code = code
	snippet.Language = language
	snippet.AccessLevel = accessLevel

	if err := s.snippetRepo.Update(snippet); err != nil {
		return nil, err
	}

	return snippet, nil
}

// DeleteSnippet удаляет сниппет по ID
func (s *snippetService) DeleteSnippet(id uint) error {
	return s.snippetRepo.Delete(id)
}

// SearchSnippets выполняет поиск сниппетов по запросу
func (s *snippetService) SearchSnippets(query string, pagination *models.Pagination) (*models.PaginatedResult, error) {
	snippets, total, err := s.snippetRepo.Search(query, pagination)
	if err != nil {
		return nil, err
	}

	// Calculate total pages
	totalPages := int((total + int64(pagination.PageSize) - 1) / int64(pagination.PageSize))

	return &models.PaginatedResult{
		Data:       snippets,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}
