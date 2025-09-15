package app

import (
	"fmt"
	"log"
	"time"

	"codestash/configs"
	"codestash/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitDatabase инициализирует подключение к базе данных PostgreSQL
func InitDatabase(config *configs.Config) (*gorm.DB, error) {
	// Формирование строки подключения
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		config.DBHost, config.DBUser, config.DBPassword, config.DBName, config.DBPort)

	// Подключение к базе данных
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})

	if err != nil {
		return nil, fmt.Errorf("не удалось подключиться к базе данных: %w", err)
	}

	// Настройка пула соединений
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("не удалось получить объект sql.DB: %w", err)
	}

	// Настройка параметров пула соединений
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Автоматическая миграция моделей
	if err := db.AutoMigrate(
		&models.User{},
		&models.Snippet{},
		&models.Tag{},
		&models.SnippetTag{},
		&models.UserFavorite{},
	); err != nil {
		return nil, fmt.Errorf("не удалось выполнить миграцию базы данных: %w", err)
	}

	log.Println("Подключение к базе данных успешно установлено")
	return db, nil
}
