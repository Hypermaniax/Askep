package berita

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"askep/backend/internal/modules/asrama"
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

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, includeDrafts bool, now time.Time, filter Filter) ([]Berita, int64, error) {
	apply := func(query *gorm.DB) *gorm.DB {
		query = query.Model(&Berita{})
		if asramaID != nil {
			query = query.Where("asrama_id = ?", *asramaID)
		}
		if !includeDrafts {
			query = query.Where("is_published = ? AND published_at IS NOT NULL AND published_at <= ?", true, now)
		}
		if filter.IsPublished != nil {
			query = query.Where("is_published = ?", *filter.IsPublished)
		}
		if filter.Kategori != "" {
			query = query.Where("LOWER(kategori) = ?", filter.Kategori)
		}
		if filter.Q != "" {
			pattern := "%" + filter.Q + "%"
			query = query.Where("LOWER(judul) LIKE ? OR LOWER(slug) LIKE ? OR LOWER(COALESCE(ringkasan, '')) LIKE ? OR LOWER(isi) LIKE ?", pattern, pattern, pattern, pattern)
		}
		return query
	}
	var total int64
	if err := apply(r.db.WithContext(ctx)).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung berita: %w", err)
	}
	var list []Berita
	if err := apply(r.db.WithContext(ctx)).Preload("Asrama").
		Order("created_at DESC, id DESC").
		Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca berita: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Berita, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Berita
	result := query.Preload("Asrama").Preload("Pembuat").Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca berita: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) SlugExists(ctx context.Context, tx *gorm.DB, slug string, excludeID *uuid.UUID) (bool, error) {
	query := r.conn(tx).WithContext(ctx).Model(&Berita{}).Where("slug = ?", slug)
	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return false, fmt.Errorf("memeriksa slug berita: %w", err)
	}
	return total > 0, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Berita) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat berita: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Berita{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui berita: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where("id = ?", id).Delete(&Berita{}).Error; err != nil {
		return fmt.Errorf("menghapus berita: %w", err)
	}
	return nil
}

func (r *Repository) ListPublic(ctx context.Context, now time.Time, filter PublicFilter) ([]Berita, int64, error) {
	apply := func(query *gorm.DB) *gorm.DB {
		query = query.Model(&Berita{}).Where("is_published = ? AND published_at IS NOT NULL AND published_at <= ?", true, now)
		if filter.AsramaID != nil {
			query = query.Where("asrama_id = ?", *filter.AsramaID)
		}
		if filter.Kategori != "" {
			query = query.Where("LOWER(kategori) = ?", filter.Kategori)
		}
		return query
	}
	var total int64
	if err := apply(r.db.WithContext(ctx)).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung berita publik: %w", err)
	}
	var list []Berita
	if err := apply(r.db.WithContext(ctx)).Preload("Asrama").
		Order("published_at DESC, id DESC").
		Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca berita publik: %w", err)
	}
	return list, total, nil
}

func (r *Repository) PublicFilterOptions(ctx context.Context, now time.Time) ([]string, []asrama.Asrama, error) {
	db := r.db.WithContext(ctx).Model(&Berita{}).
		Where("is_published = ? AND published_at IS NOT NULL AND published_at <= ?", true, now)
	var rawKategori []string
	if err := db.Session(&gorm.Session{}).Where("kategori IS NOT NULL AND kategori <> ''").
		Distinct("kategori").Order("kategori ASC").Pluck("kategori", &rawKategori).Error; err != nil {
		return nil, nil, fmt.Errorf("membaca kategori publik: %w", err)
	}
	seen := make(map[string]string, len(rawKategori))
	for _, value := range rawKategori {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, ok := seen[key]; !ok {
			seen[key] = trimmed
		}
	}
	kategori := make([]string, 0, len(seen))
	for _, value := range seen {
		kategori = append(kategori, value)
	}
	sort.Slice(kategori, func(i, j int) bool {
		left, right := strings.ToLower(kategori[i]), strings.ToLower(kategori[j])
		if left == right {
			return kategori[i] < kategori[j]
		}
		return left < right
	})
	var asramaIDs []uuid.UUID
	if err := db.Session(&gorm.Session{}).Distinct("asrama_id").Pluck("asrama_id", &asramaIDs).Error; err != nil {
		return nil, nil, fmt.Errorf("membaca asrama publik: %w", err)
	}
	var asramaList []asrama.Asrama
	if len(asramaIDs) > 0 {
		if err := r.db.WithContext(ctx).Where("id IN ?", asramaIDs).Order("nama ASC, id ASC").Find(&asramaList).Error; err != nil {
			return nil, nil, fmt.Errorf("membaca data asrama publik: %w", err)
		}
	}
	return kategori, asramaList, nil
}

func (r *Repository) FindPublicBySlug(ctx context.Context, slug string, now time.Time) (*Berita, error) {
	var item Berita
	result := r.db.WithContext(ctx).
		Where("slug = ? AND is_published = ? AND published_at IS NOT NULL AND published_at <= ?", slug, true, now).
		Preload("Asrama").Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca berita publik: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}
