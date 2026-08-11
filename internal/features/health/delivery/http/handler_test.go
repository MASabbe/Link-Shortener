package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/config"
	"link-shortener/internal/features/health/usecase"
	"link-shortener/internal/shared/middleware"
)

type mockPinger struct {
	err error
}

func (m *mockPinger) Ping(ctx context.Context) error {
	return m.err
}

func TestHealthHandler_HealthCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)
	appCfg := config.AppConfig{
		Name:        "link-shortener",
		Version:     "1.0.0",
		Environment: "test",
	}

	uc := usecase.NewHealthUseCase(&mockPinger{}, &mockPinger{})
	h := NewHandler(appCfg, uc)

	r := gin.New()
	RegisterRoutes(r, h)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp middleware.ResponseEnvelope
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp.Success)

	dataMap, ok := resp.Data.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "ok", dataMap["status"])
	assert.Equal(t, "link-shortener", dataMap["app"])
}

func TestHealthHandler_ReadinessCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)
	appCfg := config.AppConfig{Name: "link-shortener"}

	t.Run("All dependencies healthy", func(t *testing.T) {
		uc := usecase.NewHealthUseCase(&mockPinger{err: nil}, &mockPinger{err: nil})
		h := NewHandler(appCfg, uc)

		r := gin.New()
		RegisterRoutes(r, h)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/ready", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)
	})

	t.Run("Postgres down returns 503", func(t *testing.T) {
		uc := usecase.NewHealthUseCase(&mockPinger{err: errors.New("connection timeout")}, &mockPinger{err: nil})
		h := NewHandler(appCfg, uc)

		r := gin.New()
		RegisterRoutes(r, h)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/ready", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)

		var resp middleware.ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.False(t, resp.Success)
	})
}
