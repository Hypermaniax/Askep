package rbac

import (
	"log/slog"
	"net/http"

	"askep/backend/internal/httpx"
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	access *AccessService
}

func NewHandler(access *AccessService) *Handler {
	return &Handler{access: access}
}

func (h *Handler) MeAsramas(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}

	response, err := h.access.ListMeAsramas(c.Request.Context(), principal.UserID, principal.IsSuperAdmin)
	if err != nil {
		slog.Error("gagal membaca daftar asrama pengguna")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": response})
}
