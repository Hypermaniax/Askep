package laporan

import (
	"context"
	"fmt"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kegiatan"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/modules/tamu"
	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func selectUserBrief(db *gorm.DB) *gorm.DB {
	return db.Select("id", "nama", "email", "no_hp", "asal_daerah", "jenis_kelamin", "status_pelajar")
}

func selectAsramaBrief(db *gorm.DB) *gorm.DB {
	return db.Select("id", "nama")
}

func selectKamarBrief(db *gorm.DB) *gorm.DB {
	return db.Select("id", "kode")
}

func (r *Repository) FindAsrama(ctx context.Context, id uuid.UUID) (*asrama.Asrama, error) {
	var item asrama.Asrama
	result := r.db.WithContext(ctx).Select("id", "nama").Where(&asrama.Asrama{ID: id}).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, fmt.Errorf("membaca asrama laporan: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &item, nil
}

func (r *Repository) ListPenghuni(ctx context.Context, asramaID *uuid.UUID, status string, checkInRange dateRange) ([]warga.Penghuni, error) {
	query := r.db.WithContext(ctx).Model(&warga.Penghuni{}).
		Preload("User", selectUserBrief).
		Preload("Kamar", selectKamarBrief).
		Preload("Asrama", selectAsramaBrief)
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if checkInRange.From != nil {
		query = query.Where("check_in_at >= ?", *checkInRange.From)
	}
	if checkInRange.To != nil {
		query = query.Where("check_in_at < ?", *checkInRange.To)
	}
	var list []warga.Penghuni
	if err := query.Order("asrama_id ASC, check_in_at DESC, id DESC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca laporan penghuni: %w", err)
	}
	return list, nil
}

func (r *Repository) ListTagihan(ctx context.Context, asramaID *uuid.UUID, periode string) ([]keuangan.Tagihan, error) {
	query := r.db.WithContext(ctx).Model(&keuangan.Tagihan{}).
		Preload("Asrama", selectAsramaBrief).
		Preload("Penghuni.User", selectUserBrief).
		Preload("Penghuni.Kamar", selectKamarBrief)
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if periode != "" {
		query = query.Where("periode = ?", periode)
	}
	var list []keuangan.Tagihan
	if err := query.Order("asrama_id ASC, periode ASC, created_at ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca laporan tagihan: %w", err)
	}
	return list, nil
}

func (r *Repository) ListPembayaran(ctx context.Context, asramaID *uuid.UUID, periode string) ([]keuangan.Pembayaran, error) {
	query := r.db.WithContext(ctx).Model(&keuangan.Pembayaran{}).
		Preload("Tagihan", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "asrama_id", "penghuni_id", "periode")
		}).
		Preload("Tagihan.Asrama", selectAsramaBrief).
		Preload("Tagihan.Penghuni.User", selectUserBrief)
	if asramaID != nil || periode != "" {
		sub := r.db.Model(&keuangan.Tagihan{}).Select("id")
		if asramaID != nil {
			sub = sub.Where("asrama_id = ?", *asramaID)
		}
		if periode != "" {
			sub = sub.Where("periode = ?", periode)
		}
		query = query.Where("tagihan_id IN (?)", sub)
	}
	var list []keuangan.Pembayaran
	if err := query.Order("created_at ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca laporan pembayaran: %w", err)
	}
	return list, nil
}

func (r *Repository) ListInventaris(ctx context.Context, asramaID *uuid.UUID, kondisi string) ([]inventaris.Inventaris, error) {
	query := r.db.WithContext(ctx).Model(&inventaris.Inventaris{}).
		Preload("Asrama", selectAsramaBrief).
		Preload("Kamar", selectKamarBrief)
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if kondisi != "" {
		query = query.Where("kondisi = ?", kondisi)
	}
	var list []inventaris.Inventaris
	if err := query.Order("asrama_id ASC, nama ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca laporan inventaris: %w", err)
	}
	return list, nil
}

func (r *Repository) ListKegiatan(ctx context.Context, asramaID *uuid.UUID, dari, sampai string, kegiatanID *uuid.UUID) ([]kegiatan.Kegiatan, error) {
	query := r.db.WithContext(ctx).Model(&kegiatan.Kegiatan{}).
		Preload("Asrama", selectAsramaBrief)
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if dari != "" {
		query = query.Where("tanggal >= ?", dari)
	}
	if sampai != "" {
		query = query.Where("tanggal <= ?", sampai)
	}
	if kegiatanID != nil {
		query = query.Where("id = ?", *kegiatanID)
	}
	var list []kegiatan.Kegiatan
	if err := query.Order("tanggal ASC, waktu_mulai ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca laporan kegiatan: %w", err)
	}
	return list, nil
}

func (r *Repository) ListAbsensi(ctx context.Context, kegiatanIDs []uuid.UUID) ([]kegiatan.AbsensiKegiatan, error) {
	if len(kegiatanIDs) == 0 {
		return []kegiatan.AbsensiKegiatan{}, nil
	}
	var list []kegiatan.AbsensiKegiatan
	if err := r.db.WithContext(ctx).Where("kegiatan_id IN ?", kegiatanIDs).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "nama")
		}).
		Order("kegiatan_id ASC, dicatat_at ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca laporan absensi: %w", err)
	}
	return list, nil
}

func (r *Repository) ListTamu(ctx context.Context, asramaID *uuid.UUID, waktuRange dateRange) ([]tamu.Tamu, error) {
	query := r.db.WithContext(ctx).Model(&tamu.Tamu{}).
		Preload("Asrama", selectAsramaBrief).
		Preload("Warga", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "nama")
		})
	if asramaID != nil {
		query = query.Where("asrama_id = ?", *asramaID)
	}
	if waktuRange.From != nil {
		query = query.Where("waktu_masuk >= ?", *waktuRange.From)
	}
	if waktuRange.To != nil {
		query = query.Where("waktu_masuk < ?", *waktuRange.To)
	}
	var list []tamu.Tamu
	if err := query.Order("waktu_masuk DESC, id DESC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("membaca laporan tamu: %w", err)
	}
	return list, nil
}
