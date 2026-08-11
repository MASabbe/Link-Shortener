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
	"link-shortener/internal/features/users/dto"
	"link-shortener/internal/shared/middleware"
)

type mockUserUseCase struct {
	getProfileFn    func(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error)
	updateProfileFn func(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.UserResponse, error)
}

func (m *mockUserUseCase) GetProfile(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	if m.getProfileFn != nil {
		return m.getProfileFn(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserUseCase) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	if m.updateProfileFn != nil {
		return m.updateProfileFn(ctx, userID, req)
	}
	return nil, nil
}

func TestUsersHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := uuid.New()

	// Mock Auth middleware injecting test user ID
	mockAuthMiddleware := func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, userID)
		c.Set(middleware.ContextKeyUserEmail, "user@example.com")
		c.Next()
	}

	t.Run("GetMe Authenticated Success", func(t *testing.T) {
		mockUC := &mockUserUseCase{
			getProfileFn: func(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
				return &dto.UserResponse{
					ID:          id,
					Email:       "user@example.com",
					DisplayName: "Test User",
					Role:        "user",
					IsActive:    true,
					CreatedAt:   time.Now().UTC(),
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
	})

	t.Run("UpdateMe Success", func(t *testing.T) {
		mockUC := &mockUserUseCase{
			updateProfileFn: func(ctx context.Context, id uuid.UUID, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
				return &dto.UserResponse{
					ID:          id,
					Email:       "user@example.com",
					DisplayName: req.DisplayName,
					Role:        "user",
					IsActive:    true,
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, mockAuthMiddleware, NewHandler(mockUC))

		payload := dto.UpdateProfileRequest{
			DisplayName: "Updated Name",
		}
		body, _ := json.Marshal(payload)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/users/me", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
	})
}
