package pengumuman

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const auditEntityPengumuman = "pengumuman"

var (
	ErrNotFound         = errors.New("pengumuman tidak ditemukan")
	ErrForbidden        = errors.New("aksi pengumuman tidak diizinkan")
	ErrAlreadyPublished = errors.New("pengumuman sudah terbit")
	ErrNotPublished     = errors.New("pengumuman belum terbit")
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

func trimmedRequired(value, field, label string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", &ValidationError{Field: field, Message: label + " wajib diisi."}
	}
	return trimmed, nil
}

func (s *Service) canManage(ctx context.Context, ac middleware.AsramaContext) (bool, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return false, nil
	}
	allowed, err := s.checker.CheckPermission(ctx, ac, "pengumuman", middleware.AksiManage)
	if err != nil {
		return false, err
	}
	return allowed, nil
}

func (s *Service) includeDrafts(ctx context.Context, ac middleware.AsramaContext) (bool, error) {
	if ac.AllAsrama {
		if !ac.IsSuperAdmin {
			return false, ErrForbidden
		}
		return true, nil
	}
	return s.canManage(ctx, ac)
}

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, page, perPage int) (ListResponse, error) {
	page, perPage = normalizePage(page, perPage)
	includeDrafts, err := s.includeDrafts(ctx, ac)
	if err != nil {
		return ListResponse{}, err
	}
	var asramaID *uuid.UUID
	if !ac.AllAsrama {
		if ac.AsramaID == nil {
			return ListResponse{}, ErrForbidden
		}
		asramaID = ac.AsramaID
	}
	list, total, err := s.repo.List(ctx, asramaID, includeDrafts, page, perPage)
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
	includeDrafts, err := s.includeDrafts(ctx, ac)
	if err != nil {
		return nil, err
	}
	if !includeDrafts && !item.IsPublished {
		return nil, ErrNotFound
	}
	response := toResponse(item)
	return &response, nil
}

func (s *Service) Create(ctx context.Context, ac middleware.AsramaContext, req CreateRequest) (*Response, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	asramaID := *ac.AsramaID
	judul, err := trimmedRequired(req.Judul, "judul", "Judul")
	if err != nil {
		return nil, err
	}
	isi, err := trimmedRequired(req.Isi, "isi", "Isi")
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	item := Pengumuman{
		ID: uuid.New(), AsramaID: asramaID, Judul: judul, Isi: isi,
		IsPublished: false, CreatedBy: ac.UserID, CreatedAt: now, UpdatedAt: now,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Create(ctx, tx, &item); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "pengumuman.create",
			Entitas: auditEntityPengumuman, EntitasID: &item.ID,
			Detail: map[string]any{"judul": judul, "is_published": false},
		})
	})
	if err != nil {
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
	changedFields := make([]string, 0, 2)
	if req.Judul != nil {
		judul, requiredErr := trimmedRequired(*req.Judul, "judul", "Judul")
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["judul"] = judul
		changedFields = append(changedFields, "judul")
	}
	if req.Isi != nil {
		isi, requiredErr := trimmedRequired(*req.Isi, "isi", "Isi")
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["isi"] = isi
		changedFields = append(changedFields, "isi")
	}
	if len(updates) > 0 {
		sort.Strings(changedFields)
		updates["updated_at"] = time.Now().UTC()
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := s.repo.Update(ctx, tx, id, updates); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengumuman.update",
				Entitas: auditEntityPengumuman, EntitasID: &id,
				Detail: map[string]any{"fields": changedFields},
			})
		})
		if err != nil {
			return nil, err
		}
	}
	return s.responseByID(ctx, id)
}

func (s *Service) Publish(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if item.IsPublished {
		return nil, ErrAlreadyPublished
	}
	now := time.Now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Update(ctx, tx, id, map[string]any{
			"is_published": true, "published_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengumuman.publish",
			Entitas: auditEntityPengumuman, EntitasID: &id,
			Detail: map[string]any{"judul": item.Judul, "is_published": true},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) Unpublish(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if !item.IsPublished {
		return nil, ErrNotPublished
	}
	now := time.Now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Update(ctx, tx, id, map[string]any{
			"is_published": false, "published_at": nil, "updated_at": now,
		}); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengumuman.unpublish",
			Entitas: auditEntityPengumuman, EntitasID: &id,
			Detail: map[string]any{"judul": item.Judul, "is_published": false},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*DeleteResponse, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Delete(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pengumuman.delete",
			Entitas: auditEntityPengumuman, EntitasID: &id,
			Detail: map[string]any{"judul": item.Judul},
		})
	})
	if err != nil {
		return nil, err
	}
	return &DeleteResponse{ID: id, Deleted: true}, nil
}

func (s *Service) findWritable(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Pengumuman, error) {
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
