package data

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primarykey"`
	Username  string         `gorm:"uniqueIndex;not null"`
	Email     string         `gorm:"uniqueIndex;not null"`
	Password  string         `gorm:"not null"`
	Role      string         `gorm:"not null;default:'user'"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Snippet struct {
	ID          uint   `gorm:"primarykey"`
	Title       string `gorm:"not null"`
	Description string
	Code        string `gorm:"not null"`
	Language    string `gorm:"not null"`
	IsPublic    bool   `gorm:"default:true"`
	UserID      uint
	User        User
	Tags        []Tag `gorm:"many2many:snippet_tags;"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Tag struct {
	ID        uint   `gorm:"primarykey"`
	TagName   string `gorm:"uniqueIndex;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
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
