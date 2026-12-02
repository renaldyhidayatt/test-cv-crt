package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"go.uber.org/zap"

	"hello/internal/config"
	"hello/internal/database"
	"hello/internal/handler"
	"hello/internal/middlewares"
	"hello/internal/repository"
	"hello/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "gagal memuat konfigurasi: %v\n", err)
		os.Exit(1)
	}

	logger := newLogger(cfg.AppEnv)
	defer func() { _ = logger.Sync() }()
	zap.ReplaceGlobals(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.DatabaseURL, cfg.DBMaxConns, cfg.DBDebug, logger)
	if err != nil {
		logger.Error("gagal konek ke database", zap.Error(err))
		os.Exit(1)
	}
	if sqlDB, dbErr := db.DB(); dbErr == nil {
		defer sqlDB.Close()
	}

	if err := database.AutoMigrate(db); err != nil {
		logger.Error("gagal menjalankan migrasi", zap.Error(err))
		os.Exit(1)
	}

	repo := repository.NewPostgresRepository(db)
	svc := service.New(repo)
	productHandler := handler.New(svc)

	e := echo.New()
	e.HTTPErrorHandler = middlewares.ErrorHandler(logger)
	e.Use(
		middleware.Recover(),
		middleware.RequestID(),
		middlewares.RequestLogger(logger),
	)

	e.GET("/health", func(c *echo.Context) error {
		return middlewares.JSON(c, http.StatusOK, "OK", map[string]string{"env": cfg.AppEnv}, nil)
	})

	productHandler.Register(e.Group("/api"))

	sc := echo.StartConfig{
		Address:         cfg.Address,
		GracefulTimeout: cfg.ShutdownTimeout,
		// Banner/port Echo tidak perlu: logger zap sudah mencatat address.
		HideBanner: true,
		HidePort:   true,
	}
	logger.Info("server berjalan",
		zap.String("address", cfg.Address),
		zap.String("env", cfg.AppEnv),
	)

	if err := sc.Start(ctx, e); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server berhenti dengan error", zap.Error(err))
		os.Exit(1)
	}
	logger.Info("server berhenti dengan rapi")
}

func newLogger(env string) *zap.Logger {
	if env == "production" {
		if l, err := zap.NewProduction(); err == nil {
			return l
		}
	}
	devCfg := zap.NewDevelopmentConfig()
	if l, err := devCfg.Build(zap.AddStacktrace(zap.DPanicLevel)); err == nil {
		return l
	}
	return zap.NewNop()
}
