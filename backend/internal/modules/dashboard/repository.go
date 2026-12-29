package dashboard

import (
	"context"
	"fmt"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kamar"
	"askep/backend/internal/modules/kegiatan"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/modules/pendaftaran"
	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) HasActiveMembership(ctx context.Context, userID uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Table("user_roles").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Joins("JOIN asramas ON asramas.id = user_roles.asrama_id").
		Where("user_roles.user_id = ? AND asramas.is_active = ? AND roles.asrama_id = user_roles.asrama_id AND roles.is_locked = ?", userID, true, false).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("memeriksa keanggotaan asrama: %w", err)
	}
	return count > 0, nil
}

func (r *Repository) FindAsrama(ctx context.Context, asramaID uuid.UUID) (*asrama.Asrama, error) {
	var item asrama.Asrama
	result := r.db.WithContext(ctx).Where("id = ? AND is_active = ?", asramaID, true).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca asrama: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) ListActiveAsrama(ctx context.Context) ([]asrama.Asrama, error) {
	var list []asrama.Asrama
	if err := r.db.WithContext(ctx).Where("is_active = ?", true).Order("nama ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca asrama aktif: %w", err)
	}
	return list, nil
}

func (r *Repository) LatestPendaftaran(ctx context.Context, userID uuid.UUID) (*pendaftaran.Pendaftaran, error) {
	var item pendaftaran.Pendaftaran
	result := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Preload("Asrama").
		Order("created_at DESC, id DESC").
		Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pendaftaran terakhir: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) CountPendaftaranPending(ctx context.Context, asramaID uuid.UUID) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&pendaftaran.Pendaftaran{}).
		Where("asrama_id = ? AND status = ?", asramaID, pendaftaran.StatusPending).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("menghitung pendaftaran pending: %w", err)
	}
	return count, nil
}

func (r *Repository) CountPenghuniAktif(ctx context.Context, asramaID uuid.UUID) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&warga.Penghuni{}).
		Where("asrama_id = ? AND status = ?", asramaID, warga.StatusPenghuniAktif).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("menghitung penghuni aktif: %w", err)
	}
	return count, nil
}

func (r *Repository) KamarStats(ctx context.Context, asramaID uuid.UUID) (aktif, terpakai, kapasitas, penghuniBerkamar int64, err error) {
	var list []kamar.Kamar
	if err = r.db.WithContext(ctx).Where("asrama_id = ? AND is_active = ?", asramaID, true).Find(&list).Error; err != nil {
		return 0, 0, 0, 0, fmt.Errorf("membaca kamar aktif: %w", err)
	}
	roomIDs := make([]uuid.UUID, 0, len(list))
	for i := range list {
		roomIDs = append(roomIDs, list[i].ID)
		kapasitas += int64(list[i].Kapasitas)
	}
	aktif = int64(len(roomIDs))
	if len(roomIDs) == 0 {
		return aktif, 0, kapasitas, 0, nil
	}
	if err = r.db.WithContext(ctx).Model(&warga.Penghuni{}).
		Where("asrama_id = ? AND status = ? AND kamar_id IN ?", asramaID, warga.StatusPenghuniAktif, roomIDs).
		Count(&penghuniBerkamar).Error; err != nil {
		return 0, 0, 0, 0, fmt.Errorf("menghitung penghuni berkamar: %w", err)
	}
	if err = r.db.WithContext(ctx).Model(&warga.Penghuni{}).
		Where("asrama_id = ? AND status = ? AND kamar_id IN ?", asramaID, warga.StatusPenghuniAktif, roomIDs).
		Distinct("kamar_id").Count(&terpakai).Error; err != nil {
		return 0, 0, 0, 0, fmt.Errorf("menghitung kamar terpakai: %w", err)
	}
	return aktif, terpakai, kapasitas, penghuniBerkamar, nil
}

func (r *Repository) CountTagihanBelumLunasAsrama(ctx context.Context, asramaID uuid.UUID) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&keuangan.Tagihan{}).
		Where("asrama_id = ? AND status <> ?", asramaID, keuangan.StatusTagihanPaid).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("menghitung tagihan belum lunas: %w", err)
	}
	return count, nil
}

func (r *Repository) CountTagihanBelumLunasPribadi(ctx context.Context, asramaID, userID uuid.UUID) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&keuangan.Tagihan{}).
		Joins("JOIN penghuni ON penghuni.id = tagihans.penghuni_id").
		Where("tagihans.asrama_id = ? AND tagihans.status <> ? AND penghuni.user_id = ?", asramaID, keuangan.StatusTagihanPaid, userID).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("menghitung tagihan belum lunas pribadi: %w", err)
	}
	return count, nil
}

func (r *Repository) CountPembayaranPending(ctx context.Context, asramaID uuid.UUID) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&keuangan.Pembayaran{}).
		Joins("JOIN tagihans ON tagihans.id = pembayarans.tagihan_id").
		Where("tagihans.asrama_id = ? AND pembayarans.status = ?", asramaID, keuangan.StatusPembayaranPending).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("menghitung pembayaran pending: %w", err)
	}
	return count, nil
}

func (r *Repository) CountInventarisRusak(ctx context.Context, asramaID uuid.UUID) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&inventaris.Inventaris{}).
		Where("asrama_id = ? AND kondisi IN ?", asramaID, []string{inventaris.KondisiRusakRingan, inventaris.KondisiRusakBerat}).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("menghitung inventaris rusak: %w", err)
	}
	return count, nil
}

func (r *Repository) CountKegiatanSejak(ctx context.Context, asramaID uuid.UUID, today string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&kegiatan.Kegiatan{}).
		Where("asrama_id = ? AND tanggal >= ?", asramaID, today).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("menghitung kegiatan terdekat: %w", err)
	}
	return count, nil
}
