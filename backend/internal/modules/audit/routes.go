package audit

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "audit", middleware.AksiView)
	routes := protected.Group("/audit-logs", asramaMiddleware)
	routes.GET("", view, handler.List)
}
