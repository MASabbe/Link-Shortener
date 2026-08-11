package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/features/analytics/dto"
	sharedDomain "link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/middleware"
)

type mockAnalyticsUseCase struct {
	getSummaryFn func(ctx context.Context, urlID, userID uuid.UUID, query dto.AnalyticsQuery) (*dto.AnalyticsSummaryResponse, error)
	listClicksFn func(ctx context.Context, urlID, userID uuid.UUID, query dto.AnalyticsQuery) (*dto.PaginatedClicksResponse, error)
}

func (m *mockAnalyticsUseCase) GetSummary(ctx context.Context, urlID, userID uuid.UUID, query dto.AnalyticsQuery) (*dto.AnalyticsSummaryResponse, error) {
	if m.getSummaryFn != nil {
		return m.getSummaryFn(ctx, urlID, userID, query)
	}
	return nil, nil
}

func (m *mockAnalyticsUseCase) ListClicks(ctx context.Context, urlID, userID uuid.UUID, query dto.AnalyticsQuery) (*dto.PaginatedClicksResponse, error) {
	if m.listClicksFn != nil {
		return m.listClicksFn(ctx, urlID, userID, query)
	}
	return nil, nil
}

func TestAnalyticsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := uuid.New()
	targetURLID := uuid.New()

	mockAuthMiddleware := func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, userID)
		c.Next()
	}

	t.Run("GetSummary Success", func(t *testing.T) {
		mockUC := &mockAnalyticsUseCase{
			getSummaryFn: func(ctx context.Context, urlID, uid uuid.UUID, query dto.AnalyticsQuery) (*dto.AnalyticsSummaryResponse, error) {
				return &dto.AnalyticsSummaryResponse{
					URLID:          targetURLID,
					TotalClicks:    100,
					UniqueVisitors: 80,
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/urls/"+targetURLID.String()+"/analytics/summary?interval=day", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
	})

	t.Run("GetClicks Success", func(t *testing.T) {
		mockUC := &mockAnalyticsUseCase{
			listClicksFn: func(ctx context.Context, urlID, uid uuid.UUID, query dto.AnalyticsQuery) (*dto.PaginatedClicksResponse, error) {
				return &dto.PaginatedClicksResponse{
					Clicks: []dto.ClickDetailResponse{
						{
							ID:        1,
							ClickedAt: time.Now().UTC(),
							IPHash:    "hash",
						},
					},
					Pagination: sharedDomain.NewPaginationMetadata(1, 20, 1),
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/urls/"+targetURLID.String()+"/analytics?page=1&per_page=20", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
		assert.NotNil(t, resp.Metadata)
	})
}
