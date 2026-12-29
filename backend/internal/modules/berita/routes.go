package berita

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "berita", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "berita", middleware.AksiManage)
	routes := protected.Group("/berita", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.GET("/:id", view, handler.Get)
	routes.GET("/:id/cover", view, handler.DownloadCover)
	routes.POST("", manage, handler.Create)
	routes.PUT("/:id", manage, handler.Update)
	routes.PATCH("/:id", manage, handler.Update)
	routes.DELETE("/:id", manage, handler.Delete)
	routes.POST("/:id/publish", manage, handler.Publish)
	routes.POST("/:id/unpublish", manage, handler.Unpublish)
	routes.POST("/:id/cover", manage, handler.UploadCover)
	routes.DELETE("/:id/cover", manage, handler.DeleteCover)
}

func RegisterPublicRoutes(public *gin.RouterGroup, handler *Handler) {
	public.GET("/berita", handler.ListPublic)
	public.GET("/berita/opsi-filter", handler.PublicFilterOptions)
	public.GET("/berita/:slug", handler.GetPublicBySlug)
	public.GET("/berita/:slug/cover", handler.PublicCover)
}
