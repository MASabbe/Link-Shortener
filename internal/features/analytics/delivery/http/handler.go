package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"link-shortener/internal/features/analytics/dto"
	"link-shortener/internal/features/analytics/usecase"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/middleware"
)

// Handler handles analytics reporting HTTP endpoints.
type Handler struct {
	useCase usecase.AnalyticsUseCase
}

// NewHandler creates a new Analytics HTTP handler.
func NewHandler(useCase usecase.AnalyticsUseCase) *Handler {
	return &Handler{useCase: useCase}
}

// GetSummary returns aggregated analytics metrics for a specific shortened URL.
func (h *Handler) GetSummary(c *gin.Context) {
	userID, err := middleware.GetAuthUserID(c)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	idStr := c.Param("id")
	urlID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid URL ID format (must be a valid UUID)", nil))
		return
	}

	var query dto.AnalyticsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid analytics query parameters", err.Error()))
		return
	}

	summary, err := h.useCase.GetSummary(c.Request.Context(), urlID, userID, query)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, summary)
}

// GetClicks returns paginated raw click events history for a specific shortened URL.
func (h *Handler) GetClicks(c *gin.Context) {
	userID, err := middleware.GetAuthUserID(c)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	idStr := c.Param("id")
	urlID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid URL ID format (must be a valid UUID)", nil))
		return
	}

	var query dto.AnalyticsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid analytics query parameters", err.Error()))
		return
	}

	resp, err := h.useCase.ListClicks(c.Request.Context(), urlID, userID, query)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccessWithMeta(c, resp.Clicks, resp.Pagination)
}
