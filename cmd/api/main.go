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
	if err := db.AutoMigrate(&model.User{}, &model.Note{}, &model.RefreshToken{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, repository.NewRefreshTokenRepository(db), cfg.JWTSecret)
	userSvc := service.NewUserService(userRepo)

	notes := handler.NewNoteHandler(service.NewNoteService(repository.NewNoteRepository(db)))
	auth := handler.NewAuthHandler(authSvc, userSvc)
	admin := handler.NewAdminHandler(userSvc)
	authRequired := middleware.AuthRequired(authSvc)

	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatalf("trusted proxies: %v", err)
	}
	r.Use(
		gin.Logger(),
		middleware.Recovery(),
		middleware.ErrorHandler(),
		middleware.SecurityHeaders(),
		middleware.CORS(cfg.CORSAllowedOrigins),
		middleware.RateLimit(100),
	)
	r.NoRoute(handler.RouteNotFound)
	api := r.Group("/api/v1")
	auth.RegisterRoutes(api, authRequired, middleware.RateLimit(5))
	notes.RegisterRoutes(api.Group("", authRequired))
	admin.RegisterRoutes(api.Group("/admin", authRequired, middleware.RequireRole("admin")))

	log.Printf("listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
