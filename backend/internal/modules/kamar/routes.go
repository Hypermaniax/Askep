package kamar

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "kamar", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "kamar", middleware.AksiManage)
	routes := protected.Group("/kamars", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.GET("/:id", view, handler.Get)
	routes.POST("", manage, handler.Create)
	routes.PATCH("/:id", manage, handler.Update)
	routes.DELETE("/:id", manage, handler.Delete)
}
