package kegiatan

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"askep/backend/internal/storage"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	auditEntityKegiatan = "kegiatan"
	auditEntityAbsensi  = "absensi_kegiatan"
)

var (
	ErrNotFound      = errors.New("kegiatan tidak ditemukan")
	ErrForbidden     = errors.New("aksi kegiatan tidak diizinkan")
	ErrHasAbsensi    = errors.New("kegiatan masih memiliki data absensi")
	ErrCoverNotFound = errors.New("cover kegiatan tidak ditemukan")
	ErrStorage       = errors.New("penyimpanan cover tidak tersedia")
)

type Access interface {
	CheckPermission(ctx context.Context, ac middleware.AsramaContext, menuKode, aksi string) (bool, error)
}

type Service struct {
	db     *gorm.DB
	repo   *Repository
	store  *storage.Store
	access Access
	now    func() time.Time
}

func NewService(db *gorm.DB, store *storage.Store, access Access) *Service {
	return &Service{db: db, repo: NewRepository(db), store: store, access: access, now: time.Now}
}

func (s *Service) MaxUploadBytes() int64 {
	if s.store == nil {
		return 0
	}
	return s.store.MaxBytes()
}

func lokasiJakarta() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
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

func parseTanggal(value string) (time.Time, string, error) {
	trimmed := strings.TrimSpace(value)
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, "", &ValidationError{Field: "tanggal", Message: "Tanggal tidak valid (format YYYY-MM-DD)."}
	}
	return parsed, parsed.Format("2006-01-02"), nil
}

func normalizeJam(value, field string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", &ValidationError{Field: field, Message: "Waktu tidak boleh kosong."}
	}
	for _, layout := range []string{"15:04", "15:04:05"} {
		parsed, err := time.Parse(layout, trimmed)
		if err == nil {
			return parsed.Format("15:04"), nil
		}
	}
	return "", &ValidationError{Field: field, Message: "Waktu tidak valid (format HH:MM)."}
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

func (s *Service) isManager(ctx context.Context, ac middleware.AsramaContext) (bool, error) {
	if ac.IsSuperAdmin {
		return true, nil
	}
	if s.access == nil {
		return false, nil
	}
	allowed, err := s.access.CheckPermission(ctx, ac, "absensi_kegiatan", middleware.AksiManage)
	if err != nil {
		return false, err
	}
	return allowed, nil
}

func canRead(ac middleware.AsramaContext, asramaID uuid.UUID) bool {
	if ac.AllAsrama {
		return ac.IsSuperAdmin
	}
	return ac.AsramaID != nil && *ac.AsramaID == asramaID
}

func (s *Service) List(ctx context.Context, ac middleware.AsramaContext, filter Filter) (ListResponse, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Q = strings.ToLower(strings.TrimSpace(filter.Q))
	if filter.TanggalDari != "" {
		_, normalized, err := parseTanggal(filter.TanggalDari)
		if err != nil {
			return ListResponse{}, err
		}
		filter.TanggalDari = normalized
	}
	if filter.TanggalSampai != "" {
		_, normalized, err := parseTanggal(filter.TanggalSampai)
		if err != nil {
			return ListResponse{}, err
		}
		filter.TanggalSampai = normalized
	}
	if filter.TanggalDari != "" && filter.TanggalSampai != "" && filter.TanggalDari > filter.TanggalSampai {
		return ListResponse{}, &ValidationError{Field: "tanggal_sampai", Message: "Tanggal akhir harus >= tanggal awal."}
	}
	manager, err := s.isManager(ctx, ac)
	if err != nil {
		return ListResponse{}, err
	}
	var asramaID *uuid.UUID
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
	}
	list, total, err := s.repo.List(ctx, asramaID, filter)
	if err != nil {
		return ListResponse{}, err
	}
	response := ListResponse{
		Items: make([]Response, 0, len(list)),
		Meta:  ListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total},
	}
	var own map[uuid.UUID]string
	if !manager {
		ids := make([]uuid.UUID, 0, len(list))
		for i := range list {
			ids = append(ids, list[i].ID)
		}
		own, err = s.repo.ListAbsensiByUser(ctx, ids, ac.UserID)
		if err != nil {
			return ListResponse{}, err
		}
	}
	for i := range list {
		item := toResponse(&list[i])
		if !manager {
			if status, ok := own[list[i].ID]; ok {
				value := status
				item.KehadiranSaya = &value
			}
		}
		response.Items = append(response.Items, item)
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
	manager, err := s.isManager(ctx, ac)
	if err != nil {
		return nil, err
	}
	response := toResponse(item)
	if !manager {
		own, findErr := s.repo.FindAbsensi(ctx, nil, item.ID, ac.UserID)
		if findErr != nil {
			return nil, findErr
		}
		if own != nil {
			status := own.Status
			response.KehadiranSaya = &status
		}
		return &response, nil
	}
	wargaAktif, err := s.repo.ListActiveWarga(ctx, item.AsramaID)
	if err != nil {
		return nil, err
	}
	absensiList, err := s.repo.ListAbsensiByKegiatan(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	absensiByUser := make(map[uuid.UUID]AbsensiKegiatan, len(absensiList))
	for i := range absensiList {
		absensiByUser[absensiList[i].UserID] = absensiList[i]
	}
	rekap := RekapResponse{TotalWarga: len(wargaAktif), BelumDitandai: make([]WargaOption, 0)}
	wargaItems := make([]AbsensiWargaItem, 0, len(wargaAktif))
	for i := range wargaAktif {
		penghuni := wargaAktif[i]
		option := WargaOption{UserID: penghuni.UserID}
		if penghuni.User != nil {
			option.Nama = penghuni.User.Nama
			option.Email = penghuni.User.Email
		}
		if penghuni.Kamar != nil {
			option.KamarKode = penghuni.Kamar.Kode
		}
		itemWarga := AbsensiWargaItem{UserID: option.UserID, Nama: option.Nama, Email: option.Email, KamarKode: option.KamarKode}
		if absensi, ok := absensiByUser[penghuni.UserID]; ok {
			status := absensi.Status
			itemWarga.Status = &status
			catat := absensi.DicatatAt
			itemWarga.DicatatAt = &catat
			switch status {
			case StatusHadir:
				rekap.Hadir++
			case StatusIzin:
				rekap.Izin++
			case StatusSakit:
				rekap.Sakit++
			case StatusAlpa:
				rekap.Alpa++
			}
		} else {
			rekap.BelumDitandai = append(rekap.BelumDitandai, option)
		}
		wargaItems = append(wargaItems, itemWarga)
	}
	rekap.JumlahBelumDitandai = len(rekap.BelumDitandai)
	absensiResponses := make([]AbsensiResponse, 0, len(absensiList))
	for i := range absensiList {
		absensiResponses = append(absensiResponses, toAbsensiResponse(&absensiList[i]))
	}
	response.Rekap = &rekap
	response.Warga = wargaItems
	response.Absensi = absensiResponses
	return &response, nil
}

func (s *Service) Create(ctx context.Context, ac middleware.AsramaContext, req CreateRequest) (*Response, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	asramaID := *ac.AsramaID
	nama := strings.TrimSpace(req.Nama)
	if nama == "" {
		return nil, &ValidationError{Field: "nama", Message: "Nama kegiatan wajib diisi."}
	}
	tanggal, tanggalText, err := parseTanggal(req.Tanggal)
	if err != nil {
		return nil, err
	}
	mulai, err := normalizeJam(req.WaktuMulai, "waktu_mulai")
	if err != nil {
		return nil, err
	}
	var selesai *string
	if req.WaktuSelesai != nil && strings.TrimSpace(*req.WaktuSelesai) != "" {
		value, jamErr := normalizeJam(*req.WaktuSelesai, "waktu_selesai")
		if jamErr != nil {
			return nil, jamErr
		}
		if value < mulai {
			return nil, &ValidationError{Field: "waktu_selesai", Message: "Waktu selesai harus >= waktu mulai."}
		}
		selesai = &value
	}
	tampil := false
	if req.TampilDiPublik != nil {
		tampil = *req.TampilDiPublik
	}
	now := s.now().UTC()
	item := Kegiatan{
		ID: uuid.New(), AsramaID: asramaID, Nama: nama, Deskripsi: strings.TrimSpace(req.Deskripsi),
		Tanggal: tanggal, WaktuMulai: mulai, WaktuSelesai: selesai,
		Lokasi: normalizeOptionalText(req.Lokasi), TampilDiPublik: tampil,
		CreatedBy: ac.UserID, CreatedAt: now, UpdatedAt: now,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Create(ctx, tx, &item); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "kegiatan.create",
			Entitas: auditEntityKegiatan, EntitasID: &item.ID,
			Detail: map[string]any{"nama": nama, "tanggal": tanggalText, "tampil_di_publik": tampil},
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
	changed := make([]string, 0)
	if req.Nama != nil {
		nama := strings.TrimSpace(*req.Nama)
		if nama == "" {
			return nil, &ValidationError{Field: "nama", Message: "Nama kegiatan wajib diisi."}
		}
		updates["nama"] = nama
		changed = append(changed, "nama")
	}
	if req.Deskripsi != nil {
		updates["deskripsi"] = strings.TrimSpace(*req.Deskripsi)
		changed = append(changed, "deskripsi")
	}
	if req.Tanggal != nil {
		tanggal, _, parseErr := parseTanggal(*req.Tanggal)
		if parseErr != nil {
			return nil, parseErr
		}
		updates["tanggal"] = tanggal
		changed = append(changed, "tanggal")
	}
	effectiveMulai := formatJam(item.WaktuMulai)
	if req.WaktuMulai != nil {
		mulai, jamErr := normalizeJam(*req.WaktuMulai, "waktu_mulai")
		if jamErr != nil {
			return nil, jamErr
		}
		effectiveMulai = mulai
		updates["waktu_mulai"] = mulai
		changed = append(changed, "waktu_mulai")
	}
	effectiveSelesai := ""
	if item.WaktuSelesai != nil {
		effectiveSelesai = formatJam(*item.WaktuSelesai)
	}
	selesaiChanged := false
	if req.WaktuSelesai != nil {
		trimmed := strings.TrimSpace(*req.WaktuSelesai)
		if trimmed == "" {
			updates["waktu_selesai"] = nil
			effectiveSelesai = ""
		} else {
			value, jamErr := normalizeJam(trimmed, "waktu_selesai")
			if jamErr != nil {
				return nil, jamErr
			}
			updates["waktu_selesai"] = value
			effectiveSelesai = value
		}
		selesaiChanged = true
		changed = append(changed, "waktu_selesai")
	}
	if (req.WaktuMulai != nil || selesaiChanged) && effectiveSelesai != "" && effectiveSelesai < effectiveMulai {
		return nil, &ValidationError{Field: "waktu_selesai", Message: "Waktu selesai harus >= waktu mulai."}
	}
	if req.Lokasi != nil {
		updates["lokasi"] = normalizeOptionalText(req.Lokasi)
		changed = append(changed, "lokasi")
	}
	publicChanged := false
	if req.TampilDiPublik != nil {
		if *req.TampilDiPublik != item.TampilDiPublik {
			publicChanged = true
		}
		updates["tampil_di_publik"] = *req.TampilDiPublik
		changed = append(changed, "tampil_di_publik")
	}
	if len(updates) > 0 {
		updates["updated_at"] = s.now().UTC()
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := s.repo.Update(ctx, tx, id, updates); err != nil {
				return err
			}
			detail := map[string]any{"fields": changed, "tampil_di_publik": item.TampilDiPublik}
			if req.TampilDiPublik != nil {
				detail["tampil_di_publik"] = *req.TampilDiPublik
			}
			if publicChanged {
				detail["previous_tampil_di_publik"] = item.TampilDiPublik
			}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "kegiatan.update",
				Entitas: auditEntityKegiatan, EntitasID: &id, Detail: detail,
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
		count, countErr := s.repo.CountAbsensi(ctx, tx, id)
		if countErr != nil {
			return countErr
		}
		if count > 0 {
			return ErrHasAbsensi
		}
		if err := s.repo.Delete(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "kegiatan.delete",
			Entitas: auditEntityKegiatan, EntitasID: &id,
			Detail: map[string]any{"nama": item.Nama, "tampil_di_publik": item.TampilDiPublik},
		})
	})
	if err != nil {
		return nil, err
	}
	if item.CoverPath != nil && s.store != nil {
		_ = s.store.Remove(*item.CoverPath)
	}
	return &DeleteResponse{ID: id, Deleted: true}, nil
}

func (s *Service) UploadCover(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, data []byte) (*Response, error) {
	if s.store == nil {
		return nil, ErrStorage
	}
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	prefix := "kegiatan/" + item.AsramaID.String() + "/" + item.ID.String()
	relPath, _, _, err := s.store.Save(prefix, data)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	var oldPath *string
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, findErr := s.repo.FindByID(ctx, tx, id, true)
		if findErr != nil {
			return findErr
		}
		if locked == nil {
			return ErrNotFound
		}
		oldPath = locked.CoverPath
		if updateErr := s.repo.Update(ctx, tx, id, map[string]any{"cover_path": relPath, "updated_at": now}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "kegiatan.update",
			Entitas: auditEntityKegiatan, EntitasID: &id,
			Detail: map[string]any{"fields": []string{"cover"}, "cover_changed": true, "tampil_di_publik": locked.TampilDiPublik},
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

func (s *Service) DeleteCover(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Response, error) {
	item, err := s.findWritable(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if item.CoverPath == nil {
		return nil, ErrCoverNotFound
	}
	oldPath := *item.CoverPath
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if updateErr := s.repo.Update(ctx, tx, id, map[string]any{"cover_path": nil, "updated_at": s.now().UTC()}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "kegiatan.update",
			Entitas: auditEntityKegiatan, EntitasID: &id,
			Detail: map[string]any{"fields": []string{"cover"}, "cover_changed": true, "tampil_di_publik": item.TampilDiPublik},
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

func (s *Service) DownloadCover(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (string, string, error) {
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
	if item.CoverPath == nil {
		return "", "", ErrCoverNotFound
	}
	return s.coverFilePath(*item.CoverPath)
}

func (s *Service) PublicCover(ctx context.Context, id uuid.UUID) (string, string, error) {
	if s.store == nil {
		return "", "", ErrStorage
	}
	today := s.now().In(lokasiJakarta()).Format("2006-01-02")
	item, err := s.repo.FindPublicByID(ctx, id, today)
	if err != nil {
		return "", "", err
	}
	if item == nil || item.CoverPath == nil {
		return "", "", ErrNotFound
	}
	return s.coverFilePath(*item.CoverPath)
}

func (s *Service) coverFilePath(relPath string) (string, string, error) {
	absPath, err := s.store.Path(relPath)
	if err != nil {
		return "", "", err
	}
	if _, statErr := os.Stat(absPath); statErr != nil {
		if errors.Is(statErr, os.ErrNotExist) {
			return "", "", ErrCoverNotFound
		}
		return "", "", fmt.Errorf("memeriksa cover kegiatan: %w", statErr)
	}
	parts := strings.Split(relPath, "/")
	name := parts[len(parts)-1]
	return absPath, name, nil
}

func (s *Service) UpsertAbsensi(ctx context.Context, ac middleware.AsramaContext, kegiatanID, userID uuid.UUID, status string) (*AbsensiResponse, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	if !IsValidStatusAbsensi(status) {
		return nil, &ValidationError{Field: "status", Message: "Status kehadiran tidak valid."}
	}
	kegiatanItem, err := s.repo.FindByID(ctx, nil, kegiatanID, false)
	if err != nil {
		return nil, err
	}
	if kegiatanItem == nil {
		return nil, ErrNotFound
	}
	if kegiatanItem.AsramaID != *ac.AsramaID {
		return nil, ErrForbidden
	}
	penghuni, err := s.repo.FindActivePenghuni(ctx, nil, kegiatanItem.AsramaID, userID)
	if err != nil {
		return nil, err
	}
	if penghuni == nil {
		return nil, &ValidationError{Field: "user_id", Message: "Pengguna bukan warga aktif asrama ini."}
	}
	now := s.now().UTC()
	item := AbsensiKegiatan{
		ID: uuid.New(), KegiatanID: kegiatanItem.ID, UserID: userID,
		Status: status, DicatatOleh: ac.UserID, DicatatAt: now, UpdatedAt: now,
	}
	var savedID uuid.UUID
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		lockedKegiatan, findErr := s.repo.FindByID(ctx, tx, kegiatanID, true)
		if findErr != nil {
			return findErr
		}
		if lockedKegiatan == nil {
			return ErrNotFound
		}
		if lockedKegiatan.AsramaID != *ac.AsramaID {
			return ErrForbidden
		}
		if upsertErr := s.repo.UpsertAbsensi(ctx, tx, &item); upsertErr != nil {
			return upsertErr
		}
		saved, findAbsensiErr := s.repo.FindAbsensi(ctx, tx, kegiatanID, userID)
		if findAbsensiErr != nil {
			return findAbsensiErr
		}
		if saved == nil {
			return ErrNotFound
		}
		savedID = saved.ID
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &lockedKegiatan.AsramaID, UserID: &ac.UserID, Aksi: "absensi.upsert",
			Entitas: auditEntityAbsensi, EntitasID: &savedID,
			Detail: map[string]any{"kegiatan_id": kegiatanID, "status": status},
		})
	})
	if err != nil {
		return nil, err
	}
	saved, err := s.repo.FindAbsensiByID(ctx, savedID)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, ErrNotFound
	}
	response := toAbsensiResponse(saved)
	return &response, nil
}

func (s *Service) ListPublic(ctx context.Context, filter PublicFilter) (PublicListResponse, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	today := s.now().In(lokasiJakarta()).Format("2006-01-02")
	list, total, err := s.repo.ListPublic(ctx, today, filter)
	if err != nil {
		return PublicListResponse{}, err
	}
	response := PublicListResponse{
		Items: make([]PublicResponse, 0, len(list)),
		Meta:  ListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toPublicResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) findWritable(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Kegiatan, error) {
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
