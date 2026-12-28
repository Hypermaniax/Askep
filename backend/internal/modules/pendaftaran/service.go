package pendaftaran

import (
	"context"
	"errors"
	"strings"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/middleware"
	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/warga"
	"askep/backend/internal/storage"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const auditEntityPendaftaran = "pendaftaran"

var (
	ErrNotFound          = errors.New("pendaftaran tidak ditemukan")
	ErrAsramaNotFound    = errors.New("asrama tidak ditemukan")
	ErrClosed            = errors.New("pendaftaran asrama ditutup")
	ErrAlreadyPending    = errors.New("masih ada pendaftaran pending")
	ErrAlreadyRegistered = errors.New("sudah terdaftar di asrama ini")
	ErrNoPending         = errors.New("tidak ada pendaftaran pending")
	ErrNotPending        = errors.New("pendaftaran bukan pending")
	ErrForbidden         = errors.New("aksi pendaftaran tidak diizinkan")
	ErrAlreadyPenghuni   = errors.New("pengguna sudah menjadi penghuni aktif")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type Access interface {
	AssignWargaRole(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) error
	ResolveAsrama(ctx context.Context, userID uuid.UUID, isSuperAdmin bool, asramaID uuid.UUID) (middleware.AsramaContext, bool, error)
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
	return &Service{db: db, repo: NewRepository(db), store: store, access: access, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) MaxUploadBytes() int64 {
	if s.store == nil {
		return 0
	}
	return s.store.MaxBytes()
}

func (s *Service) GetSaya(ctx context.Context, userID uuid.UUID) (SayaResponse, error) {
	history, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return SayaResponse{}, err
	}
	options, err := s.ListOpenAsrama(ctx)
	if err != nil {
		return SayaResponse{}, err
	}
	response := SayaResponse{
		Riwayat: make([]PendaftaranResponse, 0, len(history)),
		Asramas: options,
	}
	for i := range history {
		response.Riwayat = append(response.Riwayat, toResponse(&history[i]))
	}
	if len(history) > 0 {
		latest := toResponse(&history[0])
		response.Pendaftaran = &latest
	}
	return response, nil
}

func (s *Service) ListOpenAsrama(ctx context.Context) ([]AsramaOption, error) {
	list, err := s.repo.ListOpenAsrama(ctx)
	if err != nil {
		return nil, err
	}
	options := make([]AsramaOption, 0, len(list))
	for i := range list {
		options = append(options, toAsramaOption(&list[i]))
	}
	return options, nil
}

func (s *Service) Submit(ctx context.Context, userID uuid.UUID, input SubmitInput) (*PendaftaranResponse, error) {
	if input.AsramaID == uuid.Nil {
		return nil, &ValidationError{Field: "asrama_id", Message: "Asrama tujuan wajib dipilih."}
	}
	item, err := s.repo.FindAsramaByID(ctx, nil, input.AsramaID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrAsramaNotFound
	}
	if !item.IsActive || !item.PendaftaranDibuka {
		return nil, ErrClosed
	}
	user, err := s.repo.FindUserByID(ctx, nil, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, &ValidationError{Field: "user", Message: "Pengguna tidak ditemukan."}
	}
	if err := validateUser(user, item); err != nil {
		return nil, err
	}

	docs, err := normalizeSubmitDocs(input.Dokumen)
	if err != nil {
		return nil, err
	}
	for _, required := range item.DokumenWajib {
		if !IsAllowedDokumenJenis(required) {
			return nil, &ValidationError{Field: "dokumen", Message: "Konfigurasi dokumen wajib asrama tidak didukung."}
		}
		if _, ok := docs[required]; !ok {
			return nil, &ValidationError{Field: "dokumen_" + required, Message: "Dokumen " + required + " wajib diunggah."}
		}
	}
	for jenis := range docs {
		if !IsAllowedDokumenJenis(jenis) {
			return nil, &ValidationError{Field: "dokumen", Message: "Jenis dokumen tidak didukung."}
		}
	}

	existingPending, err := s.repo.FindPendingByUser(ctx, nil, userID)
	if err != nil {
		return nil, err
	}
	if existingPending != nil {
		return nil, ErrAlreadyPending
	}
	existingActive, err := s.repo.FindActiveByAsramaUser(ctx, nil, input.AsramaID, userID)
	if err != nil {
		return nil, err
	}
	if existingActive != nil {
		return nil, ErrAlreadyRegistered
	}

	saved := make([]DokumenPendaftaran, 0, len(docs))
	cleanup := func() {
		for i := range saved {
			_ = s.store.Remove(saved[i].FilePath)
		}
	}
	for jenis, upload := range docs {
		relPath, mime, size, saveErr := s.store.Save("pendaftaran/"+userID.String(), upload.Data)
		if saveErr != nil {
			cleanup()
			return nil, mapStorageError(jenis, saveErr)
		}
		nama := storage.SanitizeFilename(upload.NamaAsli)
		if nama == "" {
			nama = "dokumen_" + jenis
		}
		saved = append(saved, DokumenPendaftaran{
			ID: uuid.New(), Jenis: jenis, FilePath: relPath, NamaAsli: nama,
			Mime: mime, UkuranBytes: size, UploadedAt: s.now(),
		})
	}

	now := s.now()
	create := Pendaftaran{
		ID: uuid.New(), AsramaID: input.AsramaID, UserID: userID,
		Alamat: strings.TrimSpace(input.Alamat), Catatan: strings.TrimSpace(input.Catatan),
		Status: StatusPending, CreatedAt: now, UpdatedAt: now,
	}
	for i := range saved {
		saved[i].PendaftaranID = create.ID
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Create(ctx, tx, &create); err != nil {
			return err
		}
		for i := range saved {
			if err := s.repo.CreateDokumen(ctx, tx, &saved[i]); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &create.AsramaID, UserID: &userID, Aksi: "pendaftaran.submit",
			Entitas: auditEntityPendaftaran, EntitasID: &create.ID, Detail: map[string]any{"status": StatusPending},
		})
	})
	if err != nil {
		cleanup()
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrAlreadyPending
		}
		return nil, err
	}
	return s.responseByID(ctx, create.ID)
}

func (s *Service) UploadDocument(ctx context.Context, userID uuid.UUID, jenis, namaAsli string, data []byte) (*DokumenResponse, error) {
	if !IsAllowedDokumenJenis(jenis) {
		return nil, &ValidationError{Field: "jenis", Message: "Jenis dokumen tidak didukung."}
	}
	pending, err := s.repo.FindPendingByUser(ctx, nil, userID)
	if err != nil {
		return nil, err
	}
	if pending == nil {
		return nil, ErrNoPending
	}
	relPath, mime, size, err := s.store.Save("pendaftaran/"+userID.String(), data)
	if err != nil {
		return nil, mapStorageError(jenis, err)
	}
	nama := storage.SanitizeFilename(namaAsli)
	if nama == "" {
		nama = "dokumen_" + jenis
	}
	now := s.now()
	var result DokumenPendaftaran
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		existing, findErr := s.repo.FindDokumenByJenis(ctx, tx, pending.ID, jenis)
		if findErr != nil {
			return findErr
		}
		if existing != nil {
			updates := map[string]any{"file_path": relPath, "nama_asli": nama, "mime": mime, "ukuran_bytes": size, "uploaded_at": now}
			if err := s.repo.UpdateDokumen(ctx, tx, existing.ID, updates); err != nil {
				return err
			}
			result = DokumenPendaftaran{ID: existing.ID, PendaftaranID: pending.ID, Jenis: jenis, FilePath: relPath, NamaAsli: nama, Mime: mime, UkuranBytes: size, UploadedAt: now}
			_ = existing
		} else {
			result = DokumenPendaftaran{ID: uuid.New(), PendaftaranID: pending.ID, Jenis: jenis, FilePath: relPath, NamaAsli: nama, Mime: mime, UkuranBytes: size, UploadedAt: now}
			if err := s.repo.CreateDokumen(ctx, tx, &result); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &pending.AsramaID, UserID: &userID, Aksi: "pendaftaran.upload_dokumen",
			Entitas: auditEntityPendaftaran, EntitasID: &pending.ID, Detail: map[string]any{"jenis": jenis},
		})
	})
	if err != nil {
		_ = s.store.Remove(relPath)
		return nil, err
	}
	response := toDokumenResponse(&result)
	return &response, nil
}

func (s *Service) ChangeAsrama(ctx context.Context, userID uuid.UUID, asramaID uuid.UUID) (*PendaftaranResponse, error) {
	pending, err := s.repo.FindPendingByUser(ctx, nil, userID)
	if err != nil {
		return nil, err
	}
	if pending == nil {
		return nil, ErrNoPending
	}
	if asramaID == uuid.Nil {
		return nil, &ValidationError{Field: "asrama_id", Message: "Asrama tujuan wajib dipilih."}
	}
	item, err := s.repo.FindAsramaByID(ctx, nil, asramaID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrAsramaNotFound
	}
	if !item.IsActive || !item.PendaftaranDibuka {
		return nil, ErrClosed
	}
	user, err := s.repo.FindUserByID(ctx, nil, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, &ValidationError{Field: "user", Message: "Pengguna tidak ditemukan."}
	}
	if err := validateUser(user, item); err != nil {
		return nil, err
	}
	docs := make(map[string]struct{}, len(pending.Dokumen))
	for i := range pending.Dokumen {
		if pending.Dokumen[i].FilePath != "" && pending.Dokumen[i].UkuranBytes > 0 {
			docs[pending.Dokumen[i].Jenis] = struct{}{}
		}
	}
	for _, required := range item.DokumenWajib {
		if _, ok := docs[required]; !ok {
			return nil, &ValidationError{Field: "dokumen_" + required, Message: "Dokumen " + required + " wajib diunggah."}
		}
	}
	if pending.AsramaID == asramaID {
		return s.responseByID(ctx, pending.ID)
	}
	existing, err := s.repo.FindActiveByAsramaUser(ctx, nil, asramaID, userID)
	if err != nil {
		return nil, err
	}
	if existing != nil && existing.ID != pending.ID {
		return nil, ErrAlreadyRegistered
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.UpdateFields(ctx, tx, pending.ID, map[string]any{"asrama_id": asramaID, "updated_at": s.now()}); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &asramaID, UserID: &userID, Aksi: "pendaftaran.change_asrama",
			Entitas: auditEntityPendaftaran, EntitasID: &pending.ID,
			Detail: map[string]any{"asrama_asal_id": pending.AsramaID.String()},
		})
	})
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrAlreadyRegistered
		}
		return nil, err
	}
	return s.responseByID(ctx, pending.ID)
}

func (s *Service) ListManager(ctx context.Context, ac middleware.AsramaContext, filter ListFilter) (ListResponse, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 {
		filter.PerPage = 20
	}
	if filter.PerPage > 100 {
		filter.PerPage = 100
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
	list, total, err := s.repo.ListManager(ctx, asramaID, filter)
	if err != nil {
		return ListResponse{}, err
	}
	response := ListResponse{
		Items: make([]PendaftaranResponse, 0, len(list)),
		Meta:  ListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) Approve(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*PendaftaranResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		item, findErr := s.repo.FindByID(ctx, tx, id, true)
		if findErr != nil {
			return findErr
		}
		if item == nil {
			return ErrNotFound
		}
		if !sameAsrama(ac, item.AsramaID) {
			return ErrForbidden
		}
		if item.Status != StatusPending {
			return ErrNotPending
		}
		active, countErr := s.repo.CountPenghuniAktif(ctx, tx, item.AsramaID, item.UserID)
		if countErr != nil {
			return countErr
		}
		if active > 0 {
			return ErrAlreadyPenghuni
		}
		now := s.now()
		if err := s.repo.UpdateFields(ctx, tx, item.ID, map[string]any{
			"status": StatusApproved, "reviewed_by": ac.UserID, "reviewed_at": now,
			"alasan_penolakan": nil, "updated_at": now,
		}); err != nil {
			return err
		}
		penghuni := warga.Penghuni{
			ID: uuid.New(), AsramaID: item.AsramaID, UserID: item.UserID,
			Status: warga.StatusPenghuniAktif, CheckInAt: now, CreatedBy: ac.UserID,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := s.repo.CreatePenghuni(ctx, tx, &penghuni); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrAlreadyPenghuni
			}
			return err
		}
		if s.access != nil {
			if err := s.access.AssignWargaRole(ctx, tx, item.AsramaID, item.UserID); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pendaftaran.approve",
			Entitas: auditEntityPendaftaran, EntitasID: &item.ID, Detail: map[string]any{"status": StatusApproved},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) Reject(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, alasan string) (*PendaftaranResponse, error) {
	alasan = strings.TrimSpace(alasan)
	if alasan == "" {
		return nil, &ValidationError{Field: "alasan_penolakan", Message: "Alasan penolakan wajib diisi."}
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		item, findErr := s.repo.FindByID(ctx, tx, id, true)
		if findErr != nil {
			return findErr
		}
		if item == nil {
			return ErrNotFound
		}
		if !sameAsrama(ac, item.AsramaID) {
			return ErrForbidden
		}
		if item.Status != StatusPending {
			return ErrNotPending
		}
		now := s.now()
		if err := s.repo.UpdateFields(ctx, tx, item.ID, map[string]any{
			"status": StatusRejected, "alasan_penolakan": alasan, "reviewed_by": ac.UserID,
			"reviewed_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &item.AsramaID, UserID: &ac.UserID, Aksi: "pendaftaran.reject",
			Entitas: auditEntityPendaftaran, EntitasID: &item.ID, Detail: map[string]any{"status": StatusRejected, "has_reason": true},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.responseByID(ctx, id)
}

func (s *Service) DownloadDocument(ctx context.Context, principal middleware.Principal, docID uuid.UUID) (string, string, string, error) {
	doc, err := s.repo.FindDokumenByID(ctx, docID)
	if err != nil {
		return "", "", "", err
	}
	if doc == nil || doc.Pendaftaran == nil {
		return "", "", "", ErrNotFound
	}
	allowed := doc.Pendaftaran.UserID == principal.UserID
	if !allowed && principal.IsSuperAdmin {
		allowed = true
	}
	if !allowed && s.access != nil {
		ac, ok, resolveErr := s.access.ResolveAsrama(ctx, principal.UserID, false, doc.Pendaftaran.AsramaID)
		if resolveErr != nil {
			return "", "", "", resolveErr
		}
		if ok {
			permitted, checkErr := s.access.CheckPermission(ctx, ac, "pendaftaran", middleware.AksiView)
			if checkErr != nil {
				return "", "", "", checkErr
			}
			allowed = permitted
		}
	}
	if !allowed {
		return "", "", "", ErrForbidden
	}
	absPath, err := s.store.Path(doc.FilePath)
	if err != nil {
		return "", "", "", err
	}
	return absPath, doc.NamaAsli, doc.Mime, nil
}

func (s *Service) responseByID(ctx context.Context, id uuid.UUID) (*PendaftaranResponse, error) {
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

func validateUser(user *auth.User, item *asrama.Asrama) error {
	expectedGender := "L"
	if item.Jenis == asrama.JenisPutri {
		expectedGender = "P"
	}
	if strings.ToUpper(strings.TrimSpace(user.JenisKelamin)) != expectedGender {
		return &ValidationError{Field: "jenis_kelamin", Message: "Jenis kelamin tidak sesuai dengan jenis asrama."}
	}
	if item.SyaratAsalDaerah != nil && strings.TrimSpace(*item.SyaratAsalDaerah) != "" {
		required := strings.TrimSpace(*item.SyaratAsalDaerah)
		if !strings.EqualFold(strings.TrimSpace(user.AsalDaerah), required) {
			return &ValidationError{Field: "asal_daerah", Message: "Asal daerah tidak memenuhi syarat asrama."}
		}
	}
	if item.WajibStatusPelajar && user.StatusPelajar != "pelajar" && user.StatusPelajar != "mahasiswa" {
		return &ValidationError{Field: "status_pelajar", Message: "Status pelajar/mahasiswa wajib diisi."}
	}
	return nil
}

func normalizeSubmitDocs(input []DocumentUpload) (map[string]DocumentUpload, error) {
	result := make(map[string]DocumentUpload, len(input))
	for _, doc := range input {
		jenis := strings.TrimSpace(doc.Jenis)
		if !IsAllowedDokumenJenis(jenis) {
			return nil, &ValidationError{Field: "jenis", Message: "Jenis dokumen tidak didukung."}
		}
		if _, exists := result[jenis]; exists {
			return nil, &ValidationError{Field: "dokumen_" + jenis, Message: "Dokumen duplikat."}
		}
		if len(doc.Data) == 0 {
			return nil, &ValidationError{Field: "dokumen_" + jenis, Message: "File dokumen kosong."}
		}
		result[jenis] = doc
	}
	return result, nil
}

func mapStorageError(jenis string, err error) error {
	switch {
	case errors.Is(err, storage.ErrFileTooLarge):
		return &ValidationError{Field: "dokumen_" + jenis, Message: "Ukuran file melebihi batas maksimal."}
	case errors.Is(err, storage.ErrInvalidFormat):
		return &ValidationError{Field: "dokumen_" + jenis, Message: "Format file harus JPG, PNG, atau PDF."}
	default:
		return err
	}
}

func sameAsrama(ac middleware.AsramaContext, asramaID uuid.UUID) bool {
	if ac.AllAsrama {
		return false
	}
	return ac.AsramaID != nil && *ac.AsramaID == asramaID
}
