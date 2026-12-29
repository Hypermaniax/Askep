package audit

import (
	"errors"
	"log/slog"
	"net/http"

	"askep/backend/internal/httpx"
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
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
		From     string `form:"from" json:"from" binding:"max=10"`
		To       string `form:"to" json:"to" binding:"max=10"`
		UserID   string `form:"user_id" json:"user_id" binding:"max=36"`
		Aksi     string `form:"aksi" json:"aksi" binding:"max=80"`
		Entitas  string `form:"entitas" json:"entitas" binding:"max=60"`
		AsramaID string `form:"asrama_id" json:"asrama_id" binding:"max=36"`
		Page     int    `form:"page" json:"page"`
		PageSize int    `form:"page_size" json:"page_size"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	response, err := h.service.List(c.Request.Context(), ac, Filter{
		From: query.From, To: query.To, UserID: query.UserID, Aksi: query.Aksi,
		Entitas: query.Entitas, AsramaID: query.AsramaID, Page: query.Page, PageSize: query.PageSize,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) respondError(c *gin.Context, err error) {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Filter audit tidak valid.", []httpx.ErrorDetail{{Field: validationErr.Field, Message: validationErr.Message}})
		return
	}
	if errors.Is(err, ErrForbidden) {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk audit asrama ini.", nil)
		return
	}
	slog.Error("permintaan audit gagal")
	httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
}
