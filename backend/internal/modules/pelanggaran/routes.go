package pelanggaran

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "pelanggaran", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "pelanggaran", middleware.AksiManage)
	routes := protected.Group("/pelanggaran", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.GET("/saya", view, handler.ListSaya)
	routes.GET("/:id", view, handler.Get)
	routes.POST("", manage, handler.Create)
	routes.PATCH("/:id", manage, handler.Update)
	routes.DELETE("/:id", manage, handler.Delete)
}
