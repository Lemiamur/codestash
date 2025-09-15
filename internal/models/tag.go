package models

import (
	"time"

	"gorm.io/gorm"
)

type Tag struct {
	TagID     uint           `gorm:"primaryKey;autoIncrement" json:"tag_id"`
	TagName   string         `gorm:"uniqueIndex;not null" json:"tag_name"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Tag) TableName() string {
	return "tags"
}
