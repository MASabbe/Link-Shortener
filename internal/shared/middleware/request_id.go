package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"link-shortener/internal/shared/infrastructure/logger"
)

const (
	// HeaderXRequestID is the standard HTTP header for tracing request correlation.
	HeaderXRequestID = "X-Request-ID"
	// ContextKeyRequestID is the context key where the request ID is stored.
	ContextKeyRequestID = "request_id"
)

type requestIDCtxKey struct{}

// RequestID returns a Gin middleware that ensures every request has a unique Request ID.
func RequestID(appLogger *logger.Logger) gin.HandlerFunc {
	if appLogger == nil {
		appLogger = logger.NewNop()
	}
	return func(c *gin.Context) {
		reqID := strings.TrimSpace(c.GetHeader(HeaderXRequestID))
		if reqID == "" {
			reqID = uuid.New().String()
		}

		// Set header in response
		c.Header(HeaderXRequestID, reqID)

		// Set in Gin context
		c.Set(ContextKeyRequestID, reqID)

		// Set in standard request context with child logger
		reqLogger := appLogger.WithRequestID(reqID)
		ctx := context.WithValue(c.Request.Context(), requestIDCtxKey{}, reqID)
		ctx = reqLogger.WithContext(ctx)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// GetRequestID extracts the request ID from a gin.Context.
func GetRequestID(c *gin.Context) string {
	if val, exists := c.Get(ContextKeyRequestID); exists {
		if id, ok := val.(string); ok {
			return id
		}
	}
	return ""
}

// GetRequestIDFromContext extracts the request ID from a standard context.Context.
func GetRequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if val, ok := ctx.Value(requestIDCtxKey{}).(string); ok {
		return val
	}
	return ""
}
