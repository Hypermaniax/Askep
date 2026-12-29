package impor

import (
	"log/slog"
	"net/http"
	"strings"

	"askep/backend/internal/httpx"
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

const (
	menuDataWarga  = "data_warga"
	menuInventaris = "inventaris"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, checker middleware.PermissionChecker, asramaMiddleware gin.HandlerFunc) {
	importRoutes := protected.Group("/impor", asramaMiddleware)
	importRoutes.GET("/template", requireTemplatePermission(checker), handler.Template)
	importRoutes.POST("/warga", middleware.RequirePermission(checker, menuDataWarga, middleware.AksiImport), handler.ImportWarga)
	importRoutes.POST("/inventaris", middleware.RequirePermission(checker, menuInventaris, middleware.AksiImport), handler.ImportInventaris)

	exportRoutes := protected.Group("/export", asramaMiddleware)
	exportRoutes.GET("/warga", middleware.RequirePermission(checker, menuDataWarga, middleware.AksiExport), handler.ExportWarga)
	exportRoutes.GET("/inventaris", middleware.RequirePermission(checker, menuInventaris, middleware.AksiExport), handler.ExportInventaris)
}

func requireTemplatePermission(checker middleware.PermissionChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		asramaContext, ok := middleware.AsramaContextFromContext(c)
		if !ok {
			httpx.AbortError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
			return
		}
		if asramaContext.AllAsrama {
			httpx.AbortError(c, http.StatusBadRequest, "BAD_REQUEST", "Pilih asrama aktif terlebih dahulu.", nil)
			return
		}
		jenis := strings.ToLower(strings.TrimSpace(c.Query("jenis")))
		menuKode := ""
		switch jenis {
		case JenisWarga:
			menuKode = menuDataWarga
		case JenisInventaris:
			menuKode = menuInventaris
		default:
			httpx.AbortError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Jenis impor tidak valid.", []httpx.ErrorDetail{{Field: "jenis", Message: "Jenis harus warga atau inventaris."}})
			return
		}
		allowed, err := checker.CheckPermission(c.Request.Context(), asramaContext, menuKode, middleware.AksiImport)
		if err != nil {
			slog.Error("gagal memeriksa izin impor")
			httpx.AbortError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
			return
		}
		if !allowed {
			httpx.AbortError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk mengakses fitur ini.", nil)
			return
		}
		c.Next()
	}
}
