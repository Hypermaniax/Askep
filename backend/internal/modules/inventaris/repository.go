package inventaris

import (
	"context"
	"fmt"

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
	return query.Preload("Asrama").Preload("Kamar")
}

func (r *Repository) scope(ctx context.Context, asramaID *uuid.UUID, filter Filter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&Inventaris{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if filter.KamarID != nil {
		query = query.Where("kamar_id = ?", *filter.KamarID)
	}
	if filter.Lokasi == "umum" {
		query = query.Where("kamar_id IS NULL")
	}
	if filter.Lokasi == "kamar" {
		query = query.Where("kamar_id IS NOT NULL")
	}
	if filter.Kategori != "" {
		query = query.Where("LOWER(kategori) = ?", filter.Kategori)
	}
	if filter.Kondisi != "" {
		query = query.Where("kondisi = ?", filter.Kondisi)
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(kategori) LIKE ? OR LOWER(catatan) LIKE ?", pattern, pattern, pattern)
	}
	return query
}

func orderClause(sort string) string {
	switch sort {
	case "nama_desc":
		return "nama DESC, id ASC"
	case "terbaru":
		return "created_at DESC, id DESC"
	case "terlama":
		return "created_at ASC, id ASC"
	default:
		return "nama ASC, id ASC"
	}
}

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, filter Filter) ([]Inventaris, int64, error) {
	var total int64
	if err := r.scope(ctx, asramaID, filter).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung inventaris: %w", err)
	}
	query := r.db.WithContext(ctx).Model(&Inventaris{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if filter.KamarID != nil {
		query = query.Where("kamar_id = ?", *filter.KamarID)
	}
	if filter.Lokasi == "umum" {
		query = query.Where("kamar_id IS NULL")
	}
	if filter.Lokasi == "kamar" {
		query = query.Where("kamar_id IS NOT NULL")
	}
	if filter.Kategori != "" {
		query = query.Where("LOWER(kategori) = ?", filter.Kategori)
	}
	if filter.Kondisi != "" {
		query = query.Where("kondisi = ?", filter.Kondisi)
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(kategori) LIKE ? OR LOWER(catatan) LIKE ?", pattern, pattern, pattern)
	}
	var list []Inventaris
	if err := r.preloads(query).Order(orderClause(filter.Sort)).Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca inventaris: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Inventaris, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Inventaris
	result := r.preloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca inventaris: %w", result.Error)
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
		return nil, fmt.Errorf("membaca kamar: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Inventaris) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat inventaris: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Inventaris{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui inventaris: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where("id = ?", id).Delete(&Inventaris{}).Error; err != nil {
		return fmt.Errorf("menghapus inventaris: %w", err)
	}
	return nil
}

func (r *Repository) ListActiveKamar(ctx context.Context, asramaID *uuid.UUID) ([]kamar.Kamar, error) {
	asramaSub := r.db.WithContext(ctx).Table("asramas").Select("id").Where("is_active = ?", true)
	query := r.db.WithContext(ctx).Where("is_active = ?", true).Where("asrama_id IN (?)", asramaSub)
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	var list []kamar.Kamar
	if err := query.Preload("Asrama").Order("asrama_id ASC, kode ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca kamar aktif: %w", err)
	}
	return list, nil
}
