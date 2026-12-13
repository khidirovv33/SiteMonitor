package app

import (
	"database/sql"
	"fmt"
	"net/http"

	"sitemonitor/internal/config"
	"sitemonitor/internal/handler"
	"sitemonitor/internal/middleware"
	"sitemonitor/internal/repository"
	"sitemonitor/internal/service"
	"sitemonitor/internal/service/monitoring"
	"sitemonitor/pkg/database"
)

type App struct {
	DB                *sql.DB
	Handler           http.Handler
	MonitoringService *monitoring.MonitoringService
}

func New() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("загрузка конфигурации: %w", err)
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
	)

	db, err := database.Connect(dsn)
	if err != nil {
		return nil, fmt.Errorf("подключение к PostgreSQL: %w", err)
	}

	userRepo := repository.NewUserRepository(db)
	siteRepo := repository.NewSiteRepository(db)
	checkResultRepo := repository.NewCheckResultRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	userSettingsRepo := repository.NewUserSettingsRepository(db)
	statsRepo := repository.NewStatsRepository(db)

	userService := service.NewUserService(userRepo, cfg.JWTSecret)
	siteService := service.NewSiteService(siteRepo)
	checkResultService := service.NewCheckResultService(checkResultRepo)
	notificationService := service.NewNotificationService(notificationRepo)
	userSettingsService := service.NewUserSettingsService(userSettingsRepo)
	statsService := service.NewStatsService(statsRepo)

	monitoringService := monitoring.NewMonitoringService(
		siteService,
		checkResultService,
		notificationService,
	)

	siteHandler := handler.NewSiteHandler(siteService, checkResultService)
	userHandler := handler.NewUserHandler(userService)
	checkResultHandler := handler.NewCheckResultHandler(checkResultService, siteService)
	notificationHandler := handler.NewNotificationHandler(notificationService)
	userSettingsHandler := handler.NewUserSettingsHandler(userSettingsService)
	statsHandler := handler.NewStatsHandler(statsService)

	mux := http.NewServeMux()

	// Публичные маршруты
	mux.HandleFunc("POST /users", userHandler.Create)
	mux.HandleFunc("POST /login", userHandler.Login)

	mux.HandleFunc("GET /health", handler.HealthHandler)

	// Защищённые маршруты
	mux.Handle("GET /check", middleware.AuthMiddleware(http.HandlerFunc(handler.CheckSiteHandler), cfg.JWTSecret))
	mux.Handle("POST /sites", middleware.AuthMiddleware(http.HandlerFunc(siteHandler.Create), cfg.JWTSecret))
	mux.Handle("GET /sites", middleware.AuthMiddleware(http.HandlerFunc(siteHandler.GetAllByUserID), cfg.JWTSecret))
	mux.Handle("GET /sites/{id}", middleware.AuthMiddleware(http.HandlerFunc(siteHandler.GetByID), cfg.JWTSecret))
	mux.Handle("PATCH /sites/{id}", middleware.AuthMiddleware(http.HandlerFunc(siteHandler.Update), cfg.JWTSecret))
	mux.Handle("DELETE /sites/{id}", middleware.AuthMiddleware(http.HandlerFunc(siteHandler.Delete), cfg.JWTSecret))
	mux.Handle("GET /check-results", middleware.AuthMiddleware(http.HandlerFunc(checkResultHandler.GetAllByUserID), cfg.JWTSecret))
	mux.Handle("GET /check-results/search", middleware.AuthMiddleware(http.HandlerFunc(checkResultHandler.Search), cfg.JWTSecret))
	mux.Handle("GET /check-results/export", middleware.AuthMiddleware(http.HandlerFunc(checkResultHandler.Export), cfg.JWTSecret))
	mux.Handle("GET /stats/sites", middleware.AuthMiddleware(http.HandlerFunc(statsHandler.Sites), cfg.JWTSecret))
	mux.Handle("GET /stats/overview", middleware.AuthMiddleware(http.HandlerFunc(statsHandler.Overview), cfg.JWTSecret))
	mux.Handle("GET /incidents", middleware.AuthMiddleware(http.HandlerFunc(statsHandler.Incidents), cfg.JWTSecret))
	mux.Handle("GET /notifications", middleware.AuthMiddleware(http.HandlerFunc(notificationHandler.GetAll), cfg.JWTSecret))
	mux.Handle("GET /settings", middleware.AuthMiddleware(http.HandlerFunc(userSettingsHandler.Get), cfg.JWTSecret))
	mux.Handle("PATCH /settings", middleware.AuthMiddleware(http.HandlerFunc(userSettingsHandler.Update), cfg.JWTSecret))
	mux.Handle("POST /sites/{id}/check", middleware.AuthMiddleware(http.HandlerFunc(siteHandler.Check), cfg.JWTSecret))

	return &App{
		DB:                db,
		Handler:           middleware.CORSMiddleware(mux, cfg.CORSOrigins),
		MonitoringService: monitoringService,
	}, nil
}
