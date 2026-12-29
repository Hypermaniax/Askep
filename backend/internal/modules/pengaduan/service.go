package pengaduan

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"askep/backend/internal/storage"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	auditEntityPengaduan = "pengaduan"
	maxFotoBytes         = int64(5 << 20)
	maxJudulLength       = 160
	maxKategoriLength    = 60
	maxDeskripsiLength   = 5000
)

var (
	ErrNotFound     = errors.New("pengaduan tidak ditemukan")
	ErrFotoNotFound = errors.New("foto pengaduan tidak ditemukan")
	ErrForbidden    = errors.New("aksi pengaduan tidak diizinkan")
	ErrStorage      = errors.New("penyimpanan foto tidak tersedia")
)

var jakartaLocation = loadJakartaLocation()

func loadJakartaLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return location
}

type Service struct {
	db    *gorm.DB
	repo  *Repository
	store *storage.Store
}

func NewService(db *gorm.DB, store *storage.Store) *Service {
	return &Service{db: db, repo: NewRepository(db), store: store}
}

func (s *Service) MaxUploadBytes() int64 {
	if s.store != nil && s.store.MaxBytes() < maxFotoBytes {
		return s.store.MaxBytes()
	}
	return maxFotoBytes
}

func normalizePage(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	return page, perPage
}

func trimmedRequired(value, field, label string, maxLength int) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", &ValidationError{Field: field, Message: label + " wajib diisi."}
	}
	if utf8.RuneCountInString(trimmed) > maxLength {
		return "", &ValidationError{Field: field, Message: fmt.Sprintf("%s maksimal %d karakter.", label, maxLength)}
	}
	return trimmed, nil
}

type normalizedCreate struct {
	judul     string
	kategori  string
	deskripsi string
	kamarID   *uuid.UUID
}

func normalizeCreateRequest(req CreateRequest) (normalizedCreate, error) {
	judul, err := trimmedRequired(req.Judul, "judul", "Judul", maxJudulLength)
	if err != nil {
		return normalizedCreate{}, err
	}
	kategori, err := trimmedRequired(req.Kategori, "kategori", "Kategori", maxKategoriLength)
	if err != nil {
		return normalizedCreate{}, err
	}
	deskripsi, err := trimmedRequired(req.Deskripsi, "deskripsi", "Deskripsi", maxDeskripsiLength)
	if err != nil {
		return normalizedCreate{}, err
	}
	var kamarID *uuid.UUID
	if req.KamarID != nil {
		raw := strings.TrimSpace(*req.KamarID)
		if raw != "" {
			id, parseErr := uuid.Parse(raw)
			if parseErr != nil {
				return normalizedCreate{}, &ValidationError{Field: "kamar_id", Message: "ID kamar tidak valid."}
			}
			kamarID = &id
		}
	}
	return normalizedCreate{judul: judul, kategori: kategori, deskripsi: deskripsi, kamarID: kamarID}, nil
}

func parseTanggal(value string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", value, jakartaLocation)
}

func tanggalRange(filter Filter) (*time.Time, *time.Time, error) {
	dariRaw := strings.TrimSpace(filter.TanggalDari)
	sampaiRaw := strings.TrimSpace(filter.TanggalSampai)
	var dari, sampai *time.Time
	if dariRaw != "" {
		parsed, err := parseTanggal(dariRaw)
		if err != nil {
			return nil, nil, &ValidationError{Field: "tanggal_dari", Message: "Format tanggal harus YYYY-MM-DD."}
		}
		utc := parsed.UTC()
		dari = &utc
	}
	if sampaiRaw != "" {
		parsed, err := parseTanggal(sampaiRaw)
		if err != nil {
			return nil, nil, &ValidationError{Field: "tanggal_sampai", Message: "Format tanggal harus YYYY-MM-DD."}
		}
		utc := parsed.AddDate(0, 0, 1).UTC()
		sampai = &utc
	}
	if dari != nil && sampai != nil && !dari.Before(*sampai) {
		return nil, nil, &ValidationError{Field: "tanggal_sampai", Message: "Tanggal akhir tidak boleh sebelum tanggal awal."}
	}
	return dari, sampai, nil
}

func validateFotoData(data []byte) error {
	if len(data) == 0 {
		return &ValidationError{Field: "foto", Message: "File foto tidak boleh kosong."}
	}
	if int64(len(data)) > maxFotoBytes {
		return storage.ErrFileTooLarge
	}
	mime := http.DetectContentType(data)
	if mime != "image/jpeg" && mime != "image/png" {
		return &ValidationError{Field: "foto", Message: "Format foto harus JPG atau PNG."}
	}
	return nil
}

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, filter Filter) (ListResponse, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Status = strings.TrimSpace(filter.Status)
	if filter.Status != "" && !IsValidStatus(filter.Status) {
		return ListResponse{}, &ValidationError{Field: "status", Message: "Status pengaduan tidak valid."}
	}
	filter.Kategori = strings.ToLower(strings.TrimSpace(filter.Kategori))
	filter.Q = strings.ToLower(strings.TrimSpace(filter.Q))
	waktuDari, waktuSampai, err := tanggalRange(filter)
	if err != nil {
		return ListResponse{}, err
	}
	var asramaID *uuid.UUID
	if ac.AllAsrama {
		if !ac.IsSuperAdmin {
			return ListResponse{}, ErrForbidden
		}
	} else {
		if ac.AsramaID == nil {
			return ListResponse{}, ErrForbidden
		}
		asramaID = ac.AsramaID
	}
	list, total, err := s.repo.List(ctx, asramaID, filter, waktuDari, waktuSampai)
	if err != nil {
		return ListResponse{}, err
	}
	response := ListResponse{
		Items: make([]Response, 0, len(list)),
		Meta:  ListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) Get(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Response, error) {
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	if !canRead(ac, item.AsramaID) {
		return nil, ErrForbidden
	}
	response := toResponse(item)
	return &response, nil
}

func (s *Service) Create(ctx context.Context, ac middleware.AsramaContext, req CreateRequest) (*Response, error) {
	return s.create(ctx, ac, req, nil, false)
}

func (s *Service) CreateWithFoto(ctx context.Context, ac middleware.AsramaContext, req CreateRequest, data []byte) (*Response, error) {
	return s.create(ctx, ac, req, data, true)
}

func (s *Service) create(ctx context.Context, ac middleware.AsramaContext, req CreateRequest, fotoData []byte, hasFoto bool) (*Response, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	asramaID := *ac.AsramaID
	normalized, err := normalizeCreateRequest(req)
	if err != nil {
		return nil, err
	}
	if normalized.kamarID != nil {
		if err := s.validateKamar(ctx, nil, asramaID, *normalized.kamarID); err != nil {
			return nil, err
		}
	}
	now := time.Now().UTC()
	item := Pengaduan{
		ID: uuid.New(), AsramaID: asramaID, KamarID: normalized.kamarID,
		Judul: normalized.judul, Kategori: normalized.kategori, Deskripsi: normalized.deskripsi,
		Status: StatusBaru, DilaporkanOleh: ac.UserID,
		CreatedAt: now, UpdatedAt: now,
	}
	var relPath string
	if hasFoto {
		if s.store == nil {
			return nil, ErrStorage
		}
		if err := validateFotoData(fotoData); err != nil {
			return nil, err
		}
		prefix := "pengaduan/" + asramaID.String() + "/" + item.ID.String()
		savedPath, _, _, saveErr := s.store.Save(prefix, fotoData)
		if saveErr != nil {
			return nil, saveErr
		}
		relPath = savedPath
		item.FotoPath = &relPath
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if createErr := s.repo.Create(ctx, tx, &item); createErr != nil {
			return createErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "pengaduan.create",
			Entitas: auditEntityPengaduan, EntitasID: &item.ID,
			Detail: map[string]any{
				"status":    item.Status,
				"kategori":  item.Kategori,
				"has_kamar": item.KamarID != nil,
				"has_foto":  item.FotoPath != nil,
			},
		})
	})
	if err != nil {
		if relPath != "" && s.store != nil {
			_ = s.store.Remove(relPath)
		}
		return nil, err
	}
	return s.responseByID(ctx, item.ID)
}

func (s *Service) Update(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req UpdateRequest) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	updates := make(map[string]any)
	changedFields := make([]string, 0, 5)
	if req.Judul != nil {
		judul, requiredErr := trimmedRequired(*req.Judul, "judul", "Judul", maxJudulLength)
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["judul"] = judul
		changedFields = append(changedFields, "judul")
	}
	if req.Kategori != nil {
		kategori, requiredErr := trimmedRequired(*req.Kategori, "kategori", "Kategori", maxKategoriLength)
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["kategori"] = kategori
		changedFields = append(changedFields, "kategori")
	}
	if req.Deskripsi != nil {
		deskripsi, requiredErr := trimmedRequired(*req.Deskripsi, "deskripsi", "Deskripsi", maxDeskripsiLength)
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["deskripsi"] = deskripsi
		changedFields = append(changedFields, "deskripsi")
	}
	if req.KamarID.Set {
		if req.KamarID.Invalid {
			return nil, &ValidationError{Field: "kamar_id", Message: "ID kamar tidak valid."}
		}
		if req.KamarID.Value != nil {
			if validateErr := s.validateKamar(ctx, nil, item.AsramaID, *req.KamarID.Value); validateErr != nil {
				return nil, validateErr
			}
			updates["kamar_id"] = *req.KamarID.Value
		} else {
			updates["kamar_id"] = nil
		}
		changedFields = append(changedFields, "kamar_id")
	}
	statusChanged := false
	if req.Status != nil {
		newStatus := strings.TrimSpace(*req.Status)
		if !IsValidStatus(newStatus) {
			return nil, &ValidationError{Field: "status", Message: "Status pengaduan tidak valid."}
		}
		if newStatus != item.Status {
			statusChanged = true
			updates["status"] = newStatus
			if newStatus == StatusBaru {
				updates["ditangani_oleh"] = nil
			} else {
				updates["ditangani_oleh"] = ac.UserID
			}
		}
	}
	tanggapan := item.Tanggapan
	tanggapanChanged := false
	if req.Tanggapan != nil {
		trimmed := strings.TrimSpace(*req.Tanggapan)
		if trimmed == "" {
			tanggapan = nil
		} else {
			tanggapan = &trimmed
		}
		tanggapanChanged = !equalStringPtr(item.Tanggapan, tanggapan)
		if tanggapanChanged {
			if tanggapan == nil {
				updates["tanggapan"] = nil
			} else {
				updates["tanggapan"] = *tanggapan
			}
		}
	}
	if len(changedFields) == 0 && !statusChanged && !tanggapanChanged {
		return s.responseByID(ctx, id)
	}
	updates["updated_at"] = time.Now().UTC()
	auditFields := append([]string{}, changedFields...)
	if tanggapanChanged && !statusChanged {
		auditFields = append(auditFields, "tanggapan")
	}
	sort.Strings(auditFields)
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if updateErr := s.repo.Update(ctx, tx, id, updates); updateErr != nil {
			return updateErr
		}
		if len(auditFields) > 0 {
			if auditErr := audit.Record(ctx, tx, audit.Event{
				AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengaduan.update",
				Entitas: auditEntityPengaduan, EntitasID: &id,
				Detail: map[string]any{"fields": auditFields},
			}); auditErr != nil {
				return auditErr
			}
		}
		if statusChanged {
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengaduan.status",
				Entitas: auditEntityPengaduan, EntitasID: &id,
				Detail: map[string]any{
					"status":          strings.TrimSpace(*req.Status),
					"previous_status": item.Status,
					"has_tanggapan":   tanggapan != nil,
				},
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) UpdateStatus(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req UpdateStatusRequest) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	status := strings.TrimSpace(req.Status)
	if !IsValidStatus(status) {
		return nil, &ValidationError{Field: "status", Message: "Status pengaduan tidak valid."}
	}
	tanggapan := item.Tanggapan
	tanggapanChanged := false
	if req.Tanggapan != nil {
		trimmed := strings.TrimSpace(*req.Tanggapan)
		if trimmed == "" {
			tanggapan = nil
		} else {
			tanggapan = &trimmed
		}
		tanggapanChanged = !equalStringPtr(item.Tanggapan, tanggapan)
	}
	statusChanged := item.Status != status
	if !statusChanged && !tanggapanChanged {
		return s.responseByID(ctx, id)
	}
	updates := map[string]any{
		"status":     status,
		"updated_at": time.Now().UTC(),
	}
	if status == StatusBaru {
		updates["ditangani_oleh"] = nil
	} else {
		updates["ditangani_oleh"] = ac.UserID
	}
	if tanggapanChanged {
		if tanggapan == nil {
			updates["tanggapan"] = nil
		} else {
			updates["tanggapan"] = *tanggapan
		}
	}
	aksi := "pengaduan.status"
	detail := map[string]any{
		"status":          status,
		"previous_status": item.Status,
		"has_tanggapan":   tanggapan != nil,
	}
	if !statusChanged {
		aksi = "pengaduan.update"
		detail = map[string]any{
			"fields":        []string{"tanggapan"},
			"has_tanggapan": tanggapan != nil,
		}
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if updateErr := s.repo.Update(ctx, tx, id, updates); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: aksi,
			Entitas: auditEntityPengaduan, EntitasID: &id, Detail: detail,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) UpdateTanggapan(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req UpdateTanggapanRequest) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if req.Tanggapan == nil {
		return nil, &ValidationError{Field: "tanggapan", Message: "Tanggapan wajib dikirim."}
	}
	trimmed := strings.TrimSpace(*req.Tanggapan)
	var tanggapan *string
	if trimmed != "" {
		tanggapan = &trimmed
	}
	if equalStringPtr(item.Tanggapan, tanggapan) {
		return s.responseByID(ctx, id)
	}
	updates := map[string]any{
		"updated_at": time.Now().UTC(),
	}
	if tanggapan == nil {
		updates["tanggapan"] = nil
	} else {
		updates["tanggapan"] = *tanggapan
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if updateErr := s.repo.Update(ctx, tx, id, updates); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengaduan.update",
			Entitas: auditEntityPengaduan, EntitasID: &id,
			Detail: map[string]any{"fields": []string{"tanggapan"}, "has_tanggapan": tanggapan != nil},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) UploadFoto(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, data []byte) (*Response, error) {
	if s.store == nil {
		return nil, ErrStorage
	}
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if err := validateFotoData(data); err != nil {
		return nil, err
	}
	prefix := "pengaduan/" + item.AsramaID.String() + "/" + item.ID.String()
	relPath, _, _, err := s.store.Save(prefix, data)
	if err != nil {
		return nil, err
	}
	var oldPath *string
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, findErr := s.repo.FindByID(ctx, tx, id, true)
		if findErr != nil {
			return findErr
		}
		if locked == nil {
			return ErrNotFound
		}
		oldPath = locked.FotoPath
		if updateErr := s.repo.Update(ctx, tx, id, map[string]any{"foto_path": relPath, "updated_at": time.Now().UTC()}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengaduan.update",
			Entitas: auditEntityPengaduan, EntitasID: &id,
			Detail: map[string]any{"fields": []string{"foto"}, "foto_changed": true},
		})
	})
	if err != nil {
		_ = s.store.Remove(relPath)
		return nil, err
	}
	if oldPath != nil && *oldPath != relPath {
		_ = s.store.Remove(*oldPath)
	}
	return s.responseByID(ctx, id)
}

func (s *Service) DeleteFoto(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if item.FotoPath == nil {
		return nil, ErrFotoNotFound
	}
	oldPath := *item.FotoPath
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if updateErr := s.repo.Update(ctx, tx, id, map[string]any{"foto_path": nil, "updated_at": time.Now().UTC()}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengaduan.update",
			Entitas: auditEntityPengaduan, EntitasID: &id,
			Detail: map[string]any{"fields": []string{"foto"}, "foto_changed": true},
		})
	})
	if err != nil {
		return nil, err
	}
	if s.store != nil {
		_ = s.store.Remove(oldPath)
	}
	return s.responseByID(ctx, id)
}

func (s *Service) DownloadFoto(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (string, string, error) {
	if s.store == nil {
		return "", "", ErrStorage
	}
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return "", "", err
	}
	if item == nil {
		return "", "", ErrNotFound
	}
	if !canRead(ac, item.AsramaID) {
		return "", "", ErrForbidden
	}
	if item.FotoPath == nil {
		return "", "", ErrFotoNotFound
	}
	absPath, err := s.store.Path(*item.FotoPath)
	if err != nil {
		return "", "", ErrFotoNotFound
	}
	if _, statErr := os.Stat(absPath); statErr != nil {
		if errors.Is(statErr, os.ErrNotExist) {
			return "", "", ErrFotoNotFound
		}
		return "", "", fmt.Errorf("memeriksa foto pengaduan: %w", statErr)
	}
	return absPath, filepath.Base(absPath), nil
}

func (s *Service) Delete(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*DeleteResponse, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	oldPath := item.FotoPath
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if deleteErr := s.repo.Delete(ctx, tx, id); deleteErr != nil {
			return deleteErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengaduan.delete",
			Entitas: auditEntityPengaduan, EntitasID: &id,
			Detail: map[string]any{"status": item.Status, "has_foto": item.FotoPath != nil},
		})
	})
	if err != nil {
		return nil, err
	}
	if oldPath != nil && s.store != nil {
		_ = s.store.Remove(*oldPath)
	}
	return &DeleteResponse{ID: id, Deleted: true}, nil
}

func (s *Service) findWritable(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Pengaduan, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	if item.AsramaID != *ac.AsramaID {
		return nil, ErrForbidden
	}
	return item, nil
}

func (s *Service) validateKamar(ctx context.Context, tx *gorm.DB, asramaID, kamarID uuid.UUID) error {
	item, err := s.repo.FindKamarByID(ctx, tx, kamarID)
	if err != nil {
		return err
	}
	if item == nil || item.AsramaID != asramaID {
		return &ValidationError{Field: "kamar_id", Message: "Kamar tidak ditemukan di asrama aktif."}
	}
	return nil
}

func canRead(ac middleware.AsramaContext, asramaID uuid.UUID) bool {
	if ac.AllAsrama {
		return ac.IsSuperAdmin
	}
	return ac.AsramaID != nil && *ac.AsramaID == asramaID
}

func equalStringPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (s *Service) responseByID(ctx context.Context, id uuid.UUID) (*Response, error) {
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	response := toResponse(item)
	return &response, nil
}
