package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"link-shortener/internal/shared/infrastructure/logger"
)

// HTTPLogger creates a structured access logger middleware for Gin.
func HTTPLogger(appLogger *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		rawQuery := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		reqID := GetRequestID(c)
		clientIP := c.ClientIP()
		method := c.Request.Method
		bytesOut := c.Writer.Size()

		// Skip health check logging to reduce log noise
		if path == "/health" || path == "/ready" || path == "/healthz" || path == "/readyz" {
			return
		}

		fields := map[string]interface{}{
			"status":     status,
			"method":     method,
			"path":       path,
			"query":      rawQuery,
			"ip":         clientIP,
			"latency_ms": float64(latency.Microseconds()) / 1000.0,
			"bytes_out":  bytesOut,
			"request_id": reqID,
			"user_agent": c.Request.UserAgent(),
		}

		log := logger.FromContext(c.Request.Context())
		if status >= 500 {
			log.Error(nil, "HTTP request failed with server error", fields)
		} else if status >= 400 {
			log.Warn("HTTP request failed with client error", fields)
		} else {
			log.Info("HTTP request processed successfully", fields)
		}
	}
}
