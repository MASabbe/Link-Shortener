package http

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the hot-path redirect route on the Gin router.
func RegisterRoutes(router *gin.Engine, h *Handler) {
	router.GET("/:short_code", h.Redirect)
}
