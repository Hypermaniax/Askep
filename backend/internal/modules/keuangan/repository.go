package keuangan

import (
	"context"
	"fmt"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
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

func (r *Repository) tagihanPreloads(query *gorm.DB) *gorm.DB {
	return query.
		Preload("Asrama").
		Preload("Penghuni.User").
		Preload("Penghuni.Kamar").
		Preload("Pembayaran", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC, id DESC")
		})
}

func (r *Repository) pembayaranPreloads(query *gorm.DB) *gorm.DB {
	return query.
		Preload("Tagihan.Asrama").
		Preload("Tagihan.Penghuni.User").
		Preload("Tagihan.Penghuni.Kamar")
}

func (r *Repository) tagihanScope(asramaID *uuid.UUID, userID *uuid.UUID, filter TagihanFilter) *gorm.DB {
	query := r.db.Model(&Tagihan{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if userID != nil {
		penghuniSub := r.db.Model(&warga.Penghuni{}).Select("id").Where("user_id = ?", *userID)
		query = query.Where("penghuni_id IN (?)", penghuniSub)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Periode != "" {
		query = query.Where("periode = ?", filter.Periode)
	}
	if filter.Warga != "" {
		pattern := "%" + filter.Warga + "%"
		userSub := r.db.Model(&auth.User{}).Select("id").Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
		penghuniSub := r.db.Model(&warga.Penghuni{}).Select("id").Where("user_id IN (?)", userSub)
		query = query.Where("penghuni_id IN (?)", penghuniSub)
	}
	return query
}

func (r *Repository) ListTagihan(ctx context.Context, asramaID *uuid.UUID, userID *uuid.UUID, filter TagihanFilter) ([]Tagihan, int64, error) {
	var total int64
	if err := r.tagihanScope(asramaID, userID, filter).WithContext(ctx).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung tagihan: %w", err)
	}
	var list []Tagihan
	query := r.db.WithContext(ctx).Model(&Tagihan{})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if userID != nil {
		penghuniSub := r.db.Model(&warga.Penghuni{}).Select("id").Where("user_id = ?", *userID)
		query = query.Where("penghuni_id IN (?)", penghuniSub)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Periode != "" {
		query = query.Where("periode = ?", filter.Periode)
	}
	if filter.Warga != "" {
		pattern := "%" + filter.Warga + "%"
		userSub := r.db.Model(&auth.User{}).Select("id").Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
		penghuniSub := r.db.Model(&warga.Penghuni{}).Select("id").Where("user_id IN (?)", userSub)
		query = query.Where("penghuni_id IN (?)", penghuniSub)
	}
	if err := r.tagihanPreloads(query).Order("created_at DESC, id DESC").Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca tagihan: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindTagihanByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Tagihan, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Tagihan
	result := r.tagihanPreloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca tagihan: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) CountPendingByTagihan(ctx context.Context, tx *gorm.DB, tagihanID uuid.UUID) (int64, error) {
	var total int64
	if err := r.conn(tx).WithContext(ctx).Model(&Pembayaran{}).
		Where("tagihan_id = ? AND status = ?", tagihanID, StatusPembayaranPending).
		Count(&total).Error; err != nil {
		return 0, fmt.Errorf("menghitung pembayaran pending: %w", err)
	}
	return total, nil
}

func (r *Repository) CreatePembayaran(ctx context.Context, tx *gorm.DB, item *Pembayaran) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat pembayaran: %w", err)
	}
	return nil
}

func (r *Repository) UpdateTagihan(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Tagihan{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui tagihan: %w", err)
	}
	return nil
}

func (r *Repository) UpdatePembayaran(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) error {
	if err := r.conn(tx).WithContext(ctx).Model(&Pembayaran{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("memperbarui pembayaran: %w", err)
	}
	return nil
}

func (r *Repository) pembayaranScope(asramaID *uuid.UUID, filter PembayaranFilter) *gorm.DB {
	tagihanSub := r.db.Model(&Tagihan{}).Select("id")
	if asramaID != nil {
		tagihanSub = tagihanSub.Where("asrama_id = ?", *asramaID)
	}
	if filter.Periode != "" {
		tagihanSub = tagihanSub.Where("periode = ?", filter.Periode)
	}
	if filter.Warga != "" {
		pattern := "%" + filter.Warga + "%"
		userSub := r.db.Model(&auth.User{}).Select("id").Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
		penghuniSub := r.db.Model(&warga.Penghuni{}).Select("id").Where("user_id IN (?)", userSub)
		tagihanSub = tagihanSub.Where("penghuni_id IN (?)", penghuniSub)
	}
	query := r.db.Model(&Pembayaran{})
	if asramaID != nil || filter.Periode != "" || filter.Warga != "" {
		query = query.Where("tagihan_id IN (?)", tagihanSub)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	return query
}

func (r *Repository) ListPembayaran(ctx context.Context, asramaID *uuid.UUID, filter PembayaranFilter) ([]Pembayaran, int64, error) {
	var total int64
	if err := r.pembayaranScope(asramaID, filter).WithContext(ctx).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("menghitung pembayaran: %w", err)
	}
	var list []Pembayaran
	query := r.db.WithContext(ctx).Model(&Pembayaran{})
	tagihanSub := r.db.Model(&Tagihan{}).Select("id")
	if asramaID != nil {
		tagihanSub = tagihanSub.Where("asrama_id = ?", *asramaID)
	}
	if filter.Periode != "" {
		tagihanSub = tagihanSub.Where("periode = ?", filter.Periode)
	}
	if filter.Warga != "" {
		pattern := "%" + filter.Warga + "%"
		userSub := r.db.Model(&auth.User{}).Select("id").Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
		penghuniSub := r.db.Model(&warga.Penghuni{}).Select("id").Where("user_id IN (?)", userSub)
		tagihanSub = tagihanSub.Where("penghuni_id IN (?)", penghuniSub)
	}
	if asramaID != nil || filter.Periode != "" || filter.Warga != "" {
		query = query.Where("tagihan_id IN (?)", tagihanSub)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if err := r.pembayaranPreloads(query).Order("created_at ASC, id ASC").Offset((filter.Page - 1) * filter.PerPage).Limit(filter.PerPage).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("membaca pembayaran: %w", err)
	}
	return list, total, nil
}

func (r *Repository) FindPembayaranByID(ctx context.Context, tx *gorm.DB, id uuid.UUID, lock bool) (*Pembayaran, error) {
	query := r.conn(tx).WithContext(ctx).Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var item Pembayaran
	result := r.pembayaranPreloads(query).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca pembayaran: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) ListAsramaAktifBerbayar(ctx context.Context) ([]asrama.Asrama, error) {
	var list []asrama.Asrama
	if err := r.db.WithContext(ctx).Where("is_active = ? AND iuran_nominal > ?", true, 0).Order("id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca asrama aktif: %w", err)
	}
	return list, nil
}

func (r *Repository) ListPenghuniAktifByAsrama(ctx context.Context, asramaID uuid.UUID) ([]warga.Penghuni, error) {
	var list []warga.Penghuni
	if err := r.db.WithContext(ctx).
		Where("asrama_id = ? AND status = ?", asramaID, warga.StatusPenghuniAktif).
		Order("id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca penghuni aktif: %w", err)
	}
	return list, nil
}

func (r *Repository) CreateTagihanBatch(ctx context.Context, tx *gorm.DB, items []Tagihan) (int64, error) {
	if len(items) == 0 {
		return 0, nil
	}
	result := r.conn(tx).WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&items)
	if result.Error != nil {
		return 0, fmt.Errorf("membuat tagihan: %w", result.Error)
	}
	return result.RowsAffected, nil
}
