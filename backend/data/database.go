package data

import (
	"codestash/backend/config"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	log.Println("Database connection successful. Running migrations...")
	err = db.AutoMigrate(&User{}, &Snippet{}, &Collection{}, &CollectionSnippet{}, &Tag{}, &SnippetTag{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
