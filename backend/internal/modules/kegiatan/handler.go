package kegiatan

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"askep/backend/internal/httpx"
	"askep/backend/internal/middleware"
	"askep/backend/internal/storage"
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
		TanggalDari    string `form:"tanggal_dari"`
		TanggalSampai  string `form:"tanggal_sampai"`
		Q              string `form:"q" binding:"max=100"`
		TampilDiPublik *bool  `form:"tampil_di_publik"`
		Page           int    `form:"page"`
		PerPage        int    `form:"per_page"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	response, err := h.service.List(c.Request.Context(), ac, Filter{
		TanggalDari: query.TanggalDari, TanggalSampai: query.TanggalSampai,
		Q: query.Q, TampilDiPublik: query.TampilDiPublik,
		Page: query.Page, PerPage: query.PerPage,
	})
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

func (h *Handler) UploadCover(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	if !strings.HasPrefix(c.ContentType(), "multipart/form-data") {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Cover wajib diunggah sebagai multipart.", nil)
		return
	}
	maxBytes := h.service.MaxUploadBytes()
	if maxBytes > 0 {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+1<<20)
	}
	if err := c.Request.ParseMultipartForm(16 << 20); err != nil {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Ukuran atau format unggahan tidak valid.", nil)
		return
	}
	headers := c.Request.MultipartForm.File["file"]
	if len(headers) == 0 {
		headers = c.Request.MultipartForm.File["cover"]
	}
	if len(headers) == 0 {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "File cover wajib diunggah.", nil)
		return
	}
	data, err := readUpload(headers[0], maxBytes)
	if err != nil {
		h.respondError(c, err)
		return
	}
	response, err := h.service.UploadCover(c.Request.Context(), ac, id, data)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) DeleteCover(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.DeleteCover(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) DownloadCover(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	absPath, name, err := h.service.DownloadCover(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	serveCover(c, absPath, name)
}

func (h *Handler) UpsertAbsensi(c *gin.Context) {
	kegiatanID, ok := parseID(c)
	if !ok {
		return
	}
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "ID pengguna tidak valid.", nil)
		return
	}
	var req UpsertAbsensiRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.UpsertAbsensi(c.Request.Context(), ac, kegiatanID, userID, req.Status)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) ListPublic(c *gin.Context) {
	var query struct {
		Page    int `form:"page"`
		PerPage int `form:"per_page"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		return
	}
	response, err := h.service.ListPublic(c.Request.Context(), PublicFilter{Page: query.Page, PerPage: query.PerPage})
	if err != nil {
		slog.Error("permintaan kegiatan publik gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) PublicCover(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	absPath, name, err := h.service.PublicCover(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrCoverNotFound) {
			httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Cover kegiatan tidak ditemukan.", nil)
			return
		}
		slog.Error("permintaan cover publik gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
		return
	}
	serveCover(c, absPath, name)
}

func serveCover(c *gin.Context, absPath, name string) {
	contentType := mime.TypeByExtension(filepath.Ext(absPath))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	disposition := mime.FormatMediaType("inline", map[string]string{"filename": name})
	if disposition == "" {
		disposition = "inline"
	}
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", disposition)
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(absPath)
}

func (h *Handler) respondError(c *gin.Context, err error) {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: validationErr.Field, Message: validationErr.Message}})
		return
	}
	switch {
	case errors.Is(err, storage.ErrFileTooLarge), errors.Is(err, storage.ErrInvalidFormat):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Ukuran atau format file tidak valid.", nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Kegiatan tidak ditemukan.", nil)
	case errors.Is(err, ErrCoverNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Cover kegiatan tidak ditemukan.", nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk kegiatan ini.", nil)
	case errors.Is(err, ErrHasAbsensi):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Kegiatan masih memiliki data absensi.", nil)
	default:
		slog.Error("permintaan kegiatan gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}

func parseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		if c.FullPath() != "" && strings.Contains(c.FullPath(), "/public/") {
			httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan.", nil)
			return uuid.Nil, false
		}
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "ID tidak valid.", nil)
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

func readUpload(header *multipart.FileHeader, maxBytes int64) ([]byte, error) {
	file, err := header.Open()
	if err != nil {
		return nil, &ValidationError{Field: "file", Message: "File tidak dapat dibaca."}
	}
	defer func() { _ = file.Close() }()
	reader := io.Reader(file)
	if maxBytes > 0 {
		reader = io.LimitReader(file, maxBytes+1)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, &ValidationError{Field: "file", Message: "File tidak dapat dibaca."}
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return nil, storage.ErrFileTooLarge
	}
	return data, nil
}
