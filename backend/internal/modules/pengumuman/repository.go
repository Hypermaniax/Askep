package pengumuman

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

func (r *Repository) preloads(query *gorm.DB) *gorm.DB {
	return query.Preload("Asrama").Preload("Pembuat")
}

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, includeDrafts bool, page, perPage int) ([]Pengumuman, int64, error) {
	scope := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&Pengumuman{})
		if asramaID != nil {
			query = query.Where("asrama_id = ?", *asramaID)
		}
		if !includeDrafts {
			query = query.Where("is_published = ?", true)
		}
		return query
	}
	var total int64
	if err := scope().Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung pengumuman: %w", err)
	}
	var list []Pengumuman
	if err := r.preloads(scope()).Order("created_at DESC, id DESC").Offset((page - 1) * perPage).Limit(perPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca pengumuman: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Pengumuman, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Pengumuman
	result := r.preloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pengumuman: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Pengumuman) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat pengumuman: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Pengumuman{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui pengumuman: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where("id = ?", id).Delete(&Pengumuman{}).Error; err != nil {
		return fmt.Errorf("menghapus pengumuman: %w", err)
	}
	return nil
}
