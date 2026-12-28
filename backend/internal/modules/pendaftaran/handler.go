package pendaftaran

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

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Submit(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	input, ok := h.parseSubmit(c)
	if !ok {
		return
	}
	item, err := h.service.Submit(c.Request.Context(), principal.UserID, input)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

func (h *Handler) Form(c *gin.Context) {
	options, err := h.service.ListOpenAsrama(c.Request.Context())
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"asramas": options}})
}

func (h *Handler) GetSaya(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	response, err := h.service.GetSaya(c.Request.Context(), principal.UserID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) UploadDocument(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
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
	jenis := strings.TrimSpace(c.PostForm("jenis"))
	headers := c.Request.MultipartForm.File["file"]
	if len(headers) == 0 {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "File wajib diunggah.", nil)
		return
	}
	data, err := readUpload(headers[0], maxBytes)
	if err != nil {
		h.respondError(c, err)
		return
	}
	result, err := h.service.UploadDocument(c.Request.Context(), principal.UserID, jenis, headers[0].Filename, data)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) ChangeAsrama(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	var req ChangeAsramaRequest
	if !bindJSON(c, &req) {
		return
	}
	item, err := h.service.ChangeAsrama(c.Request.Context(), principal.UserID, req.AsramaID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (h *Handler) List(c *gin.Context) {
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	var query struct {
		Status  string `form:"status" binding:"omitempty,oneof=pending approved rejected"`
		Page    int    `form:"page"`
		PerPage int    `form:"per_page"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		if !httpx.ValidationError(c, err) {
			httpx.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "Filter tidak valid.", nil)
		}
		return
	}
	response, err := h.service.ListManager(c.Request.Context(), ac, ListFilter{Status: query.Status, Page: query.Page, PerPage: query.PerPage})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *Handler) Approve(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	ac, ok := middleware.AsramaContextFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Konteks asrama tidak tersedia.", nil)
		return
	}
	item, err := h.service.Approve(c.Request.Context(), ac, id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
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
	item, err := h.service.Reject(c.Request.Context(), ac, id, req.AlasanPenolakan)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (h *Handler) DownloadDocument(c *gin.Context) {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
		return
	}
	id, ok := parseID(c)
	if !ok {
		return
	}
	absPath, namaAsli, mimeType, err := h.service.DownloadDocument(c.Request.Context(), principal, id)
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

func (h *Handler) parseSubmit(c *gin.Context) (SubmitInput, bool) {
	if strings.HasPrefix(c.ContentType(), "multipart/form-data") {
		maxBytes := h.service.MaxUploadBytes()
		if maxBytes > 0 {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes*6+(1<<20))
		}
		if err := c.Request.ParseMultipartForm(16 << 20); err != nil {
			httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Ukuran atau format unggahan tidak valid.", nil)
			return SubmitInput{}, false
		}
		form := c.Request.MultipartForm
		asramaID, err := uuid.Parse(strings.TrimSpace(c.PostForm("asrama_id")))
		if err != nil {
			httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: "asrama_id", Message: "Asrama tujuan wajib dipilih."}})
			return SubmitInput{}, false
		}
		input := SubmitInput{AsramaID: asramaID, Alamat: c.PostForm("alamat"), Catatan: c.PostForm("catatan")}
		seen := map[string]struct{}{}
		for _, jenis := range []string{JenisDokumenKTP, JenisDokumenKK, JenisDokumenKartuPelajar} {
			headers := form.File[jenis]
			if len(headers) == 0 {
				headers = form.File["dokumen_"+jenis]
			}
			if len(headers) == 0 {
				continue
			}
			data, readErr := readUpload(headers[0], maxBytes)
			if readErr != nil {
				h.respondError(c, readErr)
				return SubmitInput{}, false
			}
			input.Dokumen = append(input.Dokumen, DocumentUpload{Jenis: jenis, NamaAsli: headers[0].Filename, Data: data})
			seen[jenis] = struct{}{}
		}
		if headers := form.File["file"]; len(headers) > 0 {
			jenis := strings.TrimSpace(c.PostForm("jenis"))
			if _, exists := seen[jenis]; !exists {
				data, readErr := readUpload(headers[0], maxBytes)
				if readErr != nil {
					h.respondError(c, readErr)
					return SubmitInput{}, false
				}
				input.Dokumen = append(input.Dokumen, DocumentUpload{Jenis: jenis, NamaAsli: headers[0].Filename, Data: data})
			}
		}
		return input, true
	}

	var req SubmitRequest
	if !bindJSON(c, &req) {
		return SubmitInput{}, false
	}
	return SubmitInput{AsramaID: req.AsramaID, Alamat: req.Alamat, Catatan: req.Catatan}, true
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

func (h *Handler) respondError(c *gin.Context, err error) {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", []httpx.ErrorDetail{{Field: validationErr.Field, Message: validationErr.Message}})
		return
	}
	switch {
	case errors.Is(err, storage.ErrFileTooLarge), errors.Is(err, storage.ErrInvalidFormat):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Ukuran atau format file tidak valid.", nil)
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrAsramaNotFound):
		httpx.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan.", nil)
	case errors.Is(err, ErrClosed):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Pendaftaran asrama tujuan sedang ditutup.", nil)
	case errors.Is(err, ErrAlreadyPending):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Anda masih memiliki pendaftaran yang menunggu.", nil)
	case errors.Is(err, ErrAlreadyRegistered):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Anda sudah terdaftar di asrama ini.", nil)
	case errors.Is(err, ErrNoPending), errors.Is(err, ErrNotPending):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Pendaftaran tidak dalam status pending.", nil)
	case errors.Is(err, ErrAlreadyPenghuni):
		httpx.WriteError(c, http.StatusConflict, "CONFLICT", "Pengguna sudah menjadi penghuni aktif.", nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk pendaftaran ini.", nil)
	default:
		slog.Error("permintaan pendaftaran gagal")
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
