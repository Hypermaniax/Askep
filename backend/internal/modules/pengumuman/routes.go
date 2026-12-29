package pengumuman

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "pengumuman", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "pengumuman", middleware.AksiManage)
	routes := protected.Group("/pengumuman", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.POST("", manage, handler.Create)
	routes.GET("/:id", view, handler.Get)
	routes.PATCH("/:id", manage, handler.Update)
	routes.DELETE("/:id", manage, handler.Delete)
	routes.POST("/:id/publish", manage, handler.Publish)
	routes.POST("/:id/unpublish", manage, handler.Unpublish)
}
