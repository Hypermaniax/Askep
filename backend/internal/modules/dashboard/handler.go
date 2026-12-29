package dashboard

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"askep/backend/internal/httpx"
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Get(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	var asramaID *uuid.UUID
	raw := strings.TrimSpace(c.GetHeader("X-Asrama-Id"))
	if raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Header X-Asrama-Id tidak valid.", nil)
			return
		}
		asramaID = &parsed
	}
	response, err := h.service.Get(c.Request.Context(), principal, asramaID)
	if err != nil {
		switch {
		case errors.Is(err, ErrForbidden):
			httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki akses ke dashboard ini.", nil)
		case errors.Is(err, ErrAsramaRequired):
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Asrama aktif wajib dipilih.", nil)
		default:
			slog.Error("permintaan dashboard gagal")
			httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}
