package laporan

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"askep/backend/internal/httpx"
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Get(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	if strings.TrimSpace(c.Query("asrama_id")) != "" {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Gunakan header X-Asrama-Id untuk memilih asrama.", nil)
		return
	}
	var filter Filter
	if !bindQuery(c, &filter) {
		return
	}
	report, err := h.service.Get(c.Request.Context(), ac, c.Param("jenis"), filter)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": report})
}

func (h *Handler) Export(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	if strings.TrimSpace(c.Query("asrama_id")) != "" {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Gunakan header X-Asrama-Id untuk memilih asrama.", nil)
		return
	}
	var filter Filter
	if !bindQuery(c, &filter) {
		return
	}
	file, err := h.service.Export(c.Request.Context(), ac, c.Param("jenis"), c.Query("format"), filter)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, file.Nama))
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, file.ContentType, file.Data)
}

func bindQuery(c *gin.Context, filter *Filter) bool {
	if err := c.ShouldBindQuery(filter); err != nil {
		if httpx.ValidationError(c, err) {
			return false
		}
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		return false
	}
	return true
}

func (h *Handler) respondError(c *gin.Context, err error) {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: validationErr.Field, Message: validationErr.Message}})
		return
	}
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Jenis laporan tidak ditemukan.", nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk laporan ini.", nil)
	default:
		slog.Error("permintaan laporan gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}
