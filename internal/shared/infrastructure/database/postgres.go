package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"link-shortener/internal/config"
	"link-shortener/internal/shared/infrastructure/logger"
)

// DBTX defines the minimal interface for executing queries against a pool or an active transaction.
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (commandTag pgconn.CommandTag, err error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Postgres is a thread-safe wrapper around pgxpool.Pool.
type Postgres struct {
	pool *pgxpool.Pool
	log  *logger.Logger
}

// NewPostgres initializes a new PostgreSQL connection pool configured for high concurrency.
func NewPostgres(ctx context.Context, cfg config.PostgresConfig, log *logger.Logger) (*Postgres, error) {
	connStr := cfg.ConnectionString()

	poolConfig, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, fmt.Errorf("unable to parse postgres config: %w", err)
	}

	// Configure connection pool parameters
	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod

	// Configure runtime query timeout
	if cfg.StatementTimeout > 0 {
		poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = fmt.Sprintf("%d", cfg.StatementTimeout.Milliseconds())
	}

	// Create pool with context timeout
	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(dialCtx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create postgres connection pool: %w", err)
	}

	// Ping database to verify initial connectivity
	if err := pool.Ping(dialCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping postgres database: %w", err)
	}

	log.Info("PostgreSQL connection pool established successfully", map[string]interface{}{
		"max_conns": cfg.MaxConns,
		"min_conns": cfg.MinConns,
		"database":  cfg.Database,
	})

	return &Postgres{
		pool: pool,
		log:  log,
	}, nil
}

// Pool returns the underlying pgxpool.Pool.
func (p *Postgres) Pool() *pgxpool.Pool {
	return p.pool
}

// Ping checks if the PostgreSQL database is alive and reachable.
func (p *Postgres) Ping(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return p.pool.Ping(pingCtx)
}

// Close gracefully closes all connections in the pool.
func (p *Postgres) Close() {
	if p.pool != nil {
		p.log.Info("Closing PostgreSQL connection pool")
		p.pool.Close()
	}
}

// Stats returns connection pool statistics for monitoring.
func (p *Postgres) Stats() *pgxpool.Stat {
	return p.pool.Stat()
}
