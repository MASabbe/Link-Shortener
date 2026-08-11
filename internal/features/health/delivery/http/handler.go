package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"link-shortener/internal/config"
	"link-shortener/internal/features/health/usecase"
	"link-shortener/internal/shared/middleware"
)

// Handler handles health and readiness HTTP requests.
type Handler struct {
	cfg     config.AppConfig
	useCase *usecase.HealthUseCase
}

// NewHandler creates a new health delivery handler.
func NewHandler(cfg config.AppConfig, useCase *usecase.HealthUseCase) *Handler {
	return &Handler{
		cfg:     cfg,
		useCase: useCase,
	}
}

// HealthCheck (Liveness probe) returns 200 OK without running heavy queries.
func (h *Handler) HealthCheck(c *gin.Context) {
	middleware.JSONSuccess(c, gin.H{
		"status":    "ok",
		"app":       h.cfg.Name,
		"version":   h.cfg.Version,
		"env":       h.cfg.Environment,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// ReadinessCheck (Readiness probe) verifies live connectivity to Postgres and Redis.
func (h *Handler) ReadinessCheck(c *gin.Context) {
	report, isReady := h.useCase.CheckReadiness(c.Request.Context())

	if !isReady {
		c.JSON(http.StatusServiceUnavailable, middleware.ResponseEnvelope{
			Success:   false,
			Data:      report,
			RequestID: middleware.GetRequestID(c),
		})
		return
	}

	middleware.JSONSuccess(c, report)
}
