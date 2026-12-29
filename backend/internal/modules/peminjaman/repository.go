package peminjaman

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

func (r *Repository) areaScope(ctx context.Context, asramaID *uuid.UUID, filter AreaFilter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&Area{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if filter.Jenis != "" {
		query = query.Where("LOWER(jenis) = ?", filter.Jenis)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	return query
}

func (r *Repository) ListAreas(ctx context.Context, asramaID *uuid.UUID, filter AreaFilter) ([]Area, int64, error) {
	var total int64
	if err := r.areaScope(ctx, asramaID, filter).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung area: %w", err)
	}
	var list []Area
	if err := r.areaScope(ctx, asramaID, filter).
		Preload("Asrama", func(db *gorm.DB) *gorm.DB { return db.Select("id", "nama") }).
		Order("nama ASC, id ASC").
		Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca area: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindAreaByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Area, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Area
	result := query.Preload("Asrama", func(db *gorm.DB) *gorm.DB { return db.Select("id", "nama") }).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca area: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) CreateArea(ctx context.Context, tx *gorm.DB, item *Area) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat area: %w", err)
	}
	return nil
}

func (r *Repository) UpdateArea(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Area{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui area: %w", err)
	}
	return nil
}

func (r *Repository) DeleteArea(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where("id = ?", id).Delete(&Area{}).Error; err != nil {
		return fmt.Errorf("menghapus area: %w", err)
	}
	return nil
}

func (r *Repository) CountPeminjamanByArea(ctx context.Context, tx *gorm.DB, areaID uuid.UUID) (int64, error) {
	var count int64
	if err := r.conn(tx).WithContext(ctx).Model(&PeminjamanArea{}).Where("area_id = ?", areaID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("menghitung riwayat peminjaman area: %w", err)
	}
	return count, nil
}

func (r *Repository) peminjamanScope(ctx context.Context, asramaID *uuid.UUID, filter PeminjamanFilter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&PeminjamanArea{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if filter.Tanggal != "" {
		query = query.Where("tanggal = ?", filter.Tanggal)
	}
	if filter.TanggalDari != "" {
		query = query.Where("tanggal >= ?", filter.TanggalDari)
	}
	if filter.TanggalSampai != "" {
		query = query.Where("tanggal <= ?", filter.TanggalSampai)
	}
	if filter.AreaID != nil {
		query = query.Where("area_id = ?", *filter.AreaID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		query = query.Where("LOWER(peminjam_nama) LIKE ? OR LOWER(keperluan) LIKE ? OR LOWER(COALESCE(catatan, '')) LIKE ?", pattern, pattern, pattern)
	}
	return query
}

func (r *Repository) preloadPeminjaman(query *gorm.DB) *gorm.DB {
	return query.
		Preload("Asrama", func(db *gorm.DB) *gorm.DB { return db.Select("id", "nama") }).
		Preload("Area", func(db *gorm.DB) *gorm.DB { return db.Select("id", "asrama_id", "nama", "jenis") }).
		Preload("Warga", func(db *gorm.DB) *gorm.DB { return db.Select("id", "nama") }).
		Preload("Pembuat", func(db *gorm.DB) *gorm.DB { return db.Select("id", "nama") })
}

func (r *Repository) ListPeminjaman(ctx context.Context, asramaID *uuid.UUID, filter PeminjamanFilter) ([]PeminjamanArea, int64, error) {
	var total int64
	if err := r.peminjamanScope(ctx, asramaID, filter).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung peminjaman area: %w", err)
	}
	var list []PeminjamanArea
	if err := r.preloadPeminjaman(r.peminjamanScope(ctx, asramaID, filter)).
		Order("tanggal ASC, jam_mulai ASC, id ASC").
		Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca peminjaman area: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindPeminjamanByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*PeminjamanArea, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item PeminjamanArea
	result := r.preloadPeminjaman(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca peminjaman area: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) ListBentrok(ctx context.Context, tx *gorm.DB, asramaID, areaID uuid.UUID, tanggal, jamMulai, jamSelesai string, excludeID *uuid.UUID) ([]PeminjamanArea, error) {
	query := r.conn(tx).WithContext(ctx).Model(&PeminjamanArea{}).
		Where("asrama_id = ? AND area_id = ? AND tanggal = ? AND status = ?", asramaID, areaID, tanggal, StatusDijadwalkan).
		Where("jam_mulai < ? AND jam_selesai > ?", jamSelesai, jamMulai)
	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}
	var list []PeminjamanArea
	if err := query.
		Preload("Area", func(db *gorm.DB) *gorm.DB { return db.Select("id", "asrama_id", "nama", "jenis") }).
		Order("jam_mulai ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("mencari bentrok peminjaman area: %w", err)
	}
	return list, nil
}

func (r *Repository) CreatePeminjaman(ctx context.Context, tx *gorm.DB, item *PeminjamanArea) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat peminjaman area: %w", err)
	}
	return nil
}

func (r *Repository) UpdatePeminjaman(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&PeminjamanArea{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui peminjaman area: %w", err)
	}
	return nil
}

func (r *Repository) FindActivePenghuni(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) (*warga.Penghuni, error) {
	var item warga.Penghuni
	result := r.conn(tx).WithContext(ctx).
		Where("asrama_id = ? AND user_id = ? AND status = ?", asramaID, userID, warga.StatusPenghuniAktif).
		Preload("User", func(db *gorm.DB) *gorm.DB { return db.Select("id", "nama", "is_active") }).
		Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca penghuni aktif peminjaman: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}
