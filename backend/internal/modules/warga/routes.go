package warga

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	view := middleware.RequirePermission(checker, "data_warga", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "data_warga", middleware.AksiManage)
	routes := protected.Group("/warga", asramaMiddleware)
	routes.GET("", view, handler.List)
	routes.GET("/:id", view, handler.Get)
	routes.POST("/:id/check-in", manage, handler.CheckIn)
	routes.POST("/:id/check-out", manage, handler.CheckOut)
	routes.POST("/:id/pindah-kamar", manage, handler.PindahKamar)
	routes.PATCH("/:id/status", manage, handler.SetActive)
}
