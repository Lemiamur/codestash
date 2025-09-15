package models

type UserFavorite struct {
	UserID    uint `gorm:"primaryKey" json:"user_id"`
	SnippetID uint `gorm:"primaryKey" json:"snippet_id"`
}

func (UserFavorite) TableName() string {
	return "user_favorites"
}
