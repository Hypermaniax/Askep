package pengguna

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	routes := protected.Group("/pengguna", middleware.RequireSuperAdmin())
	routes.GET("", handler.List)
	routes.POST("", handler.Create)
	routes.POST("/:id/reset-password", handler.ResetPassword)
	routes.POST("/:id/nonaktif", handler.Nonaktif)
	routes.POST("/:id/aktif", handler.Aktif)
	routes.POST("/:id/revoke-sessions", handler.RevokeSessions)
}
