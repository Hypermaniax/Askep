package pengguna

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
	var query struct {
		Q        string `form:"q" json:"q" binding:"max=100"`
		IsActive *bool  `form:"is_active" json:"is_active"`
		Status   string `form:"status" json:"status" binding:"omitempty,oneof=active inactive"`
		AsramaID string `form:"asrama_id" json:"asrama_id" binding:"max=36"`
		RoleID   string `form:"role_id" json:"role_id" binding:"max=36"`
		Page     int    `form:"page" json:"page"`
		PerPage  int    `form:"per_page" json:"per_page"`
		PageSize int    `form:"page_size" json:"page_size"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	perPage := query.PerPage
	if perPage <= 0 {
		perPage = query.PageSize
	}
	active := query.IsActive
	if active == nil && strings.TrimSpace(query.Status) != "" {
		value := strings.ToLower(strings.TrimSpace(query.Status)) == "active"
		active = &value
	}
	response, err := h.service.List(c.Request.Context(), Filter{
		Q: query.Q, IsActive: active, AsramaID: query.AsramaID, RoleID: query.RoleID,
		Page: query.Page, PerPage: perPage,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) Create(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	var req CreateRequest
	if !bindJSON(c, &req) {
		return
	}
	response, err := h.service.Create(c.Request.Context(), principal.UserID, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": response})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	response, err := h.service.ResetPassword(c.Request.Context(), principal.UserID, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) Nonaktif(c *gin.Context) { h.setActive(c, false) }

func (h *Handler) Aktif(c *gin.Context) { h.setActive(c, true) }

func (h *Handler) setActive(c *gin.Context, active bool) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	response, err := h.service.SetActive(c.Request.Context(), principal.UserID, id, active)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) RevokeSessions(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	response, err := h.service.RevokeSessions(c.Request.Context(), principal.UserID, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) respondError(c *gin.Context, err error) {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: validationErr.Field, Message: validationErr.Message}})
		return
	}
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Pengguna tidak ditemukan.", nil)
	case errors.Is(err, ErrEmailTaken):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Email sudah terdaftar.", nil)
	case errors.Is(err, ErrLastSuperAdmin):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Super Admin aktif terakhir tidak dapat dinonaktifkan.", nil)
	default:
		slog.Error("permintaan manajemen pengguna gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}

func parseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "ID pengguna tidak valid.", nil)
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
