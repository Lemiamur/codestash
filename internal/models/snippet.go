package models

import (
	"time"

	"gorm.io/gorm"
)

type Snippet struct {
	SnippetID   uint           `gorm:"primaryKey;autoIncrement" json:"snippet_id"`
	UserID      uint           `gorm:"not null" json:"user_id"`
	User        User           `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Title       string         `gorm:"not null" json:"title"`
	Description string         `json:"description"`
	Code        string         `gorm:"not null" json:"code"`
	Language    string         `gorm:"not null" json:"language"`
	AccessLevel string         `gorm:"not null;default:'private'" json:"access_level"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Snippet) TableName() string {
	return "snippets"
}
