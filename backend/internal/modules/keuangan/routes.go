package keuangan

import (
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	tagihanView := middleware.RequirePermission(checker, "keuangan.tagihan", middleware.AksiView)
	pembayaranView := middleware.RequirePermission(checker, "keuangan.pembayaran", middleware.AksiView)
	pembayaranManage := middleware.RequirePermission(checker, "keuangan.pembayaran", middleware.AksiManage)

	tagihan := protected.Group("/tagihan", asramaMiddleware)
	tagihan.GET("", tagihanView, handler.ListTagihan)
	tagihan.POST("/:id/pembayaran", tagihanView, handler.UploadPembayaran)

	pembayaran := protected.Group("/pembayaran", asramaMiddleware)
	pembayaran.GET("", pembayaranView, handler.ListPembayaran)
	pembayaran.POST("/:id/verify", pembayaranManage, handler.Verify)
	pembayaran.POST("/:id/reject", pembayaranManage, handler.Reject)
	pembayaran.GET("/:id/bukti", handler.DownloadBukti)
}
