package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// CachedURL represents the lightweight URL payload stored in Redis.
type CachedURL struct {
	ID          uuid.UUID  `json:"id"`
	OriginalURL string     `json:"original_url"`
	IsActive    bool       `json:"is_active"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// URLCache defines the cache-aside interface for URL lookups and invalidation.
type URLCache interface {
	Get(ctx context.Context, shortCode string) (*CachedURL, error)
	Set(ctx context.Context, url *ShortURL, ttl time.Duration) error
	Delete(ctx context.Context, shortCode string) error
	SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error
	IsNotFound(ctx context.Context, shortCode string) bool
}
