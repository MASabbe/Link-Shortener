package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"link-shortener/internal/shared/infrastructure/logger"
)

// MigrationFile represents a parsed migration SQL file.
type MigrationFile struct {
	Version   int
	Name      string
	Direction string // "up" or "down"
	FilePath  string
}

// Migrator manages applying and rolling back SQL migrations.
type Migrator struct {
	pool      *pgxpool.Pool
	log       *logger.Logger
	sourceDir string
}

// NewMigrator initializes a Migrator.
func NewMigrator(pool *pgxpool.Pool, sourceDir string, log *logger.Logger) *Migrator {
	return &Migrator{
		pool:      pool,
		sourceDir: sourceDir,
		log:       log,
	}
}

// InitSchema ensures the schema_migrations tracking table exists.
func (m *Migrator) InitSchema(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`
	_, err := m.pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}
	return nil
}

// GetAppliedVersions returns all migration versions currently applied in the database.
func (m *Migrator) GetAppliedVersions(ctx context.Context) (map[int]time.Time, error) {
	if err := m.InitSchema(ctx); err != nil {
		return nil, err
	}

	rows, err := m.pool.Query(ctx, "SELECT version, applied_at FROM schema_migrations ORDER BY version ASC")
	if err != nil {
		return nil, fmt.Errorf("failed to query applied migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[int]time.Time)
	for rows.Next() {
		var version int
		var appliedAt time.Time
		if err := rows.Scan(&version, &appliedAt); err != nil {
			return nil, err
		}
		applied[version] = appliedAt
	}
	return applied, nil
}

// Up runs all unapplied "up" migrations in chronological order.
func (m *Migrator) Up(ctx context.Context) (int, error) {
	applied, err := m.GetAppliedVersions(ctx)
	if err != nil {
		return 0, err
	}

	files, err := m.loadFiles("up")
	if err != nil {
		return 0, err
	}

	appliedCount := 0
	for _, f := range files {
		if _, exists := applied[f.Version]; exists {
			continue // Already applied
		}

		m.log.Info("Applying migration...", map[string]interface{}{
			"version": f.Version,
			"name":    f.Name,
		})

		content, err := os.ReadFile(f.FilePath)
		if err != nil {
			return appliedCount, fmt.Errorf("failed to read migration file %s: %w", f.FilePath, err)
		}

		// Execute migration inside a transaction
		tx, err := m.pool.Begin(ctx)
		if err != nil {
			return appliedCount, fmt.Errorf("failed to start transaction for migration %d: %w", f.Version, err)
		}

		if _, err := tx.Exec(ctx, string(content)); err != nil {
			_ = tx.Rollback(ctx)
			return appliedCount, fmt.Errorf("migration %d failed: %w", f.Version, err)
		}

		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version, name, applied_at) VALUES ($1, $2, NOW())", f.Version, f.Name); err != nil {
			_ = tx.Rollback(ctx)
			return appliedCount, fmt.Errorf("failed to record migration %d: %w", f.Version, err)
		}

		if err := tx.Commit(ctx); err != nil {
			return appliedCount, fmt.Errorf("failed to commit migration %d: %w", f.Version, err)
		}

		m.log.Info("Migration applied successfully", map[string]interface{}{
			"version": f.Version,
			"name":    f.Name,
		})
		appliedCount++
	}

	return appliedCount, nil
}

// Down rolls back the single most recently applied migration.
func (m *Migrator) Down(ctx context.Context) error {
	applied, err := m.GetAppliedVersions(ctx)
	if err != nil {
		return err
	}

	if len(applied) == 0 {
		m.log.Info("No migrations to roll back")
		return nil
	}

	// Find highest applied version
	var latestVersion int
	for v := range applied {
		if v > latestVersion {
			latestVersion = v
		}
	}

	downFiles, err := m.loadFiles("down")
	if err != nil {
		return err
	}

	var targetFile *MigrationFile
	for _, f := range downFiles {
		if f.Version == latestVersion {
			targetFile = &f
			break
		}
	}

	if targetFile == nil {
		return fmt.Errorf("corresponding down migration file for version %d not found", latestVersion)
	}

	m.log.Info("Rolling back migration...", map[string]interface{}{
		"version": targetFile.Version,
		"name":    targetFile.Name,
	})

	content, err := os.ReadFile(targetFile.FilePath)
	if err != nil {
		return fmt.Errorf("failed to read down migration file %s: %w", targetFile.FilePath, err)
	}

	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}

	if _, err := tx.Exec(ctx, string(content)); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("rollback of migration %d failed: %w", targetFile.Version, err)
	}

	if _, err := tx.Exec(ctx, "DELETE FROM schema_migrations WHERE version = $1", targetFile.Version); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("failed to delete migration record %d: %w", targetFile.Version, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit rollback transaction: %w", err)
	}

	m.log.Info("Rollback completed successfully", map[string]interface{}{
		"version": targetFile.Version,
	})

	return nil
}

func (m *Migrator) loadFiles(direction string) ([]MigrationFile, error) {
	entries, err := os.ReadDir(m.sourceDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory %s: %w", m.sourceDir, err)
	}

	var files []MigrationFile
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, "."+direction+".sql") {
			continue
		}

		parts := strings.Split(name, "_")
		if len(parts) < 2 {
			continue
		}

		version, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}

		files = append(files, MigrationFile{
			Version:   version,
			Name:      name,
			Direction: direction,
			FilePath:  filepath.Join(m.sourceDir, name),
		})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Version < files[j].Version
	})

	return files, nil
}
