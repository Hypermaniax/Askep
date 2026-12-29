package peminjaman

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
	auditEntityArea       = "area"
	auditEntityPeminjaman = "peminjaman_area"
	menuKode              = "peminjaman_area"
	maxNamaArea           = 120
	maxJenisArea          = 40
	maxCatatan            = 5000
	maxPeminjamNama       = 120
	maxKeperluan          = 5000
)

var (
	ErrAreaNotFound       = errors.New("area tidak ditemukan")
	ErrPeminjamanNotFound = errors.New("peminjaman area tidak ditemukan")
	ErrForbidden          = errors.New("aksi peminjaman area tidak diizinkan")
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

func trimmedText(value string, field, label string, maxLength int) (string, error) {
	trimmed := strings.TrimSpace(value)
	if utf8.RuneCountInString(trimmed) > maxLength {
		return "", &ValidationError{Field: field, Message: label + " terlalu panjang."}
	}
	return trimmed, nil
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

func parseJam(value, field string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", &ValidationError{Field: field, Message: "Waktu wajib diisi."}
	}
	for _, layout := range []string{"15:04", "15:04:05"} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return parsed.Format("15:04"), nil
		}
	}
	return "", &ValidationError{Field: field, Message: "Waktu tidak valid (format HH:MM)."}
}

func validateJamRange(mulai, selesai string) error {
	if selesai <= mulai {
		return &ValidationError{Field: "jam_selesai", Message: "Jam selesai harus setelah jam mulai."}
	}
	return nil
}

func parseStatus(raw *string, defaultStatus string) (string, error) {
	if raw == nil {
		return defaultStatus, nil
	}
	status := strings.ToLower(strings.TrimSpace(*raw))
	if !IsValidStatus(status) {
		return "", &ValidationError{Field: "status", Message: "Status peminjaman tidak valid."}
	}
	return status, nil
}

func requiredUUIDField(value OptionalUUID, field, label string) (uuid.UUID, error) {
	if value.Invalid {
		return uuid.Nil, &ValidationError{Field: field, Message: label + " tidak valid."}
	}
	if !value.Set || value.Value == nil {
		return uuid.Nil, &ValidationError{Field: field, Message: label + " wajib dipilih."}
	}
	return *value.Value, nil
}

func optionalUUIDField(value OptionalUUID, field, label string) (*uuid.UUID, error) {
	if value.Invalid {
		return nil, &ValidationError{Field: field, Message: label + " tidak valid."}
	}
	return value.Value, nil
}

func (s *Service) isManager(ctx context.Context, ac middleware.AsramaContext) (bool, error) {
	if ac.IsSuperAdmin {
		return true, nil
	}
	if s.checker == nil {
		return false, nil
	}
	return s.checker.CheckPermission(ctx, ac, menuKode, middleware.AksiManage)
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

func canRead(ac middleware.AsramaContext, asramaID uuid.UUID) bool {
	if ac.AllAsrama {
		return ac.IsSuperAdmin
	}
	return ac.AsramaID != nil && *ac.AsramaID == asramaID
}

func readScope(ac middleware.AsramaContext) (*uuid.UUID, error) {
	if ac.AllAsrama {
		if !ac.IsSuperAdmin {
			return nil, ErrForbidden
		}
		return nil, nil
	}
	if ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	return ac.AsramaID, nil
}

func normalizeAreaFilter(filter AreaFilter) AreaFilter {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Jenis = strings.ToLower(strings.TrimSpace(filter.Jenis))
	return filter
}

type normalizedAreaCreate struct {
	nama      string
	jenis     string
	kapasitas *int
	catatan   string
	isActive  bool
}

func normalizeCreateAreaRequest(req CreateAreaRequest) (normalizedAreaCreate, error) {
	nama, err := trimmedRequired(req.Nama, "nama", "Nama area", maxNamaArea)
	if err != nil {
		return normalizedAreaCreate{}, err
	}
	jenis, err := trimmedRequired(req.Jenis, "jenis", "Jenis area", maxJenisArea)
	if err != nil {
		return normalizedAreaCreate{}, err
	}
	if req.Kapasitas.Invalid {
		return normalizedAreaCreate{}, &ValidationError{Field: "kapasitas", Message: "Kapasitas tidak valid."}
	}
	if req.Kapasitas.Value != nil && *req.Kapasitas.Value < 1 {
		return normalizedAreaCreate{}, &ValidationError{Field: "kapasitas", Message: "Kapasitas minimal 1."}
	}
	catatan, err := trimmedText(req.Catatan, "catatan", "Catatan", maxCatatan)
	if err != nil {
		return normalizedAreaCreate{}, err
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	return normalizedAreaCreate{
		nama: nama, jenis: jenis, kapasitas: req.Kapasitas.Value, catatan: catatan, isActive: isActive,
	}, nil
}

type areaUpdatePlan struct {
	updates map[string]any
	fields  []string
}

func equalIntPtr(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func buildAreaUpdatePlan(item *Area, req UpdateAreaRequest) (areaUpdatePlan, error) {
	plan := areaUpdatePlan{updates: map[string]any{}}
	if req.Nama != nil {
		nama, err := trimmedRequired(*req.Nama, "nama", "Nama area", maxNamaArea)
		if err != nil {
			return areaUpdatePlan{}, err
		}
		if nama != item.Nama {
			plan.updates["nama"] = nama
			plan.fields = append(plan.fields, "nama")
		}
	}
	if req.Jenis != nil {
		jenis, err := trimmedRequired(*req.Jenis, "jenis", "Jenis area", maxJenisArea)
		if err != nil {
			return areaUpdatePlan{}, err
		}
		if jenis != item.Jenis {
			plan.updates["jenis"] = jenis
			plan.fields = append(plan.fields, "jenis")
		}
	}
	if req.Kapasitas.Set || req.Kapasitas.Invalid {
		if req.Kapasitas.Invalid {
			return areaUpdatePlan{}, &ValidationError{Field: "kapasitas", Message: "Kapasitas tidak valid."}
		}
		if req.Kapasitas.Value != nil && *req.Kapasitas.Value < 1 {
			return areaUpdatePlan{}, &ValidationError{Field: "kapasitas", Message: "Kapasitas minimal 1."}
		}
		if !equalIntPtr(req.Kapasitas.Value, item.Kapasitas) {
			if req.Kapasitas.Value == nil {
				plan.updates["kapasitas"] = nil
			} else {
				plan.updates["kapasitas"] = *req.Kapasitas.Value
			}
			plan.fields = append(plan.fields, "kapasitas")
		}
	}
	if req.Catatan != nil {
		catatan, err := trimmedText(*req.Catatan, "catatan", "Catatan", maxCatatan)
		if err != nil {
			return areaUpdatePlan{}, err
		}
		if catatan != item.Catatan {
			plan.updates["catatan"] = catatan
			plan.fields = append(plan.fields, "catatan")
		}
	}
	if req.IsActive != nil && *req.IsActive != item.IsActive {
		plan.updates["is_active"] = *req.IsActive
		plan.fields = append(plan.fields, "is_active")
	}
	sort.Strings(plan.fields)
	return plan, nil
}

func (s *Service) ListAreas(ctx context.Context, ac middleware.AsramaContext, filter AreaFilter) (AreaListResponse, error) {
	filter = normalizeAreaFilter(filter)
	asramaID, err := readScope(ac)
	if err != nil {
		return AreaListResponse{}, err
	}
	list, total, err := s.repo.ListAreas(ctx, asramaID, filter)
	if err != nil {
		return AreaListResponse{}, err
	}
	response := AreaListResponse{
		Items: make([]AreaResponse, 0, len(list)),
		Meta:  ListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toAreaResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) GetArea(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*AreaResponse, error) {
	item, err := s.repo.FindAreaByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrAreaNotFound
	}
	if !canRead(ac, item.AsramaID) {
		return nil, ErrForbidden
	}
	response := toAreaResponse(item)
	return &response, nil
}

func (s *Service) CreateArea(ctx context.Context, ac middleware.AsramaContext, req CreateAreaRequest) (*AreaResponse, error) {
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	normalized, err := normalizeCreateAreaRequest(req)
	if err != nil {
		return nil, err
	}
	asramaID := *ac.AsramaID
	now := time.Now().UTC()
	item := Area{
		ID: uuid.New(), AsramaID: asramaID, Nama: normalized.nama, Jenis: normalized.jenis,
		Kapasitas: normalized.kapasitas, Catatan: normalized.catatan, IsActive: normalized.isActive,
		CreatedAt: now, UpdatedAt: now,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.CreateArea(ctx, tx, &item); err != nil {
			return err
		}
		if !normalized.isActive {
			if err := s.repo.UpdateArea(ctx, tx, item.ID, map[string]any{"is_active": false}); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "area.create",
			Entitas: auditEntityArea, EntitasID: &item.ID,
			Detail: map[string]any{"is_active": normalized.isActive, "has_kapasitas": item.Kapasitas != nil},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.areaResponseByID(ctx, item.ID)
}

func (s *Service) UpdateArea(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req UpdateAreaRequest) (*AreaResponse, error) {
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	item, err := s.findWritableArea(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	plan, err := buildAreaUpdatePlan(item, req)
	if err != nil {
		return nil, err
	}
	if len(plan.updates) == 0 {
		return s.areaResponseByID(ctx, id)
	}
	plan.updates["updated_at"] = time.Now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.UpdateArea(ctx, tx, id, plan.updates); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "area.update",
			Entitas: auditEntityArea, EntitasID: &id,
			Detail: map[string]any{"fields": plan.fields},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.areaResponseByID(ctx, id)
}

func (s *Service) DeleteArea(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*AreaResponse, error) {
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	item, err := s.findWritableArea(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	deactivated := false
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		history, countErr := s.repo.CountPeminjamanByArea(ctx, tx, id)
		if countErr != nil {
			return countErr
		}
		if history > 0 {
			deactivated = true
			if err := s.repo.UpdateArea(ctx, tx, id, map[string]any{"is_active": false, "updated_at": time.Now().UTC()}); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Event{
				AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "area.deactivate",
				Entitas: auditEntityArea, EntitasID: &id, Detail: map[string]any{"is_active": false},
			})
		}
		if err := s.repo.DeleteArea(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "area.delete",
			Entitas: auditEntityArea, EntitasID: &id,
		})
	})
	if err != nil {
		return nil, err
	}
	if deactivated {
		item.IsActive = false
	}
	response := toAreaResponse(item)
	return &response, nil
}

func (s *Service) findWritableArea(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*Area, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	item, err := s.repo.FindAreaByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrAreaNotFound
	}
	if item.AsramaID != *ac.AsramaID {
		return nil, ErrForbidden
	}
	return item, nil
}

func (s *Service) areaResponseByID(ctx context.Context, id uuid.UUID) (*AreaResponse, error) {
	item, err := s.repo.FindAreaByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrAreaNotFound
	}
	response := toAreaResponse(item)
	return &response, nil
}

type normalizedPeminjamanCreate struct {
	areaID       uuid.UUID
	tanggal      time.Time
	tanggalText  string
	jamMulai     string
	jamSelesai   string
	peminjamNama string
	wargaID      *uuid.UUID
	keperluan    string
	status       string
	catatan      string
}

func normalizeCreatePeminjaman(req CreatePeminjamanRequest) (normalizedPeminjamanCreate, error) {
	areaID, err := requiredUUIDField(req.AreaID, "area_id", "Area")
	if err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	tanggal, tanggalText, err := parseTanggal(req.Tanggal, "tanggal")
	if err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	jamMulai, err := parseJam(req.JamMulai, "jam_mulai")
	if err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	jamSelesai, err := parseJam(req.JamSelesai, "jam_selesai")
	if err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	if err := validateJamRange(jamMulai, jamSelesai); err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	peminjamNama, err := trimmedRequired(req.PeminjamNama, "peminjam_nama", "Nama peminjam", maxPeminjamNama)
	if err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	wargaID, err := optionalUUIDField(req.WargaID, "warga_id", "Warga")
	if err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	keperluan, err := trimmedRequired(req.Keperluan, "keperluan", "Keperluan", maxKeperluan)
	if err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	status, err := parseStatus(req.Status, StatusDijadwalkan)
	if err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	catatan, err := trimmedText(req.Catatan, "catatan", "Catatan", maxCatatan)
	if err != nil {
		return normalizedPeminjamanCreate{}, err
	}
	return normalizedPeminjamanCreate{
		areaID: areaID, tanggal: tanggal, tanggalText: tanggalText, jamMulai: jamMulai, jamSelesai: jamSelesai,
		peminjamNama: peminjamNama, wargaID: wargaID, keperluan: keperluan, status: status, catatan: catatan,
	}, nil
}

type peminjamanUpdatePlan struct {
	updates         map[string]any
	fields          []string
	areaID          uuid.UUID
	areaChanged     bool
	wargaID         *uuid.UUID
	wargaChanged    bool
	tanggalText     string
	jamMulai        string
	jamSelesai      string
	status          string
	scheduleChanged bool
}

func buildPeminjamanUpdatePlan(item *PeminjamanArea, req UpdatePeminjamanRequest) (peminjamanUpdatePlan, error) {
	plan := peminjamanUpdatePlan{
		updates: map[string]any{}, areaID: item.AreaID, wargaID: item.WargaID,
		tanggalText: item.Tanggal.Format("2006-01-02"), jamMulai: formatJam(item.JamMulai),
		jamSelesai: formatJam(item.JamSelesai), status: item.Status,
	}
	if req.AreaID.Set || req.AreaID.Invalid {
		if req.AreaID.Invalid {
			return peminjamanUpdatePlan{}, &ValidationError{Field: "area_id", Message: "Area tidak valid."}
		}
		if req.AreaID.Value == nil {
			return peminjamanUpdatePlan{}, &ValidationError{Field: "area_id", Message: "Area wajib dipilih."}
		}
		if *req.AreaID.Value != item.AreaID {
			plan.areaID = *req.AreaID.Value
			plan.areaChanged = true
			plan.scheduleChanged = true
			plan.updates["area_id"] = plan.areaID
			plan.fields = append(plan.fields, "area_id")
		}
	}
	if req.Tanggal != nil {
		parsed, text, err := parseTanggal(*req.Tanggal, "tanggal")
		if err != nil {
			return peminjamanUpdatePlan{}, err
		}
		if text != plan.tanggalText {
			plan.tanggalText = text
			plan.scheduleChanged = true
			plan.updates["tanggal"] = parsed
			plan.fields = append(plan.fields, "tanggal")
		}
	}
	if req.JamMulai != nil {
		jam, err := parseJam(*req.JamMulai, "jam_mulai")
		if err != nil {
			return peminjamanUpdatePlan{}, err
		}
		if jam != plan.jamMulai {
			plan.jamMulai = jam
			plan.scheduleChanged = true
			plan.updates["jam_mulai"] = jam
			plan.fields = append(plan.fields, "jam_mulai")
		}
	}
	if req.JamSelesai != nil {
		jam, err := parseJam(*req.JamSelesai, "jam_selesai")
		if err != nil {
			return peminjamanUpdatePlan{}, err
		}
		if jam != plan.jamSelesai {
			plan.jamSelesai = jam
			plan.scheduleChanged = true
			plan.updates["jam_selesai"] = jam
			plan.fields = append(plan.fields, "jam_selesai")
		}
	}
	if err := validateJamRange(plan.jamMulai, plan.jamSelesai); err != nil {
		return peminjamanUpdatePlan{}, err
	}
	if req.PeminjamNama != nil {
		nama, err := trimmedRequired(*req.PeminjamNama, "peminjam_nama", "Nama peminjam", maxPeminjamNama)
		if err != nil {
			return peminjamanUpdatePlan{}, err
		}
		if nama != item.PeminjamNama {
			plan.updates["peminjam_nama"] = nama
			plan.fields = append(plan.fields, "peminjam_nama")
		}
	}
	if req.WargaID.Set || req.WargaID.Invalid {
		if req.WargaID.Invalid {
			return peminjamanUpdatePlan{}, &ValidationError{Field: "warga_id", Message: "Warga tidak valid."}
		}
		if req.WargaID.Value == nil {
			if item.WargaID != nil {
				plan.wargaID = nil
				plan.wargaChanged = true
				plan.updates["warga_id"] = nil
				plan.fields = append(plan.fields, "warga_id")
			}
		} else if item.WargaID == nil || *item.WargaID != *req.WargaID.Value {
			plan.wargaID = req.WargaID.Value
			plan.wargaChanged = true
			plan.updates["warga_id"] = *req.WargaID.Value
			plan.fields = append(plan.fields, "warga_id")
		}
	}
	if req.Keperluan != nil {
		keperluan, err := trimmedRequired(*req.Keperluan, "keperluan", "Keperluan", maxKeperluan)
		if err != nil {
			return peminjamanUpdatePlan{}, err
		}
		if keperluan != item.Keperluan {
			plan.updates["keperluan"] = keperluan
			plan.fields = append(plan.fields, "keperluan")
		}
	}
	if req.Status != nil {
		status, err := parseStatus(req.Status, "")
		if err != nil {
			return peminjamanUpdatePlan{}, err
		}
		if status != item.Status {
			plan.status = status
			plan.scheduleChanged = true
			plan.updates["status"] = status
			plan.fields = append(plan.fields, "status")
		}
	}
	if req.Catatan != nil {
		catatan, err := trimmedText(*req.Catatan, "catatan", "Catatan", maxCatatan)
		if err != nil {
			return peminjamanUpdatePlan{}, err
		}
		if catatan != item.Catatan {
			plan.updates["catatan"] = catatan
			plan.fields = append(plan.fields, "catatan")
		}
	}
	sort.Strings(plan.fields)
	return plan, nil
}

func normalizePeminjamanFilter(filter PeminjamanFilter) (PeminjamanFilter, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	filter.Q = strings.ToLower(strings.TrimSpace(filter.Q))
	filter.Status = strings.ToLower(strings.TrimSpace(filter.Status))
	if filter.Status != "" && !IsValidStatus(filter.Status) {
		return PeminjamanFilter{}, &ValidationError{Field: "status", Message: "Status peminjaman tidak valid."}
	}
	if strings.TrimSpace(filter.Tanggal) != "" {
		_, text, err := parseTanggal(filter.Tanggal, "tanggal")
		if err != nil {
			return PeminjamanFilter{}, err
		}
		filter.Tanggal = text
	} else {
		filter.Tanggal = ""
	}
	if strings.TrimSpace(filter.TanggalDari) != "" {
		_, text, err := parseTanggal(filter.TanggalDari, "tanggal_dari")
		if err != nil {
			return PeminjamanFilter{}, err
		}
		filter.TanggalDari = text
	} else {
		filter.TanggalDari = ""
	}
	if strings.TrimSpace(filter.TanggalSampai) != "" {
		_, text, err := parseTanggal(filter.TanggalSampai, "tanggal_sampai")
		if err != nil {
			return PeminjamanFilter{}, err
		}
		filter.TanggalSampai = text
	} else {
		filter.TanggalSampai = ""
	}
	if filter.TanggalDari != "" && filter.TanggalSampai != "" && filter.TanggalDari > filter.TanggalSampai {
		return PeminjamanFilter{}, &ValidationError{Field: "tanggal_sampai", Message: "Tanggal akhir harus >= tanggal awal."}
	}
	return filter, nil
}

func (s *Service) validateArea(ctx context.Context, tx *gorm.DB, asramaID, areaID uuid.UUID) (*Area, error) {
	area, err := s.repo.FindAreaByID(ctx, tx, areaID, false)
	if err != nil {
		return nil, err
	}
	if area == nil || area.AsramaID != asramaID {
		return nil, &ValidationError{Field: "area_id", Message: "Area tidak ditemukan di asrama aktif."}
	}
	if !area.IsActive {
		return nil, &ValidationError{Field: "area_id", Message: "Area nonaktif."}
	}
	return area, nil
}

func (s *Service) validateWarga(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) error {
	penghuni, err := s.repo.FindActivePenghuni(ctx, tx, asramaID, userID)
	if err != nil {
		return err
	}
	if penghuni == nil || penghuni.User == nil || !penghuni.User.IsActive {
		return &ValidationError{Field: "warga_id", Message: "Warga tidak ditemukan atau tidak aktif di asrama aktif."}
	}
	return nil
}

func (s *Service) findBentrok(ctx context.Context, asramaID, areaID uuid.UUID, tanggal, jamMulai, jamSelesai string, excludeID *uuid.UUID) ([]BentrokResponse, error) {
	list, err := s.repo.ListBentrok(ctx, nil, asramaID, areaID, tanggal, jamMulai, jamSelesai, excludeID)
	if err != nil {
		return nil, err
	}
	return toBentrokResponses(list), nil
}

func (s *Service) ListPeminjaman(ctx context.Context, ac middleware.AsramaContext, filter PeminjamanFilter) (PeminjamanListResponse, error) {
	normalized, err := normalizePeminjamanFilter(filter)
	if err != nil {
		return PeminjamanListResponse{}, err
	}
	asramaID, err := readScope(ac)
	if err != nil {
		return PeminjamanListResponse{}, err
	}
	list, total, err := s.repo.ListPeminjaman(ctx, asramaID, normalized)
	if err != nil {
		return PeminjamanListResponse{}, err
	}
	response := PeminjamanListResponse{
		Items: make([]PeminjamanResponse, 0, len(list)),
		Meta:  ListMeta{Page: normalized.Page, PerPage: normalized.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toPeminjamanResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) GetPeminjaman(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*PeminjamanResponse, error) {
	item, err := s.repo.FindPeminjamanByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrPeminjamanNotFound
	}
	if !canRead(ac, item.AsramaID) {
		return nil, ErrForbidden
	}
	response := toPeminjamanResponse(item)
	return &response, nil
}

func (s *Service) CreatePeminjaman(ctx context.Context, ac middleware.AsramaContext, req CreatePeminjamanRequest, confirm bool) (*PeminjamanMutationResponse, error) {
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	normalized, err := normalizeCreatePeminjaman(req)
	if err != nil {
		return nil, err
	}
	asramaID := *ac.AsramaID
	if _, err := s.validateArea(ctx, nil, asramaID, normalized.areaID); err != nil {
		return nil, err
	}
	if normalized.wargaID != nil {
		if err := s.validateWarga(ctx, nil, asramaID, *normalized.wargaID); err != nil {
			return nil, err
		}
	}
	conflicts := make([]BentrokResponse, 0)
	if normalized.status == StatusDijadwalkan {
		conflicts, err = s.findBentrok(ctx, asramaID, normalized.areaID, normalized.tanggalText, normalized.jamMulai, normalized.jamSelesai, nil)
		if err != nil {
			return nil, err
		}
	}
	if len(conflicts) > 0 && !confirm {
		return &PeminjamanMutationResponse{Bentrok: conflicts, ButuhKonfirmasi: true}, nil
	}
	now := time.Now().UTC()
	item := PeminjamanArea{
		ID: uuid.New(), AsramaID: asramaID, AreaID: normalized.areaID, Tanggal: normalized.tanggal,
		JamMulai: normalized.jamMulai, JamSelesai: normalized.jamSelesai,
		PeminjamNama: normalized.peminjamNama, WargaID: normalized.wargaID,
		Keperluan: normalized.keperluan, Status: normalized.status, Catatan: normalized.catatan,
		CreatedBy: ac.UserID, CreatedAt: now, UpdatedAt: now,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.CreatePeminjaman(ctx, tx, &item); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &ac.UserID, Aksi: "peminjaman.create",
			Entitas: auditEntityPeminjaman, EntitasID: &item.ID,
			Detail: map[string]any{
				"tanggal": normalized.tanggalText, "jam_mulai": normalized.jamMulai,
				"jam_selesai": normalized.jamSelesai, "status": normalized.status,
				"has_warga": normalized.wargaID != nil, "jumlah_bentrok": len(conflicts),
			},
		})
	})
	if err != nil {
		return nil, err
	}
	saved, err := s.peminjamanResponseByID(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	return &PeminjamanMutationResponse{PeminjamanResponse: saved, Bentrok: conflicts, ButuhKonfirmasi: false}, nil
}

func (s *Service) UpdatePeminjaman(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, req UpdatePeminjamanRequest, confirm bool) (*PeminjamanMutationResponse, error) {
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	item, err := s.findWritablePeminjaman(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	plan, err := buildPeminjamanUpdatePlan(item, req)
	if err != nil {
		return nil, err
	}
	if plan.areaChanged {
		if _, err := s.validateArea(ctx, nil, item.AsramaID, plan.areaID); err != nil {
			return nil, err
		}
	}
	if plan.wargaChanged && plan.wargaID != nil {
		if err := s.validateWarga(ctx, nil, item.AsramaID, *plan.wargaID); err != nil {
			return nil, err
		}
	}
	if len(plan.updates) == 0 {
		saved, err := s.peminjamanResponseByID(ctx, id)
		if err != nil {
			return nil, err
		}
		return &PeminjamanMutationResponse{PeminjamanResponse: saved, Bentrok: make([]BentrokResponse, 0), ButuhKonfirmasi: false}, nil
	}
	conflicts := make([]BentrokResponse, 0)
	if plan.status == StatusDijadwalkan && plan.scheduleChanged {
		conflicts, err = s.findBentrok(ctx, item.AsramaID, plan.areaID, plan.tanggalText, plan.jamMulai, plan.jamSelesai, &item.ID)
		if err != nil {
			return nil, err
		}
	}
	if len(conflicts) > 0 && !confirm {
		return &PeminjamanMutationResponse{Bentrok: conflicts, ButuhKonfirmasi: true}, nil
	}
	plan.updates["updated_at"] = time.Now().UTC()
	action := "peminjaman.update"
	if item.Status != StatusDibatalkan && plan.status == StatusDibatalkan {
		action = "peminjaman.cancel"
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.UpdatePeminjaman(ctx, tx, id, plan.updates); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: action,
			Entitas: auditEntityPeminjaman, EntitasID: &id,
			Detail: map[string]any{
				"fields": plan.fields, "status": plan.status, "jumlah_bentrok": len(conflicts),
			},
		})
	})
	if err != nil {
		return nil, err
	}
	saved, err := s.peminjamanResponseByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &PeminjamanMutationResponse{PeminjamanResponse: saved, Bentrok: conflicts, ButuhKonfirmasi: false}, nil
}

func (s *Service) CancelPeminjaman(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*PeminjamanMutationResponse, error) {
	if err := s.requireManager(ctx, ac); err != nil {
		return nil, err
	}
	item, err := s.findWritablePeminjaman(ctx, ac, id)
	if err != nil {
		return nil, err
	}
	if item.Status == StatusDibatalkan {
		saved, err := s.peminjamanResponseByID(ctx, id)
		if err != nil {
			return nil, err
		}
		return &PeminjamanMutationResponse{PeminjamanResponse: saved, Bentrok: make([]BentrokResponse, 0), ButuhKonfirmasi: false}, nil
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.UpdatePeminjaman(ctx, tx, id, map[string]any{
			"status": StatusDibatalkan, "updated_at": time.Now().UTC(),
		}); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "peminjaman.cancel",
			Entitas: auditEntityPeminjaman, EntitasID: &id,
			Detail: map[string]any{"status": StatusDibatalkan},
		})
	})
	if err != nil {
		return nil, err
	}
	saved, err := s.peminjamanResponseByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &PeminjamanMutationResponse{PeminjamanResponse: saved, Bentrok: make([]BentrokResponse, 0), ButuhKonfirmasi: false}, nil
}

func (s *Service) findWritablePeminjaman(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*PeminjamanArea, error) {
	if ac.AllAsrama || ac.AsramaID == nil {
		return nil, ErrForbidden
	}
	item, err := s.repo.FindPeminjamanByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrPeminjamanNotFound
	}
	if item.AsramaID != *ac.AsramaID {
		return nil, ErrForbidden
	}
	return item, nil
}

func (s *Service) peminjamanResponseByID(ctx context.Context, id uuid.UUID) (*PeminjamanResponse, error) {
	item, err := s.repo.FindPeminjamanByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrPeminjamanNotFound
	}
	response := toPeminjamanResponse(item)
	return &response, nil
}
