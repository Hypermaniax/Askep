package kegiatan

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "absensi_kegiatan", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "absensi_kegiatan", middleware.AksiManage)
	routes := protected.Group("/kegiatan", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.GET("/:id", view, handler.Get)
	routes.GET("/:id/cover", view, handler.DownloadCover)
	routes.POST("", manage, handler.Create)
	routes.PATCH("/:id", manage, handler.Update)
	routes.DELETE("/:id", manage, handler.Delete)
	routes.POST("/:id/cover", manage, handler.UploadCover)
	routes.DELETE("/:id/cover", manage, handler.DeleteCover)
	routes.PUT("/:id/absensi/:userId", manage, handler.UpsertAbsensi)
}

func RegisterPublicRoutes(public *gin.RouterGroup, handler *Handler) {
	public.GET("/kegiatan", handler.ListPublic)
	public.GET("/kegiatan/:id/cover", handler.PublicCover)
}
