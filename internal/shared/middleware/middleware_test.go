package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/config"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func setupTestRouter() (*gin.Engine, *logger.Logger) {
	log := logger.NewNop()
	r := gin.New()
	r.Use(RequestID(log))
	r.Use(Recovery(log))
	return r, log
}

func TestMiddleware_RequestID(t *testing.T) {
	r, _ := setupTestRouter()

	var capturedReqID string
	r.GET("/test-id", func(c *gin.Context) {
		capturedReqID = GetRequestID(c)
		JSONSuccess(c, map[string]string{"status": "ok"})
	})

	t.Run("Generates new Request-ID if none provided", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/test-id", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.NotEmpty(t, w.Header().Get(HeaderXRequestID))
		assert.Equal(t, w.Header().Get(HeaderXRequestID), capturedReqID)
	})

	t.Run("Preserves incoming Request-ID", func(t *testing.T) {
		customID := "custom-trace-uuid-12345"
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/test-id", nil)
		req.Header.Set(HeaderXRequestID, customID)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, customID, w.Header().Get(HeaderXRequestID))
		assert.Equal(t, customID, capturedReqID)
	})
}

func TestMiddleware_Recovery(t *testing.T) {
	r, _ := setupTestRouter()

	r.GET("/panic", func(c *gin.Context) {
		panic("database crashed unexpectedly")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/panic", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var resp ErrorEnvelope
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.False(t, resp.Success)
	assert.Equal(t, domain.CodeInternalServerError, resp.Error.Code)
	assert.NotEmpty(t, resp.RequestID)
}

func TestMiddleware_JSONErrorMapping(t *testing.T) {
	r, _ := setupTestRouter()

	r.GET("/custom-error", func(c *gin.Context) {
		JSONError(c, domain.NewNotFoundError("URL not found"))
	})

	r.GET("/generic-error", func(c *gin.Context) {
		JSONError(c, errors.New("raw unhandled sql error"))
	})

	t.Run("Maps domain.AppError correctly", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/custom-error", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)

		var resp ErrorEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.False(t, resp.Success)
		assert.Equal(t, domain.CodeNotFound, resp.Error.Code)
		assert.Equal(t, "URL not found", resp.Error.Message)
	})

	t.Run("Sanitizes generic unhandled error", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/generic-error", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)

		var resp ErrorEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.False(t, resp.Success)
		assert.Equal(t, domain.CodeInternalServerError, resp.Error.Code)
		assert.NotContains(t, resp.Error.Message, "sql error")
	})
}

func TestMiddleware_CORS(t *testing.T) {
	corsCfg := config.CORSConfig{
		AllowedOrigins:   []string{"https://app.example.com"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           1 * time.Hour,
	}

	r := gin.New()
	r.Use(CORS(corsCfg))
	r.GET("/api/test", func(c *gin.Context) {
		JSONSuccess(c, "ok")
	})

	t.Run("Allowed Origin Preflight", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodOptions, "/api/test", nil)
		req.Header.Set("Origin", "https://app.example.com")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Equal(t, "https://app.example.com", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
	})

	t.Run("Disallowed Origin", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/test", nil)
		req.Header.Set("Origin", "https://malicious.com")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
	})
}

func TestMiddleware_BodyLimit(t *testing.T) {
	r := gin.New()
	r.Use(BodyLimit(100)) // 100 bytes max
	r.POST("/upload", func(c *gin.Context) {
		JSONSuccess(c, "uploaded")
	})

	t.Run("Exceeds max bytes", func(t *testing.T) {
		largeBody := strings.Repeat("A", 200)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/upload", strings.NewReader(largeBody))
		req.Header.Set("Content-Length", "200")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
	})
}
