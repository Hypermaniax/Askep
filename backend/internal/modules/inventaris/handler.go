package inventaris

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

func (h *Handler) List(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	var query struct {
		KamarID  string `form:"kamar_id"`
		Lokasi   string `form:"lokasi" binding:"omitempty,oneof=umum kamar"`
		Kategori string `form:"kategori" binding:"max=80"`
		Kondisi  string `form:"kondisi" binding:"omitempty,oneof=baik rusak_ringan rusak_berat"`
		Q        string `form:"q" binding:"max=100"`
		Sort     string `form:"sort" binding:"omitempty,oneof=nama_asc nama_desc terbaru terlama"`
		Page     int    `form:"page"`
		PerPage  int    `form:"per_page"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	var kamarID *uuid.UUID
	if strings.TrimSpace(query.KamarID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(query.KamarID))
		if err != nil {
			httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: "kamar_id", Message: "ID kamar tidak valid."}})
			return
		}
		kamarID = &id
	}
	response, err := h.service.List(c.Request.Context(), ac, Filter{
		KamarID: kamarID, Lokasi: query.Lokasi, Kategori: query.Kategori,
		Kondisi: query.Kondisi, Q: query.Q, Sort: query.Sort,
		Page: query.Page, PerPage: query.PerPage,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) ListKamarOptions(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.ListKamarOptions(c.Request.Context(), ac)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.Get(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.Create(c.Request.Context(), ac, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": response})
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req UpdateRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.Update(c.Request.Context(), ac, id, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.Delete(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data inventaris tidak ditemukan.", nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk inventaris ini.", nil)
	case errors.Is(err, ErrKamarInvalid):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: "kamar_id", Message: "Kamar tidak ditemukan di asrama aktif."}})
	case errors.Is(err, ErrInvalidInput):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data inventaris tidak valid.", nil)
	default:
		slog.Error("permintaan inventaris gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}

func parseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "ID inventaris tidak valid.", nil)
		return uuid.Nil, false
	}
	return id, true
}

func bindJSON(c *gin.Context, destination any) bool {
	if err := c.ShouldBindJSON(destination); err != nil {
		if httpx.ValidationError(c, err) {
			return false
		}
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Format permintaan tidak valid.", nil)
		return false
	}
	return true
}
