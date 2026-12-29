package tamu

import (
	"context"
	"fmt"
	"time"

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
	return query.Preload("Asrama").Preload("Warga").Preload("Pencatat")
}

func (r *Repository) filterScope(ctx context.Context, asramaID *uuid.UUID, filter Filter, waktuDari, waktuSampai *time.Time) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&Tamu{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if waktuDari != nil {
		query = query.Where("waktu_masuk >= ?", *waktuDari)
	}
	if waktuSampai != nil {
		query = query.Where("waktu_masuk < ?", *waktuSampai)
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_hp) LIKE ? OR LOWER(asal) LIKE ? OR LOWER(tujuan) LIKE ? OR LOWER(catatan) LIKE ?", pattern, pattern, pattern, pattern, pattern)
	}
	return query
}

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, filter Filter, waktuDari, waktuSampai *time.Time) ([]Tamu, int64, error) {
	var total int64
	if err := r.filterScope(ctx, asramaID, filter, waktuDari, waktuSampai).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung tamu: %w", err)
	}
	query := r.filterScope(ctx, asramaID, filter, waktuDari, waktuSampai)
	var list []Tamu
	if err := r.preloads(query).Order("waktu_masuk DESC, id DESC").Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca tamu: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Tamu, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Tamu
	result := r.preloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca tamu: %w", result.Error)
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
		Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca penghuni aktif: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) ListActiveWarga(ctx context.Context, asramaID *uuid.UUID) ([]warga.Penghuni, error) {
	asramaSub := r.db.WithContext(ctx).Table("asramas").Select("id").Where("is_active = ?", true)
	userSub := r.db.WithContext(ctx).Table("users").Select("id").Where("is_active = ?", true)
	query := r.db.WithContext(ctx).
		Where("status = ?", warga.StatusPenghuniAktif).
		Where("asrama_id IN (?)", asramaSub).
		Where("user_id IN (?)", userSub)
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	var list []warga.Penghuni
	if err := query.Preload("User").Preload("Kamar").Preload("Asrama").Order("asrama_id ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca warga aktif: %w", err)
	}
	return list, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Tamu) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat tamu: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Tamu{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui tamu: %w", err)
	}
	return nil
}
