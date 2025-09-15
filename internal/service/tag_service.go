package service

import (
	"codestash/internal/core/domain"
	"codestash/internal/models"
)

// TagService интерфейс для работы с тегами
type TagService interface {
	CreateTag(name string) (*models.Tag, error)
	GetTagByID(id uint) (*models.Tag, error)
	GetTagByName(name string) (*models.Tag, error)
	GetAllTags() ([]models.Tag, error)
	UpdateTag(id uint, name string) (*models.Tag, error)
	DeleteTag(id uint) error
}

// tagService реализация TagService
type tagService struct {
	tagRepo domain.TagRepository
}

// NewTagService создает новый экземпляр tagService
func NewTagService(tagRepo domain.TagRepository) TagService {
	return &tagService{tagRepo: tagRepo}
}

// CreateTag создает новый тег
func (s *tagService) CreateTag(name string) (*models.Tag, error) {
	tag := &models.Tag{
		TagName: name,
	}

	if err := s.tagRepo.Create(tag); err != nil {
		return nil, err
	}

	return tag, nil
}

// GetTagByID получает тег по ID
func (s *tagService) GetTagByID(id uint) (*models.Tag, error) {
	return s.tagRepo.GetByID(id)
}

// GetTagByName получает тег по имени
func (s *tagService) GetTagByName(name string) (*models.Tag, error) {
	return s.tagRepo.GetByName(name)
}

// GetAllTags получает все теги
func (s *tagService) GetAllTags() ([]models.Tag, error) {
	return s.tagRepo.GetAll()
}

// UpdateTag обновляет информацию о теге
func (s *tagService) UpdateTag(id uint, name string) (*models.Tag, error) {
	tag, err := s.tagRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	tag.TagName = name

	if err := s.tagRepo.Update(tag); err != nil {
		return nil, err
	}

	return tag, nil
}

// DeleteTag удаляет тег по ID
func (s *tagService) DeleteTag(id uint) error {
	return s.tagRepo.Delete(id)
}
