package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

// Recovery returns a middleware that recovers from any panics and writes a 500 error envelope.
func Recovery(appLogger *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				reqID := GetRequestID(c)
				stack := string(debug.Stack())

				appLogger.Error(fmt.Errorf("%v", r), "Panic recovered in HTTP handler", map[string]interface{}{
					"request_id": reqID,
					"path":       c.Request.URL.Path,
					"method":     c.Request.Method,
					"stack":      stack,
				})

				c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorEnvelope{
					Success: false,
					Error: ErrorDetail{
						Code:    domain.CodeInternalServerError,
						Message: "An unexpected error occurred while processing your request",
					},
					RequestID: reqID,
				})
			}
		}()
		c.Next()
	}
}
