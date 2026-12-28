package warga

import (
	"context"
	"fmt"

	"askep/backend/internal/modules/auth"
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
	return query.Preload("User").Preload("Kamar").Preload("Asrama")
}

func (r *Repository) List(ctx context.Context, asramaID *uuid.UUID, filter Filter) ([]Penghuni, int64, error) {
	base := r.db.WithContext(ctx).Model(&Penghuni{})
	if asramaID != nil {
		base = base.Where(&Penghuni{AsramaID: *asramaID})
	}
	if filter.Status != "" {
		base = base.Where(&Penghuni{Status: filter.Status})
	}
	if filter.KamarID != nil {
		base = base.Where(&Penghuni{KamarID: filter.KamarID})
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		sub := r.db.Model(&auth.User{}).Select("id").Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
		base = base.Where("user_id IN (?)", sub)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung warga: %w", err)
	}
	query := r.db.WithContext(ctx).Where(&Penghuni{})
	if asramaID != nil {
		query = query.Where(&Penghuni{AsramaID: *asramaID})
	}
	if filter.Status != "" {
		query = query.Where(&Penghuni{Status: filter.Status})
	}
	if filter.KamarID != nil {
		query = query.Where(&Penghuni{KamarID: filter.KamarID})
	}
	if filter.Q != "" {
		pattern := "%" + filter.Q + "%"
		sub := r.db.Model(&auth.User{}).Select("id").Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
		query = query.Where("user_id IN (?)", sub)
	}
	var list []Penghuni
	if err := r.preloads(query).Order("created_at DESC, id DESC").Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca warga: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Penghuni, error) {
	query := r.conn(tx).WithContext(ctx).Where(&Penghuni{ID: id})
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Penghuni
	result := r.preloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca penghuni: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) FindActiveByUserAsrama(ctx context.Context, tx *gorm.DB, asramaID, userID uuid.UUID, lock bool) (*Penghuni, error) {
	query := r.conn(tx).WithContext(ctx).Where(&Penghuni{AsramaID: asramaID, UserID: userID, Status: StatusPenghuniAktif})
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Penghuni
	result := r.preloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca penghuni aktif: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) FindUserByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*auth.User, error) {
	var user auth.User
	result := r.conn(tx).WithContext(ctx).Where(&auth.User{ID: id}).Limit(1).Find(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pengguna: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &user, nil
}

func (r *Repository) FindKamarByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*kamar.Kamar, error) {
	query := r.conn(tx).WithContext(ctx).Where(&kamar.Kamar{ID: id})
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item kamar.Kamar
	result := query.Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca kamar: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) LockKamars(ctx context.Context, tx *gorm.DB, ids []uuid.UUID) ([]kamar.Kamar, error) {
	var list []kamar.Kamar
	if err := tx.WithContext(ctx).Where("id IN ?", ids).Clauses(clause.Locking{Strength: "UPDATE"}).Order("id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("mengunci kamar: %w", err)
	}
	return list, nil
}

func (r *Repository) CountActiveInKamar(ctx context.Context, tx *gorm.DB, kamarID uuid.UUID) (int64, error) {
	var total int64
	if err := r.conn(tx).WithContext(ctx).Model(&Penghuni{}).Where(&Penghuni{KamarID: &kamarID, Status: StatusPenghuniAktif}).Count(&total).Error; err != nil {
		return 0, fmt.Errorf("menghitung penghuni kamar: %w", err)
	}
	return total, nil
}

func (r *Repository) Create(ctx context.Context, tx *gorm.DB, item *Penghuni) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat penghuni: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Penghuni{}).Where(&Penghuni{ID: id}).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui penghuni: %w", err)
	}
	return nil
}

func (r *Repository) UpdateUserActive(ctx context.Context, tx *gorm.DB, userID uuid.UUID, active bool) error {
	if err := r.conn(tx).WithContext(ctx).Model(&auth.User{}).Where(&auth.User{ID: userID}).Updates(map[string]any{"is_active": active}).Error; err != nil {
		return fmt.Errorf("memperbarui status pengguna: %w", err)
	}
	return nil
}

func (r *Repository) CreateMutasi(ctx context.Context, tx *gorm.DB, item *MutasiKamar) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat mutasi kamar: %w", err)
	}
	return nil
}

func (r *Repository) ListMutasi(ctx context.Context, penghuniID uuid.UUID) ([]MutasiKamar, error) {
	var list []MutasiKamar
	if err := r.db.WithContext(ctx).Where(&MutasiKamar{PenghuniID: penghuniID}).
		Preload("KamarAsal").Preload("KamarTujuan").Preload("Pelaku").
		Order("created_at ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca riwayat mutasi kamar: %w", err)
	}
	return list, nil
}
