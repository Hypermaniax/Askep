package struktur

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
	auditEntityStruktur = "struktur_organisasi"
	maxJabatanLength    = 100
	maxNamaLength       = 120
	maxPeriodeLength    = 100
	maxKontakLength     = 100
)

var (
	ErrNotFound  = errors.New("data struktur organisasi tidak ditemukan")
	ErrForbidden = errors.New("aksi struktur organisasi tidak diizinkan")
)

type Service struct {
	db      *gorm.DB
	repo    *Repository
	checker middleware.PermissionChecker
}

func NewService(db *gorm.DB, checker middleware.PermissionChecker) *Service {
	return &Service{db: db, repo: NewRepository(db), checker: checker}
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

func normalizeOptional(value *string, field, label string, maxLength int) (*string, error) {
	if value == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > maxLength {
		return nil, &ValidationError{Field: field, Message: label + " terlalu panjang."}
	}
	return &trimmed, nil
}

func optionalFromRequest(value OptionalString, field, label string, maxLength int) (*string, error) {
	if value.Invalid {
		return nil, &ValidationError{Field: field, Message: label + " tidak valid."}
	}
	return normalizeOptional(value.Value, field, label, maxLength)
}

type normalizedCreate struct {
	jabatan string
	nama    string
	periode *string
	kontak  *string
	urutan  int
}

func normalizeCreateRequest(req CreateRequest) (normalizedCreate, error) {
	jabatan, err := trimmedRequired(req.Jabatan, "jabatan", "Jabatan", maxJabatanLength)
	if err != nil {
		return normalizedCreate{}, err
	}
	nama, err := trimmedRequired(req.Nama, "nama", "Nama", maxNamaLength)
	if err != nil {
		return normalizedCreate{}, err
	}
	if req.Urutan < 0 {
		return normalizedCreate{}, &ValidationError{Field: "urutan", Message: "Urutan tidak boleh negatif."}
	}
	periode, err := optionalFromRequest(req.Periode, "periode", "Periode", maxPeriodeLength)
	if err != nil {
		return normalizedCreate{}, err
	}
	kontak, err := optionalFromRequest(req.Kontak, "kontak", "Kontak", maxKontakLength)
	if err != nil {
		return normalizedCreate{}, err
	}
	return normalizedCreate{
		jabatan: jabatan, nama: nama, periode: periode, kontak: kontak, urutan: req.Urutan,
	}, nil
}

type updatePlan struct {
	updates map[string]any
	fields  []string
}

func equalOptional(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func buildUpdatePlan(item *StrukturOrganisasi, req UpdateRequest) (updatePlan, error) {
	plan := updatePlan{updates: map[string]any{}}
	if req.Jabatan != nil {
		jabatan, err := trimmedRequired(*req.Jabatan, "jabatan", "Jabatan", maxJabatanLength)
		if err != nil {
			return updatePlan{}, err
		}
		if jabatan != item.Jabatan {
			plan.updates["jabatan"] = jabatan
			plan.fields = append(plan.fields, "jabatan")
		}
	}
	if req.Nama != nil {
		nama, err := trimmedRequired(*req.Nama, "nama", "Nama", maxNamaLength)
		if err != nil {
			return updatePlan{}, err
		}
		if nama != item.Nama {
			plan.updates["nama"] = nama
			plan.fields = append(plan.fields, "nama")
		}
	}
	if req.Periode.Set {
		periode, err := optionalFromRequest(req.Periode, "periode", "Periode", maxPeriodeLength)
		if err != nil {
			return updatePlan{}, err
		}
		if !equalOptional(periode, item.Periode) {
			plan.updates["periode"] = periode
			plan.fields = append(plan.fields, "periode")
		}
	}
	if req.Kontak.Set {
		kontak, err := optionalFromRequest(req.Kontak, "kontak", "Kontak", maxKontakLength)
		if err != nil {
			return updatePlan{}, err
		}
		if !equalOptional(kontak, item.Kontak) {
			plan.updates["kontak"] = kontak
			plan.fields = append(plan.fields, "kontak")
		}
	}
	if req.Urutan != nil {
		if *req.Urutan < 0 {
			return updatePlan{}, &ValidationError{Field: "urutan", Message: "Urutan tidak boleh negatif."}
		}
		if *req.Urutan != item.Urutan {
			plan.updates["urutan"] = *req.Urutan
			plan.fields = append(plan.fields, "urutan")
		}
	}
	sort.Strings(plan.fields)
	return plan, nil
}

func (s *Service) isManager(ctx context.Context, ac middleware.AsramaContext) (bool, error) {
	if ac.IsSuperAdmin {
		return true, nil
	}
	if s.checker == nil {
		return false, nil
	}
	return s.checker.CheckPermission(ctx, ac, "struktur_organisasi", middleware.AksiManage)
}

func (s *Service) requireManager(ctx context.Context, ac middleware.AsramaContext) error {
	if ac.AllAsrama || ac.AsramaID == nil {
		return ErrForbidden
	}
	allowed, err := s.isManager(ctx, ac)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, page, perPage int) (ListResponse, error) {
	page, perPage = normalizePage(page, perPage)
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
	list, total, err := s.repo.List(ctx, asramaID, page, perPage)
	if err != nil {
		return ListResponse{}, err
	}
	response := ListResponse{
		Items: make([]Response, 0, len(list)),
		Meta:  ListMeta{Page: page, PerPage: perPage, Total: total},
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
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	normalized, err := normalizeCreateRequest(req)
	if err != nil {
		return nil, err
	}
	asramaID := *ac.AsramaID
	now := time.Now().UTC()
	item := StrukturOrganisasi{
		ID: uuid.New(), AsramaID: asramaID, Jabatan: normalized.jabatan, Nama: normalized.nama,
		Periode: normalized.periode, Kontak: normalized.kontak, Urutan: normalized.urutan,
		CreatedAt: now, UpdatedAt: now,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Create(ctx, tx, &item); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "struktur.create",
			Entitas: auditEntityStruktur, EntitasID: &item.ID,
			Detail: map[string]any{
				"urutan": normalized.urutan, "has_periode": normalized.periode != nil, "has_kontak": normalized.kontak != nil,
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
	plan, err := buildUpdatePlan(item, req)
	if err != nil {
		return nil, err
	}
	if len(plan.updates) == 0 {
		return s.responseByID(ctx, id)
	}
	plan.updates["updated_at"] = time.Now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Update(ctx, tx, id, plan.updates); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "struktur.update",
			Entitas: auditEntityStruktur, EntitasID: &id,
			Detail: map[string]any{"fields": plan.fields},
		})
	})
	if err != nil {
		return nil, err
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
		if err := s.repo.Delete(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "struktur.delete",
			Entitas: auditEntityStruktur, EntitasID: &id,
			Detail: map[string]any{
				"urutan": item.Urutan, "has_periode": item.Periode != nil, "has_kontak": item.Kontak != nil,
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return &DeleteResponse{ID: id, Deleted: true}, nil
}

func (s *Service) findWritable(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*StrukturOrganisasi, error) {
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	if ac.AsramaID == nil || item.AsramaID != *ac.AsramaID {
		return nil, ErrForbidden
	}
	return item, nil
}

func canRead(ac middleware.AsramaContext, asramaID uuid.UUID) bool {
	if ac.AllAsrama {
		return ac.IsSuperAdmin
	}
	return ac.AsramaID != nil && *ac.AsramaID == asramaID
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
