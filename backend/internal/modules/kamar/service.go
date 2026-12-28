package kamar

import (
	"context"
	"errors"
	"strings"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const auditEntityKamar = "kamar"

var (
	ErrNotFound      = errors.New("kamar tidak ditemukan")
	ErrForbidden     = errors.New("aksi kamar tidak diizinkan")
	ErrKodeTaken     = errors.New("kode kamar sudah digunakan")
	ErrKamarOccupied = errors.New("kamar masih ditempati penghuni aktif")
	ErrInvalidInput  = errors.New("data kamar tidak valid")
)

type Service struct {
	db   *gorm.DB
	repo *Repository
}

func NewService(db *gorm.DB) *Service { return &Service{db: db, repo: NewRepository(db)} }

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, filter KamarFilter) (ListResponse, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 {
		filter.PerPage = 20
	}
	if filter.PerPage > 100 {
		filter.PerPage = 100
	}
	filter.Q = strings.TrimSpace(filter.Q)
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
	list, total, err := s.repo.List(ctx, asramaID, filter)
	if err != nil {
		return ListResponse{}, err
	}
	ids := make([]uuid.UUID, 0, len(list))
	for i := range list {
		ids = append(ids, list[i].ID)
	}
	occupancy, err := s.repo.CountOccupants(ctx, ids)
	if err != nil {
		return ListResponse{}, err
	}
	response := ListResponse{Items: make([]KamarResponse, 0, len(list)), Meta: ListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total}}
	for i := range list {
		response.Items = append(response.Items, toResponse(&list[i], occupancy[list[i].ID]))
	}
	return response, nil
}

func (s *Service) Get(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*KamarResponse, error) {
	item, err := s.repo.FindByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	if !ac.IsSuperAdmin && (ac.AsramaID == nil || *ac.AsramaID != item.AsramaID) {
		return nil, ErrForbidden
	}
	occupants, err := s.repo.CountOccupants(ctx, []uuid.UUID{item.ID})
	if err != nil {
		return nil, err
	}
	response := toResponse(item, occupants[item.ID])
	return &response, nil
}

func (s *Service) Create(ctx context.Context, ac middleware.AsramaContext, req CreateKamarRequest) (*KamarResponse, error) {
	if ac.AsramaID == nil || ac.AllAsrama || ac.IsSuperAdmin && ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	asramaID := *ac.AsramaID
	kode := strings.TrimSpace(req.Kode)
	if kode == "" || req.Kapasitas < 1 {
		return nil, ErrInvalidInput
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	now := time.Now().UTC()
	item := Kamar{ID: uuid.New(), AsramaID: asramaID, Kode: kode, Kapasitas: req.Kapasitas, Keterangan: strings.TrimSpace(req.Keterangan), IsActive: active, CreatedAt: now, UpdatedAt: now}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		existing, findErr := s.repo.FindByKode(ctx, tx, asramaID, kode)
		if findErr != nil {
			return findErr
		}
		if existing != nil {
			return ErrKodeTaken
		}
		if err := s.repo.Create(ctx, tx, &item); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrKodeTaken
			}
			return err
		}
		if !active {
			if err := s.repo.Update(ctx, tx, item.ID, map[string]any{"is_active": false}); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Event{AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "kamar.create", Entitas: auditEntityKamar, EntitasID: &item.ID, Detail: map[string]any{"kode": kode}})
	})
	if err != nil {
		return nil, err
	}
	response := toResponse(&item, 0)
	return &response, nil
}

func (s *Service) Update(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req UpdateKamarRequest) (*KamarResponse, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	updates := make(map[string]any)
	if req.Kode != nil {
		kode := strings.TrimSpace(*req.Kode)
		if kode == "" {
			return nil, ErrInvalidInput
		}
		updates["kode"] = kode
	}
	if req.Kapasitas != nil {
		if *req.Kapasitas < 1 {
			return nil, ErrInvalidInput
		}
		updates["kapasitas"] = *req.Kapasitas
	}
	if req.Keterangan != nil {
		updates["keterangan"] = strings.TrimSpace(*req.Keterangan)
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) > 0 {
		updates["updated_at"] = time.Now().UTC()
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if kode, ok := updates["kode"].(string); ok {
				existing, findErr := s.repo.FindByKode(ctx, tx, item.AsramaID, kode)
				if findErr != nil {
					return findErr
				}
				if existing != nil && existing.ID != id {
					return ErrKodeTaken
				}
			}
			if err := s.repo.Update(ctx, tx, id, updates); err != nil {
				if errors.Is(err, gorm.ErrDuplicatedKey) {
					return ErrKodeTaken
				}
				return err
			}
			return audit.Record(ctx, tx, audit.Event{AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "kamar.update", Entitas: auditEntityKamar, EntitasID: &id})
		})
		if err != nil {
			return nil, err
		}
	}
	return s.Get(ctx, ac, id)
}

func (s *Service) Delete(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*KamarResponse, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	var deactivated bool
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		active, countErr := s.repo.CountActiveOccupants(ctx, tx, id)
		if countErr != nil {
			return countErr
		}
		if active > 0 {
			return ErrKamarOccupied
		}
		history, histErr := s.repo.CountHistory(ctx, tx, id)
		if histErr != nil {
			return histErr
		}
		if history > 0 {
			deactivated = true
			if err := s.repo.Update(ctx, tx, id, map[string]any{"is_active": false, "updated_at": time.Now().UTC()}); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Event{AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "kamar.deactivate", Entitas: auditEntityKamar, EntitasID: &id})
		}
		if err := s.repo.Delete(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "kamar.delete", Entitas: auditEntityKamar, EntitasID: &id})
	})
	if err != nil {
		return nil, err
	}
	item.IsActive = !deactivated
	response := toResponse(item, 0)
	return &response, nil
}

func (s *Service) findWritable(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Kamar, error) {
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

func toResponse(item *Kamar, occupants int64) KamarResponse {
	return KamarResponse{ID: item.ID, AsramaID: item.AsramaID, Kode: item.Kode, Kapasitas: item.Kapasitas, Keterangan: item.Keterangan, IsActive: item.IsActive, JumlahPenghuni: occupants, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
