package pendaftaran

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	protected.POST("/pendaftaran", handler.Submit)
	protected.GET("/pendaftaran/form", handler.Form)
	protected.GET("/pendaftaran/saya", handler.GetSaya)
	protected.PATCH("/pendaftaran/saya/asrama", handler.ChangeAsrama)
	protected.POST("/pendaftaran/saya/dokumen", handler.UploadDocument)
	protected.GET("/pendaftaran/dokumen/:id", handler.DownloadDocument)

	view := middleware.RequirePermission(checker, "pendaftaran", middleware.AksiView)
	manage := middleware.RequirePermission(checker, "pendaftaran", middleware.AksiManage)
	protected.GET("/pendaftaran", asramaMiddleware, view, handler.List)
	protected.POST("/pendaftaran/:id/approve", asramaMiddleware, manage, handler.Approve)
	protected.POST("/pendaftaran/:id/reject", asramaMiddleware, manage, handler.Reject)
}
