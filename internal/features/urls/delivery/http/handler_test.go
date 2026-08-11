package http

import (
	"bytes"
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
	"link-shortener/internal/features/urls/dto"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/middleware"
)

type mockURLUseCase struct {
	createFn     func(ctx context.Context, userID *uuid.UUID, req dto.CreateShortURLRequest) (*dto.ShortURLResponse, error)
	getByIDFn    func(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*dto.ShortURLResponse, error)
	listByUserFn func(ctx context.Context, userID uuid.UUID, query dto.ListURLsQuery) (*dto.PaginatedURLResponse, error)
	updateFn     func(ctx context.Context, id uuid.UUID, userID uuid.UUID, req dto.UpdateShortURLRequest) (*dto.ShortURLResponse, error)
	deleteFn     func(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

func (m *mockURLUseCase) Create(ctx context.Context, userID *uuid.UUID, req dto.CreateShortURLRequest) (*dto.ShortURLResponse, error) {
	if m.createFn != nil {
		return m.createFn(ctx, userID, req)
	}
	return nil, nil
}

func (m *mockURLUseCase) GetByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*dto.ShortURLResponse, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id, userID)
	}
	return nil, nil
}

func (m *mockURLUseCase) ListByUser(ctx context.Context, userID uuid.UUID, query dto.ListURLsQuery) (*dto.PaginatedURLResponse, error) {
	if m.listByUserFn != nil {
		return m.listByUserFn(ctx, userID, query)
	}
	return nil, nil
}

func (m *mockURLUseCase) Update(ctx context.Context, id uuid.UUID, userID uuid.UUID, req dto.UpdateShortURLRequest) (*dto.ShortURLResponse, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, userID, req)
	}
	return nil, nil
}

func (m *mockURLUseCase) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id, userID)
	}
	return nil
}

func TestURLsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := uuid.New()

	mockAuthMiddleware := func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, userID)
		c.Set(middleware.ContextKeyUserEmail, "user@example.com")
		c.Next()
	}

	t.Run("Create URL Success", func(t *testing.T) {
		mockUC := &mockURLUseCase{
			createFn: func(ctx context.Context, uid *uuid.UUID, req dto.CreateShortURLRequest) (*dto.ShortURLResponse, error) {
				return &dto.ShortURLResponse{
					ID:          uuid.New(),
					ShortCode:   "my-alias",
					ShortURL:    "https://sho.rt/my-alias",
					OriginalURL: req.OriginalURL,
					IsActive:    true,
					CreatedAt:   time.Now().UTC(),
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		payload := dto.CreateShortURLRequest{
			OriginalURL: "https://example.com/target",
			CustomAlias: "my-alias",
		}
		body, _ := json.Marshal(payload)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/urls", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
	})

	t.Run("Create URL SSRF Error", func(t *testing.T) {
		mockUC := &mockURLUseCase{
			createFn: func(ctx context.Context, uid *uuid.UUID, req dto.CreateShortURLRequest) (*dto.ShortURLResponse, error) {
				return nil, domain.NewSSRFError("Blocked internal host")
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		payload := dto.CreateShortURLRequest{
			OriginalURL: "http://127.0.0.1:8080",
		}
		body, _ := json.Marshal(payload)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/urls", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	})

	t.Run("List URLs Success", func(t *testing.T) {
		mockUC := &mockURLUseCase{
			listByUserFn: func(ctx context.Context, uid uuid.UUID, query dto.ListURLsQuery) (*dto.PaginatedURLResponse, error) {
				return &dto.PaginatedURLResponse{
					URLs: []dto.ShortURLResponse{
						{
							ID:          uuid.New(),
							ShortCode:   "code1",
							OriginalURL: "https://example1.com",
							IsActive:    true,
						},
					},
					Pagination: domain.NewPaginationMetadata(1, 20, 1),
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/urls?page=1&per_page=10", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
		assert.NotNil(t, resp.Metadata)
	})

	t.Run("Get URL Detail Success", func(t *testing.T) {
		targetID := uuid.New()
		mockUC := &mockURLUseCase{
			getByIDFn: func(ctx context.Context, id uuid.UUID, uid uuid.UUID) (*dto.ShortURLResponse, error) {
				return &dto.ShortURLResponse{
					ID:          id,
					ShortCode:   "code1",
					OriginalURL: "https://example1.com",
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/urls/"+targetID.String(), nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Update URL Success", func(t *testing.T) {
		targetID := uuid.New()
		mockUC := &mockURLUseCase{
			updateFn: func(ctx context.Context, id uuid.UUID, uid uuid.UUID, req dto.UpdateShortURLRequest) (*dto.ShortURLResponse, error) {
				return &dto.ShortURLResponse{
					ID:          id,
					ShortCode:   "code1",
					OriginalURL: *req.OriginalURL,
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		newDest := "https://example.com/updated"
		payload := dto.UpdateShortURLRequest{
			OriginalURL: &newDest,
		}
		body, _ := json.Marshal(payload)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/urls/"+targetID.String(), bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Delete URL Success", func(t *testing.T) {
		targetID := uuid.New()
		mockUC := &mockURLUseCase{
			deleteFn: func(ctx context.Context, id uuid.UUID, uid uuid.UUID) error {
				return nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodDelete, "/api/v1/urls/"+targetID.String(), nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}
