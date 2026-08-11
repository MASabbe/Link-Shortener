package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/features/redirects/domain"
	sharedDomain "link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

type mockRedirectRepo struct {
	urls        map[string]*domain.CachedRedirect
	shouldError bool
}

func newMockRedirectRepo() *mockRedirectRepo {
	return &mockRedirectRepo{urls: make(map[string]*domain.CachedRedirect)}
}

func (m *mockRedirectRepo) GetByShortCode(ctx context.Context, shortCode string) (*domain.CachedRedirect, error) {
	if m.shouldError {
		return nil, errors.New("database connection failure")
	}
	u, exists := m.urls[shortCode]
	if !exists {
		return nil, sharedDomain.NewNotFoundError("Short URL not found")
	}
	return u, nil
}

type mockRedirectCache struct {
	cached      map[string]*domain.CachedRedirect
	notFounds   map[string]bool
	shouldError bool
}

func newMockRedirectCache() *mockRedirectCache {
	return &mockRedirectCache{
		cached:    make(map[string]*domain.CachedRedirect),
		notFounds: make(map[string]bool),
	}
}

func (m *mockRedirectCache) Get(ctx context.Context, shortCode string) (*domain.CachedRedirect, error) {
	if m.shouldError {
		return nil, errors.New("redis timeout")
	}
	return m.cached[shortCode], nil
}

func (m *mockRedirectCache) Set(ctx context.Context, shortCode string, redirect *domain.CachedRedirect, ttl time.Duration) error {
	if m.shouldError {
		return errors.New("redis set error")
	}
	m.cached[shortCode] = redirect
	return nil
}

func (m *mockRedirectCache) SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error {
	m.notFounds[shortCode] = true
	return nil
}

func (m *mockRedirectCache) IsNotFound(ctx context.Context, shortCode string) bool {
	return m.notFounds[shortCode]
}

type mockClickPublisher struct {
	published []domain.ClickEvent
	fail      bool
}

func (m *mockClickPublisher) Publish(ctx context.Context, event domain.ClickEvent) error {
	if m.fail {
		return errors.New("publisher buffer full")
	}
	m.published = append(m.published, event)
	return nil
}

func (m *mockClickPublisher) Close() error {
	return nil
}

func TestRedirectUseCase(t *testing.T) {
	ctx := context.Background()
	log := logger.NewNop()
	meta := domain.ClickEventMetadata{
		IPAddress: "192.0.2.1",
		UserAgent: "Mozilla/5.0",
		Referer:   "https://google.com",
	}

	t.Run("Cache Hit returns destination immediately and publishes analytics", func(t *testing.T) {
		repo := newMockRedirectRepo()
		cache := newMockRedirectCache()
		pub := &mockClickPublisher{}
		uc := NewRedirectUseCase(repo, cache, pub, log)

		urlID := uuid.New()
		cache.cached["fast-code"] = &domain.CachedRedirect{
			ID:          urlID,
			OriginalURL: "https://example.com/fast",
			IsActive:    true,
		}

		dest, err := uc.ResolveRedirect(ctx, "fast-code", meta)
		require.NoError(t, err)
		assert.Equal(t, "https://example.com/fast", dest)

		// Analytics emitted
		require.Len(t, pub.published, 1)
		assert.Equal(t, "fast-code", pub.published[0].ShortCode)
		assert.Equal(t, urlID, pub.published[0].URLID)
	})

	t.Run("Cache Miss queries database, populates Redis, and redirects", func(t *testing.T) {
		repo := newMockRedirectRepo()
		cache := newMockRedirectCache()
		pub := &mockClickPublisher{}
		uc := NewRedirectUseCase(repo, cache, pub, log)

		urlID := uuid.New()
		repo.urls["miss-code"] = &domain.CachedRedirect{
			ID:          urlID,
			OriginalURL: "https://example.com/from-db",
			IsActive:    true,
		}

		dest, err := uc.ResolveRedirect(ctx, "miss-code", meta)
		require.NoError(t, err)
		assert.Equal(t, "https://example.com/from-db", dest)

		// Check cache populated
		assert.NotNil(t, cache.cached["miss-code"])
		assert.Equal(t, "https://example.com/from-db", cache.cached["miss-code"].OriginalURL)

		// Check analytics emitted
		require.Len(t, pub.published, 1)
	})

	t.Run("Redis Failure falls back to database without failing", func(t *testing.T) {
		repo := newMockRedirectRepo()
		cache := newMockRedirectCache()
		cache.shouldError = true // Simulate Redis outage
		pub := &mockClickPublisher{}
		uc := NewRedirectUseCase(repo, cache, pub, log)

		repo.urls["fallback-code"] = &domain.CachedRedirect{
			ID:          uuid.New(),
			OriginalURL: "https://example.com/fallback",
			IsActive:    true,
		}

		dest, err := uc.ResolveRedirect(ctx, "fallback-code", meta)
		require.NoError(t, err, "Redirect must succeed despite Redis outage")
		assert.Equal(t, "https://example.com/fallback", dest)
	})

	t.Run("Expired URL in Cache returns 410 Gone", func(t *testing.T) {
		repo := newMockRedirectRepo()
		cache := newMockRedirectCache()
		pub := &mockClickPublisher{}
		uc := NewRedirectUseCase(repo, cache, pub, log)

		past := time.Now().UTC().Add(-1 * time.Hour)
		cache.cached["expired-code"] = &domain.CachedRedirect{
			ID:          uuid.New(),
			OriginalURL: "https://example.com/expired",
			IsActive:    true,
			ExpiresAt:   &past,
		}

		_, err := uc.ResolveRedirect(ctx, "expired-code", meta)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeResourceExpired, appErr.Code())
		assert.Equal(t, 410, appErr.HTTPStatus())
	})

	t.Run("Disabled URL in Cache returns 410 Gone", func(t *testing.T) {
		repo := newMockRedirectRepo()
		cache := newMockRedirectCache()
		pub := &mockClickPublisher{}
		uc := NewRedirectUseCase(repo, cache, pub, log)

		cache.cached["disabled-code"] = &domain.CachedRedirect{
			ID:          uuid.New(),
			OriginalURL: "https://example.com/disabled",
			IsActive:    false,
		}

		_, err := uc.ResolveRedirect(ctx, "disabled-code", meta)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeResourceInactive, appErr.Code())
		assert.Equal(t, 410, appErr.HTTPStatus())
	})

	t.Run("Non-existent URL sets negative cache and returns 404", func(t *testing.T) {
		repo := newMockRedirectRepo()
		cache := newMockRedirectCache()
		pub := &mockClickPublisher{}
		uc := NewRedirectUseCase(repo, cache, pub, log)

		_, err := uc.ResolveRedirect(ctx, "unknown-code", meta)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeNotFound, appErr.Code())

		// Check negative cache was set
		assert.True(t, cache.IsNotFound(ctx, "unknown-code"))

		// Subsequent call hits negative cache immediately without DB query
		_, err = uc.ResolveRedirect(ctx, "unknown-code", meta)
		require.Error(t, err)
	})

	t.Run("Database Failure returns internal error", func(t *testing.T) {
		repo := newMockRedirectRepo()
		repo.shouldError = true
		cache := newMockRedirectCache()
		pub := &mockClickPublisher{}
		uc := NewRedirectUseCase(repo, cache, pub, log)

		_, err := uc.ResolveRedirect(ctx, "db-error-code", meta)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "database connection failure")
	})

	t.Run("Analytics Failure does NOT fail redirect", func(t *testing.T) {
		repo := newMockRedirectRepo()
		cache := newMockRedirectCache()
		pub := &mockClickPublisher{fail: true}
		uc := NewRedirectUseCase(repo, cache, pub, log)

		cache.cached["analytics-fail-code"] = &domain.CachedRedirect{
			ID:          uuid.New(),
			OriginalURL: "https://example.com/ok",
			IsActive:    true,
		}

		dest, err := uc.ResolveRedirect(ctx, "analytics-fail-code", meta)
		require.NoError(t, err, "Redirect must succeed even if analytics publisher fails")
		assert.Equal(t, "https://example.com/ok", dest)
	})

	t.Run("Reserved System Alias is rejected by format validator", func(t *testing.T) {
		repo := newMockRedirectRepo()
		cache := newMockRedirectCache()
		pub := &mockClickPublisher{}
		uc := NewRedirectUseCase(repo, cache, pub, log)

		_, err := uc.ResolveRedirect(ctx, "admin", meta)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeInvalidInput, appErr.Code())
	})
}
