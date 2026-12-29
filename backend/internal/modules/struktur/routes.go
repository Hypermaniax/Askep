package struktur

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "struktur_organisasi", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "struktur_organisasi", middleware.AksiManage)
	routes := protected.Group("/struktur-organisasi", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.POST("", manage, handler.Create)
	routes.GET("/:id", view, handler.Get)
	routes.PATCH("/:id", manage, handler.Update)
	routes.DELETE("/:id", manage, handler.Delete)
}
