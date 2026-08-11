package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"link-shortener/internal/features/redirects/domain"
	"link-shortener/internal/features/redirects/usecase"
	"link-shortener/internal/shared/middleware"
)

// Handler handles high-performance URL redirection.
type Handler struct {
	useCase usecase.RedirectUseCase
}

// NewHandler creates a new Redirect HTTP handler.
func NewHandler(useCase usecase.RedirectUseCase) *Handler {
	return &Handler{useCase: useCase}
}

// Redirect resolves the short code and performs an immediate HTTP 307 temporary redirect.
func (h *Handler) Redirect(c *gin.Context) {
	shortCode := c.Param("short_code")

	meta := domain.ClickEventMetadata{
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Referer:   c.Request.Referer(),
	}

	destURL, err := h.useCase.ResolveRedirect(c.Request.Context(), shortCode, meta)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, destURL)
}
