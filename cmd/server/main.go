package main

import (
	"amazon/internal/config"
	"amazon/internal/http/router"
	storage2 "amazon/internal/storage"
	"log/slog"
	"os"

	_ "amazon/cmd/server/docs" // важно: импорт для инициализации сгенерированных docs

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Amazon API
// @version 1.0
// @description API сервер для управления товарами и пользователями
// @host localhost:8080
// @BasePath /
// @schemes http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description    Введите JWT с префиксом "Bearer " (например, "Bearer eyJhbGciOiJI...").
func main() {

	cfg := config.MustLoad()

	log := setupLogger()

	storage, err := storage2.New(cfg.StoragePath)
	if err != nil {
		log.Error("Falid db", err)
		os.Exit(1)
	}

	r := router.Router(log, storage)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run()
}

func setupLogger() *slog.Logger {
	var log *slog.Logger
	log = slog.New(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
	)
	return log
}
