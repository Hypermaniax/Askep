package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"askep/backend/internal/httpx"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const asramaErrorLogMessage = "gagal memeriksa konteks asrama"

func Asrama(resolver AsramaResolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := PrincipalFromContext(c)
		if !ok {
			httpx.AbortError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
			return
		}

		rawAsramaID := strings.TrimSpace(c.GetHeader("X-Asrama-Id"))
		if rawAsramaID == "" {
			if principal.IsSuperAdmin {
				SetAsramaContext(c, AsramaContext{
					UserID:       principal.UserID,
					IsSuperAdmin: true,
					AllAsrama:    true,
				})
				c.Next()
				return
			}
			httpx.AbortError(c, http.StatusBadRequest, "BAD_REQUEST", "Asrama aktif wajib dipilih.", nil)
			return
		}

		asramaID, err := uuid.Parse(rawAsramaID)
		if err != nil {
			httpx.AbortError(c, http.StatusBadRequest, "BAD_REQUEST", "Header X-Asrama-Id tidak valid.", nil)
			return
		}

		asramaContext, allowed, err := resolver.ResolveAsrama(c.Request.Context(), principal.UserID, principal.IsSuperAdmin, asramaID)
		if err != nil {
			slog.Error(asramaErrorLogMessage)
			httpx.AbortError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
			return
		}
		if !allowed {
			httpx.AbortError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki akses ke asrama ini.", nil)
			return
		}

		asramaContext.UserID = principal.UserID
		asramaContext.IsSuperAdmin = principal.IsSuperAdmin
		SetAsramaContext(c, asramaContext)
		c.Next()
	}
}

func RequirePermission(checker PermissionChecker, menuKode, aksi string) gin.HandlerFunc {
	return func(c *gin.Context) {
		asramaContext, ok := AsramaContextFromContext(c)
		if !ok {
			httpx.AbortError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
			return
		}

		if asramaContext.AllAsrama && (aksi == AksiManage || aksi == AksiImport) {
			httpx.AbortError(c, http.StatusBadRequest, "BAD_REQUEST", "Pilih asrama aktif terlebih dahulu untuk aksi tulis.", nil)
			return
		}

		allowed, err := checker.CheckPermission(c.Request.Context(), asramaContext, menuKode, aksi)
		if err != nil {
			slog.Error(asramaErrorLogMessage)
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
