package kegiatan

import (
	"context"
	"fmt"

	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) conn(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, filter Filter) ([]Kegiatan, int64, error) {
	base := r.db.WithContext(ctx).Model(&Kegiatan{})
	if asramaID != nil {
		base = base.Where("asrama_id = ?", *asramaID)
	}
	if filter.TanggalDari != "" {
		base = base.Where("tanggal >= ?", filter.TanggalDari)
	}
	if filter.TanggalSampai != "" {
		base = base.Where("tanggal <= ?", filter.TanggalSampai)
	}
	if filter.TampilDiPublik != nil {
		base = base.Where("tampil_di_publik = ?", *filter.TampilDiPublik)
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		base = base.Where("LOWER(nama) LIKE ? OR LOWER(deskripsi) LIKE ? OR LOWER(COALESCE(lokasi, '')) LIKE ?", pattern, pattern, pattern)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung kegiatan: %w", err)
	}
	query := r.db.WithContext(ctx).Model(&Kegiatan{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if filter.TanggalDari != "" {
		query = query.Where("tanggal >= ?", filter.TanggalDari)
	}
	if filter.TanggalSampai != "" {
		query = query.Where("tanggal <= ?", filter.TanggalSampai)
	}
	if filter.TampilDiPublik != nil {
		query = query.Where("tampil_di_publik = ?", *filter.TampilDiPublik)
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(deskripsi) LIKE ? OR LOWER(COALESCE(lokasi, '')) LIKE ?", pattern, pattern, pattern)
	}
	var list []Kegiatan
	if err := query.Preload("Asrama").Order("tanggal DESC, waktu_mulai DESC, id DESC").Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca kegiatan: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Kegiatan, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Kegiatan
	result := query.Preload("Asrama").Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca kegiatan: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Kegiatan) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat kegiatan: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Kegiatan{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui kegiatan: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where("id = ?", id).Delete(&Kegiatan{}).Error; err != nil {
		return fmt.Errorf("menghapus kegiatan: %w", err)
	}
	return nil
}

func (r *Repository) CountAbsensi(ctx context.Context, tx *gorm.DB, kegiatanID uuid.UUID) (int64, error) {
	var total int64
	if err := r.conn(tx).WithContext(ctx).Model(&AbsensiKegiatan{}).Where("kegiatan_id = ?", kegiatanID).Count(&total).Error; err != nil {
		return 0, fmt.Errorf("menghitung absensi kegiatan: %w", err)
	}
	return total, nil
}

func (r *Repository) ListActiveWarga(ctx context.Context, asramaID uuid.UUID) ([]warga.Penghuni, error) {
	var list []warga.Penghuni
	if err := r.db.WithContext(ctx).
		Where("asrama_id = ? AND status = ?", asramaID, warga.StatusPenghuniAktif).
		Preload("User").Preload("Kamar").
		Order("id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca warga aktif: %w", err)
	}
	return list, nil
}

func (r *Repository) FindActivePenghuni(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) (*warga.Penghuni, error) {
	var item warga.Penghuni
	result := r.conn(tx).WithContext(ctx).
		Where("asrama_id = ? AND user_id = ? AND status = ?", asramaID, userID, warga.StatusPenghuniAktif).
		Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca penghuni aktif: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) ListAbsensiByKegiatan(ctx context.Context, kegiatanID uuid.UUID) ([]AbsensiKegiatan, error) {
	var list []AbsensiKegiatan
	if err := r.db.WithContext(ctx).Where("kegiatan_id = ?", kegiatanID).
		Preload("User").Preload("Pencatat").
		Order("dicatat_at ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca absensi kegiatan: %w", err)
	}
	return list, nil
}

func (r *Repository) ListAbsensiByUser(ctx context.Context, kegiatanIDs []uuid.UUID, userID uuid.UUID) (map[uuid.UUID]string, error) {
	result := make(map[uuid.UUID]string, len(kegiatanIDs))
	if len(kegiatanIDs) == 0 {
		return result, nil
	}
	var list []AbsensiKegiatan
	if err := r.db.WithContext(ctx).Where("kegiatan_id IN ? AND user_id = ?", kegiatanIDs, userID).Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca absensi milik warga: %w", err)
	}
	for i := range list {
		result[list[i].KegiatanID] = list[i].Status
	}
	return result, nil
}

func (r *Repository) FindAbsensi(ctx context.Context, tx *gorm.DB, kegiatanID, userID uuid.UUID) (*AbsensiKegiatan, error) {
	var item AbsensiKegiatan
	result := r.conn(tx).WithContext(ctx).Where("kegiatan_id = ? AND user_id = ?", kegiatanID, userID).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca absensi: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) FindAbsensiByID(ctx context.Context, id uuid.UUID) (*AbsensiKegiatan, error) {
	var item AbsensiKegiatan
	result := r.db.WithContext(ctx).Where("id = ?", id).Preload("User").Preload("Pencatat").Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca absensi: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) UpsertAbsensi(ctx context.Context, tx *gorm.DB, item *AbsensiKegiatan) error {
	updates := clause.Assignments(map[string]any{
		"status": item.Status, "dicatat_oleh": item.DicatatOleh,
		"dicatat_at": item.DicatatAt, "updated_at": item.UpdatedAt,
	})
	err := r.conn(tx).WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "kegiatan_id"}, {Name: "user_id"}},
		DoUpdates: updates,
	}).Create(item).Error
	if err != nil {
		return fmt.Errorf("menyimpan absensi: %w", err)
	}
	return nil
}

func (r *Repository) ListPublic(ctx context.Context, today string, filter PublicFilter) ([]Kegiatan, int64, error) {
	base := r.db.WithContext(ctx).Model(&Kegiatan{}).
		Where("tampil_di_publik = ? AND tanggal >= ?", true, today)
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung kegiatan publik: %w", err)
	}
	var list []Kegiatan
	err := r.db.WithContext(ctx).
		Where("tampil_di_publik = ? AND tanggal >= ?", true, today).
		Preload("Asrama").
		Order("tanggal ASC, waktu_mulai ASC, id ASC").
		Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).
		Find(&list).Error
	if err != nil {
		return nil, 0, fmt.Errorf("membaca kegiatan publik: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindPublicByID(ctx context.Context, id uuid.UUID, today string) (*Kegiatan, error) {
	var item Kegiatan
	result := r.db.WithContext(ctx).
		Where("id = ? AND tampil_di_publik = ? AND tanggal >= ?", id, true, today).
		Preload("Asrama").Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca kegiatan publik: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}
