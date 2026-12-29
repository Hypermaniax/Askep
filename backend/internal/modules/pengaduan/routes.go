package pengaduan

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "pengaduan", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "pengaduan", middleware.AksiManage)
	routes := protected.Group("/pengaduan", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.POST("", manage, handler.Create)
	routes.GET("/:id", view, handler.Get)
	routes.PATCH("/:id", manage, handler.Update)
	routes.DELETE("/:id", manage, handler.Delete)
	routes.PATCH("/:id/status", manage, handler.UpdateStatus)
	routes.PATCH("/:id/tanggapan", manage, handler.UpdateTanggapan)
	routes.POST("/:id/foto", manage, handler.UploadFoto)
	routes.GET("/:id/foto", view, handler.DownloadFoto)
	routes.DELETE("/:id/foto", manage, handler.DeleteFoto)
}
