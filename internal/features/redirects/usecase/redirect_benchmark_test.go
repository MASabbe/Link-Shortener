package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/features/redirects/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

type failingRedirectCache struct{}

func (f *failingRedirectCache) Get(ctx context.Context, shortCode string) (*domain.CachedRedirect, error) {
	return nil, errors.New("redis connection refused")
}
func (f *failingRedirectCache) Set(ctx context.Context, shortCode string, redirect *domain.CachedRedirect, ttl time.Duration) error {
	return errors.New("redis connection refused")
}
func (f *failingRedirectCache) SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error {
	return errors.New("redis connection refused")
}
func (f *failingRedirectCache) IsNotFound(ctx context.Context, shortCode string) bool {
	return false
}

func BenchmarkRedirect_CacheHit(b *testing.B) {
	repo := newMockRedirectRepo()
	cache := newMockRedirectCache()
	pub := &mockClickPublisher{}
	log := logger.NewNop()
	uc := NewRedirectUseCase(repo, cache, pub, log)

	cache.cached["bench-code"] = &domain.CachedRedirect{
		ID:          uuid.New(),
		OriginalURL: "https://example.com/bench",
		IsActive:    true,
	}

	ctx := context.Background()
	meta := domain.ClickEventMetadata{
		IPAddress: "127.0.0.1",
		UserAgent: "BenchAgent/1.0",
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = uc.ResolveRedirect(ctx, "bench-code", meta)
	}
}

func BenchmarkRedirect_CacheMiss(b *testing.B) {
	repo := newMockRedirectRepo()
	cache := newMockRedirectCache()
	pub := &mockClickPublisher{}
	log := logger.NewNop()
	uc := NewRedirectUseCase(repo, cache, pub, log)

	repo.urls["bench-miss"] = &domain.CachedRedirect{
		ID:          uuid.New(),
		OriginalURL: "https://example.com/miss",
		IsActive:    true,
	}

	ctx := context.Background()
	meta := domain.ClickEventMetadata{
		IPAddress: "127.0.0.1",
		UserAgent: "BenchAgent/1.0",
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = uc.ResolveRedirect(ctx, "bench-miss", meta)
	}
}

func BenchmarkRedirect_DBFallback_RedisDown(b *testing.B) {
	repo := newMockRedirectRepo()
	cache := &failingRedirectCache{}
	pub := &mockClickPublisher{}
	log := logger.NewNop()
	uc := NewRedirectUseCase(repo, cache, pub, log)

	repo.urls["bench-fallback"] = &domain.CachedRedirect{
		ID:          uuid.New(),
		OriginalURL: "https://example.com/fallback",
		IsActive:    true,
	}

	ctx := context.Background()
	meta := domain.ClickEventMetadata{
		IPAddress: "127.0.0.1",
		UserAgent: "BenchAgent/1.0",
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = uc.ResolveRedirect(ctx, "bench-fallback", meta)
	}
}
