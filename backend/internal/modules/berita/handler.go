package berita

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
		Q           string `form:"q" binding:"max=100"`
		Kategori    string `form:"kategori" binding:"max=60"`
		IsPublished *bool  `form:"is_published"`
		Status      string `form:"status"`
		Page        int    `form:"page"`
		PerPage     int    `form:"per_page"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	response, err := h.service.List(c.Request.Context(), ac, Filter{
		Q: query.Q, Kategori: query.Kategori, IsPublished: query.IsPublished,
		Status: query.Status, Page: query.Page, PerPage: query.PerPage,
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

func (h *Handler) Publish(c *gin.Context) {
	h.changePublished(c, true)
}

func (h *Handler) Unpublish(c *gin.Context) {
	h.changePublished(c, false)
}

func (h *Handler) changePublished(c *gin.Context, publish bool) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	var (
		response *Response
		err      error
	)
	if publish {
		response, err = h.service.Publish(c.Request.Context(), ac, id)
	} else {
		response, err = h.service.Unpublish(c.Request.Context(), ac, id)
	}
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

func (h *Handler) ListPublic(c *gin.Context) {
	var query struct {
		Page     int    `form:"page"`
		PerPage  int    `form:"per_page"`
		Kategori string `form:"kategori"`
		AsramaID string `form:"asrama_id"`
		Asrama   string `form:"asrama"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	rawAsramaID := strings.TrimSpace(query.AsramaID)
	if rawAsramaID == "" {
		rawAsramaID = strings.TrimSpace(query.Asrama)
	}
	var asramaID *uuid.UUID
	if rawAsramaID != "" {
		parsed, err := uuid.Parse(rawAsramaID)
		if err != nil {
			httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: "asrama_id", Message: "Asrama harus berupa UUID yang valid."}})
			return
		}
		asramaID = &parsed
	}
	response, err := h.service.ListPublic(c.Request.Context(), PublicFilter{
		Page: query.Page, PerPage: query.PerPage, Kategori: query.Kategori, AsramaID: asramaID,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) PublicFilterOptions(c *gin.Context) {
	response, err := h.service.PublicFilterOptions(c.Request.Context())
	if err != nil {
		slog.Error("permintaan opsi filter berita publik gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) GetPublicBySlug(c *gin.Context) {
	response, err := h.service.GetPublicBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		h.respondPublicError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) PublicCover(c *gin.Context) {
	absPath, name, err := h.service.PublicCover(c.Request.Context(), c.Param("slug"))
	if err != nil {
		h.respondPublicError(c, err)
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

func (h *Handler) respondPublicError(c *gin.Context, err error) {
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrCoverNotFound) {
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Berita tidak ditemukan.", nil)
		return
	}
	if errors.Is(err, ErrStorage) {
		slog.Error("permintaan berita publik gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
		return
	}
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: validationErr.Field, Message: validationErr.Message}})
		return
	}
	slog.Error("permintaan berita publik gagal")
	httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
}

func (h *Handler) respondError(c *gin.Context, err error) {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: validationErr.Field, Message: validationErr.Message}})
		return
	}
	switch {
	case errors.Is(err, storage.ErrFileTooLarge), errors.Is(err, storage.ErrInvalidFormat), errors.Is(err, storage.ErrInvalidPath), errors.Is(err, ErrInvalidCoverFormat):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Ukuran atau format file tidak valid.", nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Berita tidak ditemukan.", nil)
	case errors.Is(err, ErrCoverNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Cover berita tidak ditemukan.", nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk berita ini.", nil)
	case errors.Is(err, ErrSlugTaken):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Slug berita sudah digunakan.", nil)
	case errors.Is(err, ErrAlreadyPublished):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Berita sudah terbit.", nil)
	case errors.Is(err, ErrNotPublished):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Berita belum terbit.", nil)
	default:
		slog.Error("permintaan berita gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}

func parseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "ID berita tidak valid.", nil)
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
