package asrama

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) conn(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *Repository) List(ctx context.Context, onlyActive bool) ([]Asrama, error) {
	var list []Asrama
	query := r.db.WithContext(ctx)
	if onlyActive {
		query = query.Where(&Asrama{IsActive: true})
	}
	if err := query.Order("nama ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca daftar asrama: %w", err)
	}
	return list, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*Asrama, error) {
	var item Asrama
	result := r.conn(tx).WithContext(ctx).Where(&Asrama{ID: id}).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca asrama: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Asrama) error {
	if err := r.conn(tx).WithContext(ctx).Select("*").Create(item).Error; err != nil {
		return fmt.Errorf("membuat asrama: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Asrama{}).Where(&Asrama{ID: id}).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui asrama: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	if err := r.conn(tx).WithContext(ctx).Where(&Asrama{ID: id}).Delete(&Asrama{}).Error; err != nil {
		return fmt.Errorf("menghapus asrama: %w", err)
	}
	return nil
}
