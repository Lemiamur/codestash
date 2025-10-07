package main

import (
	"codestash/backend/api"
	"codestash/backend/config"
	"codestash/backend/data"
	"codestash/backend/domain"
	"fmt"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("could not load config: %v", err)
	}

	db, err := data.NewDB(cfg)
	if err != nil {
		log.Fatalf("could not connect to database: %v", err)
	}

	repo := data.NewRepository(db)
	service := domain.NewService(repo, cfg.JWTSecret)
	handlers := api.NewHandlers(service)

	router := api.NewRouter(handlers)

	serverAddr := fmt.Sprintf("0.0.0.0:%s", cfg.ServerPort)
	log.Printf("Server starting on %s", serverAddr)
	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
