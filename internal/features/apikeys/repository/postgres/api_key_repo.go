package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"link-shortener/internal/features/apikeys/domain"
	sharedDomain "link-shortener/internal/shared/domain"
)

// PostgresAPIKeyRepo implements domain.APIKeyRepository with PostgreSQL.
type PostgresAPIKeyRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresAPIKeyRepo creates a new PostgresAPIKeyRepo.
func NewPostgresAPIKeyRepo(pool *pgxpool.Pool) *PostgresAPIKeyRepo {
	return &PostgresAPIKeyRepo{pool: pool}
}

// Create inserts a new API key record.
func (r *PostgresAPIKeyRepo) Create(ctx context.Context, key *domain.APIKey) error {
	query := `
		INSERT INTO api_keys (
			id, user_id, name, key_prefix, key_hash, scopes, rate_limit_rpm, is_active, expires_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.pool.Exec(ctx, query,
		key.ID,
		key.UserID,
		key.Name,
		key.KeyPrefix,
		key.KeyHash,
		key.Scopes,
		key.RateLimitRPM,
		key.IsActive,
		key.ExpiresAt,
		key.CreatedAt,
		key.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert api key: %w", err)
	}
	return nil
}

// GetByID retrieves an API key by its unique identifier and owner ID.
func (r *PostgresAPIKeyRepo) GetByID(ctx context.Context, id, userID uuid.UUID) (*domain.APIKey, error) {
	query := `
		SELECT id, user_id, name, key_prefix, key_hash, scopes, rate_limit_rpm, is_active, expires_at, last_used_at, created_at, updated_at
		FROM api_keys
		WHERE id = $1 AND user_id = $2
	`
	var k domain.APIKey
	err := r.pool.QueryRow(ctx, query, id, userID).Scan(
		&k.ID,
		&k.UserID,
		&k.Name,
		&k.KeyPrefix,
		&k.KeyHash,
		&k.Scopes,
		&k.RateLimitRPM,
		&k.IsActive,
		&k.ExpiresAt,
		&k.LastUsedAt,
		&k.CreatedAt,
		&k.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharedDomain.NewNotFoundError("API key not found")
		}
		return nil, fmt.Errorf("failed to query api key: %w", err)
	}
	return &k, nil
}

// GetByHash finds an active API key by its secret SHA-256 hash.
func (r *PostgresAPIKeyRepo) GetByHash(ctx context.Context, keyHash string) (*domain.APIKey, error) {
	query := `
		SELECT id, user_id, name, key_prefix, key_hash, scopes, rate_limit_rpm, is_active, expires_at, last_used_at, created_at, updated_at
		FROM api_keys
		WHERE key_hash = $1 AND is_active = true
	`
	var k domain.APIKey
	err := r.pool.QueryRow(ctx, query, keyHash).Scan(
		&k.ID,
		&k.UserID,
		&k.Name,
		&k.KeyPrefix,
		&k.KeyHash,
		&k.Scopes,
		&k.RateLimitRPM,
		&k.IsActive,
		&k.ExpiresAt,
		&k.LastUsedAt,
		&k.CreatedAt,
		&k.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharedDomain.NewUnauthorizedError("Invalid or inactive API key")
		}
		return nil, fmt.Errorf("failed to query api key by hash: %w", err)
	}
	return &k, nil
}

// ListByUserID returns all API keys owned by the user.
func (r *PostgresAPIKeyRepo) ListByUserID(ctx context.Context, userID uuid.UUID) ([]domain.APIKey, error) {
	query := `
		SELECT id, user_id, name, key_prefix, scopes, rate_limit_rpm, is_active, expires_at, last_used_at, created_at, updated_at
		FROM api_keys
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query api keys list: %w", err)
	}
	defer rows.Close()

	var keys []domain.APIKey
	for rows.Next() {
		var k domain.APIKey
		err := rows.Scan(
			&k.ID,
			&k.UserID,
			&k.Name,
			&k.KeyPrefix,
			&k.Scopes,
			&k.RateLimitRPM,
			&k.IsActive,
			&k.ExpiresAt,
			&k.LastUsedAt,
			&k.CreatedAt,
			&k.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan api key: %w", err)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

// Revoke deactivates an API key.
func (r *PostgresAPIKeyRepo) Revoke(ctx context.Context, id, userID uuid.UUID) error {
	query := `
		UPDATE api_keys
		SET is_active = false, updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND is_active = true
	`
	res, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to revoke api key: %w", err)
	}
	if res.RowsAffected() == 0 {
		return sharedDomain.NewNotFoundError("API key not found or already revoked")
	}
	return nil
}

// TouchLastUsed asynchronously updates last_used_at timestamp.
func (r *PostgresAPIKeyRepo) TouchLastUsed(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE api_keys SET last_used_at = NOW() WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
