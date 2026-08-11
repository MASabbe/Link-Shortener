package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"link-shortener/internal/features/apikeys/dto"
	"link-shortener/internal/features/apikeys/usecase"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/middleware"
)

// Handler handles API key management endpoints.
type Handler struct {
	useCase usecase.APIKeyUseCase
}

// NewHandler creates a new API key HTTP handler.
func NewHandler(useCase usecase.APIKeyUseCase) *Handler {
	return &Handler{useCase: useCase}
}

// Create generates a new API key for the authenticated user.
func (h *Handler) Create(c *gin.Context) {
	userID, err := middleware.GetAuthUserID(c)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	var req dto.CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid request body", err.Error()))
		return
	}

	resp, err := h.useCase.CreateAPIKey(c.Request.Context(), userID, req)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONCreated(c, resp)
}

// List returns all API keys belonging to the authenticated user.
func (h *Handler) List(c *gin.Context) {
	userID, err := middleware.GetAuthUserID(c)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	keys, err := h.useCase.ListAPIKeys(c.Request.Context(), userID)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, keys)
}

// Revoke deactivates an existing API key.
func (h *Handler) Revoke(c *gin.Context) {
	userID, err := middleware.GetAuthUserID(c)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	idStr := c.Param("id")
	keyID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid API key ID format", nil))
		return
	}

	if err := h.useCase.RevokeAPIKey(c.Request.Context(), keyID, userID); err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, gin.H{
		"message": "API key revoked successfully",
	})
}
