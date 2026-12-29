package tamu

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "buku_tamu", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "buku_tamu", middleware.AksiManage)
	routes := protected.Group("/tamu", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.GET("/warga", view, handler.ListWargaOptions)
	routes.POST("", manage, handler.Create)
	routes.GET("/:id", view, handler.Get)
	routes.PATCH("/:id", manage, handler.Update)
}
