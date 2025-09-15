package models

type SnippetTag struct {
	SnippetID uint `gorm:"primaryKey" json:"snippet_id"`
	TagID     uint `gorm:"primaryKey" json:"tag_id"`
}

func (SnippetTag) TableName() string {
	return "snippet_tags"
}
