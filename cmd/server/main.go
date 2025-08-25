package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"byfood/internal/books/repository/postgres"
	"byfood/internal/books/usecase"
	"byfood/internal/config"
	"byfood/internal/infrastructure"

	"byfood/internal/http/handlers"
	"byfood/internal/http/router"

	"byfood/internal/validation"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if err := infrastructure.InitLogger(cfg.Logging.Level); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	logger := infrastructure.GetLogger()

	database, err := infrastructure.NewDatabase(cfg)
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer database.Close()

	validate := validator.New()
	validation.RegisterCustomValidators(validate)

	bookRepo := postgres.NewBookRepository(database.DB)

	bookUseCase := usecase.NewBookUseCase(bookRepo)

	bookHandler := handlers.NewBookHandler(bookUseCase)

	app := router.SetupRouter(cfg, bookHandler)

	go func() {
		addr := cfg.Server.Host + ":" + cfg.Server.Port
		logger.Info("Starting server", zap.String("addr", addr))
		if err := app.Listen(addr); err != nil {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}
