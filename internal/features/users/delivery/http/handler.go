package http

import (
	"github.com/gin-gonic/gin"
	"link-shortener/internal/features/users/dto"
	"link-shortener/internal/features/users/usecase"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/middleware"
)

// Handler handles user profile HTTP endpoints.
type Handler struct {
	useCase usecase.UserUseCase
}

// NewHandler creates a new users HTTP handler.
func NewHandler(useCase usecase.UserUseCase) *Handler {
	return &Handler{useCase: useCase}
}

// GetMe returns the profile of the currently authenticated user.
func (h *Handler) GetMe(c *gin.Context) {
	userID, err := middleware.GetAuthUserID(c)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	profile, err := h.useCase.GetProfile(c.Request.Context(), userID)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, profile)
}

// UpdateMe modifies the profile of the currently authenticated user.
func (h *Handler) UpdateMe(c *gin.Context) {
	userID, err := middleware.GetAuthUserID(c)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid profile update payload", err.Error()))
		return
	}

	updated, err := h.useCase.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, updated)
}
