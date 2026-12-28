package inventaris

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

const auditEntityInventaris = "inventaris"

var (
	ErrNotFound     = errors.New("inventaris tidak ditemukan")
	ErrForbidden    = errors.New("aksi inventaris tidak diizinkan")
	ErrKamarInvalid = errors.New("kamar tidak ditemukan atau bukan milik asrama")
	ErrInvalidInput = errors.New("data inventaris tidak valid")
)

type Service struct {
	db   *gorm.DB
	repo *Repository
}

func NewService(db *gorm.DB) *Service { return &Service{db: db, repo: NewRepository(db)} }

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

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, filter Filter) (ListResponse, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Kategori = strings.ToLower(strings.TrimSpace(filter.Kategori))
	filter.Q = strings.ToLower(strings.TrimSpace(filter.Q))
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

func (s *Service) ListKamarOptions(ctx context.Context, ac middleware.AsramaContext) (KamarOptionResponse, error) {
	var asramaID *uuid.UUID
	if ac.AllAsrama {
		if !ac.IsSuperAdmin {
			return KamarOptionResponse{}, ErrForbidden
		}
	} else {
		if ac.AsramaID == nil {
			return KamarOptionResponse{}, ErrForbidden
		}
		asramaID = ac.AsramaID
	}
	rooms, err := s.repo.ListActiveKamar(ctx, asramaID)
	if err != nil {
		return KamarOptionResponse{}, err
	}
	response := KamarOptionResponse{Items: make([]KamarOption, 0, len(rooms))}
	for i := range rooms {
		option := KamarOption{ID: rooms[i].ID, AsramaID: rooms[i].AsramaID, Kode: rooms[i].Kode, Kapasitas: rooms[i].Kapasitas}
		if rooms[i].Asrama != nil {
			option.AsramaNama = rooms[i].Asrama.Nama
		}
		response.Items = append(response.Items, option)
	}
	return response, nil
}

func (s *Service) Create(ctx context.Context, ac middleware.AsramaContext, req CreateRequest) (*Response, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	asramaID := *ac.AsramaID
	nama := strings.TrimSpace(req.Nama)
	kategori := strings.TrimSpace(req.Kategori)
	if nama == "" || kategori == "" || req.Jumlah < 1 || !IsValidKondisi(req.Kondisi) {
		return nil, ErrInvalidInput
	}
	if req.KamarID != nil {
		if err := s.validateKamar(ctx, nil, asramaID, *req.KamarID); err != nil {
			return nil, err
		}
	}
	now := time.Now().UTC()
	item := Inventaris{
		ID: uuid.New(), AsramaID: asramaID, KamarID: req.KamarID,
		Nama: nama, Kategori: kategori, Jumlah: req.Jumlah, Kondisi: req.Kondisi,
		Catatan: strings.TrimSpace(req.Catatan), CreatedAt: now, UpdatedAt: now,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Create(ctx, tx, &item); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "inventaris.create",
			Entitas: auditEntityInventaris, EntitasID: &item.ID,
			Detail: map[string]any{"nama": nama, "kategori": kategori, "jumlah": item.Jumlah, "kondisi": item.Kondisi},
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
	if req.Nama != nil {
		nama := strings.TrimSpace(*req.Nama)
		if nama == "" {
			return nil, ErrInvalidInput
		}
		updates["nama"] = nama
	}
	if req.Kategori != nil {
		kategori := strings.TrimSpace(*req.Kategori)
		if kategori == "" {
			return nil, ErrInvalidInput
		}
		updates["kategori"] = kategori
	}
	if req.Jumlah != nil {
		if *req.Jumlah < 1 {
			return nil, ErrInvalidInput
		}
		updates["jumlah"] = *req.Jumlah
	}
	if req.Kondisi != nil {
		if !IsValidKondisi(*req.Kondisi) {
			return nil, ErrInvalidInput
		}
		updates["kondisi"] = *req.Kondisi
	}
	if req.Catatan != nil {
		updates["catatan"] = strings.TrimSpace(*req.Catatan)
	}
	if req.KamarID.Set {
		if req.KamarID.Value != nil {
			if err := s.validateKamar(ctx, nil, item.AsramaID, *req.KamarID.Value); err != nil {
				return nil, err
			}
			updates["kamar_id"] = *req.KamarID.Value
		} else {
			updates["kamar_id"] = nil
		}
	}
	if len(updates) > 0 {
		updates["updated_at"] = time.Now().UTC()
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := s.repo.Update(ctx, tx, id, updates); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "inventaris.update",
				Entitas: auditEntityInventaris, EntitasID: &id,
			})
		})
		if err != nil {
			return nil, err
		}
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
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "inventaris.delete",
			Entitas: auditEntityInventaris, EntitasID: &id,
			Detail: map[string]any{"nama": item.Nama},
		})
	})
	if err != nil {
		return nil, err
	}
	return &DeleteResponse{ID: id, Deleted: true}, nil
}

func (s *Service) findWritable(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Inventaris, error) {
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
		return ErrKamarInvalid
	}
	return nil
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
