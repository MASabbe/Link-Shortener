package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/features/analytics/domain"
	"link-shortener/internal/features/analytics/dto"
	urlDomain "link-shortener/internal/features/urls/domain"
)

func BenchmarkAnalytics_GetSummary(b *testing.B) {
	ownerID := uuid.New()
	urlID := uuid.New()

	urlRepo := newMockURLRepo()
	urlRepo.urls[urlID] = &urlDomain.ShortURL{
		ID:        urlID,
		UserID:    &ownerID,
		ShortCode: "bench-link",
	}

	analyticsRepo := &mockAnalyticsRepo{
		summary: &domain.AnalyticsSummary{
			URLID:          urlID,
			TotalClicks:    1250,
			UniqueVisitors: 840,
			TopReferrers: []domain.TopItem{
				{Name: "twitter.com", Count: 500, Percentage: 40.0},
				{Name: "google.com", Count: 300, Percentage: 24.0},
			},
			TimeSeries: []domain.TimeSeriesPoint{
				{Timestamp: time.Now().UTC().AddDate(0, 0, -2), Clicks: 400},
				{Timestamp: time.Now().UTC().AddDate(0, 0, -1), Clicks: 450},
				{Timestamp: time.Now().UTC(), Clicks: 400},
			},
		},
	}

	uc := NewAnalyticsUseCase(analyticsRepo, urlRepo)
	query := dto.AnalyticsQuery{Interval: "day"}
	ctx := context.Background()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = uc.GetSummary(ctx, urlID, ownerID, query)
	}
}

func BenchmarkAnalytics_ListClicks(b *testing.B) {
	ownerID := uuid.New()
	urlID := uuid.New()

	urlRepo := newMockURLRepo()
	urlRepo.urls[urlID] = &urlDomain.ShortURL{
		ID:        urlID,
		UserID:    &ownerID,
		ShortCode: "bench-link",
	}

	clicks := make([]domain.ClickEvent, 50)
	for i := 0; i < 50; i++ {
		clicks[i] = domain.ClickEvent{
			ID:            int64(i + 1),
			URLID:         urlID,
			ClickedAt:     time.Now().UTC(),
			IPHash:        "a3b4c5d6e7f8",
			Browser:       "Chrome",
			OS:            "macOS",
			DeviceType:    "desktop",
			RefererDomain: "news.ycombinator.com",
		}
	}

	analyticsRepo := &mockAnalyticsRepo{
		clicks: clicks,
	}

	uc := NewAnalyticsUseCase(analyticsRepo, urlRepo)
	query := dto.AnalyticsQuery{Page: 1, PerPage: 50}
	ctx := context.Background()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = uc.ListClicks(ctx, urlID, ownerID, query)
	}
}
