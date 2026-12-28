package warga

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

const auditEntityWarga = "penghuni"

var (
	ErrNotFound             = errors.New("warga tidak ditemukan")
	ErrForbidden            = errors.New("aksi warga tidak diizinkan")
	ErrKamarNotFound        = errors.New("kamar tidak ditemukan")
	ErrKamarInactive        = errors.New("kamar tidak aktif")
	ErrKamarDifferentAsrama = errors.New("kamar bukan milik asrama ini")
	ErrKamarPenuh           = errors.New("kamar penuh")
	ErrAlreadyCheckedIn     = errors.New("warga sudah menempati kamar")
	ErrNotCheckedIn         = errors.New("warga belum menempati kamar")
	ErrNotActive            = errors.New("penghuni tidak aktif")
	ErrSameKamar            = errors.New("kamar tujuan sama dengan kamar asal")
	ErrInvalidInput         = errors.New("data tidak valid")
)

type Access interface {
	AssignWargaRole(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) error
}

type Service struct {
	db     *gorm.DB
	repo   *Repository
	access Access
	now    func() time.Time
}

func NewService(db *gorm.DB, access Access) *Service {
	return &Service{db: db, repo: NewRepository(db), access: access, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, filter Filter) (ListResponse, error) {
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
	response := ListResponse{Items: make([]WargaResponse, 0, len(list)), Meta: ListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total}}
	for i := range list {
		response.Items = append(response.Items, toWargaResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) Get(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*WargaDetailResponse, error) {
	item, err := s.findPenghuni(ctx, nil, ac, id, false, false)
	if err != nil {
		return nil, err
	}
	mutasi, err := s.repo.ListMutasi(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	detail := WargaDetailResponse{WargaResponse: toWargaResponse(item), RiwayatMutasi: make([]MutasiResponse, 0, len(mutasi))}
	for i := range mutasi {
		detail.RiwayatMutasi = append(detail.RiwayatMutasi, toMutasiResponse(&mutasi[i]))
	}
	return &detail, nil
}

func (s *Service) CheckIn(ctx context.Context, ac middleware.AsramaContext, id, kamarID uuid.UUID) (*WargaDetailResponse, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	var penghuniID uuid.UUID
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		room, err := s.repo.FindKamarByID(ctx, tx, kamarID, true)
		if err != nil {
			return err
		}
		if room == nil {
			return ErrKamarNotFound
		}
		if room.AsramaID != *ac.AsramaID {
			return ErrKamarDifferentAsrama
		}
		if !room.IsActive {
			return ErrKamarInactive
		}
		occupants, err := s.repo.CountActiveInKamar(ctx, tx, room.ID)
		if err != nil {
			return err
		}
		if occupants >= int64(room.Kapasitas) {
			return ErrKamarPenuh
		}
		target, err := s.repo.FindByID(ctx, tx, id, true)
		if err != nil {
			return err
		}
		now := s.now()
		if target != nil {
			if target.AsramaID != *ac.AsramaID {
				return ErrForbidden
			}
			if target.Status != StatusPenghuniAktif {
				return ErrNotActive
			}
			if target.KamarID != nil {
				return ErrAlreadyCheckedIn
			}
			if err := s.repo.Update(ctx, tx, target.ID, map[string]any{"kamar_id": room.ID, "updated_at": now}); err != nil {
				return err
			}
			penghuniID = target.ID
		} else {
			user, err := s.repo.FindUserByID(ctx, tx, id)
			if err != nil {
				return err
			}
			if user == nil || !user.IsActive {
				return ErrNotFound
			}
			existing, err := s.repo.FindActiveByUserAsrama(ctx, tx, *ac.AsramaID, user.ID, true)
			if err != nil {
				return err
			}
			if existing != nil {
				if existing.KamarID != nil {
					return ErrAlreadyCheckedIn
				}
				if err := s.repo.Update(ctx, tx, existing.ID, map[string]any{"kamar_id": room.ID, "updated_at": now}); err != nil {
					return err
				}
				penghuniID = existing.ID
			} else {
				created := Penghuni{ID: uuid.New(), AsramaID: *ac.AsramaID, UserID: user.ID, KamarID: &room.ID, Status: StatusPenghuniAktif, CheckInAt: now, CreatedBy: ac.UserID, CreatedAt: now, UpdatedAt: now}
				if err := s.repo.Create(ctx, tx, &created); err != nil {
					return err
				}
				if s.access != nil {
					if err := s.access.AssignWargaRole(ctx, tx, *ac.AsramaID, user.ID); err != nil {
						return err
					}
				}
				penghuniID = created.ID
			}
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: ac.AsramaID, UserID: &ac.UserID, Aksi: "warga.check_in",
			Entitas: auditEntityWarga, EntitasID: &penghuniID, Detail: map[string]any{"kamar_id": room.ID.String()},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, ac, penghuniID)
}

func (s *Service) CheckOut(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*WargaDetailResponse, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	var penghuniID uuid.UUID
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		item, err := s.findPenghuni(ctx, tx, ac, id, true, true)
		if err != nil {
			return err
		}
		if item.Status != StatusPenghuniAktif {
			return ErrNotActive
		}
		now := s.now()
		if err := s.repo.Update(ctx, tx, item.ID, map[string]any{"status": StatusPenghuniMovedOut, "check_out_at": now, "updated_at": now}); err != nil {
			return err
		}
		penghuniID = item.ID
		return audit.Record(ctx, tx, audit.Event{AsramaID: ac.AsramaID, UserID: &ac.UserID, Aksi: "warga.check_out", Entitas: auditEntityWarga, EntitasID: &item.ID})
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, ac, penghuniID)
}

func (s *Service) PindahKamar(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req PindahKamarRequest) (*WargaDetailResponse, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	alasan := strings.TrimSpace(req.Alasan)
	if alasan == "" {
		return nil, ErrInvalidInput
	}
	var penghuniID uuid.UUID
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		item, err := s.findPenghuni(ctx, tx, ac, id, true, true)
		if err != nil {
			return err
		}
		if item.Status != StatusPenghuniAktif {
			return ErrNotActive
		}
		if item.KamarID == nil {
			return ErrNotCheckedIn
		}
		if *item.KamarID == req.KamarTujuanID {
			return ErrSameKamar
		}
		rooms, err := s.repo.LockKamars(ctx, tx, []uuid.UUID{*item.KamarID, req.KamarTujuanID})
		if err != nil {
			return err
		}
		byID := make(map[uuid.UUID]bool, len(rooms))
		var targetRoom *kamarRef
		for i := range rooms {
			byID[rooms[i].ID] = true
			if rooms[i].ID == req.KamarTujuanID {
				targetRoom = &kamarRef{ID: rooms[i].ID, AsramaID: rooms[i].AsramaID, Kapasitas: rooms[i].Kapasitas, IsActive: rooms[i].IsActive}
			}
		}
		if !byID[*item.KamarID] {
			return ErrKamarNotFound
		}
		if targetRoom == nil {
			return ErrKamarNotFound
		}
		if targetRoom.AsramaID != item.AsramaID {
			return ErrKamarDifferentAsrama
		}
		if !targetRoom.IsActive {
			return ErrKamarInactive
		}
		occupants, err := s.repo.CountActiveInKamar(ctx, tx, targetRoom.ID)
		if err != nil {
			return err
		}
		if occupants >= int64(targetRoom.Kapasitas) {
			return ErrKamarPenuh
		}
		now := s.now()
		if err := s.repo.Update(ctx, tx, item.ID, map[string]any{"kamar_id": targetRoom.ID, "updated_at": now}); err != nil {
			return err
		}
		mutasi := MutasiKamar{
			ID: uuid.New(), AsramaID: item.AsramaID, PenghuniID: item.ID,
			KamarAsalID: *item.KamarID, KamarTujuanID: targetRoom.ID,
			Alasan: alasan, DipindahkanOleh: ac.UserID, CreatedAt: now,
		}
		if err := s.repo.CreateMutasi(ctx, tx, &mutasi); err != nil {
			return err
		}
		penghuniID = item.ID
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: ac.AsramaID, UserID: &ac.UserID, Aksi: "kamar.pindah",
			Entitas: auditEntityWarga, EntitasID: &item.ID,
			Detail: map[string]any{"kamar_asal_id": item.KamarID.String(), "kamar_tujuan_id": targetRoom.ID.String()},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, ac, penghuniID)
}

func (s *Service) SetActive(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, active bool) (*WargaDetailResponse, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	var penghuniID uuid.UUID
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		item, err := s.findPenghuni(ctx, tx, ac, id, true, true)
		if err != nil {
			return err
		}
		user, err := s.repo.FindUserByID(ctx, tx, item.UserID)
		if err != nil {
			return err
		}
		if user == nil {
			return ErrNotFound
		}
		if err := s.repo.UpdateUserActive(ctx, tx, user.ID, active); err != nil {
			return err
		}
		penghuniID = item.ID
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: ac.AsramaID, UserID: &ac.UserID, Aksi: "warga.set_active",
			Entitas: auditEntityWarga, EntitasID: &item.ID, Detail: map[string]any{"is_active": active},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, ac, penghuniID)
}

func (s *Service) findPenghuni(ctx context.Context, tx *gorm.DB, ac middleware.AsramaContext, id uuid.UUID, lock, write bool) (*Penghuni, error) {
	item, err := s.repo.FindByID(ctx, tx, id, lock)
	if err != nil {
		return nil, err
	}
	if item != nil {
		if !allowedScope(ac, item.AsramaID, write) {
			return nil, ErrForbidden
		}
		return item, nil
	}
	if ac.AsramaID != nil && !ac.AllAsrama {
		item, err = s.repo.FindActiveByUserAsrama(ctx, tx, *ac.AsramaID, id, lock)
		if err != nil {
			return nil, err
		}
		if item != nil {
			if !allowedScope(ac, item.AsramaID, write) {
				return nil, ErrForbidden
			}
			return item, nil
		}
	}
	return nil, ErrNotFound
}

func allowedScope(ac middleware.AsramaContext, asramaID uuid.UUID, write bool) bool {
	if write || !ac.IsSuperAdmin {
		if ac.AllAsrama || ac.AsramaID == nil {
			return false
		}
		return *ac.AsramaID == asramaID
	}
	return true
}

type kamarRef struct {
	ID        uuid.UUID
	AsramaID  uuid.UUID
	Kapasitas int
	IsActive  bool
}
