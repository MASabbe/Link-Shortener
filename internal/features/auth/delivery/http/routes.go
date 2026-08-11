package http

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts authentication endpoints onto the API v1 router group.
func RegisterRoutes(router *gin.RouterGroup, h *Handler) {
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", h.Register)
		authGroup.POST("/login", h.Login)
		authGroup.POST("/refresh", h.Refresh)
		authGroup.POST("/logout", h.Logout)
	}
}
