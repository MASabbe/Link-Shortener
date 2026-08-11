package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"link-shortener/internal/shared/domain"
)

// BodyLimit restricts the maximum bytes allowed in an incoming request body.
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, ErrorEnvelope{
				Success: false,
				Error: ErrorDetail{
					Code:    domain.CodeInvalidInput,
					Message: "Request body exceeds maximum allowed size limit",
				},
				RequestID: GetRequestID(c),
			})
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
