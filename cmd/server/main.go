package main

import (
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"

	"moodie-backend/internal/handler"
	"moodie-backend/internal/repository"
	"moodie-backend/internal/router"
	"moodie-backend/internal/service"
	"moodie-backend/pkg/database"
	jwtpkg "moodie-backend/pkg/jwt"
)

func main() {
	// Config
	dbDSN := getEnv("DB_DSN", "moodie.db")
	jwtSecret := getEnv("JWT_SECRET", "")
	if jwtSecret == "" {
		if os.Getenv("GIN_MODE") == "release" {
			slog.Error("JWT_SECRET environment variable is required in production")
			os.Exit(1)
		}
		jwtSecret = "dev-secret-key-do-not-use-in-production"
	}
	port := getEnv("PORT", "8080")

	// Database
	db, err := database.New(dbDSN)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}

	// JWT
	jwtService := jwtpkg.NewService(jwtSecret)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	recordRepo := repository.NewRecordRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	tagRepo := repository.NewTagRepository(db)

	// Services
	authService := service.NewAuthService(userRepo, refreshTokenRepo, jwtService)
	userService := service.NewUserService(userRepo)
	recordService := service.NewRecordService(recordRepo)
	tagService := service.NewTagService(tagRepo)

	// Handlers
	handlers := &handler.Handlers{
		Auth:   handler.NewAuthHandler(authService),
		User:   handler.NewUserHandler(userService),
		Record: handler.NewRecordHandler(recordService),
		Tag:    handler.NewTagHandler(tagService),
	}

	// Router
	r := gin.Default()
	router.Setup(r, jwtService, handlers)

	slog.Info("server starting", "port", port)
	if err := r.Run(":" + port); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
