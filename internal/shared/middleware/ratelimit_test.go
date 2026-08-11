package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"link-shortener/internal/shared/infrastructure/logger"
)

func TestKeyExtractors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("KeyByClient with API Key", func(t *testing.T) {
		apiKeyID := uuid.New()
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set(ContextKeyAPIKeyID, apiKeyID)

		key := KeyByClient(c)
		assert.Equal(t, "apikey:"+apiKeyID.String(), key)
	})

	t.Run("KeyByClient with User ID", func(t *testing.T) {
		userID := uuid.New()
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set(ContextKeyUserID, userID)

		key := KeyByClient(c)
		assert.Equal(t, "user:"+userID.String(), key)
	})

	t.Run("KeyByClient with Anonymous IP", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "192.0.2.1:12345"
		c.Request = req

		key := KeyByClient(c)
		assert.Equal(t, "ip:192.0.2.1", key)
	})
}

func TestRateLimit_RedisDown_FailsOpen(t *testing.T) {
	gin.SetMode(gin.TestMode)
	log := logger.NewNop()

	r := gin.New()
	// Pass nil Redis client to simulate unavailable Redis
	r.Use(RateLimit(nil, "test", 5, 1*time.Minute, KeyByIP, log))
	r.GET("/ping", func(c *gin.Context) {
		JSONSuccess(c, "pong")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
