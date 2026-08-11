package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"link-shortener/internal/config"
)

// CORS creates a cross-origin resource sharing middleware.
func CORS(cfg config.CORSConfig) gin.HandlerFunc {
	allowAllOrigins := false
	originsMap := make(map[string]bool)
	for _, origin := range cfg.AllowedOrigins {
		if origin == "*" {
			allowAllOrigins = true
			break
		}
		originsMap[strings.ToLower(strings.TrimSpace(origin))] = true
	}

	methodsStr := strings.Join(cfg.AllowedMethods, ", ")
	headersStr := strings.Join(cfg.AllowedHeaders, ", ")
	exposedHeadersStr := strings.Join(cfg.ExposedHeaders, ", ")
	maxAgeStr := fmt.Sprintf("%d", int(cfg.MaxAge.Seconds()))

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		if origin != "" {
			if allowAllOrigins {
				c.Header("Access-Control-Allow-Origin", "*")
			} else if originsMap[strings.ToLower(origin)] {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
			}

			if cfg.AllowCredentials && !allowAllOrigins {
				c.Header("Access-Control-Allow-Credentials", "true")
			}

			if exposedHeadersStr != "" {
				c.Header("Access-Control-Expose-Headers", exposedHeadersStr)
			}
		}

		if c.Request.Method == http.MethodOptions {
			if origin != "" {
				c.Header("Access-Control-Allow-Methods", methodsStr)
				c.Header("Access-Control-Allow-Headers", headersStr)
				c.Header("Access-Control-Max-Age", maxAgeStr)
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
