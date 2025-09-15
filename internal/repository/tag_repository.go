package repository

import (
	"codestash/internal/core/domain"
	"codestash/internal/models"

	"gorm.io/gorm"
)

// TagRepository интерфейс для работы с тегами в базе данных
type TagRepository interface {
	domain.TagRepository
}

// tagRepository реализация TagRepository
type tagRepository struct {
	db *gorm.DB
}

// NewTagRepository создает новый экземпляр tagRepository
func NewTagRepository(db *gorm.DB) TagRepository {
	return &tagRepository{db: db}
}

// Create создает новый тег
func (r *tagRepository) Create(tag *models.Tag) error {
	return r.db.Create(tag).Error
}

// GetByID получает тег по ID
func (r *tagRepository) GetByID(id uint) (*models.Tag, error) {
	var tag models.Tag
	if err := r.db.First(&tag, id).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

// GetByName получает тег по имени
func (r *tagRepository) GetByName(name string) (*models.Tag, error) {
	var tag models.Tag
	if err := r.db.Where("tag_name = ?", name).First(&tag).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

// GetAll получает все теги
func (r *tagRepository) GetAll() ([]models.Tag, error) {
	var tags []models.Tag
	if err := r.db.Find(&tags).Error; err != nil {
		return nil, err
	}
	return tags, nil
}

// Update обновляет информацию о теге
func (r *tagRepository) Update(tag *models.Tag) error {
	return r.db.Save(tag).Error
}

// Delete удаляет тег по ID
func (r *tagRepository) Delete(id uint) error {
	return r.db.Delete(&models.Tag{}, id).Error
}
