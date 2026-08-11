package usecase

import (
	"context"

	"github.com/google/uuid"
	"link-shortener/internal/features/analytics/domain"
	"link-shortener/internal/features/analytics/dto"
	urlDomain "link-shortener/internal/features/urls/domain"
	sharedDomain "link-shortener/internal/shared/domain"
)

// AnalyticsUseCase defines business operations for querying link analytics.
type AnalyticsUseCase interface {
	GetSummary(ctx context.Context, urlID uuid.UUID, userID uuid.UUID, query dto.AnalyticsQuery) (*dto.AnalyticsSummaryResponse, error)
	ListClicks(ctx context.Context, urlID uuid.UUID, userID uuid.UUID, query dto.AnalyticsQuery) (*dto.PaginatedClicksResponse, error)
}

type analyticsUseCase struct {
	analyticsRepo domain.AnalyticsRepository
	urlRepo       urlDomain.URLRepository
}

// NewAnalyticsUseCase creates a new AnalyticsUseCase instance.
func NewAnalyticsUseCase(analyticsRepo domain.AnalyticsRepository, urlRepo urlDomain.URLRepository) AnalyticsUseCase {
	return &analyticsUseCase{
		analyticsRepo: analyticsRepo,
		urlRepo:       urlRepo,
	}
}

// GetSummary compiles aggregated metrics for a URL after validating user ownership.
func (uc *analyticsUseCase) GetSummary(ctx context.Context, urlID uuid.UUID, userID uuid.UUID, query dto.AnalyticsQuery) (*dto.AnalyticsSummaryResponse, error) {
	// 1. Verify URL existence and ownership
	shortURL, err := uc.urlRepo.GetByID(ctx, urlID)
	if err != nil {
		return nil, err
	}
	if shortURL.UserID == nil || *shortURL.UserID != userID {
		return nil, sharedDomain.NewForbiddenError("You do not have permission to view analytics for this URL")
	}

	// 2. Query summary from analytics repository
	summary, err := uc.analyticsRepo.GetSummary(ctx, urlID, query.StartDate, query.EndDate, query.Interval)
	if err != nil {
		return nil, err
	}

	resp := dto.ToAnalyticsSummaryResponse(summary)
	return &resp, nil
}

// ListClicks retrieves paginated click history for a URL after validating user ownership.
func (uc *analyticsUseCase) ListClicks(ctx context.Context, urlID uuid.UUID, userID uuid.UUID, query dto.AnalyticsQuery) (*dto.PaginatedClicksResponse, error) {
	// 1. Verify URL existence and ownership
	shortURL, err := uc.urlRepo.GetByID(ctx, urlID)
	if err != nil {
		return nil, err
	}
	if shortURL.UserID == nil || *shortURL.UserID != userID {
		return nil, sharedDomain.NewForbiddenError("You do not have permission to view analytics for this URL")
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PerPage <= 0 || query.PerPage > 100 {
		query.PerPage = 50
	}
	offset := (query.Page - 1) * query.PerPage

	// 2. Query paginated click events
	events, totalCount, err := uc.analyticsRepo.ListClicks(ctx, urlID, query.StartDate, query.EndDate, query.PerPage, offset)
	if err != nil {
		return nil, err
	}

	respList := dto.ToClickDetailResponseList(events)
	meta := sharedDomain.NewPaginationMetadata(query.Page, query.PerPage, totalCount)

	return &dto.PaginatedClicksResponse{
		Clicks:     respList,
		Pagination: meta,
	}, nil
}
