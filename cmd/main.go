package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/3XBAT/time-tracker/internal/config"
	"github.com/3XBAT/time-tracker/internal/handlers"
	"github.com/3XBAT/time-tracker/internal/service"
	"github.com/3XBAT/time-tracker/internal/storage"
	"github.com/3XBAT/time-tracker/server"
	"github.com/golang-migrate/migrate/v4"
	"go.uber.org/zap"
	"os"
	"os/signal"
	"syscall"

	// Драйвер для выполнения миграций
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	// Драйвер для получения миграций из файлов
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

// @title Time Tracker API
// @version 1.01
// @description API Server for TimeTracker Application

// @host localhost:8080
// @BasePath /

func main() {
	log := setupLogger(envLocal)

	log.Info("starting application")

	cfg := config.MustLoad()

	m, err := migrate.New(
		"file://migrations",
		fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
			cfg.DB.Username,
			cfg.DB.Password,
			cfg.DB.Host,
			cfg.DB.Port,
			cfg.DB.DBName,
			cfg.DB.SSLMode),
	)
	if err != nil {
		panic(err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("No migrations to apply")
		}
	}

	db, err := storage.NewPostgresDB(cfg)
	if err != nil {
		log.Warn(err.Error())
	}

	dataStorage := storage.NewStorage(db)
	services := service.NewService(log, dataStorage)
	handler := handlers.NewHandler(services)

	srv := new(server.Server)
	go func() {
		if err := srv.Run(cfg.Port, handler.InitRoutes()); err != nil {
			log.Errorw("error occurred while running the server", "error", err)
		}
	}()

	log.Info("server started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	if err := srv.ShutDown(context.Background()); err != nil {
		log.Errorw("error occurred while shutting down server", "error", err)
	}

	if err := db.Close(); err != nil {
		log.Errorw("error occurred while closing db", "error", err)
	}

}

func setupLogger(env string) *zap.SugaredLogger {
	cfg := zap.NewProductionConfig()
	cfg.OutputPaths = []string{"stdout"}
	cfg.ErrorOutputPaths = []string{"stdout"}
	if env == envLocal {
		cfg.Encoding = "console"
		cfg.EncoderConfig = zap.NewDevelopmentEncoderConfig()
	}
	if env == envLocal || env == envDev {
		cfg.Level.SetLevel(zap.DebugLevel)
	}
	logger, err := cfg.Build()
	if err != nil {
		panic(err)
	}
	return logger.Sugar()
}
