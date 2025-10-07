package data

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// --- User ---
func (r *Repository) CreateUser(user *User) error {
	return r.db.Create(user).Error
}

func (r *Repository) GetUserByUsername(username string) (*User, error) {
	var user User
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetUserByID(id uint) (*User, error) {
	var user User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetAllUsers() ([]User, error) {
	var users []User
	err := r.db.Find(&users).Error
	return users, err
}

func (r *Repository) UpdateUser(user *User) error {
	return r.db.Save(user).Error
}

// Мягкое удаление пользователя
func (r *Repository) DeleteUser(id uint) error {
	return r.db.Delete(&User{}, id).Error
}

func (r *Repository) CountUsers() (int64, error) {
	var count int64
	err := r.db.Model(&User{}).Count(&count).Error
	return count, err
}

// --- Snippet ---
func (r *Repository) CreateSnippet(snippet *Snippet) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var processedTags []Tag
		for _, tag := range snippet.Tags {
			existingTag, err := r.getOrCreateTag(tx, tag.TagName)
			if err != nil {
				return err
			}
			processedTags = append(processedTags, *existingTag)
		}
		snippet.Tags = processedTags
		return tx.Create(snippet).Error
	})
}

func (r *Repository) UpdateSnippet(snippet *Snippet) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var processedTags []Tag
		for _, tag := range snippet.Tags {
			existingTag, err := r.getOrCreateTag(tx, tag.TagName)
			if err != nil {
				return err
			}
			processedTags = append(processedTags, *existingTag)
		}
		snippet.Tags = processedTags

		if err := tx.Model(snippet).Association("Tags").Replace(snippet.Tags); err != nil {
			return err
		}

		return tx.Save(snippet).Error
	})
}

func (r *Repository) GetSnippetByID(id uint) (*Snippet, error) {
	var snippet Snippet
	if err := r.db.Preload("User").Preload("Tags").First(&snippet, id).Error; err != nil {
		return nil, err
	}
	return &snippet, nil
}

func (r *Repository) GetPublicSnippets() ([]Snippet, error) {
	var snippets []Snippet
	err := r.db.Preload("User").Preload("Tags").Where("is_public = ?", true).Order("created_at desc").Find(&snippets).Error
	return snippets, err
}

func (r *Repository) GetUserSnippets(userID uint) ([]Snippet, error) {
	var snippets []Snippet
	err := r.db.Preload("User").Preload("Tags").Where("user_id = ?", userID).Order("created_at desc").Find(&snippets).Error
	return snippets, err
}

func (r *Repository) GetAllSnippets() ([]Snippet, error) {
	var snippets []Snippet
	err := r.db.Preload("User").Preload("Tags").Order("created_at desc").Find(&snippets).Error
	return snippets, err
}

func (r *Repository) DeleteSnippet(id uint) error {
	tx := r.db.Begin()
	if err := tx.Where("snippet_id = ?", id).Delete(&CollectionSnippet{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Where("snippet_id = ?", id).Delete(&SnippetTag{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Delete(&Snippet{}, id).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

func (r *Repository) CountSnippets() (int64, error) {
	var count int64
	err := r.db.Model(&Snippet{}).Count(&count).Error
	return count, err
}

func (r *Repository) SearchSnippets(query, language, tag string) ([]Snippet, error) {
	var snippets []Snippet
	dbQuery := r.db.Preload("User").Preload("Tags").Where("is_public = ?", true)

	if query != "" {
		searchQuery := "%" + query + "%"
		dbQuery = dbQuery.Where("title ILIKE ? OR description ILIKE ? OR code ILIKE ?", searchQuery, searchQuery, searchQuery)
	}
	if language != "" {
		dbQuery = dbQuery.Where("language ILIKE ?", "%"+language+"%")
	}
	if tag != "" {
		dbQuery = dbQuery.Joins("JOIN snippet_tags ON snippet_tags.snippet_id = snippets.id").
			Joins("JOIN tags ON tags.id = snippet_tags.tag_id").
			Where("tags.tag_name ILIKE ?", "%"+tag+"%")
	}

	err := dbQuery.Order("created_at desc").Find(&snippets).Error
	return snippets, err
}

// --- Collection ("Избранное") ---
func (r *Repository) GetOrCreateCollection(userID uint) (*Collection, error) {
	var collection Collection
	err := r.db.Preload("Snippets.User").Preload("Snippets.Tags").Where("user_id = ?", userID).FirstOrCreate(&collection, Collection{UserID: userID}).Error
	return &collection, err
}

func (r *Repository) AddSnippetToCollection(collectionID, snippetID uint) error {
	cs := CollectionSnippet{CollectionID: collectionID, SnippetID: snippetID}
	return r.db.Create(&cs).Error
}

func (r *Repository) RemoveSnippetFromCollection(collectionID, snippetID uint) error {
	return r.db.Where("collection_id = ? AND snippet_id = ?", collectionID, snippetID).Delete(&CollectionSnippet{}).Error
}

// --- Tags ---
func (r *Repository) getOrCreateTag(tx *gorm.DB, tagName string) (*Tag, error) {
	var tag Tag
	err := tx.Where("tag_name = ?", tagName).FirstOrCreate(&tag, Tag{TagName: tagName}).Error
	return &tag, err
}

func (r *Repository) GetAllTags() ([]Tag, error) {
	var tags []Tag
	err := r.db.Raw(`
		SELECT t.* FROM tags t JOIN snippet_tags st ON t.id = st.tag_id
		GROUP BY t.id ORDER BY count(st.snippet_id) DESC
	`).Scan(&tags).Error
	return tags, err
}

// --- Owner Stats ---
func (r *Repository) GetPopularTags(limit int) ([]struct {
	TagName string
	Count   int
}, error) {
	var results []struct {
		TagName string
		Count   int
	}
	err := r.db.Model(&Tag{}).
		Select("tags.tag_name, count(snippet_tags.snippet_id) as count").
		Joins("join snippet_tags on tags.id = snippet_tags.tag_id").
		Group("tags.tag_name").
		Order("count desc").
		Limit(limit).
		Scan(&results).Error
	return results, err
}

func (r *Repository) GetMostActiveUsers(limit int) ([]struct {
	Username     string
	SnippetCount int
}, error) {
	var results []struct {
		Username     string
		SnippetCount int
	}
	err := r.db.Model(&User{}).
		Select("users.username, count(snippets.id) as snippet_count").
		Joins("join snippets on users.id = snippets.user_id").
		Group("users.username").
		Order("snippet_count desc").
		Limit(limit).
		Scan(&results).Error
	return results, err
}
