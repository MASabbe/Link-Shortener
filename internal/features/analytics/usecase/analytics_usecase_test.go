package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/features/analytics/domain"
	"link-shortener/internal/features/analytics/dto"
	urlDomain "link-shortener/internal/features/urls/domain"
	sharedDomain "link-shortener/internal/shared/domain"
)

type mockURLRepo struct {
	urls map[uuid.UUID]*urlDomain.ShortURL
}

func newMockURLRepo() *mockURLRepo {
	return &mockURLRepo{urls: make(map[uuid.UUID]*urlDomain.ShortURL)}
}

func (m *mockURLRepo) Create(ctx context.Context, url *urlDomain.ShortURL) error { return nil }
func (m *mockURLRepo) GetByID(ctx context.Context, id uuid.UUID) (*urlDomain.ShortURL, error) {
	u, exists := m.urls[id]
	if !exists || u.DeletedAt != nil {
		return nil, sharedDomain.NewNotFoundError("URL not found")
	}
	return u, nil
}
func (m *mockURLRepo) GetByShortCode(ctx context.Context, shortCode string) (*urlDomain.ShortURL, error) {
	return nil, nil
}
func (m *mockURLRepo) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int, search string) ([]*urlDomain.ShortURL, int64, error) {
	return nil, 0, nil
}
func (m *mockURLRepo) Update(ctx context.Context, url *urlDomain.ShortURL) error { return nil }
func (m *mockURLRepo) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	return nil
}
func (m *mockURLRepo) ExistsByShortCode(ctx context.Context, shortCode string) (bool, error) {
	return false, nil
}

type mockAnalyticsRepo struct {
	summary *domain.AnalyticsSummary
	clicks  []domain.ClickEvent
}

func (m *mockAnalyticsRepo) BatchInsert(ctx context.Context, events []domain.ClickEvent) error {
	return nil
}

func (m *mockAnalyticsRepo) ListClicks(ctx context.Context, urlID uuid.UUID, startTime, endTime *time.Time, limit, offset int) ([]domain.ClickEvent, int64, error) {
	return m.clicks, int64(len(m.clicks)), nil
}

func (m *mockAnalyticsRepo) GetSummary(ctx context.Context, urlID uuid.UUID, startTime, endTime *time.Time, interval string) (*domain.AnalyticsSummary, error) {
	return m.summary, nil
}

func TestAnalyticsUseCase(t *testing.T) {
	ctx := context.Background()
	ownerID := uuid.New()
	nonOwnerID := uuid.New()
	urlID := uuid.New()

	urlRepo := newMockURLRepo()
	urlRepo.urls[urlID] = &urlDomain.ShortURL{
		ID:        urlID,
		UserID:    &ownerID,
		ShortCode: "analytics-link",
	}

	analyticsRepo := &mockAnalyticsRepo{
		summary: &domain.AnalyticsSummary{
			URLID:          urlID,
			TotalClicks:    42,
			UniqueVisitors: 25,
			TopReferrers: []domain.TopItem{
				{Name: "twitter.com", Count: 30, Percentage: 71.4},
			},
		},
		clicks: []domain.ClickEvent{
			{
				ID:            1,
				URLID:         urlID,
				ClickedAt:     time.Now().UTC(),
				IPHash:        "hash123",
				Browser:       "Chrome",
				OS:            "macOS",
				DeviceType:    "desktop",
				RefererDomain: "twitter.com",
			},
		},
	}

	uc := NewAnalyticsUseCase(analyticsRepo, urlRepo)

	t.Run("GetSummary owner authorized succeeds", func(t *testing.T) {
		query := dto.AnalyticsQuery{Interval: "day"}
		summary, err := uc.GetSummary(ctx, urlID, ownerID, query)
		require.NoError(t, err)
		assert.Equal(t, int64(42), summary.TotalClicks)
		assert.Equal(t, int64(25), summary.UniqueVisitors)
		assert.Len(t, summary.TopReferrers, 1)
	})

	t.Run("GetSummary non-owner returns 403 Forbidden", func(t *testing.T) {
		query := dto.AnalyticsQuery{Interval: "day"}
		_, err := uc.GetSummary(ctx, urlID, nonOwnerID, query)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeForbidden, appErr.Code())
	})

	t.Run("GetSummary unknown URL returns 404 Not Found", func(t *testing.T) {
		query := dto.AnalyticsQuery{Interval: "day"}
		_, err := uc.GetSummary(ctx, uuid.New(), ownerID, query)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeNotFound, appErr.Code())
	})

	t.Run("ListClicks owner authorized succeeds", func(t *testing.T) {
		query := dto.AnalyticsQuery{Page: 1, PerPage: 10}
		resp, err := uc.ListClicks(ctx, urlID, ownerID, query)
		require.NoError(t, err)
		assert.Len(t, resp.Clicks, 1)
		assert.Equal(t, int64(1), resp.Pagination.TotalCount)
	})

	t.Run("ListClicks non-owner returns 403 Forbidden", func(t *testing.T) {
		query := dto.AnalyticsQuery{Page: 1, PerPage: 10}
		_, err := uc.ListClicks(ctx, urlID, nonOwnerID, query)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeForbidden, appErr.Code())
	})
}
