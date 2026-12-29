package laporan

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "laporan", middleware.AksiView)
	exportPermission := middleware.RequirePermission(checker, "laporan", middleware.AksiExport)
	routes := protected.Group("/laporan", asramaMiddleware)
	routes.GET("/:jenis/export", exportPermission, handler.Export)
	routes.GET("/:jenis", view, handler.Get)
}
