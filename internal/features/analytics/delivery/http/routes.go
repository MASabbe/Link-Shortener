package http

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers analytics endpoints on the protected router group.
func RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc, h *Handler) {
	urlsGroup := router.Group("/urls")
	urlsGroup.Use(authMiddleware)
	{
		urlsGroup.GET("/:id/analytics", h.GetClicks)
		urlsGroup.GET("/:id/analytics/summary", h.GetSummary)
	}
}
