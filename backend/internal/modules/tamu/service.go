package tamu

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const auditEntityTamu = "tamu"

var (
	ErrNotFound  = errors.New("tamu tidak ditemukan")
	ErrForbidden = errors.New("aksi tamu tidak diizinkan")
)

var (
	jakartaLocation = loadJakartaLocation()
	noHPPattern     = regexp.MustCompile(`^\+?[0-9][0-9\s-]*$`)
)

func loadJakartaLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return location
}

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

func trimmedRequired(value, field, label string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", &ValidationError{Field: field, Message: label + " wajib diisi."}
	}
	return trimmed, nil
}

func normalizeNoHP(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	digits := 0
	for _, r := range trimmed {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	if trimmed == "" || !noHPPattern.MatchString(trimmed) || digits < 8 || digits > 15 {
		return "", &ValidationError{Field: "no_hp", Message: "Format nomor HP tidak valid."}
	}
	return trimmed, nil
}

func parseWaktu(value, field, label string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, &ValidationError{Field: field, Message: label + " tidak valid."}
	}
	if parsed, err := time.Parse(time.RFC3339Nano, trimmed); err == nil {
		return parsed.UTC(), nil
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05"} {
		if parsed, err := time.ParseInLocation(layout, trimmed, jakartaLocation); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, &ValidationError{Field: field, Message: label + " harus berformat ISO 8601."}
}

func parseTanggal(value string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", value, jakartaLocation)
}

func (s *Service) tanggalRange(filter Filter) (*time.Time, *time.Time, error) {
	filter.TanggalDari = strings.TrimSpace(filter.TanggalDari)
	filter.TanggalSampai = strings.TrimSpace(filter.TanggalSampai)
	var dari, sampai *time.Time
	if filter.TanggalDari != "" {
		parsed, err := parseTanggal(filter.TanggalDari)
		if err != nil {
			return nil, nil, &ValidationError{Field: "tanggal_dari", Message: "Format tanggal harus YYYY-MM-DD."}
		}
		utc := parsed.UTC()
		dari = &utc
	}
	if filter.TanggalSampai != "" {
		parsed, err := parseTanggal(filter.TanggalSampai)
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

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, filter Filter) (ListResponse, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Q = strings.ToLower(strings.TrimSpace(filter.Q))
	waktuDari, waktuSampai, err := s.tanggalRange(filter)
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

func (s *Service) ListWargaOptions(ctx context.Context, ac middleware.AsramaContext) (WargaOptionResponse, error) {
	var asramaID *uuid.UUID
	if ac.AllAsrama {
		if !ac.IsSuperAdmin {
			return WargaOptionResponse{}, ErrForbidden
		}
	} else {
		if ac.AsramaID == nil {
			return WargaOptionResponse{}, ErrForbidden
		}
		asramaID = ac.AsramaID
	}
	list, err := s.repo.ListActiveWarga(ctx, asramaID)
	if err != nil {
		return WargaOptionResponse{}, err
	}
	response := WargaOptionResponse{Items: make([]WargaOption, 0, len(list))}
	for i := range list {
		penghuni := &list[i]
		if penghuni.User == nil {
			continue
		}
		option := WargaOption{
			UserID: penghuni.UserID, Nama: penghuni.User.Nama, Email: penghuni.User.Email,
			AsramaID: penghuni.AsramaID,
		}
		if penghuni.Kamar != nil {
			option.KamarKode = penghuni.Kamar.Kode
		}
		if penghuni.Asrama != nil {
			option.AsramaNama = penghuni.Asrama.Nama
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
	nama, err := trimmedRequired(req.Nama, "nama", "Nama tamu")
	if err != nil {
		return nil, err
	}
	noHP, err := normalizeNoHP(req.NoHP)
	if err != nil {
		return nil, err
	}
	asal, err := trimmedRequired(req.Asal, "asal", "Asal")
	if err != nil {
		return nil, err
	}
	tujuan, err := trimmedRequired(req.Tujuan, "tujuan", "Tujuan")
	if err != nil {
		return nil, err
	}
	waktuMasuk := time.Now().UTC()
	if req.WaktuMasuk != nil && strings.TrimSpace(*req.WaktuMasuk) != "" {
		waktuMasuk, err = parseWaktu(*req.WaktuMasuk, "waktu_masuk", "Waktu masuk")
		if err != nil {
			return nil, err
		}
	}
	var waktuKeluar *time.Time
	if req.WaktuKeluar != nil && strings.TrimSpace(*req.WaktuKeluar) != "" {
		parsed, parseErr := parseWaktu(*req.WaktuKeluar, "waktu_keluar", "Waktu keluar")
		if parseErr != nil {
			return nil, parseErr
		}
		waktuKeluar = &parsed
	}
	if waktuKeluar != nil && waktuKeluar.Before(waktuMasuk) {
		return nil, &ValidationError{Field: "waktu_keluar", Message: "Waktu keluar tidak boleh sebelum waktu masuk."}
	}
	if req.WargaID != nil {
		if err := s.validateWargaDituju(ctx, nil, asramaID, *req.WargaID); err != nil {
			return nil, err
		}
	}
	now := time.Now().UTC()
	item := Tamu{
		ID: uuid.New(), AsramaID: asramaID, Nama: nama, NoHP: noHP,
		Asal: asal, Tujuan: tujuan, WargaID: req.WargaID,
		WaktuMasuk: waktuMasuk, WaktuKeluar: waktuKeluar,
		Catatan: strings.TrimSpace(req.Catatan), DicatatOleh: ac.UserID,
		CreatedAt: now, UpdatedAt: now,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Create(ctx, tx, &item); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "tamu.create",
			Entitas: auditEntityTamu, EntitasID: &item.ID,
			Detail: map[string]any{
				"waktu_masuk":      item.WaktuMasuk,
				"ada_warga_dituju": item.WargaID != nil,
			},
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
	changedFields := make([]string, 0, 8)
	if req.Nama != nil {
		nama, requiredErr := trimmedRequired(*req.Nama, "nama", "Nama tamu")
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["nama"] = nama
		changedFields = append(changedFields, "nama")
	}
	if req.NoHP != nil {
		noHP, normalizedErr := normalizeNoHP(*req.NoHP)
		if normalizedErr != nil {
			return nil, normalizedErr
		}
		updates["no_hp"] = noHP
		changedFields = append(changedFields, "no_hp")
	}
	if req.Asal != nil {
		asal, requiredErr := trimmedRequired(*req.Asal, "asal", "Asal")
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["asal"] = asal
		changedFields = append(changedFields, "asal")
	}
	if req.Tujuan != nil {
		tujuan, requiredErr := trimmedRequired(*req.Tujuan, "tujuan", "Tujuan")
		if requiredErr != nil {
			return nil, requiredErr
		}
		updates["tujuan"] = tujuan
		changedFields = append(changedFields, "tujuan")
	}
	if req.WargaID.Set {
		if req.WargaID.Value != nil {
			if err := s.validateWargaDituju(ctx, nil, item.AsramaID, *req.WargaID.Value); err != nil {
				return nil, err
			}
			updates["warga_id"] = *req.WargaID.Value
		} else {
			updates["warga_id"] = nil
		}
		changedFields = append(changedFields, "warga_id")
	}
	waktuMasuk := item.WaktuMasuk
	if req.WaktuMasuk.Set {
		if req.WaktuMasuk.Value == nil || strings.TrimSpace(*req.WaktuMasuk.Value) == "" {
			return nil, &ValidationError{Field: "waktu_masuk", Message: "Waktu masuk wajib diisi."}
		}
		parsed, parseErr := parseWaktu(*req.WaktuMasuk.Value, "waktu_masuk", "Waktu masuk")
		if parseErr != nil {
			return nil, parseErr
		}
		waktuMasuk = parsed
		updates["waktu_masuk"] = parsed
		changedFields = append(changedFields, "waktu_masuk")
	}
	waktuKeluar := item.WaktuKeluar
	if req.WaktuKeluar.Set {
		if req.WaktuKeluar.Value == nil || strings.TrimSpace(*req.WaktuKeluar.Value) == "" {
			waktuKeluar = nil
			updates["waktu_keluar"] = nil
		} else {
			parsed, parseErr := parseWaktu(*req.WaktuKeluar.Value, "waktu_keluar", "Waktu keluar")
			if parseErr != nil {
				return nil, parseErr
			}
			waktuKeluar = &parsed
			updates["waktu_keluar"] = parsed
		}
		changedFields = append(changedFields, "waktu_keluar")
	}
	if waktuKeluar != nil && waktuKeluar.Before(waktuMasuk) {
		return nil, &ValidationError{Field: "waktu_keluar", Message: "Waktu keluar tidak boleh sebelum waktu masuk."}
	}
	if req.Catatan != nil {
		updates["catatan"] = strings.TrimSpace(*req.Catatan)
		changedFields = append(changedFields, "catatan")
	}
	if len(updates) > 0 {
		sort.Strings(changedFields)
		updates["updated_at"] = time.Now().UTC()
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := s.repo.Update(ctx, tx, id, updates); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "tamu.update",
				Entitas: auditEntityTamu, EntitasID: &id,
				Detail: map[string]any{"fields": changedFields},
			})
		})
		if err != nil {
			return nil, err
		}
	}
	return s.responseByID(ctx, id)
}

func (s *Service) findWritable(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Tamu, error) {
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

func (s *Service) validateWargaDituju(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) error {
	penghuni, err := s.repo.FindActivePenghuni(ctx, tx, asramaID, userID)
	if err != nil {
		return err
	}
	if penghuni == nil {
		return &ValidationError{Field: "warga_id", Message: "Warga yang dituju tidak ditemukan di asrama aktif."}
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
