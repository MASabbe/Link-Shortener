package domain

import (
	"context"
	"time"
)

// RedirectRepository defines the database query interface for URL resolution.
type RedirectRepository interface {
	GetByShortCode(ctx context.Context, shortCode string) (*CachedRedirect, error)
}

// RedirectCache defines the cache-aside interface for high-performance redirect lookups.
type RedirectCache interface {
	Get(ctx context.Context, shortCode string) (*CachedRedirect, error)
	Set(ctx context.Context, shortCode string, redirect *CachedRedirect, ttl time.Duration) error
	SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error
	IsNotFound(ctx context.Context, shortCode string) bool
}

// ClickEventPublisher defines the asynchronous click analytics publisher contract.
type ClickEventPublisher interface {
	Publish(ctx context.Context, event ClickEvent) error
	Close() error
}
