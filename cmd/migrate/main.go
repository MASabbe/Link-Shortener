package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"link-shortener/internal/config"
	"link-shortener/internal/shared/infrastructure/database"
	"link-shortener/internal/shared/infrastructure/logger"
)

func main() {
	var (
		action    = flag.String("action", "up", "Migration action: up, down, or status")
		sourceDir = flag.String("dir", "migrations", "Path to migrations directory")
	)
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Config error: %v\n", err)
		os.Exit(1)
	}

	appLogger := logger.New(cfg.Logger, cfg.App)
	ctx := context.Background()

	pg, err := database.NewPostgres(ctx, cfg.Postgres, appLogger)
	if err != nil {
		appLogger.Fatal(err, "Failed to connect to PostgreSQL")
	}
	defer pg.Close()

	migrator := database.NewMigrator(pg.Pool(), *sourceDir, appLogger)

	switch *action {
	case "up":
		count, err := migrator.Up(ctx)
		if err != nil {
			appLogger.Fatal(err, "Migration up failed")
		}
		appLogger.Info(fmt.Sprintf("Applied %d migration(s)", count))

	case "down":
		err := migrator.Down(ctx)
		if err != nil {
			appLogger.Fatal(err, "Migration down failed")
		}
		appLogger.Info("Rollback completed")

	case "status":
		applied, err := migrator.GetAppliedVersions(ctx)
		if err != nil {
			appLogger.Fatal(err, "Failed to retrieve migration status")
		}
		appLogger.Info(fmt.Sprintf("Found %d applied migration(s)", len(applied)), map[string]interface{}{
			"applied_versions": applied,
		})

	default:
		fmt.Printf("Unknown action: %s. Supported actions: up, down, status\n", *action)
		os.Exit(1)
	}
}
