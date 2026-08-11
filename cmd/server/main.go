package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"link-shortener/internal/config"
	"link-shortener/internal/server"
	"link-shortener/internal/shared/infrastructure/database"
	"link-shortener/internal/shared/infrastructure/logger"
	"link-shortener/internal/shared/infrastructure/redis"
)

func main() {
	// 1. Load configuration from environment
	cfg, err := config.Load()
	if err != nil {
		// Basic fallback output before logger initialized
		println("Failed to load configuration: " + err.Error())
		os.Exit(1)
	}

	// 2. Initialize structured logger
	appLogger := logger.New(cfg.Logger, cfg.App)
	appLogger.Info("Initializing application", map[string]interface{}{
		"app":     cfg.App.Name,
		"env":     cfg.App.Environment,
		"version": cfg.App.Version,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 3. Initialize PostgreSQL Connection Pool
	pg, err := database.NewPostgres(ctx, cfg.Postgres, appLogger)
	if err != nil {
		appLogger.Fatal(err, "Failed to connect to PostgreSQL")
	}
	defer pg.Close()

	// 4. Initialize Redis Client
	rdb, err := redis.NewRedis(ctx, cfg.Redis, appLogger)
	if err != nil {
		appLogger.Fatal(err, "Failed to connect to Redis")
	}
	defer func() {
		_ = rdb.Close()
	}()

	// 5. Initialize Server and Dependency Injection Wire-Up
	srv := server.New(server.Dependencies{
		Config:   cfg,
		Logger:   appLogger,
		Postgres: pg,
		Redis:    rdb,
	})

	// 6. Start HTTP Server in background goroutine
	serverErrChan := make(chan error, 1)
	go func() {
		if err := srv.Start(); err != nil {
			serverErrChan <- err
		}
	}()

	// 7. Setup Signal Catching for Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrChan:
		appLogger.Fatal(err, "HTTP server encountered fatal runtime error")
	case sig := <-quit:
		appLogger.Info("Shutdown signal received", map[string]interface{}{
			"signal": sig.String(),
		})
	}

	// 8. Graceful Shutdown Sequence
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer shutdownCancel()

	appLogger.Info("Initiating graceful shutdown...", map[string]interface{}{
		"timeout": cfg.HTTP.ShutdownTimeout.String(),
	})

	if err := srv.Shutdown(shutdownCtx); err != nil {
		appLogger.Error(err, "HTTP server graceful shutdown failed")
	}

	appLogger.Info("Application shutdown completed successfully")
}
