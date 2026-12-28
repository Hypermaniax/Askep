package keuangan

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
	auditEntityPembayaran = "pembayaran"
	maxCatatanLength      = 1000
)

var (
	ErrNotFound      = errors.New("data keuangan tidak ditemukan")
	ErrForbidden     = errors.New("aksi keuangan tidak diizinkan")
	ErrNotUnpaid     = errors.New("tagihan tidak berstatus unpaid")
	ErrPendingExists = errors.New("masih ada pembayaran pending")
	ErrNotPending    = errors.New("pembayaran bukan pending")
	ErrInvalidState  = errors.New("status tidak mengizinkan aksi ini")
	ErrStorage       = errors.New("penyimpanan bukti tidak tersedia")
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
	return &Service{db: db, repo: NewRepository(db), store: store, access: access, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) MaxUploadBytes() int64 {
	if s.store == nil {
		return 0
	}
	return s.store.MaxBytes()
}

func (s *Service) isManager(ctx context.Context, ac middleware.AsramaContext) (bool, error) {
	if ac.IsSuperAdmin {
		return true, nil
	}
	if s.access == nil {
		return false, nil
	}
	for _, aksi := range []string{middleware.AksiView, middleware.AksiManage} {
		allowed, err := s.access.CheckPermission(ctx, ac, "keuangan.pembayaran", aksi)
		if err != nil {
			return false, err
		}
		if allowed {
			return true, nil
		}
	}
	return false, nil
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

func sameAsrama(ac middleware.AsramaContext, asramaID uuid.UUID) bool {
	return ac.AsramaID != nil && *ac.AsramaID == asramaID
}

func (s *Service) ListTagihan(ctx context.Context, ac middleware.AsramaContext, filter TagihanFilter) (TagihanListResponse, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	manager, err := s.isManager(ctx, ac)
	if err != nil {
		return TagihanListResponse{}, err
	}
	var asramaID *uuid.UUID
	var userID *uuid.UUID
	if manager {
		if ac.AllAsrama {
			if !ac.IsSuperAdmin {
				return TagihanListResponse{}, ErrForbidden
			}
		} else {
			if ac.AsramaID == nil {
				return TagihanListResponse{}, ErrForbidden
			}
			asramaID = ac.AsramaID
		}
	} else {
		if ac.AsramaID == nil {
			return TagihanListResponse{}, ErrForbidden
		}
		asramaID = ac.AsramaID
		userID = &ac.UserID
		filter.Warga = ""
	}
	list, total, err := s.repo.ListTagihan(ctx, asramaID, userID, filter)
	if err != nil {
		return TagihanListResponse{}, err
	}
	response := TagihanListResponse{
		Items: make([]TagihanResponse, 0, len(list)),
		Meta:  TagihanListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toTagihanResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) ListPembayaran(ctx context.Context, ac middleware.AsramaContext, filter PembayaranFilter) (PembayaranListResponse, error) {
	filter.Page, filter.PerPage = normalizePage(filter.Page, filter.PerPage)
	manager, err := s.isManager(ctx, ac)
	if err != nil {
		return PembayaranListResponse{}, err
	}
	if !manager {
		return PembayaranListResponse{}, ErrForbidden
	}
	var asramaID *uuid.UUID
	if ac.AllAsrama {
		if !ac.IsSuperAdmin {
			return PembayaranListResponse{}, ErrForbidden
		}
	} else {
		if ac.AsramaID == nil {
			return PembayaranListResponse{}, ErrForbidden
		}
		asramaID = ac.AsramaID
	}
	if filter.Status == "" {
		filter.Status = StatusPembayaranPending
	}
	list, total, err := s.repo.ListPembayaran(ctx, asramaID, filter)
	if err != nil {
		return PembayaranListResponse{}, err
	}
	response := PembayaranListResponse{
		Items: make([]PembayaranResponse, 0, len(list)),
		Meta:  TagihanListMeta{Page: filter.Page, PerPage: filter.PerPage, Total: total},
	}
	for i := range list {
		response.Items = append(response.Items, toPembayaranResponse(&list[i]))
	}
	return response, nil
}

func (s *Service) isOwner(ac middleware.AsramaContext, item *Tagihan) bool {
	if item == nil || item.Penghuni == nil {
		return false
	}
	if item.Penghuni.UserID != ac.UserID {
		return false
	}
	return sameAsrama(ac, item.AsramaID)
}

func (s *Service) UploadPembayaran(ctx context.Context, ac middleware.AsramaContext, tagihanID uuid.UUID, catatan, namaAsli string, data []byte) (*PembayaranResponse, error) {
	if s.store == nil {
		return nil, ErrStorage
	}
	catatan = strings.TrimSpace(catatan)
	if len(catatan) > maxCatatanLength {
		return nil, &ValidationError{Field: "catatan", Message: "Catatan terlalu panjang."}
	}
	tagihan, err := s.repo.FindTagihanByID(ctx, nil, tagihanID, false)
	if err != nil {
		return nil, err
	}
	if tagihan == nil {
		return nil, ErrNotFound
	}
	if !s.isOwner(ac, tagihan) {
		return nil, ErrForbidden
	}
	if tagihan.Status != StatusTagihanUnpaid {
		return nil, ErrNotUnpaid
	}
	pending, err := s.repo.CountPendingByTagihan(ctx, nil, tagihanID)
	if err != nil {
		return nil, err
	}
	if pending > 0 {
		return nil, ErrPendingExists
	}

	prefix := "pembayaran/" + tagihan.AsramaID.String() + "/" + tagihan.ID.String()
	relPath, mime, size, err := s.store.Save(prefix, data)
	if err != nil {
		return nil, err
	}
	nama := storage.SanitizeFilename(namaAsli)
	if nama == "" {
		nama = "bukti"
	}
	now := s.now()
	payment := Pembayaran{
		ID: uuid.New(), TagihanID: tagihan.ID, Nominal: tagihan.Nominal,
		FilePath: relPath, NamaAsli: nama, Mime: mime, UkuranBytes: size,
		Catatan: catatan, Status: StatusPembayaranPending, CreatedAt: now, UpdatedAt: now,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, findErr := s.repo.FindTagihanByID(ctx, tx, tagihanID, true)
		if findErr != nil {
			return findErr
		}
		if locked == nil {
			return ErrNotFound
		}
		if !s.isOwner(ac, locked) {
			return ErrForbidden
		}
		if locked.Status != StatusTagihanUnpaid {
			return ErrNotUnpaid
		}
		pendingCount, countErr := s.repo.CountPendingByTagihan(ctx, tx, tagihanID)
		if countErr != nil {
			return countErr
		}
		if pendingCount > 0 {
			return ErrPendingExists
		}
		if createErr := s.repo.CreatePembayaran(ctx, tx, &payment); createErr != nil {
			return createErr
		}
		if updateErr := s.repo.UpdateTagihan(ctx, tx, tagihanID, map[string]any{
			"status": StatusTagihanPendingVerification, "updated_at": now,
		}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &locked.AsramaID, UserID: &ac.UserID, Aksi: "pembayaran.upload",
			Entitas: auditEntityPembayaran, EntitasID: &payment.ID,
			Detail: map[string]any{
				"tagihan_id": locked.ID, "periode": locked.Periode,
				"nominal": payment.Nominal, "ukuran_bytes": payment.UkuranBytes,
			},
		})
	})
	if err != nil {
		_ = s.store.Remove(relPath)
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrPendingExists
		}
		return nil, err
	}
	return s.pembayaranResponseByID(ctx, payment.ID)
}

func (s *Service) VerifyPembayaran(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (*PembayaranResponse, error) {
	err := s.transitionPembayaran(ctx, ac, id, func(tx *gorm.DB, payment *Pembayaran, tagihan *Tagihan, now time.Time) error {
		if updateErr := s.repo.UpdatePembayaran(ctx, tx, payment.ID, map[string]any{
			"status": StatusPembayaranVerified, "catatan_verifikasi": nil,
			"verified_by": ac.UserID, "verified_at": now, "updated_at": now,
		}); updateErr != nil {
			return updateErr
		}
		if updateErr := s.repo.UpdateTagihan(ctx, tx, tagihan.ID, map[string]any{
			"status": StatusTagihanPaid, "updated_at": now,
		}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &tagihan.AsramaID, UserID: &ac.UserID, Aksi: "pembayaran.verify",
			Entitas: auditEntityPembayaran, EntitasID: &payment.ID,
			Detail: map[string]any{
				"tagihan_id": tagihan.ID, "periode": tagihan.Periode,
				"nominal": payment.Nominal,
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.pembayaranResponseByID(ctx, id)
}

func (s *Service) RejectPembayaran(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, catatan string) (*PembayaranResponse, error) {
	catatan = strings.TrimSpace(catatan)
	if catatan == "" {
		return nil, &ValidationError{Field: "catatan", Message: "Catatan penolakan wajib diisi."}
	}
	if len(catatan) > maxCatatanLength {
		return nil, &ValidationError{Field: "catatan", Message: "Catatan terlalu panjang."}
	}
	err := s.transitionPembayaran(ctx, ac, id, func(tx *gorm.DB, payment *Pembayaran, tagihan *Tagihan, now time.Time) error {
		if updateErr := s.repo.UpdatePembayaran(ctx, tx, payment.ID, map[string]any{
			"status": StatusPembayaranRejected, "catatan_verifikasi": catatan,
			"verified_by": ac.UserID, "verified_at": now, "updated_at": now,
		}); updateErr != nil {
			return updateErr
		}
		if updateErr := s.repo.UpdateTagihan(ctx, tx, tagihan.ID, map[string]any{
			"status": StatusTagihanUnpaid, "updated_at": now,
		}); updateErr != nil {
			return updateErr
		}
		return audit.Record(ctx, tx, audit.Event{
			AsramaID: &tagihan.AsramaID, UserID: &ac.UserID, Aksi: "pembayaran.reject",
			Entitas: auditEntityPembayaran, EntitasID: &payment.ID,
			Detail: map[string]any{
				"tagihan_id": tagihan.ID, "periode": tagihan.Periode,
				"nominal": payment.Nominal, "has_catatan": true,
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return s.pembayaranResponseByID(ctx, id)
}

func (s *Service) transitionPembayaran(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID, apply func(tx *gorm.DB, payment *Pembayaran, tagihan *Tagihan, now time.Time) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		found, findErr := s.repo.FindPembayaranByID(ctx, tx, id, false)
		if findErr != nil {
			return findErr
		}
		if found == nil || found.Tagihan == nil {
			return ErrNotFound
		}
		tagihan, tagihanErr := s.repo.FindTagihanByID(ctx, tx, found.TagihanID, true)
		if tagihanErr != nil {
			return tagihanErr
		}
		if tagihan == nil {
			return ErrNotFound
		}
		if !sameAsrama(ac, tagihan.AsramaID) {
			return ErrForbidden
		}
		payment, paymentErr := s.repo.FindPembayaranByID(ctx, tx, id, true)
		if paymentErr != nil {
			return paymentErr
		}
		if payment == nil {
			return ErrNotFound
		}
		if payment.Status != StatusPembayaranPending {
			return ErrNotPending
		}
		if tagihan.Status != StatusTagihanPendingVerification {
			return ErrInvalidState
		}
		return apply(tx, payment, tagihan, s.now())
	})
}

func (s *Service) DownloadBukti(ctx context.Context, ac middleware.AsramaContext, id uuid.UUID) (string, string, string, error) {
	if s.store == nil {
		return "", "", "", ErrStorage
	}
	payment, err := s.repo.FindPembayaranByID(ctx, nil, id, false)
	if err != nil {
		return "", "", "", err
	}
	if payment == nil || payment.Tagihan == nil {
		return "", "", "", ErrNotFound
	}
	tagihan := payment.Tagihan
	owner := tagihan.Penghuni != nil && tagihan.Penghuni.UserID == ac.UserID && sameAsrama(ac, tagihan.AsramaID)
	allowed := owner
	if !allowed && s.access != nil {
		if ac.AllAsrama {
			allowed = ac.IsSuperAdmin
		} else if sameAsrama(ac, tagihan.AsramaID) {
			permitted, checkErr := s.access.CheckPermission(ctx, ac, "keuangan.pembayaran", middleware.AksiView)
			if checkErr != nil {
				return "", "", "", checkErr
			}
			allowed = permitted
		}
	}
	if !allowed {
		return "", "", "", ErrForbidden
	}
	absPath, pathErr := s.store.Path(payment.FilePath)
	if pathErr != nil {
		return "", "", "", pathErr
	}
	if _, statErr := os.Stat(absPath); statErr != nil {
		if errors.Is(statErr, os.ErrNotExist) {
			return "", "", "", ErrNotFound
		}
		return "", "", "", fmt.Errorf("memeriksa bukti pembayaran: %w", statErr)
	}
	return absPath, payment.NamaAsli, payment.Mime, nil
}

func (s *Service) pembayaranResponseByID(ctx context.Context, id uuid.UUID) (*PembayaranResponse, error) {
	item, err := s.repo.FindPembayaranByID(ctx, nil, id, false)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	response := toPembayaranResponse(item)
	return &response, nil
}
