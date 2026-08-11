package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goRedis "github.com/redis/go-redis/v9"
	"link-shortener/internal/features/redirects/domain"
	infraRedis "link-shortener/internal/shared/infrastructure/redis"
)

const (
	redirectKeyPrefix   = "url:redirect:"
	notFoundKeyPrefix   = "url:redirect:404:"
	defaultRedirectTTL  = 24 * time.Hour
	notFoundNegativeTTL = 60 * time.Second
)

// RedisRedirectCache implements domain.RedirectCache backed by Redis.
type RedisRedirectCache struct {
	redisClient infraRedis.Client
}

// NewRedisRedirectCache creates a new RedisRedirectCache adapter.
func NewRedisRedirectCache(redisClient infraRedis.Client) *RedisRedirectCache {
	return &RedisRedirectCache{redisClient: redisClient}
}

// Get retrieves the minimal cached redirect payload from Redis.
func (c *RedisRedirectCache) Get(ctx context.Context, shortCode string) (*domain.CachedRedirect, error) {
	key := redirectKeyPrefix + shortCode
	val, err := c.redisClient.Get(ctx, key)
	if err != nil {
		if errors.Is(err, goRedis.Nil) {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("redis get error: %w", err)
	}

	var cached domain.CachedRedirect
	if err := json.Unmarshal([]byte(val), &cached); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached redirect: %w", err)
	}

	return &cached, nil
}

// Set persists a redirect payload to Redis with dynamic TTL bounded by URL expiration.
func (c *RedisRedirectCache) Set(ctx context.Context, shortCode string, redirect *domain.CachedRedirect, ttl time.Duration) error {
	key := redirectKeyPrefix + shortCode

	if ttl <= 0 {
		ttl = defaultRedirectTTL
	}
	if redirect.ExpiresAt != nil {
		remaining := time.Until(*redirect.ExpiresAt)
		if remaining <= 0 {
			return nil // Already expired, do not cache
		}
		if remaining < ttl {
			ttl = remaining
		}
	}

	data, err := json.Marshal(redirect)
	if err != nil {
		return fmt.Errorf("failed to marshal redirect: %w", err)
	}

	if err := c.redisClient.Set(ctx, key, string(data), ttl); err != nil {
		return fmt.Errorf("redis set error: %w", err)
	}

	// Evict negative lookup entry if present
	_, _ = c.redisClient.Del(ctx, notFoundKeyPrefix+shortCode)

	return nil
}

// SetNotFound sets a short-lived anti-stampede negative cache entry.
func (c *RedisRedirectCache) SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = notFoundNegativeTTL
	}
	key := notFoundKeyPrefix + shortCode
	return c.redisClient.Set(ctx, key, "1", ttl)
}

// IsNotFound checks if the short code is flagged in the negative lookup cache.
func (c *RedisRedirectCache) IsNotFound(ctx context.Context, shortCode string) bool {
	key := notFoundKeyPrefix + shortCode
	exists, err := c.redisClient.Exists(ctx, key)
	return err == nil && exists > 0
}
