package keuangan

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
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

func (h *Handler) ListTagihan(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	var query struct {
		Status  string `form:"status" binding:"omitempty,oneof=unpaid pending_verification paid"`
		Periode string `form:"periode" binding:"max=20"`
		Warga   string `form:"warga" binding:"max=100"`
		Page    int    `form:"page"`
		PerPage int    `form:"per_page"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	response, err := h.service.ListTagihan(c.Request.Context(), ac, TagihanFilter{
		Status: query.Status, Periode: query.Periode, Warga: query.Warga,
		Page: query.Page, PerPage: query.PerPage,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) UploadPembayaran(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	tagihanID, ok := parseID(c)
	if !ok {
		return
	}
	if !strings.HasPrefix(c.ContentType(), "multipart/form-data") {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Bukti pembayaran wajib diunggah sebagai multipart.", nil)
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
		headers = c.Request.MultipartForm.File["bukti"]
	}
	if len(headers) == 0 {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "File bukti wajib diunggah.", nil)
		return
	}
	data, err := readUpload(headers[0], maxBytes)
	if err != nil {
		h.respondError(c, err)
		return
	}
	response, err := h.service.UploadPembayaran(c.Request.Context(), ac, tagihanID, c.PostForm("catatan"), headers[0].Filename, data)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": response})
}

func (h *Handler) ListPembayaran(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	var query struct {
		Status  string `form:"status" binding:"omitempty,oneof=pending verified rejected"`
		Periode string `form:"periode" binding:"max=20"`
		Warga   string `form:"warga" binding:"max=100"`
		Page    int    `form:"page"`
		PerPage int    `form:"per_page"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	response, err := h.service.ListPembayaran(c.Request.Context(), ac, PembayaranFilter{
		Status: query.Status, Periode: query.Periode, Warga: query.Warga,
		Page: query.Page, PerPage: query.PerPage,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) Verify(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.VerifyPembayaran(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) Reject(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req RejectRequest
	if !bindJSON(c, &req) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	response, err := h.service.RejectPembayaran(c.Request.Context(), ac, id, req.Catatan)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) DownloadBukti(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	absPath, namaAsli, mimeType, err := h.service.DownloadBukti(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": namaAsli})
	if disposition == "" {
		disposition = "attachment"
	}
	c.Header("Content-Type", mimeType)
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
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan.", nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk data keuangan ini.", nil)
	case errors.Is(err, ErrNotUnpaid):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Tagihan tidak berstatus belum lunas.", nil)
	case errors.Is(err, ErrPendingExists):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Masih ada pembayaran yang menunggu verifikasi.", nil)
	case errors.Is(err, ErrNotPending), errors.Is(err, ErrInvalidState):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Status pembayaran atau tagihan tidak mengizinkan aksi ini.", nil)
	default:
		slog.Error("permintaan keuangan gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}

func parseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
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
