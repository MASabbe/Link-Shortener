package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/features/auth/dto"
	userDto "link-shortener/internal/features/users/dto"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/middleware"
)

type mockAuthUseCase struct {
	registerFn     func(ctx context.Context, req dto.RegisterRequest, clientIP, userAgent string) (*dto.AuthResponse, error)
	loginFn        func(ctx context.Context, req dto.LoginRequest, clientIP, userAgent string) (*dto.AuthResponse, error)
	refreshTokenFn func(ctx context.Context, rawToken string, clientIP, userAgent string) (*dto.TokenResponse, error)
	logoutFn       func(ctx context.Context, rawToken string) error
}

func (m *mockAuthUseCase) Register(ctx context.Context, req dto.RegisterRequest, clientIP, userAgent string) (*dto.AuthResponse, error) {
	if m.registerFn != nil {
		return m.registerFn(ctx, req, clientIP, userAgent)
	}
	return nil, nil
}

func (m *mockAuthUseCase) Login(ctx context.Context, req dto.LoginRequest, clientIP, userAgent string) (*dto.AuthResponse, error) {
	if m.loginFn != nil {
		return m.loginFn(ctx, req, clientIP, userAgent)
	}
	return nil, nil
}

func (m *mockAuthUseCase) RefreshToken(ctx context.Context, rawToken string, clientIP, userAgent string) (*dto.TokenResponse, error) {
	if m.refreshTokenFn != nil {
		return m.refreshTokenFn(ctx, rawToken, clientIP, userAgent)
	}
	return nil, nil
}

func (m *mockAuthUseCase) Logout(ctx context.Context, rawToken string) error {
	if m.logoutFn != nil {
		return m.logoutFn(ctx, rawToken)
	}
	return nil
}

func TestAuthHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Register Success", func(t *testing.T) {
		mockUC := &mockAuthUseCase{
			registerFn: func(ctx context.Context, req dto.RegisterRequest, clientIP, userAgent string) (*dto.AuthResponse, error) {
				return &dto.AuthResponse{
					User: userDto.UserResponse{
						ID:    uuid.New(),
						Email: req.Email,
					},
					AccessToken:  "mock-access-token",
					RefreshToken: "mock-refresh-token",
					TokenType:    "Bearer",
					ExpiresIn:    900,
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, NewHandler(mockUC))

		payload := dto.RegisterRequest{
			Email:       "charlie@example.com",
			Password:    "SecurePassword123!",
			DisplayName: "Charlie",
		}
		body, _ := json.Marshal(payload)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
	})

	t.Run("Register Conflict Returns 409", func(t *testing.T) {
		mockUC := &mockAuthUseCase{
			registerFn: func(ctx context.Context, req dto.RegisterRequest, clientIP, userAgent string) (*dto.AuthResponse, error) {
				return nil, domain.NewConflictError("Email already registered")
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, NewHandler(mockUC))

		payload := dto.RegisterRequest{
			Email:    "existing@example.com",
			Password: "SecurePassword123!",
		}
		body, _ := json.Marshal(payload)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("Login Success", func(t *testing.T) {
		mockUC := &mockAuthUseCase{
			loginFn: func(ctx context.Context, req dto.LoginRequest, clientIP, userAgent string) (*dto.AuthResponse, error) {
				return &dto.AuthResponse{
					User: userDto.UserResponse{
						ID:    uuid.New(),
						Email: req.Email,
					},
					AccessToken:  "valid-jwt",
					RefreshToken: "valid-refresh",
					TokenType:    "Bearer",
					ExpiresIn:    900,
				}, nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		apiGroup := r.Group("/api/v1")
		RegisterRoutes(apiGroup, NewHandler(mockUC))

		payload := dto.LoginRequest{
			Email:    "charlie@example.com",
			Password: "SecurePassword123!",
		}
		body, _ := json.Marshal(payload)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}
