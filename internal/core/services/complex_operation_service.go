package services

import (
	"context"
	"fmt"

	"codestash/internal/adapters/database"
	"codestash/internal/models"
	"codestash/internal/repository"
	"gorm.io/gorm"
)

// ComplexOperationService handles complex operations that require transactions
type ComplexOperationService struct {
	userRepo     repository.UserRepository
	snippetRepo  repository.SnippetRepository
	tagRepo      repository.TagRepository
	favoriteRepo repository.FavoriteRepository
	txManager    *database.TxManager
}

// NewComplexOperationService creates a new complex operation service
func NewComplexOperationService(
	userRepo repository.UserRepository,
	snippetRepo repository.SnippetRepository,
	tagRepo repository.TagRepository,
	favoriteRepo repository.FavoriteRepository,
	txManager *database.TxManager,
) *ComplexOperationService {
	return &ComplexOperationService{
		userRepo:     userRepo,
		snippetRepo:  snippetRepo,
		tagRepo:      tagRepo,
		favoriteRepo: favoriteRepo,
		txManager:    txManager,
	}
}

// CreateSnippetWithTags creates a snippet and associates it with tags in a transaction
func (s *ComplexOperationService) CreateSnippetWithTags(ctx context.Context, userID uint, title, description, code, language, accessLevel string, tagNames []string) (*models.Snippet, error) {
	var snippet *models.Snippet
	err := s.txManager.Transaction(ctx, func(ctx context.Context) error {
		// Create the snippet
		snippet = &models.Snippet{
			UserID:      userID,
			Title:       title,
			Description: description,
			Code:        code,
			Language:    language,
			AccessLevel: accessLevel,
		}

		db := s.txManager.GetDB(ctx)
		if err := db.Create(snippet).Error; err != nil {
			return fmt.Errorf("failed to create snippet: %w", err)
		}

		// Process tags
		for _, tagName := range tagNames {
			// Check if tag exists
			var tag models.Tag
			if err := db.Where("tag_name = ?", tagName).First(&tag).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					// Create new tag
					tag = models.Tag{TagName: tagName}
					if err := db.Create(&tag).Error; err != nil {
						return fmt.Errorf("failed to create tag '%s': %w", tagName, err)
					}
				} else {
					return fmt.Errorf("failed to query tag '%s': %w", tagName, err)
				}
			}

			// Create snippet-tag association
			snippetTag := models.SnippetTag{
				SnippetID: snippet.SnippetID,
				TagID:     tag.TagID,
			}
			if err := db.Create(&snippetTag).Error; err != nil {
				return fmt.Errorf("failed to associate snippet with tag '%s': %w", tagName, err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return snippet, nil
}