package http

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers user profile routes under the protected API group.
func RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc, h *Handler) {
	usersGroup := router.Group("/users")
	usersGroup.Use(authMiddleware)
	{
		usersGroup.GET("/me", h.GetMe)
		usersGroup.PATCH("/me", h.UpdateMe)
	}
}
