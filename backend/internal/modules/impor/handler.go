package impor

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"askep/backend/internal/httpx"
	"askep/backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const multipartMemoryBytes = 8 << 20

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Template(c *gin.Context) {
	data, filename, err := h.service.Template(c.Query("jenis"))
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, contentTypeXLSX, data)
}

func (h *Handler) ImportWarga(c *gin.Context) {
	if rejectRawAsramaID(c) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	filename, data, err := readImportFile(c)
	if err != nil {
		h.respondError(c, err)
		return
	}
	result, err := h.service.ImportWarga(c.Request.Context(), ac, filename, data)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) ImportInventaris(c *gin.Context) {
	if rejectRawAsramaID(c) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	filename, data, err := readImportFile(c)
	if err != nil {
		h.respondError(c, err)
		return
	}
	result, err := h.service.ImportInventaris(c.Request.Context(), ac, filename, data)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) ExportWarga(c *gin.Context) {
	if rejectRawAsramaID(c) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	var query struct {
		Status  string `form:"status" binding:"omitempty,oneof=active moved_out"`
		KamarID string `form:"kamar_id" binding:"omitempty,uuid"`
		Q       string `form:"q" binding:"max=100"`
		Format  string `form:"format" binding:"omitempty,oneof=xlsx csv"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	var kamarID *uuid.UUID
	if query.KamarID != "" {
		parsed, parseErr := uuid.Parse(query.KamarID)
		if parseErr != nil {
			httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Filter tidak valid.", []httpx.ErrorDetail{{Field: "kamar_id", Message: "Kamar ID harus berupa UUID yang valid."}})
			return
		}
		kamarID = &parsed
	}
	file, err := h.service.ExportWarga(c.Request.Context(), ac, ExportWargaFilter{
		Status: query.Status, KamarID: kamarID, Q: query.Q, Format: query.Format,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	writeExport(c, file)
}

func (h *Handler) ExportInventaris(c *gin.Context) {
	if rejectRawAsramaID(c) {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	var query struct {
		KamarID  string `form:"kamar_id" binding:"omitempty,uuid"`
		Lokasi   string `form:"lokasi" binding:"omitempty,oneof=kamar umum"`
		Kategori string `form:"kategori" binding:"max=80"`
		Kondisi  string `form:"kondisi" binding:"omitempty,oneof=baik rusak_ringan rusak_berat"`
		Q        string `form:"q" binding:"max=100"`
		Sort     string `form:"sort" binding:"omitempty,oneof=nama_asc nama_desc terbaru terlama"`
		Format   string `form:"format" binding:"omitempty,oneof=xlsx csv"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	var kamarID *uuid.UUID
	if query.KamarID != "" {
		parsed, parseErr := uuid.Parse(query.KamarID)
		if parseErr != nil {
			httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Filter tidak valid.", []httpx.ErrorDetail{{Field: "kamar_id", Message: "Kamar ID harus berupa UUID yang valid."}})
			return
		}
		kamarID = &parsed
	}
	file, err := h.service.ExportInventaris(c.Request.Context(), ac, ExportInventarisFilter{
		KamarID: kamarID, Lokasi: query.Lokasi, Kategori: query.Kategori,
		Kondisi: query.Kondisi, Q: query.Q, Sort: query.Sort, Format: query.Format,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	writeExport(c, file)
}

func writeExport(c *gin.Context, file ExportFile) {
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", file.Filename))
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, file.ContentType, file.Data)
}

func rejectRawAsramaID(c *gin.Context) bool {
	if strings.TrimSpace(c.Query("asrama_id")) == "" {
		return false
	}
	httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Gunakan header X-Asrama-Id untuk memilih asrama.", nil)
	return true
}

func readImportFile(c *gin.Context) (string, []byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxFileBytes+1<<20)
	if err := c.Request.ParseMultipartForm(multipartMemoryBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return "", nil, ErrFileTooLarge
		}
		return "", nil, &ValidationError{Field: "file", Message: "Ukuran atau format unggahan tidak valid."}
	}
	if c.Request.MultipartForm == nil || len(c.Request.MultipartForm.File["file"]) == 0 {
		return "", nil, &ValidationError{Field: "file", Message: "File wajib diunggah."}
	}
	header := c.Request.MultipartForm.File["file"][0]
	if header.Size > MaxFileBytes {
		return "", nil, ErrFileTooLarge
	}
	file, err := header.Open()
	if err != nil {
		return "", nil, &ValidationError{Field: "file", Message: "File tidak dapat dibaca."}
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, MaxFileBytes+1))
	if err != nil {
		return "", nil, &ValidationError{Field: "file", Message: "File tidak dapat dibaca."}
	}
	if int64(len(data)) > MaxFileBytes {
		return "", nil, ErrFileTooLarge
	}
	return header.Filename, data, nil
}

func (h *Handler) respondError(c *gin.Context, err error) {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "File impor tidak valid.", []httpx.ErrorDetail{{Field: validationErr.Field, Message: validationErr.Message}})
		return
	}
	var importErr *ImportError
	if errors.As(err, &importErr) {
		details := make([]httpx.ErrorDetail, 0, len(importErr.Errors))
		for _, item := range importErr.Errors {
			details = append(details, httpx.ErrorDetail{
				Field:   fmt.Sprintf("baris_%d.%s", item.Baris, item.Field),
				Message: item.Message,
			})
		}
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", fmt.Sprintf("Import gagal: %d baris tidak valid. Tidak ada data yang disimpan.", importErr.countFailedRows()), details)
		return
	}
	switch {
	case errors.Is(err, ErrAsramaRequired):
		httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Pilih asrama aktif terlebih dahulu.", nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk aksi ini.", nil)
	case errors.Is(err, ErrInvalidJenis):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Jenis impor tidak valid.", []httpx.ErrorDetail{{Field: "jenis", Message: "Jenis harus warga atau inventaris."}})
	case errors.Is(err, ErrInvalidFormat):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Format ekspor tidak valid.", []httpx.ErrorDetail{{Field: "format", Message: "Format harus xlsx atau csv."}})
	case errors.Is(err, ErrFileTooLarge):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Ukuran file maksimal 5 MB.", []httpx.ErrorDetail{{Field: "file", Message: "Ukuran file maksimal 5 MB."}})
	case errors.Is(err, ErrInvalidFile):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "File impor tidak valid.", []httpx.ErrorDetail{{Field: "file", Message: "File tidak dapat dibaca."}})
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan.", nil)
	default:
		slog.Error("permintaan impor atau ekspor gagal")
		httpx.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
	}
}
