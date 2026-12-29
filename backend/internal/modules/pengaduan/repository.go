package pengaduan

import (
	"context"
	"fmt"
	"time"

	"askep/backend/internal/modules/kamar"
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
	return query.Preload("Asrama").Preload("Kamar").Preload("Pelapor").Preload("Penangan")
}

func (r *Repository) scope(ctx context.Context, asramaID *uuid.UUID, filter Filter, waktuDari, waktuSampai *time.Time) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&Pengaduan{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Kategori != "" {
		query = query.Where("LOWER(kategori) = ?", filter.Kategori)
	}
	if filter.KamarID != nil {
		query = query.Where("kamar_id = ?", *filter.KamarID)
	}
	if waktuDari != nil {
		query = query.Where("created_at >= ?", *waktuDari)
	}
	if waktuSampai != nil {
		query = query.Where("created_at < ?", *waktuSampai)
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		query = query.Where("LOWER(judul) LIKE ? OR LOWER(kategori) LIKE ? OR LOWER(deskripsi) LIKE ?", pattern, pattern, pattern)
	}
	return query
}

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, filter Filter, waktuDari, waktuSampai *time.Time) ([]Pengaduan, int64, error) {
	var total int64
	if err := r.scope(ctx, asramaID, filter, waktuDari, waktuSampai).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung pengaduan: %w", err)
	}
	query := r.scope(ctx, asramaID, filter, waktuDari, waktuSampai)
	var list []Pengaduan
	if err := r.preloads(query).Order("created_at DESC, id DESC").
		Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca pengaduan: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Pengaduan, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Pengaduan
	result := r.preloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pengaduan: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) FindKamarByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*kamar.Kamar, error) {
	var item kamar.Kamar
	result := r.conn(tx).WithContext(ctx).Where("id = ?", id).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca kamar pengaduan: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Pengaduan) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat pengaduan: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Pengaduan{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui pengaduan: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where("id = ?", id).Delete(&Pengaduan{}).Error; err != nil {
		return fmt.Errorf("menghapus pengaduan: %w", err)
	}
	return nil
}
