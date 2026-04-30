package main

import (
	"log"
	"net/http"
	"time"

	"gorm-users-crud/internal/auth"
	"gorm-users-crud/internal/client"
	"gorm-users-crud/internal/config"
	"gorm-users-crud/internal/database"
	appHandler "gorm-users-crud/internal/handler"
	appMiddleware "gorm-users-crud/internal/middleware"
	"gorm-users-crud/internal/repository"
	"gorm-users-crud/internal/service"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("database init error: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	weatherClient := client.NewWeatherClient(&http.Client{Timeout: 60 * time.Second})
	userService := service.NewUserService(userRepo, weatherClient)
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, time.Duration(cfg.JWTTTLMin)*time.Minute)
	authService := service.NewAuthService(userRepo, jwtManager)
	userHandler := appHandler.NewUserHandler(userService)
	authHandler := appHandler.NewAuthHandler(authService)

	r := chi.NewRouter()
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.Recoverer)
	r.Use(appMiddleware.Logger)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api/v1", func(api chi.Router) {
		authHandler.RegisterRoutes(api)

		api.Group(func(protected chi.Router) {
			protected.Use(appMiddleware.AuthMiddleware(jwtManager))
			userHandler.RegisterProtectedRoutes(protected)

			protected.Group(func(admin chi.Router) {
				admin.Use(appMiddleware.RequireRole("admin"))
				userHandler.RegisterAdminRoutes(admin)
			})
		})
	})

	addr := ":" + cfg.AppPort
	log.Printf("server started on %s", addr)
	if err = http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
