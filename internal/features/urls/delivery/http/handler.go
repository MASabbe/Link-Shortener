package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"link-shortener/internal/features/urls/dto"
	"link-shortener/internal/features/urls/usecase"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/middleware"
)

// Handler handles URL management HTTP endpoints.
type Handler struct {
	useCase usecase.URLUseCase
}

// NewHandler creates a new URLs HTTP handler.
func NewHandler(useCase usecase.URLUseCase) *Handler {
	return &Handler{useCase: useCase}
}

// CreateURL shortens a destination URL for the authenticated user.
func (h *Handler) CreateURL(c *gin.Context) {
	userID, err := middleware.GetAuthUserID(c)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	var req dto.CreateShortURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid URL creation payload", err.Error()))
		return
	}

	resp, err := h.useCase.Create(c.Request.Context(), &userID, req)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONCreated(c, resp)
}

// ListURLs returns the authenticated user's URLs with pagination and optional search filter.
func (h *Handler) ListURLs(c *gin.Context) {
	userID, err := middleware.GetAuthUserID(c)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	var query dto.ListURLsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid query parameters", err.Error()))
		return
	}

	resp, err := h.useCase.ListByUser(c.Request.Context(), userID, query)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccessWithMeta(c, resp.URLs, resp.Pagination)
}

// GetURL retrieves the details of a single shortened URL by ID.
func (h *Handler) GetURL(c *gin.Context) {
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

	resp, err := h.useCase.GetByID(c.Request.Context(), urlID, userID)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, resp)
}

// UpdateURL modifies the destination URL, title, expiration, or active status of an existing short link.
func (h *Handler) UpdateURL(c *gin.Context) {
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

	var req dto.UpdateShortURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid URL update payload", err.Error()))
		return
	}

	resp, err := h.useCase.Update(c.Request.Context(), urlID, userID, req)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, resp)
}

// DeleteURL soft-deletes an existing short link and evicts it from cache.
func (h *Handler) DeleteURL(c *gin.Context) {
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

	if err := h.useCase.Delete(c.Request.Context(), urlID, userID); err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, gin.H{
		"message": "Short URL deleted successfully",
	})
}
