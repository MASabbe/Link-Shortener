package http

import "github.com/gin-gonic/gin"

// RegisterRoutes registers API key management routes under the protected group.
func RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc, h *Handler) {
	keysGroup := router.Group("/api-keys")
	keysGroup.Use(authMiddleware)
	{
		keysGroup.POST("", h.Create)
		keysGroup.GET("", h.List)
		keysGroup.DELETE("/:id", h.Revoke)
	}
}
