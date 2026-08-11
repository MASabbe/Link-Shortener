package http

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers URL management endpoints on the protected router group.
func RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc, h *Handler) {
	urlsGroup := router.Group("/urls")
	urlsGroup.Use(authMiddleware)
	{
		urlsGroup.POST("", h.CreateURL)
		urlsGroup.GET("", h.ListURLs)
		urlsGroup.GET("/:id", h.GetURL)
		urlsGroup.PATCH("/:id", h.UpdateURL)
		urlsGroup.DELETE("/:id", h.DeleteURL)
	}
}
