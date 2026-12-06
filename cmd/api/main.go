package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/Aakash-Gupta101/notes-api/internal/config"
	"github.com/Aakash-Gupta101/notes-api/internal/handler"
	"github.com/Aakash-Gupta101/notes-api/internal/middleware"
	"github.com/Aakash-Gupta101/notes-api/internal/model"
	"github.com/Aakash-Gupta101/notes-api/internal/repository"
	"github.com/Aakash-Gupta101/notes-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	if err := db.AutoMigrate(&model.Note{}, &model.User{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	notes := handler.NewNoteHandler(service.NewNoteService(repository.NewNoteRepository(db)))
	auth := handler.NewAuthHandler(service.NewAuthService(repository.NewUserRepository(db), cfg.JWTSecret))

	r := gin.New()
	r.Use(gin.Logger(), middleware.Recovery(), middleware.ErrorHandler())
	r.NoRoute(handler.RouteNotFound)
	api := r.Group("/api/v1")
	notes.RegisterRoutes(api)
	auth.RegisterRoutes(api)

	log.Printf("listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
