package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goRedis "github.com/redis/go-redis/v9"
	"link-shortener/internal/features/urls/domain"
	infraRedis "link-shortener/internal/shared/infrastructure/redis"
)

const (
	urlKeyPrefix    = "url:redirect:"
	notFoundPrefix  = "url:redirect:404:"
	defaultCacheTTL = 24 * time.Hour
	notFoundTTL     = 60 * time.Second
)

// URLCache implements domain.URLCache backed by Redis.
type URLCache struct {
	redisClient infraRedis.Client
}

// NewURLCache creates a new Redis URLCache adapter.
func NewURLCache(redisClient infraRedis.Client) *URLCache {
	return &URLCache{redisClient: redisClient}
}

// Get retrieves a cached URL from Redis.
func (c *URLCache) Get(ctx context.Context, shortCode string) (*domain.CachedURL, error) {
	key := urlKeyPrefix + shortCode
	val, err := c.redisClient.Get(ctx, key)
	if err != nil {
		if errors.Is(err, goRedis.Nil) {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("redis error during URL get: %w", err)
	}

	var cached domain.CachedURL
	if err := json.Unmarshal([]byte(val), &cached); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached URL: %w", err)
	}

	return &cached, nil
}

// Set stores a ShortURL in Redis with dynamic TTL.
func (c *URLCache) Set(ctx context.Context, url *domain.ShortURL, ttl time.Duration) error {
	key := urlKeyPrefix + url.ShortCode

	// Calculate appropriate TTL
	if ttl <= 0 {
		ttl = defaultCacheTTL
	}
	if url.ExpiresAt != nil {
		remaining := time.Until(*url.ExpiresAt)
		if remaining <= 0 {
			return nil // Already expired, do not cache
		}
		if remaining < ttl {
			ttl = remaining
		}
	}

	cached := domain.CachedURL{
		ID:          url.ID,
		OriginalURL: url.OriginalURL,
		IsActive:    url.IsActive,
		ExpiresAt:   url.ExpiresAt,
	}

	data, err := json.Marshal(cached)
	if err != nil {
		return fmt.Errorf("failed to marshal URL for cache: %w", err)
	}

	if err := c.redisClient.Set(ctx, key, string(data), ttl); err != nil {
		return fmt.Errorf("failed to set URL in redis: %w", err)
	}

	// Clear any negative lookup cache entry
	_, _ = c.redisClient.Del(ctx, notFoundPrefix+url.ShortCode)

	return nil
}

// Delete removes a URL from Redis cache (invalidation).
func (c *URLCache) Delete(ctx context.Context, shortCode string) error {
	key := urlKeyPrefix + shortCode
	_, err := c.redisClient.Del(ctx, key)
	if err != nil {
		return fmt.Errorf("failed to delete URL cache: %w", err)
	}
	return nil
}

// SetNotFound sets a short-lived negative cache entry (anti-stampede).
func (c *URLCache) SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = notFoundTTL
	}
	key := notFoundPrefix + shortCode
	return c.redisClient.Set(ctx, key, "1", ttl)
}

// IsNotFound checks if a short code is flagged in the negative lookup cache.
func (c *URLCache) IsNotFound(ctx context.Context, shortCode string) bool {
	key := notFoundPrefix + shortCode
	exists, err := c.redisClient.Exists(ctx, key)
	return err == nil && exists > 0
}
