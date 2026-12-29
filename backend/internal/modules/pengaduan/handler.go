package pengaduan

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
		Status        string `form:"status" json:"status" binding:"omitempty,oneof=baru diproses selesai ditolak"`
		Kategori      string `form:"kategori" json:"kategori" binding:"max=60"`
		KamarID       string `form:"kamar_id" json:"kamar_id"`
		Q             string `form:"q" json:"q" binding:"max=100"`
		TanggalDari   string `form:"tanggal_dari" json:"tanggal_dari" binding:"max=10"`
		TanggalSampai string `form:"tanggal_sampai" json:"tanggal_sampai" binding:"max=10"`
		Page          int    `form:"page" json:"page"`
		PerPage       int    `form:"per_page" json:"per_page"`
		PageSize      int    `form:"page_size" json:"page_size"`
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
	perPage := query.PerPage
	if perPage <= 0 {
		perPage = query.PageSize
	}
	response, err := h.service.List(c.Request.Context(), ac, Filter{
		Status: query.Status, Kategori: query.Kategori, KamarID: kamarID, Q: query.Q,
		TanggalDari: query.TanggalDari, TanggalSampai: query.TanggalSampai,
		Page: query.Page, PerPage: perPage,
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
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	if strings.HasPrefix(c.ContentType(), "multipart/form-data") {
		h.createMultipart(c, ac)
		return
	}
	var req CreateRequest
	if !bindJSON(c, &req) {
		return
	}
	response, err := h.service.Create(c.Request.Context(), ac, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": response})
}

func (h *Handler) createMultipart(c *gin.Context, ac middleware.AsramaContext) {
	maxBytes := h.service.MaxUploadBytes()
	if maxBytes > 0 {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+1<<20)
	}
	if err := c.Request.ParseMultipartForm(16 << 20); err != nil {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Ukuran atau format unggahan tidak valid.", nil)
		return
	}
	req := CreateRequest{
		Judul:     c.PostForm("judul"),
		Kategori:  c.PostForm("kategori"),
		Deskripsi: c.PostForm("deskripsi"),
	}
	if rawKamar, exists := c.GetPostForm("kamar_id"); exists {
		req.KamarID = &rawKamar
	}
	headers := c.Request.MultipartForm.File["foto"]
	if len(headers) == 0 {
		headers = c.Request.MultipartForm.File["file"]
	}
	var response *Response
	var err error
	if len(headers) > 0 {
		data, readErr := readUpload(headers[0], maxBytes)
		if readErr != nil {
			h.respondError(c, readErr)
			return
		}
		response, err = h.service.CreateWithFoto(c.Request.Context(), ac, req, data)
	} else {
		response, err = h.service.Create(c.Request.Context(), ac, req)
	}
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

func (h *Handler) UpdateStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req UpdateStatusRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.UpdateStatus(c.Request.Context(), ac, id, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) UpdateTanggapan(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req UpdateTanggapanRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.UpdateTanggapan(c.Request.Context(), ac, id, req)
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

func (h *Handler) UploadFoto(c *gin.Context) {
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
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Foto wajib diunggah sebagai multipart.", nil)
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
	headers := c.Request.MultipartForm.File["foto"]
	if len(headers) == 0 {
		headers = c.Request.MultipartForm.File["file"]
	}
	if len(headers) == 0 {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "File foto wajib diunggah.", []httpx.ErrorDetail{{Field: "foto", Message: "File foto wajib diunggah."}})
		return
	}
	data, err := readUpload(headers[0], maxBytes)
	if err != nil {
		h.respondError(c, err)
		return
	}
	response, err := h.service.UploadFoto(c.Request.Context(), ac, id, data)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) DownloadFoto(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	absPath, name, err := h.service.DownloadFoto(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	serveFoto(c, absPath, name)
}

func (h *Handler) DeleteFoto(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.DeleteFoto(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func serveFoto(c *gin.Context, absPath, name string) {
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
	c.Header("Cache-Control", "private, no-store")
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
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data pengaduan tidak ditemukan.", nil)
	case errors.Is(err, ErrFotoNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Foto pengaduan tidak ditemukan.", nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk pengaduan ini.", nil)
	case errors.Is(err, ErrStorage):
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Penyimpanan foto tidak tersedia.", nil)
	default:
		slog.Error("permintaan pengaduan gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}

func parseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "ID pengaduan tidak valid.", nil)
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
		return nil, &ValidationError{Field: "foto", Message: "File tidak dapat dibaca."}
	}
	defer func() { _ = file.Close() }()
	reader := io.Reader(file)
	if maxBytes > 0 {
		reader = io.LimitReader(file, maxBytes+1)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, &ValidationError{Field: "foto", Message: "File tidak dapat dibaca."}
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return nil, storage.ErrFileTooLarge
	}
	return data, nil
}
