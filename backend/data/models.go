package data

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Username  string         `gorm:"uniqueIndex;not null" json:"username"`
	Email     string         `gorm:"uniqueIndex;not null" json:"email"`
	Password  string         `gorm:"not null" json:"-"`
	Role      string         `gorm:"not null;default:'user'" json:"role"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Snippet struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Title       string    `gorm:"not null" json:"title"`
	Description string    `json:"description"`
	Code        string    `gorm:"not null" json:"code"`
	Language    string    `gorm:"not null" json:"language"`
	IsPublic    bool      `gorm:"default:true" json:"isPublic"`
	UserID      uint      `json:"userId"`
	User        User      `json:"user"`
	Tags        []Tag     `gorm:"many2many:snippet_tags;" json:"tags"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Tag struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	TagName   string    `gorm:"uniqueIndex;not null" json:"tagName"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

type SnippetTag struct {
	SnippetID uint `gorm:"primaryKey"`
	TagID     uint `gorm:"primaryKey"`
	CreatedAt time.Time
}

type Collection struct {
	ID        uint `gorm:"primarykey"`
	UserID    uint
	User      User
	Snippets  []Snippet `gorm:"many2many:collection_snippets;"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CollectionSnippet struct {
	CollectionID uint `gorm:"primaryKey"`
	SnippetID    uint `gorm:"primaryKey"`
	CreatedAt    time.Time
	DeletedAt    gorm.DeletedAt
}
