package database

import (
	"context"
	"fmt"

	"askep/backend/internal/audit"
	"askep/backend/internal/config"
	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/berita"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kamar"
	"askep/backend/internal/modules/kegiatan"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/modules/pelanggaran"
	"askep/backend/internal/modules/peminjaman"
	"askep/backend/internal/modules/pendaftaran"
	"askep/backend/internal/modules/pengaduan"
	"askep/backend/internal/modules/pengumuman"
	"askep/backend/internal/modules/rbac"
	"askep/backend/internal/modules/struktur"
	"askep/backend/internal/modules/tamu"
	"askep/backend/internal/modules/warga"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	maxOpenConnections = 10
	maxIdleConnections = 5
)

func Connect(ctx context.Context, cfg config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, fmt.Errorf("membuka koneksi database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("mengambil koneksi SQL: %w", err)
	}
	sqlDB.SetMaxOpenConns(maxOpenConnections)
	sqlDB.SetMaxIdleConns(maxIdleConnections)

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

func Migrate(ctx context.Context, db *gorm.DB) error {
	if err := db.WithContext(ctx).AutoMigrate(
		&asrama.Asrama{},
		&auth.User{},
		&auth.Session{},
		&rbac.Menu{},
		&rbac.Role{},
		&rbac.RoleMenu{},
		&rbac.UserRole{},
		&kamar.Kamar{},
		&inventaris.Inventaris{},
		&warga.Penghuni{},
		&warga.MutasiKamar{},
		&kegiatan.Kegiatan{},
		&kegiatan.AbsensiKegiatan{},
		&tamu.Tamu{},
		&pengaduan.Pengaduan{},
		&pelanggaran.Pelanggaran{},
		&pengumuman.Pengumuman{},
		&berita.Berita{},
		&peminjaman.Area{},
		&peminjaman.PeminjamanArea{},
		&struktur.StrukturOrganisasi{},
		&keuangan.Tagihan{},
		&keuangan.Pembayaran{},
		&pendaftaran.Pendaftaran{},
		&pendaftaran.DokumenPendaftaran{},
		&audit.Log{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	return nil
}

func Seed(ctx context.Context, db *gorm.DB, cfg config.Config) error {
	if err := rbac.SeedMenus(ctx, db); err != nil {
		return fmt.Errorf("seed menu: %w", err)
	}
	if err := rbac.SeedAccess(ctx, db, cfg.SeedSuperAdminEmail, cfg.SeedSuperAdminPassword); err != nil {
		return fmt.Errorf("seed akses: %w", err)
	}
	return nil
}

func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
