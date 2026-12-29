package dashboard

import (
	"context"
	"errors"
	"time"

	"askep/backend/internal/middleware"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrForbidden      = errors.New("dashboard tidak diizinkan")
	ErrAsramaRequired = errors.New("asrama aktif wajib dipilih")
)

var jakartaLocation = loadJakartaLocation()

func loadJakartaLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return location
}

type Service struct {
	db       *gorm.DB
	repo     *Repository
	resolver middleware.AsramaResolver
	checker  middleware.PermissionChecker
	now      func() time.Time
}

func NewService(db *gorm.DB, access interface {
	middleware.AsramaResolver
	middleware.PermissionChecker
}) *Service {
	return &Service{db: db, repo: NewRepository(db), resolver: access, checker: access, now: time.Now}
}

type metricPermissions struct {
	pendaftaran bool
	warga       bool
	kamar       bool
	tagihan     bool
	pembayaran  bool
	inventaris  bool
	kegiatan    bool
}

func int64Ptr(value int64) *int64 { return &value }

func (s *Service) Get(ctx context.Context, principal middleware.Principal, asramaID *uuid.UUID) (*Response, error) {
	if asramaID != nil {
		ac, allowed, err := s.resolver.ResolveAsrama(ctx, principal.UserID, principal.IsSuperAdmin, *asramaID)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, ErrForbidden
		}
		allowed, err = s.checker.CheckPermission(ctx, ac, "dashboard", middleware.AksiView)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, ErrForbidden
		}
		return s.asramaResponse(ctx, ac, principal.UserID, *asramaID)
	}

	if principal.IsSuperAdmin {
		ac := middleware.AsramaContext{UserID: principal.UserID, IsSuperAdmin: true, AllAsrama: true}
		allowed, err := s.checker.CheckPermission(ctx, ac, "dashboard", middleware.AksiView)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, ErrForbidden
		}
		return s.semuaAsramaResponse(ctx, ac, principal.UserID)
	}

	hasMembership, err := s.repo.HasActiveMembership(ctx, principal.UserID)
	if err != nil {
		return nil, err
	}
	if hasMembership {
		return nil, ErrAsramaRequired
	}
	return s.calonWargaResponse(ctx, principal.UserID)
}

func (s *Service) metricPermissions(ctx context.Context, ac middleware.AsramaContext) (metricPermissions, error) {
	allowed := func(menuKode string) (bool, error) {
		ok, err := s.checker.CheckPermission(ctx, ac, menuKode, middleware.AksiView)
		if err != nil {
			return false, err
		}
		return ok, nil
	}
	var perms metricPermissions
	var err error
	if perms.pendaftaran, err = allowed("pendaftaran"); err != nil {
		return metricPermissions{}, err
	}
	if perms.warga, err = allowed("data_warga"); err != nil {
		return metricPermissions{}, err
	}
	if perms.kamar, err = allowed("kamar"); err != nil {
		return metricPermissions{}, err
	}
	if perms.tagihan, err = allowed("keuangan.tagihan"); err != nil {
		return metricPermissions{}, err
	}
	if perms.pembayaran, err = allowed("keuangan.pembayaran"); err != nil {
		return metricPermissions{}, err
	}
	if perms.inventaris, err = allowed("inventaris"); err != nil {
		return metricPermissions{}, err
	}
	if perms.kegiatan, err = allowed("absensi_kegiatan"); err != nil {
		return metricPermissions{}, err
	}
	return perms, nil
}

func (s *Service) ringkasan(ctx context.Context, asramaID uuid.UUID, userID uuid.UUID, perms metricPermissions) (Ringkasan, error) {
	var result Ringkasan
	if perms.pendaftaran {
		value, err := s.repo.CountPendaftaranPending(ctx, asramaID)
		if err != nil {
			return Ringkasan{}, err
		}
		result.PendaftaranPending = int64Ptr(value)
	}
	if perms.warga {
		value, err := s.repo.CountPenghuniAktif(ctx, asramaID)
		if err != nil {
			return Ringkasan{}, err
		}
		result.PenghuniAktif = int64Ptr(value)
	}
	if perms.kamar {
		aktif, terpakai, kapasitas, penghuniBerkamar, err := s.repo.KamarStats(ctx, asramaID)
		if err != nil {
			return Ringkasan{}, err
		}
		result.KamarAktif = int64Ptr(aktif)
		result.KamarTerpakai = int64Ptr(terpakai)
		result.KapasitasKamar = int64Ptr(kapasitas)
		result.PenghuniBerkamar = int64Ptr(penghuniBerkamar)
	}
	if perms.tagihan {
		var (
			value int64
			scope string
			err   error
		)
		if perms.pembayaran {
			scope = CakupanAsrama
			value, err = s.repo.CountTagihanBelumLunasAsrama(ctx, asramaID)
		} else {
			scope = CakupanPribadi
			value, err = s.repo.CountTagihanBelumLunasPribadi(ctx, asramaID, userID)
		}
		if err != nil {
			return Ringkasan{}, err
		}
		result.TagihanBelumLunas = int64Ptr(value)
		result.CakupanTagihan = scope
	}
	if perms.pembayaran {
		value, err := s.repo.CountPembayaranPending(ctx, asramaID)
		if err != nil {
			return Ringkasan{}, err
		}
		result.PembayaranPending = int64Ptr(value)
	}
	if perms.inventaris {
		value, err := s.repo.CountInventarisRusak(ctx, asramaID)
		if err != nil {
			return Ringkasan{}, err
		}
		result.InventarisRusak = int64Ptr(value)
	}
	if perms.kegiatan {
		today := s.now().In(jakartaLocation).Format("2006-01-02")
		value, err := s.repo.CountKegiatanSejak(ctx, asramaID, today)
		if err != nil {
			return Ringkasan{}, err
		}
		result.KegiatanTerdekat = int64Ptr(value)
	}
	return result, nil
}

func (s *Service) asramaResponse(ctx context.Context, ac middleware.AsramaContext, userID uuid.UUID, asramaID uuid.UUID) (*Response, error) {
	info, err := s.repo.FindAsrama(ctx, asramaID)
	if err != nil {
		return nil, err
	}
	if info == nil {
		return nil, ErrForbidden
	}
	perms, err := s.metricPermissions(ctx, ac)
	if err != nil {
		return nil, err
	}
	summary, err := s.ringkasan(ctx, asramaID, userID, perms)
	if err != nil {
		return nil, err
	}
	return &Response{
		Mode: ModeAsrama,
		Asrama: &AsramaInfo{
			ID: info.ID, Nama: info.Nama, Jenis: info.Jenis,
		},
		Ringkasan: &summary,
	}, nil
}

func (s *Service) semuaAsramaResponse(ctx context.Context, ac middleware.AsramaContext, userID uuid.UUID) (*Response, error) {
	list, err := s.repo.ListActiveAsrama(ctx)
	if err != nil {
		return nil, err
	}
	perms, err := s.metricPermissions(ctx, ac)
	if err != nil {
		return nil, err
	}
	aggregate := Ringkasan{}
	if perms.pendaftaran {
		aggregate.PendaftaranPending = int64Ptr(0)
	}
	if perms.warga {
		aggregate.PenghuniAktif = int64Ptr(0)
	}
	if perms.kamar {
		aggregate.KamarAktif = int64Ptr(0)
		aggregate.KamarTerpakai = int64Ptr(0)
		aggregate.KapasitasKamar = int64Ptr(0)
		aggregate.PenghuniBerkamar = int64Ptr(0)
	}
	if perms.tagihan {
		aggregate.TagihanBelumLunas = int64Ptr(0)
		aggregate.CakupanTagihan = CakupanAsrama
	}
	if perms.pembayaran {
		aggregate.PembayaranPending = int64Ptr(0)
	}
	if perms.inventaris {
		aggregate.InventarisRusak = int64Ptr(0)
	}
	if perms.kegiatan {
		aggregate.KegiatanTerdekat = int64Ptr(0)
	}
	perAsrama := make([]PerAsramaRingkasan, 0, len(list))
	for i := range list {
		summary, err := s.ringkasan(ctx, list[i].ID, userID, perms)
		if err != nil {
			return nil, err
		}
		perAsrama = append(perAsrama, PerAsramaRingkasan{
			Asrama:    AsramaInfo{ID: list[i].ID, Nama: list[i].Nama, Jenis: list[i].Jenis},
			Ringkasan: summary,
		})
		addRingkasan(&aggregate, summary)
	}
	return &Response{
		Mode:      ModeSemuaAsrama,
		Ringkasan: &aggregate,
		PerAsrama: perAsrama,
	}, nil
}

func addRingkasan(target *Ringkasan, item Ringkasan) {
	add := func(dst **int64, src *int64) {
		if src == nil {
			return
		}
		if *dst == nil {
			*dst = int64Ptr(0)
		}
		**dst += *src
	}
	add(&target.PendaftaranPending, item.PendaftaranPending)
	add(&target.PenghuniAktif, item.PenghuniAktif)
	add(&target.KamarAktif, item.KamarAktif)
	add(&target.KamarTerpakai, item.KamarTerpakai)
	add(&target.KapasitasKamar, item.KapasitasKamar)
	add(&target.PenghuniBerkamar, item.PenghuniBerkamar)
	add(&target.TagihanBelumLunas, item.TagihanBelumLunas)
	add(&target.PembayaranPending, item.PembayaranPending)
	add(&target.InventarisRusak, item.InventarisRusak)
	add(&target.KegiatanTerdekat, item.KegiatanTerdekat)
}

func (s *Service) calonWargaResponse(ctx context.Context, userID uuid.UUID) (*Response, error) {
	item, err := s.repo.LatestPendaftaran(ctx, userID)
	if err != nil {
		return nil, err
	}
	response := &Response{Mode: ModeCalonWarga}
	if item != nil {
		status := &PendaftaranStatus{
			ID: item.ID, AsramaID: item.AsramaID, Status: item.Status,
			Catatan: item.Catatan, AlasanPenolakan: item.AlasanPenolakan,
			ReviewedAt: item.ReviewedAt, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
		}
		if item.Asrama != nil {
			status.AsramaNama = item.Asrama.Nama
		}
		response.Pendaftaran = status
	}
	return response, nil
}
