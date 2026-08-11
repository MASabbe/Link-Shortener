package http

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts health and readiness endpoints onto the Gin engine.
func RegisterRoutes(r *gin.Engine, h *Handler) {
	// Standard root health routes
	r.GET("/health", h.HealthCheck)
	r.GET("/ready", h.ReadinessCheck)

	// Kubernetes / cloud-native aliases
	r.GET("/healthz", h.HealthCheck)
	r.GET("/readyz", h.ReadinessCheck)
}
