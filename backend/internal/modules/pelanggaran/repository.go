package pelanggaran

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

func (r *Repository) preloads(query *gorm.DB) *gorm.DB {
	return query.Preload("Asrama").Preload("User").Preload("Pencatat")
}

func (r *Repository) scope(ctx context.Context, asramaID *uuid.UUID, filter Filter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&Pelanggaran{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if filter.UserID != nil {
		query = query.Where("user_id = ?", *filter.UserID)
	}
	if filter.Jenis != "" {
		query = query.Where("LOWER(jenis) = ?", filter.Jenis)
	}
	if filter.TanggalDari != "" {
		query = query.Where("tanggal >= ?", filter.TanggalDari)
	}
	if filter.TanggalSampai != "" {
		query = query.Where("tanggal <= ?", filter.TanggalSampai)
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		query = query.Where("LOWER(jenis) LIKE ? OR LOWER(deskripsi) LIKE ? OR LOWER(COALESCE(sanksi, '')) LIKE ?", pattern, pattern, pattern)
	}
	return query
}

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, filter Filter) ([]Pelanggaran, int64, error) {
	var total int64
	if err := r.scope(ctx, asramaID, filter).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung pelanggaran: %w", err)
	}
	query := r.scope(ctx, asramaID, filter)
	var list []Pelanggaran
	if err := r.preloads(query).Order("tanggal DESC, created_at DESC, id DESC").
		Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca pelanggaran: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Pelanggaran, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Pelanggaran
	result := r.preloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pelanggaran: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) FindActivePenghuni(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID) (*warga.Penghuni, error) {
	var item warga.Penghuni
	result := r.conn(tx).WithContext(ctx).
		Where("asrama_id = ? AND user_id = ? AND status = ?", asramaID, userID, warga.StatusPenghuniAktif).
		Preload("User").Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca warga aktif pelanggaran: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Pelanggaran) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat pelanggaran: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Pelanggaran{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui pelanggaran: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where("id = ?", id).Delete(&Pelanggaran{}).Error; err != nil {
		return fmt.Errorf("menghapus pelanggaran: %w", err)
	}
	return nil
}
