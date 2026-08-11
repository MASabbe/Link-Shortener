package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/config"
	"link-shortener/internal/features/urls/domain"
	"link-shortener/internal/features/urls/dto"
	"link-shortener/internal/features/urls/service"
)

type mockBenchURLRepo struct {
	items map[uuid.UUID]*domain.ShortURL
	list  []*domain.ShortURL
}

func newMockBenchURLRepo() *mockBenchURLRepo {
	r := &mockBenchURLRepo{
		items: make(map[uuid.UUID]*domain.ShortURL),
		list:  make([]*domain.ShortURL, 0, 50),
	}
	userID := uuid.New()
	for i := 0; i < 50; i++ {
		u := &domain.ShortURL{
			ID:          uuid.New(),
			UserID:      &userID,
			ShortCode:   "benchcode",
			OriginalURL: "https://example.com/item",
			IsActive:    true,
			CreatedAt:   time.Now().UTC(),
		}
		r.items[u.ID] = u
		r.list = append(r.list, u)
	}
	return r
}

func (m *mockBenchURLRepo) Create(ctx context.Context, url *domain.ShortURL) error {
	m.items[url.ID] = url
	return nil
}
func (m *mockBenchURLRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.ShortURL, error) {
	return m.items[id], nil
}
func (m *mockBenchURLRepo) GetByShortCode(ctx context.Context, shortCode string) (*domain.ShortURL, error) {
	return nil, nil
}
func (m *mockBenchURLRepo) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int, search string) ([]*domain.ShortURL, int64, error) {
	return m.list, int64(len(m.list)), nil
}
func (m *mockBenchURLRepo) Update(ctx context.Context, url *domain.ShortURL) error { return nil }
func (m *mockBenchURLRepo) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	return nil
}
func (m *mockBenchURLRepo) ExistsByShortCode(ctx context.Context, shortCode string) (bool, error) {
	return false, nil
}

type mockBenchURLCache struct{}

func (m *mockBenchURLCache) Set(ctx context.Context, url *domain.ShortURL, ttl time.Duration) error {
	return nil
}
func (m *mockBenchURLCache) Get(ctx context.Context, shortCode string) (*domain.CachedURL, error) {
	return nil, nil
}
func (m *mockBenchURLCache) Delete(ctx context.Context, shortCode string) error { return nil }
func (m *mockBenchURLCache) SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error {
	return nil
}
func (m *mockBenchURLCache) IsNotFound(ctx context.Context, shortCode string) bool { return false }

func BenchmarkURL_Create(b *testing.B) {
	repo := newMockBenchURLRepo()
	cache := &mockBenchURLCache{}
	gen := service.NewBase62Generator()
	appCfg := config.AppConfig{BaseURL: "http://localhost:8080"}
	uc := NewURLUseCase(repo, cache, gen, appCfg)

	userID := uuid.New()
	req := dto.CreateShortURLRequest{
		OriginalURL: "https://news.ycombinator.com/item?id=12345",
	}
	ctx := context.Background()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = uc.Create(ctx, &userID, req)
	}
}

func BenchmarkURL_List(b *testing.B) {
	repo := newMockBenchURLRepo()
	cache := &mockBenchURLCache{}
	gen := service.NewBase62Generator()
	appCfg := config.AppConfig{BaseURL: "http://localhost:8080"}
	uc := NewURLUseCase(repo, cache, gen, appCfg)

	userID := uuid.New()
	query := dto.ListURLsQuery{
		Page:    1,
		PerPage: 20,
	}
	ctx := context.Background()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = uc.ListByUser(ctx, userID, query)
	}
}
