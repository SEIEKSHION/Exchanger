package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/SEIEKSHION/Exchanger/internal/config"
	"github.com/SEIEKSHION/Exchanger/internal/handlers"
	"github.com/SEIEKSHION/Exchanger/internal/repositories"
	"github.com/SEIEKSHION/Exchanger/internal/services"
	"github.com/SEIEKSHION/Exchanger/internal/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	// Загрузка конфигурации
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Инициализация логгера
	logger := utils.NewLogger(cfg.Logging.Level)

	// Подключение к базе данных
	db, err := repositories.NewPostgresDB(cfg.Database.URL)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// Подключение к Redis
	redisClient := repositories.NewRedisClient(cfg.Redis)
	defer redisClient.Close()

	// Инициализация репозиториев
	currencyRepo := repositories.NewCurrencyRepository(db)
	rateRepo := repositories.NewRateRepository(db, redisClient, cfg.Cache.ExpirationMinutes)

	// Инициализация сервисов
	currencyService := services.NewCurrencyService(currencyRepo)
	conversionService := services.NewConversionService(rateRepo, cfg.ExternalAPI)

	// Инициализация обработчиков
	currencyHandler := handlers.NewCurrencyHandler(currencyService)
	conversionHandler := handlers.NewConversionHandler(conversionService)

	// Настройка Gin
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Middleware
	router.Use(utils.RequestIDMiddleware())
	router.Use(utils.CORSMiddleware())

	// Маршруты API
	api := router.Group("/api")
	{
		api.GET("/currencies", currencyHandler.GetAllCurrencies)
		api.GET("/convert", conversionHandler.ConvertWithParams)
		api.POST("/convert", conversionHandler.ConvertWithBody)
	}

	// Запуск сервера
	srv := &http.Server{
		Addr:    ":" + strconv.Itoa(cfg.Server.Port),
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	logger.Info().Msgf("Server started on port %d", cfg.Server.Port)

	// Ожидание сигнала завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info().Msg("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error().Err(err).Msg("Server forced to shutdown")
	}

	logger.Info().Msg("Server exited")
}
