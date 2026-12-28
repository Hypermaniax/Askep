package auth

import (
	"errors"
	"log/slog"
	"net"
	"net/http"

	"askep/backend/internal/httpx"
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

const internalErrorMessage = "Terjadi kesalahan pada server."

type Handler struct {
	service      *Service
	cookieSecure bool
}

func NewHandler(service *Service, cookieSecure bool) *Handler {
	return &Handler{service: service, cookieSecure: cookieSecure}
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if !bindJSON(c, &req) {
		return
	}
	user, err := h.service.Register(c.Request.Context(), req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": user})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if !bindJSON(c, &req) {
		return
	}
	result, err := h.service.Login(c.Request.Context(), req, requestIP(c))
	if err != nil {
		h.respondError(c, err)
		return
	}
	SetSessionCookie(c, result.Token, result.ExpiresAt, h.cookieSecure)
	c.JSON(http.StatusOK, gin.H{"data": result.User})
}

func (h *Handler) Logout(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	if err := h.service.Logout(c.Request.Context(), principal.UserID, principal.SessionID); err != nil {
		h.respondError(c, err)
		return
	}
	ClearSessionCookie(c, h.cookieSecure)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": "logged_out"}})
}

func (h *Handler) Me(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	user, err := h.service.GetProfile(c.Request.Context(), principal.UserID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": user})
}

func (h *Handler) UpdateMe(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	var req UpdateProfileRequest
	if !bindJSON(c, &req) {
		return
	}
	user, err := h.service.UpdateProfile(c.Request.Context(), principal.UserID, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": user})
}

func (h *Handler) ChangePassword(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	var req ChangePasswordRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.service.ChangePassword(c.Request.Context(), principal.UserID, req); err != nil {
		h.respondError(c, err)
		return
	}
	ClearSessionCookie(c, h.cookieSecure)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": "password_changed"}})
}

func (h *Handler) respondError(c *gin.Context, err error) {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{
			{Field: validationErr.Field, Message: validationErr.Message},
		})
		return
	}

	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Email atau password salah.", nil)
	case errors.Is(err, ErrEmailTaken):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Email sudah terdaftar.", nil)
	case errors.Is(err, ErrRateLimited):
		httpx.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak percobaan masuk. Coba lagi nanti.", nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan.", nil)
	case errors.Is(err, middleware.ErrUnauthenticated):
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
	default:
		slog.Error("permintaan auth gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", internalErrorMessage, nil)
	}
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

func requestIP(c *gin.Context) string {
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.Request.RemoteAddr
	}
	return host
}
