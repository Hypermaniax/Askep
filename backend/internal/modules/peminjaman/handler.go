package peminjaman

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

func (h *Handler) ListAreas(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	var query struct {
		Jenis    string `form:"jenis" binding:"max=40"`
		IsActive *bool  `form:"is_active"`
		Page     int    `form:"page"`
		PerPage  int    `form:"per_page"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	response, err := h.service.ListAreas(c.Request.Context(), ac, AreaFilter{
		Jenis: query.Jenis, IsActive: query.IsActive, Page: query.Page, PerPage: query.PerPage,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) GetArea(c *gin.Context) {
	id, ok := parseID(c, "area")
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.GetArea(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) CreateArea(c *gin.Context) {
	var req CreateAreaRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.CreateArea(c.Request.Context(), ac, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": response})
}

func (h *Handler) UpdateArea(c *gin.Context) {
	id, ok := parseID(c, "area")
	if !ok {
		return
	}
	var req UpdateAreaRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.UpdateArea(c.Request.Context(), ac, id, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) DeleteArea(c *gin.Context) {
	id, ok := parseID(c, "area")
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.DeleteArea(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) ListPeminjaman(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	var query struct {
		Tanggal       string `form:"tanggal"`
		TanggalDari   string `form:"tanggal_dari"`
		TanggalSampai string `form:"tanggal_sampai"`
		AreaID        string `form:"area_id"`
		Status        string `form:"status" binding:"max=20"`
		Q             string `form:"q" binding:"max=100"`
		Page          int    `form:"page"`
		PerPage       int    `form:"per_page"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	var areaID *uuid.UUID
	if strings.TrimSpace(query.AreaID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(query.AreaID))
		if err != nil {
			httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: "area_id", Message: "ID area tidak valid."}})
			return
		}
		areaID = &id
	}
	response, err := h.service.ListPeminjaman(c.Request.Context(), ac, PeminjamanFilter{
		Tanggal: query.Tanggal, TanggalDari: query.TanggalDari, TanggalSampai: query.TanggalSampai,
		AreaID: areaID, Status: query.Status, Q: query.Q, Page: query.Page, PerPage: query.PerPage,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) GetPeminjaman(c *gin.Context) {
	id, ok := parseID(c, "peminjaman area")
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.GetPeminjaman(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) CreatePeminjaman(c *gin.Context) {
	var req CreatePeminjamanRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	result, err := h.service.CreatePeminjaman(c.Request.Context(), ac, req, confirmRequest(c, req.Confirm))
	if err != nil {
		h.respondError(c, err)
		return
	}
	status := http.StatusCreated
	if result.ButuhKonfirmasi {
		status = http.StatusOK
	}
	c.JSON(status, gin.H{"data": result})
}

func (h *Handler) UpdatePeminjaman(c *gin.Context) {
	id, ok := parseID(c, "peminjaman area")
	if !ok {
		return
	}
	var req UpdatePeminjamanRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	result, err := h.service.UpdatePeminjaman(c.Request.Context(), ac, id, req, confirmRequest(c, req.Confirm))
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) CancelPeminjaman(c *gin.Context) {
	id, ok := parseID(c, "peminjaman area")
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	result, err := h.service.CancelPeminjaman(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func confirmRequest(c *gin.Context, bodyConfirm bool) bool {
	raw := strings.ToLower(strings.TrimSpace(c.Query("confirm")))
	return bodyConfirm || raw == "true" || raw == "1"
}

func (h *Handler) respondError(c *gin.Context, err error) {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: validationErr.Field, Message: validationErr.Message}})
		return
	}
	switch {
	case errors.Is(err, ErrAreaNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data area tidak ditemukan.", nil)
	case errors.Is(err, ErrPeminjamanNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data peminjaman area tidak ditemukan.", nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk peminjaman area ini.", nil)
	default:
		slog.Error("permintaan peminjaman area gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}

func parseID(c *gin.Context, label string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "ID "+label+" tidak valid.", nil)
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
