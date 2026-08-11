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
	"link-shortener/internal/features/apikeys/domain"
	"link-shortener/internal/features/apikeys/dto"
	"link-shortener/internal/shared/middleware"
)

type mockAPIKeyUseCase struct {
	createFn func(ctx context.Context, userID uuid.UUID, req dto.CreateAPIKeyRequest) (*dto.CreateAPIKeyResponse, error)
	listFn   func(ctx context.Context, userID uuid.UUID) ([]dto.APIKeyResponse, error)
	revokeFn func(ctx context.Context, id, userID uuid.UUID) error
}

func (m *mockAPIKeyUseCase) CreateAPIKey(ctx context.Context, userID uuid.UUID, req dto.CreateAPIKeyRequest) (*dto.CreateAPIKeyResponse, error) {
	if m.createFn != nil {
		return m.createFn(ctx, userID, req)
	}
	return nil, nil
}
func (m *mockAPIKeyUseCase) ListAPIKeys(ctx context.Context, userID uuid.UUID) ([]dto.APIKeyResponse, error) {
	if m.listFn != nil {
		return m.listFn(ctx, userID)
	}
	return nil, nil
}
func (m *mockAPIKeyUseCase) RevokeAPIKey(ctx context.Context, id, userID uuid.UUID) error {
	if m.revokeFn != nil {
		return m.revokeFn(ctx, id, userID)
	}
	return nil
}
func (m *mockAPIKeyUseCase) ValidateKey(ctx context.Context, rawKey string) (*domain.APIKey, error) {
	return nil, nil
}
func (m *mockAPIKeyUseCase) TouchKeyUsage(ctx context.Context, id uuid.UUID) {}

func TestAPIKeyHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := uuid.New()
	keyID := uuid.New()

	mockAuthMiddleware := func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, userID)
		c.Next()
	}

	t.Run("Create API Key Success", func(t *testing.T) {
		mockUC := &mockAPIKeyUseCase{
			createFn: func(ctx context.Context, uid uuid.UUID, req dto.CreateAPIKeyRequest) (*dto.CreateAPIKeyResponse, error) {
				return &dto.CreateAPIKeyResponse{
					ID:        keyID,
					Name:      req.Name,
					KeyPrefix: "ls_live_a1b2c3",
					RawKey:    "ls_live_a1b2c3d4e5f6g7h8",
					CreatedAt: time.Now().UTC(),
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		body, _ := json.Marshal(dto.CreateAPIKeyRequest{Name: "Staging Test"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/api-keys", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
	})

	t.Run("List API Keys Success", func(t *testing.T) {
		mockUC := &mockAPIKeyUseCase{
			listFn: func(ctx context.Context, uid uuid.UUID) ([]dto.APIKeyResponse, error) {
				return []dto.APIKeyResponse{
					{
						ID:        keyID,
						Name:      "Staging Test",
						KeyPrefix: "ls_live_a1b2c3",
						IsActive:  true,
						CreatedAt: time.Now().UTC(),
					},
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/api-keys", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
	})

	t.Run("Revoke API Key Success", func(t *testing.T) {
		mockUC := &mockAPIKeyUseCase{
			revokeFn: func(ctx context.Context, id, uid uuid.UUID) error {
				return nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodDelete, "/api/v1/api-keys/"+keyID.String(), nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
	})
}
