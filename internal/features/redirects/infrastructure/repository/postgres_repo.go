package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"link-shortener/internal/features/redirects/domain"
	sharedDomain "link-shortener/internal/shared/domain"
)

// PostgresRedirectRepo implements domain.RedirectRepository querying PostgreSQL.
type PostgresRedirectRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresRedirectRepo creates a new PostgresRedirectRepo.
func NewPostgresRedirectRepo(pool *pgxpool.Pool) *PostgresRedirectRepo {
	return &PostgresRedirectRepo{pool: pool}
}

// GetByShortCode retrieves only the minimal columns needed for redirect resolution.
func (r *PostgresRedirectRepo) GetByShortCode(ctx context.Context, shortCode string) (*domain.CachedRedirect, error) {
	query := `
		SELECT id, original_url, is_active, expires_at
		FROM urls
		WHERE short_code = $1 AND deleted_at IS NULL
	`
	row := r.pool.QueryRow(ctx, query, shortCode)

	var redirect domain.CachedRedirect
	err := row.Scan(
		&redirect.ID,
		&redirect.OriginalURL,
		&redirect.IsActive,
		&redirect.ExpiresAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharedDomain.NewNotFoundError("Short URL not found")
		}
		return nil, fmt.Errorf("failed to query short URL by code: %w", err)
	}

	return &redirect, nil
}
