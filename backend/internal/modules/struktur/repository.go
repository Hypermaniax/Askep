package struktur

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
	return query.Preload("Asrama")
}

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, page, perPage int) ([]StrukturOrganisasi, int64, error) {
	scope := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&StrukturOrganisasi{})
		if asramaID != nil {
			query = query.Where("asrama_id = ?", *asramaID)
		}
		return query
	}
	var total int64
	if err := scope().Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung struktur organisasi: %w", err)
	}
	var list []StrukturOrganisasi
	if err := r.preloads(scope()).Order("urutan ASC, jabatan ASC, id ASC").Offset((page - 1) * perPage).Limit(perPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca struktur organisasi: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*StrukturOrganisasi, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item StrukturOrganisasi
	result := r.preloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca struktur organisasi: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *StrukturOrganisasi) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat struktur organisasi: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&StrukturOrganisasi{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui struktur organisasi: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where("id = ?", id).Delete(&StrukturOrganisasi{}).Error; err != nil {
		return fmt.Errorf("menghapus struktur organisasi: %w", err)
	}
	return nil
}
