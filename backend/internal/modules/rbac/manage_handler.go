package rbac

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

func (h *Handler) MeMenus(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	var asramaID *uuid.UUID
	if raw := strings.TrimSpace(c.GetHeader("X-Asrama-Id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Header X-Asrama-Id tidak valid.", nil)
			return
		}
		asramaID = &parsed
	}
	response, err := h.access.ListMeMenus(c.Request.Context(), principal.UserID, principal.IsSuperAdmin, asramaID)
	if err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) ListMenus(c *gin.Context) {
	items, err := h.access.ListMenus(c.Request.Context())
	if err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) UpdateMenu(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req UpdateMenuRequest
	if !bindManageJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	item, err := h.access.SetMenuActive(c.Request.Context(), ac, id, *req.IsActive)
	if err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (h *Handler) ListRoles(c *gin.Context) {
	asramaID, ok := parseID(c, "id")
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	items, err := h.access.ListRoles(c.Request.Context(), ac, asramaID)
	if err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) CreateRole(c *gin.Context) {
	asramaID, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req CreateRoleRequest
	if !bindManageJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	item, err := h.access.CreateRole(c.Request.Context(), ac, asramaID, req)
	if err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

func (h *Handler) UpdateRole(c *gin.Context) {
	roleID, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req UpdateRoleRequest
	if !bindManageJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	item, err := h.access.UpdateRole(c.Request.Context(), ac, roleID, req)
	if err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (h *Handler) DeleteRole(c *gin.Context) {
	roleID, ok := parseID(c, "id")
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	if err := h.access.DeleteRole(c.Request.Context(), ac, roleID); err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": "deleted"}})
}

func (h *Handler) RoleMenus(c *gin.Context) {
	roleID, ok := parseID(c, "id")
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.access.GetRoleMenus(c.Request.Context(), ac, roleID)
	if err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) ReplaceRoleMenus(c *gin.Context) {
	roleID, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req ReplaceRoleMenusRequest
	if !bindManageJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	if err := h.access.ReplaceRoleMenus(c.Request.Context(), ac, roleID, req); err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": "updated"}})
}

func (h *Handler) ListMembers(c *gin.Context) {
	roleID, ok := parseID(c, "id")
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	items, err := h.access.ListMembers(c.Request.Context(), ac, roleID)
	if err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) AssignMember(c *gin.Context) {
	roleID, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req AssignMemberRequest
	if !bindManageJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	if err := h.access.AssignMember(c.Request.Context(), ac, roleID, req.UserID); err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": "assigned"}})
}

func (h *Handler) RemoveMember(c *gin.Context) {
	roleID, ok := parseID(c, "id")
	if !ok {
		return
	}
	userID, ok := parseID(c, "userId")
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	if err := h.access.RemoveMember(c.Request.Context(), ac, roleID, userID); err != nil {
		h.respondManageError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": "removed"}})
}

func (h *Handler) respondManageError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrRoleNotFound), errors.Is(err, ErrMenuNotFound), errors.Is(err, ErrMemberNotFound), errors.Is(err, ErrUserNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan.", nil)
	case errors.Is(err, ErrRoleLocked):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Role terkunci tidak dapat diubah.", nil)
	case errors.Is(err, ErrRoleInUse):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Role atau slug sudah digunakan.", nil)
	case errors.Is(err, ErrAsramaRequired):
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Pilih asrama aktif terlebih dahulu.", nil)
	case errors.Is(err, ErrManageForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk data ini.", nil)
	case errors.Is(err, ErrInvalidRoleInput), errors.Is(err, ErrInvalidMenuGrant):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", nil)
	default:
		slog.Error("permintaan role/menu gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}

func parseID(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "ID tidak valid.", nil)
		return uuid.Nil, false
	}
	return id, true
}

func bindManageJSON(c *gin.Context, destination any) bool {
	if err := c.ShouldBindJSON(destination); err != nil {
		if httpx.ValidationError(c, err) {
			return false
		}
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Format permintaan tidak valid.", nil)
		return false
	}
	return true
}
