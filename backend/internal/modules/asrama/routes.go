package asrama

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(group *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "pengaturan.asrama", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "pengaturan.asrama", middleware.AksiManage)

	group.POST("/asramas", middleware.RequireSuperAdmin(), handler.Create)
	routes := group.Group("/asramas", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.GET("/:id", view, handler.Get)
	routes.PATCH("/:id", manage, handler.Update)
	routes.DELETE("/:id", manage, handler.Delete)
}
