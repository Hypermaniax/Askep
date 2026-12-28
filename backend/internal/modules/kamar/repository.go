package kamar

import (
	"context"
	"fmt"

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

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, filter KamarFilter) ([]Kamar, int64, error) {
	base := r.db.WithContext(ctx).Model(&Kamar{})
	if asramaID != nil {
		base = base.Where(&Kamar{AsramaID: *asramaID})
	}
	if filter.Aktif != nil {
		base = base.Where(&Kamar{IsActive: *filter.Aktif})
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		base = base.Where("LOWER(kode) LIKE ? OR LOWER(keterangan) LIKE ?", pattern, pattern)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung kamar: %w", err)
	}
	query := r.db.WithContext(ctx).Where(&Kamar{})
	if asramaID != nil {
		query = query.Where(&Kamar{AsramaID: *asramaID})
	}
	if filter.Aktif != nil {
		query = query.Where(&Kamar{IsActive: *filter.Aktif})
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		query = query.Where("LOWER(kode) LIKE ? OR LOWER(keterangan) LIKE ?", pattern, pattern)
	}
	var list []Kamar
	if err := query.Order("kode ASC, id ASC").Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca kamar: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Kamar, error) {
	query := r.conn(tx).WithContext(ctx).Where(&Kamar{ID: id})
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Kamar
	result := query.Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca kamar: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) FindByKode(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID, kode string) (*Kamar, error) {
	var item Kamar
	result := r.conn(tx).WithContext(ctx).Where(&Kamar{AsramaID: asramaID, Kode: kode}).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca kode kamar: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Kamar) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat kamar: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Kamar{}).Where(&Kamar{ID: id}).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui kamar: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where(&Kamar{ID: id}).Delete(&Kamar{}).Error; err != nil {
		return fmt.Errorf("menghapus kamar: %w", err)
	}
	return nil
}

type occupancyRow struct {
	KamarID uuid.UUID
	Total   int64
}

func (r *Repository) CountOccupants(ctx context.Context, kamarIDs []uuid.UUID) (map[uuid.UUID]int64, error) {
	result := make(map[uuid.UUID]int64, len(kamarIDs))
	if len(kamarIDs) == 0 {
		return result, nil
	}
	var rows []occupancyRow
	if err := r.db.WithContext(ctx).Table("penghuni").
		Select("kamar_id, COUNT(*) AS total").
		Where("kamar_id IN ? AND status = ?", kamarIDs, "active").
		Group("kamar_id").Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("menghitung penghuni kamar: %w", err)
	}
	for _, row := range rows {
		result[row.KamarID] = row.Total
	}
	return result, nil
}

func (r *Repository) CountActiveOccupants(ctx context.Context, tx *gorm.DB, kamarID uuid.UUID) (int64, error) {
	var total int64
	if err := r.conn(tx).WithContext(ctx).Table("penghuni").
		Where("kamar_id = ? AND status = ?", kamarID, "active").Count(&total).Error; err != nil {
		return 0, fmt.Errorf("menghitung penghuni aktif kamar: %w", err)
	}
	return total, nil
}

func (r *Repository) CountHistory(ctx context.Context, tx *gorm.DB, kamarID uuid.UUID) (int64, error) {
	var penghuniCount int64
	if err := r.conn(tx).WithContext(ctx).Table("penghuni").Where("kamar_id = ?", kamarID).Count(&penghuniCount).Error; err != nil {
		return 0, fmt.Errorf("menghitung riwayat penghuni kamar: %w", err)
	}
	var mutasiCount int64
	if err := r.conn(tx).WithContext(ctx).Table("mutasi_kamars").
		Where("kamar_asal_id = ? OR kamar_tujuan_id = ?", kamarID, kamarID).Count(&mutasiCount).Error; err != nil {
		return 0, fmt.Errorf("menghitung riwayat mutasi kamar: %w", err)
	}
	return penghuniCount + mutasiCount, nil
}
