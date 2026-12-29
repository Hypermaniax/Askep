package peminjaman

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, menuKode, middleware.AksiView)
	manage := middleware.RequirePermission(checker, menuKode, middleware.AksiManage)

	areas := protected.Group("/area", asramaMiddleware)
	areas.GET("", view, handler.ListAreas)
	areas.GET("/:id", view, handler.GetArea)
	areas.POST("", manage, handler.CreateArea)
	areas.PATCH("/:id", manage, handler.UpdateArea)
	areas.DELETE("/:id", manage, handler.DeleteArea)

	peminjaman := protected.Group("/peminjaman-area", asramaMiddleware)
	peminjaman.GET("", view, handler.ListPeminjaman)
	peminjaman.GET("/:id", view, handler.GetPeminjaman)
	peminjaman.POST("", manage, handler.CreatePeminjaman)
	peminjaman.PATCH("/:id", manage, handler.UpdatePeminjaman)
	peminjaman.POST("/:id/cancel", manage, handler.CancelPeminjaman)
	peminjaman.DELETE("/:id", manage, handler.CancelPeminjaman)
}
