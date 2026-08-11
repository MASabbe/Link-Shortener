package http

import (
	"github.com/gin-gonic/gin"
	"link-shortener/internal/features/auth/dto"
	"link-shortener/internal/features/auth/usecase"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/middleware"
)

// Handler handles user authentication HTTP requests.
type Handler struct {
	useCase usecase.AuthUseCase
}

// NewHandler creates a new auth HTTP handler.
func NewHandler(useCase usecase.AuthUseCase) *Handler {
	return &Handler{useCase: useCase}
}

// Register creates a new user account.
func (h *Handler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid registration payload", err.Error()))
		return
	}

	clientIP := c.ClientIP()
	userAgent := c.Request.UserAgent()

	resp, err := h.useCase.Register(c.Request.Context(), req, clientIP, userAgent)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONCreated(c, resp)
}

// Login authenticates a user and returns new access/refresh tokens.
func (h *Handler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Invalid login payload", err.Error()))
		return
	}

	clientIP := c.ClientIP()
	userAgent := c.Request.UserAgent()

	resp, err := h.useCase.Login(c.Request.Context(), req, clientIP, userAgent)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, resp)
}

// Refresh handles single-use refresh token rotation.
func (h *Handler) Refresh(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Refresh token is required", err.Error()))
		return
	}

	clientIP := c.ClientIP()
	userAgent := c.Request.UserAgent()

	resp, err := h.useCase.RefreshToken(c.Request.Context(), req.RefreshToken, clientIP, userAgent)
	if err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, resp)
}

// Logout revokes the provided refresh token session.
func (h *Handler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.JSONError(c, domain.NewValidationError("Refresh token is required to logout", err.Error()))
		return
	}

	if err := h.useCase.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		middleware.JSONError(c, err)
		return
	}

	middleware.JSONSuccess(c, gin.H{
		"message": "Successfully logged out",
	})
}
