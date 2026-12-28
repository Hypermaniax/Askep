package asrama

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

const auditEntityAsrama = "asrama"

var (
	ErrNotFound     = errors.New("asrama tidak ditemukan")
	ErrForbidden    = errors.New("aksi asrama tidak diizinkan")
	ErrInUse        = errors.New("asrama masih memiliki anggota atau data terkait")
	ErrInvalidInput = errors.New("input asrama tidak valid")
)

type RoleProvisioner interface {
	ProvisionDefaultRoles(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID) error
	DeleteRolesForAsrama(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID) (inUse bool, err error)
}

type Service struct {
	db    *gorm.DB
	repo  *Repository
	roles RoleProvisioner
}

func NewService(db *gorm.DB, roles RoleProvisioner) *Service {
	return &Service{db: db, repo: NewRepository(db), roles: roles}
}

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext) ([]AsramaResponse, error) {
	items, err := s.repo.List(ctx, !ac.IsSuperAdmin)
	if err != nil {
		return nil, err
	}
	result := make([]AsramaResponse, 0, len(items))
	for i := range items {
		if !ac.IsSuperAdmin && (ac.AsramaID == nil || items[i].ID != *ac.AsramaID) {
			continue
		}
		result = append(result, toResponse(&items[i]))
	}
	return result, nil
}

func (s *Service) Get(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*AsramaResponse, error) {
	item, err := s.findAccessible(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	response := toResponse(item)
	return &response, nil
}

func (s *Service) Create(ctx context.Context, ac middleware.AsramaContext, req CreateAsramaRequest) (*AsramaResponse, error) {
	if !ac.IsSuperAdmin {
		return nil, ErrForbidden
	}
	now := time.Now().UTC()
	wajibPelajar := defaultBool(req.WajibStatusPelajar, true)
	daftarDibuka := defaultBool(req.PendaftaranDibuka, true)
	aktif := defaultBool(req.IsActive, true)
	item := Asrama{
		ID:                 uuid.New(),
		Nama:               strings.TrimSpace(req.Nama),
		Jenis:              strings.TrimSpace(req.Jenis),
		Alamat:             strings.TrimSpace(req.Alamat),
		AturanKeanggotaan:  strings.TrimSpace(req.AturanKeanggotaan),
		IuranNominal:       req.IuranNominal,
		PeriodeTagihan:     defaultString(req.PeriodeTagihan, PeriodeBulanan),
		TanggalJatuhTempo:  defaultInt(req.TanggalJatuhTempo, 1),
		SyaratAsalDaerah:   trimOptional(req.SyaratAsalDaerah),
		WajibStatusPelajar: wajibPelajar,
		DokumenWajib:       cleanDokumen(req.DokumenWajib),
		PendaftaranDibuka:  daftarDibuka,
		IsActive:           aktif,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if item.Nama == "" {
		return nil, ErrInvalidInput
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Create(ctx, tx, &item); err != nil {
			return err
		}
		fixes := make(map[string]any)
		if !daftarDibuka {
			fixes["pendaftaran_dibuka"] = false
		}
		if !aktif {
			fixes["is_active"] = false
		}
		if !wajibPelajar {
			fixes["wajib_status_pelajar"] = false
		}
		if len(fixes) > 0 {
			if err := s.repo.Update(ctx, tx, item.ID, fixes); err != nil {
				return err
			}
		}
		if s.roles != nil {
			if err := s.roles.ProvisionDefaultRoles(ctx, tx, item.ID); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID:  &item.ID,
			UserID:    &ac.UserID,
			Aksi:      "asrama.create",
			Entitas:   auditEntityAsrama,
			EntitasID: &item.ID,
			Detail:    map[string]any{"jenis": item.Jenis},
		})
	})
	if err != nil {
		return nil, err
	}
	response := toResponse(&item)
	return &response, nil
}

func (s *Service) Update(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req UpdateAsramaRequest) (*AsramaResponse, error) {
	if _, err := s.findAccessible(ctx, ac, id); err != nil {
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
	if req.Jenis != nil {
		updates["jenis"] = strings.TrimSpace(*req.Jenis)
	}
	if req.Alamat != nil {
		updates["alamat"] = strings.TrimSpace(*req.Alamat)
	}
	if req.AturanKeanggotaan != nil {
		updates["aturan_keanggotaan"] = strings.TrimSpace(*req.AturanKeanggotaan)
	}
	if req.IuranNominal != nil {
		updates["iuran_nominal"] = *req.IuranNominal
	}
	if req.PeriodeTagihan != nil {
		updates["periode_tagihan"] = strings.TrimSpace(*req.PeriodeTagihan)
	}
	if req.TanggalJatuhTempo != nil {
		updates["tanggal_jatuh_tempo"] = *req.TanggalJatuhTempo
	}
	if req.SyaratAsalDaerah != nil {
		updates["syarat_asal_daerah"] = trimOptional(req.SyaratAsalDaerah)
	}
	if req.WajibStatusPelajar != nil {
		updates["wajib_status_pelajar"] = *req.WajibStatusPelajar
	}
	if req.DokumenWajib != nil {
		updates["dokumen_wajib"] = cleanDokumen(req.DokumenWajib)
	}
	if req.PendaftaranDibuka != nil {
		updates["pendaftaran_dibuka"] = *req.PendaftaranDibuka
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	if len(updates) > 0 {
		updates["updated_at"] = time.Now().UTC()
		err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := s.repo.Update(ctx, tx, id, updates); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID:  &id,
				UserID:    &ac.UserID,
				Aksi:      "asrama.update",
				Entitas:   auditEntityAsrama,
				EntitasID: &id,
				Detail:    map[string]any{"fields": sortedKeys(updates)},
			})
		})
		if err != nil {
			return nil, err
		}
	}
	item, err := s.repo.FindByID(ctx, nil, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	response := toResponse(item)
	return &response, nil
}

func (s *Service) Delete(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) error {
	if _, err := s.findAccessible(ctx, ac, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if s.roles != nil {
			inUse, err := s.roles.DeleteRolesForAsrama(ctx, tx, id)
			if err != nil {
				return err
			}
			if inUse {
				return ErrInUse
			}
		}
		if err := s.repo.Delete(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID:  &id,
			UserID:    &ac.UserID,
			Aksi:      "asrama.delete",
			Entitas:   auditEntityAsrama,
			EntitasID: &id,
		})
	})
}

func (s *Service) findAccessible(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Asrama, error) {
	if !ac.IsSuperAdmin && (ac.AsramaID == nil || *ac.AsramaID != id) {
		return nil, ErrForbidden
	}
	item, err := s.repo.FindByID(ctx, nil, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	return item, nil
}

func defaultString(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func defaultInt(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

func defaultBool(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

func trimOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func cleanDokumen(input []string) StringList {
	result := make(StringList, 0, len(input))
	for _, item := range input {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		if key != "updated_at" {
			keys = append(keys, key)
		}
	}
	// urutan field stabil untuk audit tanpa menambah dependency.
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
