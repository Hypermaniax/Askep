package impor

import (
	"context"
	"fmt"
	"strings"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kamar"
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

func (r *Repository) FindAsrama(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*asrama.Asrama, error) {
	var item asrama.Asrama
	result := r.conn(tx).WithContext(ctx).Where(&asrama.Asrama{ID: id}).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca asrama: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) LockKamarsByKode(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID, kodes []string) ([]kamar.Kamar, error) {
	if len(kodes) == 0 {
		return nil, nil
	}
	var list []kamar.Kamar
	if err := tx.WithContext(ctx).
		Where("asrama_id = ? AND kode IN ?", asramaID, kodes).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Order("id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("mengunci kamar: %w", err)
	}
	return list, nil
}

func (r *Repository) FindKamarByKode(ctx context.Context, tx *gorm.DB, asramaID uuid.UUID, kode string) (*kamar.Kamar, error) {
	var item kamar.Kamar
	result := r.conn(tx).WithContext(ctx).
		Where("asrama_id = ? AND kode = ?", asramaID, kode).
		Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca kamar: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

type occupancyRow struct {
	KamarID uuid.UUID
	Total   int64
}

func (r *Repository) CountActiveByKamar(ctx context.Context, tx *gorm.DB, kamarIDs []uuid.UUID) (map[uuid.UUID]int64, error) {
	result := make(map[uuid.UUID]int64, len(kamarIDs))
	if len(kamarIDs) == 0 {
		return result, nil
	}
	var rows []occupancyRow
	if err := r.conn(tx).WithContext(ctx).Model(&warga.Penghuni{}).
		Select("kamar_id, COUNT(*) AS total").
		Where("kamar_id IN ? AND status = ?", kamarIDs, warga.StatusPenghuniAktif).
		Group("kamar_id").Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("menghitung penghuni kamar: %w", err)
	}
	for _, row := range rows {
		result[row.KamarID] = row.Total
	}
	return result, nil
}

func (r *Repository) FindExistingEmails(ctx context.Context, tx *gorm.DB, emails []string) (map[string]struct{}, error) {
	result := make(map[string]struct{}, len(emails))
	if len(emails) == 0 {
		return result, nil
	}
	var stored []string
	if err := r.conn(tx).WithContext(ctx).Model(&auth.User{}).
		Where("LOWER(email) IN ?", emails).
		Pluck("email", &stored).Error; err != nil {
		return nil, fmt.Errorf("memeriksa email pengguna: %w", err)
	}
	for _, email := range stored {
		result[strings.ToLower(strings.TrimSpace(email))] = struct{}{}
	}
	return result, nil
}

func (r *Repository) CreateUser(ctx context.Context, tx *gorm.DB, item *auth.User) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat pengguna: %w", err)
	}
	return nil
}

func (r *Repository) CreatePenghuni(ctx context.Context, tx *gorm.DB, item *warga.Penghuni) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat penghuni: %w", err)
	}
	return nil
}

func (r *Repository) CreateInventaris(ctx context.Context, tx *gorm.DB, item *inventaris.Inventaris) error {
	if err := r.conn(tx).WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("membuat inventaris: %w", err)
	}
	return nil
}

func (r *Repository) ListExportWarga(ctx context.Context, asramaID uuid.UUID, filter ExportWargaFilter) ([]warga.Penghuni, error) {
	query := r.db.WithContext(ctx).Model(&warga.Penghuni{}).Where("asrama_id = ?", asramaID)
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.KamarID != nil {
		query = query.Where("kamar_id = ?", *filter.KamarID)
	}
	if filter.Q != "" {
		pattern := "%" + strings.ToLower(filter.Q) + "%"
		sub := r.db.Model(&auth.User{}).Select("id").Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
		query = query.Where("user_id IN (?)", sub)
	}
	var list []warga.Penghuni
	if err := query.
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, nama, email, no_hp, jenis_kelamin, asal_daerah, status_pelajar, is_active")
		}).
		Preload("Kamar", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, kode")
		}).
		Order("created_at DESC, id DESC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca warga untuk ekspor: %w", err)
	}
	return list, nil
}

func (r *Repository) ListExportInventaris(ctx context.Context, asramaID uuid.UUID, filter ExportInventarisFilter) ([]inventaris.Inventaris, error) {
	query := r.db.WithContext(ctx).Model(&inventaris.Inventaris{}).Where("asrama_id = ?", asramaID)
	if filter.KamarID != nil {
		query = query.Where("kamar_id = ?", *filter.KamarID)
	}
	switch filter.Lokasi {
	case "umum":
		query = query.Where("kamar_id IS NULL")
	case "kamar":
		query = query.Where("kamar_id IS NOT NULL")
	}
	if filter.Kategori != "" {
		query = query.Where("LOWER(kategori) = ?", strings.ToLower(filter.Kategori))
	}
	if filter.Kondisi != "" {
		query = query.Where("kondisi = ?", filter.Kondisi)
	}
	if filter.Q != "" {
		pattern := "%" + strings.ToLower(filter.Q) + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(kategori) LIKE ? OR LOWER(catatan) LIKE ?", pattern, pattern, pattern)
	}
	var list []inventaris.Inventaris
	if err := query.
		Preload("Kamar", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, kode")
		}).
		Order(inventarisOrder(filter.Sort)).Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca inventaris untuk ekspor: %w", err)
	}
	return list, nil
}

func inventarisOrder(sort string) string {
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
