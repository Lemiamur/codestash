package repository

import (
	"codestash/internal/core/domain"
	"codestash/internal/models"

	"gorm.io/gorm"
)

type SnippetRepository interface {
	domain.SnippetRepository
}

type snippetRepository struct {
	db *gorm.DB
}

func NewSnippetRepository(db *gorm.DB) SnippetRepository {
	return &snippetRepository{db: db}
}

func (r *snippetRepository) Create(snippet *models.Snippet) error {
	return r.db.Create(snippet).Error
}
func (r *snippetRepository) GetByID(id uint) (*models.Snippet, error) {
	var snippet models.Snippet
	if err := r.db.Preload("User").First(&snippet, id).Error; err != nil {
		return nil, err
	}
	return &snippet, nil
}

func (r *snippetRepository) GetAll(pagination *models.Pagination) ([]models.Snippet, int64, error) {
	var snippets []models.Snippet
	var total int64

	query := r.db.Model(&models.Snippet{})

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if pagination != nil && pagination.Page > 0 && pagination.PageSize > 0 {
		offset := (pagination.Page - 1) * pagination.PageSize
		query = query.Offset(offset).Limit(pagination.PageSize)
	}

	// Execute query
	if err := query.Preload("User").Find(&snippets).Error; err != nil {
		return nil, 0, err
	}

	return snippets, total, nil
}

func (r *snippetRepository) GetByUserID(userID uint, pagination *models.Pagination) ([]models.Snippet, int64, error) {
	var snippets []models.Snippet
	var total int64

	query := r.db.Model(&models.Snippet{}).Where("user_id = ?", userID)

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if pagination != nil && pagination.Page > 0 && pagination.PageSize > 0 {
		offset := (pagination.Page - 1) * pagination.PageSize
		query = query.Offset(offset).Limit(pagination.PageSize)
	}

	// Execute query
	if err := query.Preload("User").Find(&snippets).Error; err != nil {
		return nil, 0, err
	}

	return snippets, total, nil
}

func (r *snippetRepository) Update(snippet *models.Snippet) error {
	return r.db.Save(snippet).Error
}

func (r *snippetRepository) Delete(id uint) error {
	return r.db.Delete(&models.Snippet{}, id).Error
}

func (r *snippetRepository) Search(query string, pagination *models.Pagination) ([]models.Snippet, int64, error) {
	var snippets []models.Snippet
	var total int64

	dbQuery := r.db.Model(&models.Snippet{}).Where("title ILIKE ? OR description ILIKE ? OR code ILIKE ?", "%"+query+"%", "%"+query+"%", "%"+query+"%")

	// Get total count
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if pagination != nil && pagination.Page > 0 && pagination.PageSize > 0 {
		offset := (pagination.Page - 1) * pagination.PageSize
		dbQuery = dbQuery.Offset(offset).Limit(pagination.PageSize)
	}

	// Execute query
	if err := dbQuery.Preload("User").Find(&snippets).Error; err != nil {
		return nil, 0, err
	}

	return snippets, total, nil
}
