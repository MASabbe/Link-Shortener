package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"link-shortener/internal/features/urls/domain"
	sharedDomain "link-shortener/internal/shared/domain"
)

// URLRepository implements domain.URLRepository using PostgreSQL.
type URLRepository struct {
	pool *pgxpool.Pool
}

// NewURLRepository creates a new PostgreSQL URLRepository.
func NewURLRepository(pool *pgxpool.Pool) *URLRepository {
	return &URLRepository{pool: pool}
}

// Create persists a new shortened URL record.
func (r *URLRepository) Create(ctx context.Context, u *domain.ShortURL) error {
	query := `
		INSERT INTO urls (
			id, user_id, original_url, short_code, title, is_custom, is_active, clicks_count, expires_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	now := time.Now().UTC()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	if u.UpdatedAt.IsZero() {
		u.UpdatedAt = now
	}

	_, err := r.pool.Exec(ctx, query,
		u.ID,
		u.UserID,
		u.OriginalURL,
		u.ShortCode,
		u.Title,
		u.IsCustom,
		u.IsActive,
		u.ClicksCount,
		u.ExpiresAt,
		u.CreatedAt,
		u.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert short URL: %w", err)
	}

	return nil
}

// GetByID retrieves a short URL by its UUID.
func (r *URLRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.ShortURL, error) {
	query := `
		SELECT id, user_id, original_url, short_code, title, is_custom, is_active, clicks_count, expires_at, created_at, updated_at, deleted_at
		FROM urls
		WHERE id = $1 AND deleted_at IS NULL
	`
	row := r.pool.QueryRow(ctx, query, id)

	var u domain.ShortURL
	var title *string
	err := row.Scan(
		&u.ID,
		&u.UserID,
		&u.OriginalURL,
		&u.ShortCode,
		&title,
		&u.IsCustom,
		&u.IsActive,
		&u.ClicksCount,
		&u.ExpiresAt,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharedDomain.NewNotFoundError("Short URL not found")
		}
		return nil, fmt.Errorf("failed to query URL by id: %w", err)
	}

	if title != nil {
		u.Title = *title
	}

	return &u, nil
}

// GetByShortCode retrieves an active short URL by its short code / alias.
func (r *URLRepository) GetByShortCode(ctx context.Context, shortCode string) (*domain.ShortURL, error) {
	query := `
		SELECT id, user_id, original_url, short_code, title, is_custom, is_active, clicks_count, expires_at, created_at, updated_at, deleted_at
		FROM urls
		WHERE short_code = $1 AND deleted_at IS NULL
	`
	row := r.pool.QueryRow(ctx, query, shortCode)

	var u domain.ShortURL
	var title *string
	err := row.Scan(
		&u.ID,
		&u.UserID,
		&u.OriginalURL,
		&u.ShortCode,
		&title,
		&u.IsCustom,
		&u.IsActive,
		&u.ClicksCount,
		&u.ExpiresAt,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharedDomain.NewNotFoundError("Short URL not found")
		}
		return nil, fmt.Errorf("failed to query URL by short code: %w", err)
	}

	if title != nil {
		u.Title = *title
	}

	return &u, nil
}

// ListByUserID returns paginated short URLs owned by a specific user.
func (r *URLRepository) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int, search string) ([]*domain.ShortURL, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	var countQuery string
	var listQuery string
	var countArgs []interface{}
	var listArgs []interface{}

	if search != "" {
		searchPattern := "%" + search + "%"
		countQuery = `
			SELECT COUNT(*) FROM urls
			WHERE user_id = $1 AND deleted_at IS NULL
			  AND (title ILIKE $2 OR original_url ILIKE $2 OR short_code ILIKE $2)
		`
		countArgs = []interface{}{userID, searchPattern}

		listQuery = `
			SELECT id, user_id, original_url, short_code, title, is_custom, is_active, clicks_count, expires_at, created_at, updated_at, deleted_at
			FROM urls
			WHERE user_id = $1 AND deleted_at IS NULL
			  AND (title ILIKE $2 OR original_url ILIKE $2 OR short_code ILIKE $2)
			ORDER BY created_at DESC
			LIMIT $3 OFFSET $4
		`
		listArgs = []interface{}{userID, searchPattern, limit, offset}
	} else {
		countQuery = `SELECT COUNT(*) FROM urls WHERE user_id = $1 AND deleted_at IS NULL`
		countArgs = []interface{}{userID}

		listQuery = `
			SELECT id, user_id, original_url, short_code, title, is_custom, is_active, clicks_count, expires_at, created_at, updated_at, deleted_at
			FROM urls
			WHERE user_id = $1 AND deleted_at IS NULL
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`
		listArgs = []interface{}{userID, limit, offset}
	}

	// 1. Get total count
	var totalCount int64
	err := r.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count user URLs: %w", err)
	}

	// 2. Fetch page rows
	rows, err := r.pool.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query user URLs: %w", err)
	}
	defer rows.Close()

	var urls []*domain.ShortURL
	for rows.Next() {
		var u domain.ShortURL
		var title *string
		err := rows.Scan(
			&u.ID,
			&u.UserID,
			&u.OriginalURL,
			&u.ShortCode,
			&title,
			&u.IsCustom,
			&u.IsActive,
			&u.ClicksCount,
			&u.ExpiresAt,
			&u.CreatedAt,
			&u.UpdatedAt,
			&u.DeletedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan URL row: %w", err)
		}
		if title != nil {
			u.Title = *title
		}
		urls = append(urls, &u)
	}

	return urls, totalCount, nil
}

// Update modifies an existing URL record owned by a specific user.
func (r *URLRepository) Update(ctx context.Context, u *domain.ShortURL) error {
	query := `
		UPDATE urls
		SET original_url = $1, title = $2, is_active = $3, expires_at = $4, updated_at = $5
		WHERE id = $6 AND user_id = $7 AND deleted_at IS NULL
	`
	u.UpdatedAt = time.Now().UTC()
	cmd, err := r.pool.Exec(ctx, query,
		u.OriginalURL,
		u.Title,
		u.IsActive,
		u.ExpiresAt,
		u.UpdatedAt,
		u.ID,
		u.UserID,
	)
	if err != nil {
		return fmt.Errorf("failed to update URL: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return sharedDomain.NewNotFoundError("Short URL not found or unauthorized")
	}

	return nil
}

// Delete soft-deletes a URL record owned by a specific user.
func (r *URLRepository) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	query := `
		UPDATE urls
		SET deleted_at = NOW()
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
	`
	cmd, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to soft delete URL: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return sharedDomain.NewNotFoundError("Short URL not found or unauthorized")
	}

	return nil
}

// ExistsByShortCode checks if an active short code / alias already exists in the database.
func (r *URLRepository) ExistsByShortCode(ctx context.Context, shortCode string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM urls WHERE short_code = $1 AND deleted_at IS NULL)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, shortCode).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check short code existence: %w", err)
	}
	return exists, nil
}
