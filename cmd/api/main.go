package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/Aakash-Gupta101/notes-api/internal/config"
	"github.com/Aakash-Gupta101/notes-api/internal/handler"
	"github.com/Aakash-Gupta101/notes-api/internal/logger"
	"github.com/Aakash-Gupta101/notes-api/internal/middleware"
	"github.com/Aakash-Gupta101/notes-api/internal/model"
	"github.com/Aakash-Gupta101/notes-api/internal/repository"
	"github.com/Aakash-Gupta101/notes-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		zap.Must(zap.NewProduction()).Fatal("load config", zap.Error(err))
	}
	log, err := logger.New(cfg.AppEnv, cfg.LogLevel)
	if err != nil {
		zap.Must(zap.NewProduction()).Fatal("create logger", zap.Error(err))
	}
	defer log.Sync()

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		TranslateError: true,
		Logger:         gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		log.Fatal("connect to database", zap.Error(err))
	}
	if err := db.AutoMigrate(&model.User{}, &model.Note{}, &model.RefreshToken{}); err != nil {
		log.Fatal("migrate", zap.Error(err))
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("get sql.DB", zap.Error(err))
	}

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, repository.NewRefreshTokenRepository(db), cfg.JWTSecret)
	userSvc := service.NewUserService(userRepo)

	notes := handler.NewNoteHandler(service.NewNoteService(repository.NewNoteRepository(db)))
	auth := handler.NewAuthHandler(authSvc, userSvc)
	admin := handler.NewAdminHandler(userSvc)
	health := handler.NewHealthHandler(sqlDB)
	authRequired := middleware.AuthRequired(authSvc)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatal("trusted proxies", zap.Error(err))
	}
	r.Use(
		middleware.RequestID(),
		middleware.RequestLogger(log),
		middleware.Recovery(log),
		middleware.ErrorHandler(log),
		middleware.SecurityHeaders(),
		middleware.CORS(cfg.CORSAllowedOrigins),
		middleware.RateLimit(100),
	)
	r.NoRoute(handler.RouteNotFound)
	health.RegisterRoutes(r)
	r.GET("/slow", func(c *gin.Context) {
		time.Sleep(5 * time.Second)
		c.JSON(http.StatusOK, gin.H{"status": "done"})
	})
	api := r.Group("/api/v1")
	auth.RegisterRoutes(api, authRequired, middleware.RateLimit(5))
	notes.RegisterRoutes(api.Group("", authRequired))
	admin.RegisterRoutes(api.Group("/admin", authRequired, middleware.RequireRole("admin")))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("listening", zap.String("addr", srv.Addr), zap.String("env", cfg.AppEnv))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("listen", zap.Error(err))
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", zap.Error(err))
	}
	if err := sqlDB.Close(); err != nil {
		log.Error("close database", zap.Error(err))
	}
	log.Info("stopped")
}
