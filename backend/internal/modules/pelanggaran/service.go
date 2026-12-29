package pelanggaran

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	auditEntityPelanggaran = "pelanggaran"
	maxJenisLength         = 120
	maxDeskripsiLength     = 5000
	maxSanksiLength        = 5000
)

var (
	ErrNotFound  = errors.New("pelanggaran tidak ditemukan")
	ErrForbidden = errors.New("aksi pelanggaran tidak diizinkan")
)

type Access interface {
	CheckPermission(ctx context.Context, ac middleware.AsramaContext, menuKode, aksi string) (bool, error)
}

type Service struct {
	db     *gorm.DB
	repo   *Repository
	access Access
	now    func() time.Time
}

func NewService(db *gorm.DB, access Access) *Service {
	return &Service{db: db, repo: NewRepository(db), access: access, now: time.Now}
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
		return "", &ValidationError{Field: field, Message: label + " terlalu panjang."}
	}
	return trimmed, nil
}

func parseUserID(raw string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.Nil, &ValidationError{Field: "user_id", Message: "Warga wajib dipilih."}
	}
	id, err := uuid.Parse(trimmed)
	if err != nil {
		return uuid.Nil, &ValidationError{Field: "user_id", Message: "ID warga tidak valid."}
	}
	return id, nil
}

func parseTanggal(value, field string) (time.Time, string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, "", &ValidationError{Field: field, Message: "Tanggal wajib diisi."}
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, "", &ValidationError{Field: field, Message: "Tanggal tidak valid (format YYYY-MM-DD)."}
	}
	return parsed, parsed.Format("2006-01-02"), nil
}

func normalizeOptionalText(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

type normalizedCreate struct {
	userID      uuid.UUID
	jenis       string
	tanggal     time.Time
	tanggalText string
	deskripsi   string
	sanksi      *string
}

func normalizeCreateRequest(req CreateRequest) (normalizedCreate, error) {
	userID, err := parseUserID(req.UserID)
	if err != nil {
		return normalizedCreate{}, err
	}
	jenis, err := trimmedRequired(req.Jenis, "jenis", "Jenis pelanggaran", maxJenisLength)
	if err != nil {
		return normalizedCreate{}, err
	}
	tanggal, tanggalText, err := parseTanggal(req.Tanggal, "tanggal")
	if err != nil {
		return normalizedCreate{}, err
	}
	deskripsi, err := trimmedRequired(req.Deskripsi, "deskripsi", "Deskripsi", maxDeskripsiLength)
	if err != nil {
		return normalizedCreate{}, err
	}
	if req.Sanksi != nil && utf8.RuneCountInString(strings.TrimSpace(*req.Sanksi)) > maxSanksiLength {
		return normalizedCreate{}, &ValidationError{Field: "sanksi", Message: "Sanksi terlalu panjang."}
	}
	return normalizedCreate{
		userID: userID, jenis: jenis, tanggal: tanggal, tanggalText: tanggalText,
		deskripsi: deskripsi, sanksi: normalizeOptionalText(req.Sanksi),
	}, nil
}

func normalizeFilter(filter Filter) (Filter, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Q = strings.ToLower(strings.TrimSpace(filter.Q))
	filter.Jenis = strings.ToLower(strings.TrimSpace(filter.Jenis))
	if strings.TrimSpace(filter.TanggalDari) != "" {
		_, normalized, err := parseTanggal(filter.TanggalDari, "tanggal_dari")
		if err != nil {
			return Filter{}, err
		}
		filter.TanggalDari = normalized
	}
	if strings.TrimSpace(filter.TanggalSampai) != "" {
		_, normalized, err := parseTanggal(filter.TanggalSampai, "tanggal_sampai")
		if err != nil {
			return Filter{}, err
		}
		filter.TanggalSampai = normalized
	}
	if filter.TanggalDari != "" && filter.TanggalSampai != "" && filter.TanggalDari > filter.TanggalSampai {
		return Filter{}, &ValidationError{Field: "tanggal_sampai", Message: "Tanggal akhir harus >= tanggal awal."}
	}
	return filter, nil
}

func (s *Service) isManager(ctx context.Context, ac middleware.AsramaContext) (bool, error) {
	if ac.IsSuperAdmin {
		return true, nil
	}
	if s.access == nil {
		return false, nil
	}
	allowed, err := s.access.CheckPermission(ctx, ac, "pelanggaran", middleware.AksiManage)
	if err != nil {
		return false, err
	}
	return allowed, nil
}

func (s *Service) requireManager(ctx context.Context, ac middleware.AsramaContext) error {
	if ac.AllAsrama || ac.AsramaID == nil {
		return ErrForbidden
	}
	manager, err := s.isManager(ctx, ac)
	if err != nil {
		return err
	}
	if !manager {
		return ErrForbidden
	}
	return nil
}

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, filter Filter) (ListResponse, error) {
	return s.list(ctx, ac, filter, false)
}

func (s *Service) ListSaya(ctx context.Context, ac middleware.AsramaContext, filter Filter) (ListResponse, error) {
	return s.list(ctx, ac, filter, true)
}

func (s *Service) list(ctx context.Context, ac middleware.AsramaContext, filter Filter, forceSelf bool) (ListResponse, error) {
	normalized, err := normalizeFilter(filter)
	if err != nil {
		return ListResponse{}, err
	}
	var asramaID *uuid.UUID
	if forceSelf {
		if ac.UserID == uuid.Nil {
			return ListResponse{}, ErrForbidden
		}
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
		owned := ac.UserID
		normalized.UserID = &owned
	} else {
		manager, managerErr := s.isManager(ctx, ac)
		if managerErr != nil {
			return ListResponse{}, managerErr
		}
		if manager {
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
		} else {
			if ac.AsramaID == nil {
				return ListResponse{}, ErrForbidden
			}
			asramaID = ac.AsramaID
			owned := ac.UserID
			normalized.UserID = &owned
		}
	}
	list, total, err := s.repo.List(ctx, asramaID, normalized)
	if err != nil {
		return ListResponse{}, err
	}
	response := ListResponse{
		Items: make([]Response, 0, len(list)),
		Meta:  ListMeta{Page: normalized.Page, PerPage: normalized.PerPage, Total: total},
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
	manager, err := s.isManager(ctx, ac)
	if err != nil {
		return nil, err
	}
	if !canRead(ac, item, manager) {
		return nil, ErrForbidden
	}
	response := toResponse(item)
	return &response, nil
}

func (s *Service) Create(ctx context.Context, ac middleware.AsramaContext, req CreateRequest) (*Response, error) {
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	asramaID := *ac.AsramaID
	normalized, err := normalizeCreateRequest(req)
	if err != nil {
		return nil, err
	}
	if err := s.validateWarga(ctx, nil, asramaID, normalized.userID); err != nil {
		return nil, err
	}
	now := s.now().UTC()
	item := Pelanggaran{
		ID: uuid.New(), AsramaID: asramaID, UserID: normalized.userID,
		Jenis: normalized.jenis, Tanggal: normalized.tanggal, Deskripsi: normalized.deskripsi,
		Sanksi: normalized.sanksi, DicatatOleh: ac.UserID,
		CreatedAt: now, UpdatedAt: now,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if createErr := s.repo.Create(ctx, tx, &item); createErr != nil {
			return createErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "pelanggaran.create",
			Entitas: auditEntityPelanggaran, EntitasID: &item.ID,
			Detail: map[string]any{
				"tanggal":    normalized.tanggalText,
				"has_sanksi": item.Sanksi != nil,
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, item.ID)
}

func (s *Service) Update(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req UpdateRequest) (*Response, error) {
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	updates := make(map[string]any)
	changedFields := make([]string, 0, 5)
	if req.UserID != nil {
		userID, parseErr := parseUserID(*req.UserID)
		if parseErr != nil {
			return nil, parseErr
		}
		if userID != item.UserID {
			if validateErr := s.validateWarga(ctx, nil, item.AsramaID, userID); validateErr != nil {
				return nil, validateErr
			}
			updates["user_id"] = userID
			changedFields = append(changedFields, "user_id")
		}
	}
	if req.Jenis != nil {
		jenis, requiredErr := trimmedRequired(*req.Jenis, "jenis", "Jenis pelanggaran", maxJenisLength)
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["jenis"] = jenis
		changedFields = append(changedFields, "jenis")
	}
	if req.Tanggal != nil {
		tanggal, _, parseErr := parseTanggal(*req.Tanggal, "tanggal")
		if parseErr != nil {
			return nil, parseErr
		}
		updates["tanggal"] = tanggal
		changedFields = append(changedFields, "tanggal")
	}
	if req.Deskripsi != nil {
		deskripsi, requiredErr := trimmedRequired(*req.Deskripsi, "deskripsi", "Deskripsi", maxDeskripsiLength)
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["deskripsi"] = deskripsi
		changedFields = append(changedFields, "deskripsi")
	}
	if req.Sanksi.Set {
		if req.Sanksi.Invalid {
			return nil, &ValidationError{Field: "sanksi", Message: "Sanksi tidak valid."}
		}
		sanksi := normalizeOptionalText(req.Sanksi.Value)
		if !equalStringPtr(item.Sanksi, sanksi) {
			if sanksi == nil {
				updates["sanksi"] = nil
			} else {
				updates["sanksi"] = *sanksi
			}
			changedFields = append(changedFields, "sanksi")
		}
	}
	if len(updates) > 0 {
		sort.Strings(changedFields)
		updates["updated_at"] = s.now().UTC()
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if updateErr := s.repo.Update(ctx, tx, id, updates); updateErr != nil {
				return updateErr
			}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pelanggaran.update",
				Entitas: auditEntityPelanggaran, EntitasID: &id,
				Detail: map[string]any{"fields": changedFields},
			})
		})
		if err != nil {
			return nil, err
		}
	}
	return s.responseByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*DeleteResponse, error) {
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if deleteErr := s.repo.Delete(ctx, tx, id); deleteErr != nil {
			return deleteErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pelanggaran.delete",
			Entitas: auditEntityPelanggaran, EntitasID: &id,
			Detail: map[string]any{
				"tanggal":    item.Tanggal.Format("2006-01-02"),
				"has_sanksi": item.Sanksi != nil,
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return &DeleteResponse{ID: id, Deleted: true}, nil
}

func (s *Service) findWritable(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Pelanggaran, error) {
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

func (s *Service) validateWarga(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) error {
	penghuni, err := s.repo.FindActivePenghuni(ctx, tx, asramaID, userID)
	if err != nil {
		return err
	}
	if penghuni == nil || penghuni.User == nil || !penghuni.User.IsActive {
		return &ValidationError{Field: "user_id", Message: "Warga tidak ditemukan atau tidak aktif di asrama ini."}
	}
	return nil
}

func canRead(ac middleware.AsramaContext, item *Pelanggaran, manager bool) bool {
	if ac.AllAsrama {
		return ac.IsSuperAdmin
	}
	if ac.AsramaID == nil || *ac.AsramaID != item.AsramaID {
		return false
	}
	if manager || ac.IsSuperAdmin {
		return true
	}
	return item.UserID == ac.UserID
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
