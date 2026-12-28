package rbac

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MenuSeed struct {
	Kode       string
	Label      string
	Path       *string
	Ikon       *string
	Urutan     int
	ParentKode string
}

var MenuSeedDefinitions = []MenuSeed{
	{Kode: "dashboard", Label: "Dashboard", Path: strPtr("/dashboard"), Ikon: strPtr("layout-dashboard"), Urutan: 1},
	{Kode: "grup.data_asrama", Label: "Data Asrama", Ikon: strPtr("building-2"), Urutan: 2},
	{Kode: "pendaftaran", Label: "Pendaftaran", Path: strPtr("/pendaftaran"), Ikon: strPtr("file-text"), Urutan: 1, ParentKode: "grup.data_asrama"},
	{Kode: "data_warga", Label: "Data Warga", Path: strPtr("/data-warga"), Ikon: strPtr("users"), Urutan: 2, ParentKode: "grup.data_asrama"},
	{Kode: "kamar", Label: "Kamar", Path: strPtr("/kamar"), Ikon: strPtr("bed-double"), Urutan: 3, ParentKode: "grup.data_asrama"},
	{Kode: "inventaris", Label: "Inventaris & Fasilitas", Path: strPtr("/inventaris"), Ikon: strPtr("boxes"), Urutan: 4, ParentKode: "grup.data_asrama"},
	{Kode: "buku_tamu", Label: "Buku Tamu", Path: strPtr("/buku-tamu"), Ikon: strPtr("notebook-pen"), Urutan: 5, ParentKode: "grup.data_asrama"},
	{Kode: "struktur_organisasi", Label: "Struktur Organisasi", Path: strPtr("/struktur-organisasi"), Ikon: strPtr("network"), Urutan: 6, ParentKode: "grup.data_asrama"},
	{Kode: "grup.keuangan", Label: "Keuangan", Ikon: strPtr("wallet"), Urutan: 3},
	{Kode: "keuangan.tagihan", Label: "Tagihan", Path: strPtr("/keuangan/tagihan"), Ikon: strPtr("receipt"), Urutan: 1, ParentKode: "grup.keuangan"},
	{Kode: "keuangan.pembayaran", Label: "Pembayaran", Path: strPtr("/keuangan/pembayaran"), Ikon: strPtr("credit-card"), Urutan: 2, ParentKode: "grup.keuangan"},
	{Kode: "grup.layanan_kegiatan", Label: "Layanan & Kegiatan", Ikon: strPtr("calendar-heart"), Urutan: 4},
	{Kode: "pengumuman", Label: "Pengumuman", Path: strPtr("/pengumuman"), Ikon: strPtr("megaphone"), Urutan: 1, ParentKode: "grup.layanan_kegiatan"},
	{Kode: "berita", Label: "Berita", Path: strPtr("/kelola/berita"), Ikon: strPtr("newspaper"), Urutan: 2, ParentKode: "grup.layanan_kegiatan"},
	{Kode: "absensi_kegiatan", Label: "Absensi Kegiatan", Path: strPtr("/absensi-kegiatan"), Ikon: strPtr("calendar-check"), Urutan: 3, ParentKode: "grup.layanan_kegiatan"},
	{Kode: "pengaduan", Label: "Pengaduan & Kerusakan", Path: strPtr("/pengaduan"), Ikon: strPtr("message-square-warning"), Urutan: 4, ParentKode: "grup.layanan_kegiatan"},
	{Kode: "pelanggaran", Label: "Pelanggaran", Path: strPtr("/pelanggaran"), Ikon: strPtr("shield-alert"), Urutan: 5, ParentKode: "grup.layanan_kegiatan"},
	{Kode: "peminjaman_area", Label: "Peminjaman Area", Path: strPtr("/peminjaman-area"), Ikon: strPtr("map-pinned"), Urutan: 6, ParentKode: "grup.layanan_kegiatan"},
	{Kode: "grup.laporan_audit", Label: "Laporan & Audit", Ikon: strPtr("file-bar-chart"), Urutan: 5},
	{Kode: "laporan", Label: "Laporan", Path: strPtr("/laporan"), Ikon: strPtr("file-spreadsheet"), Urutan: 1, ParentKode: "grup.laporan_audit"},
	{Kode: "audit", Label: "Audit", Path: strPtr("/audit"), Ikon: strPtr("scroll-text"), Urutan: 2, ParentKode: "grup.laporan_audit"},
	{Kode: "grup.pengaturan", Label: "Pengaturan", Ikon: strPtr("settings"), Urutan: 6},
	{Kode: "pengaturan.asrama", Label: "Asrama", Path: strPtr("/pengaturan/asrama"), Ikon: strPtr("building"), Urutan: 1, ParentKode: "grup.pengaturan"},
	{Kode: "pengaturan.role", Label: "Role & Akses", Path: strPtr("/pengaturan/role"), Ikon: strPtr("shield-check"), Urutan: 2, ParentKode: "grup.pengaturan"},
	{Kode: "pengaturan.menu", Label: "Menu", Path: strPtr("/pengaturan/menu"), Ikon: strPtr("list-tree"), Urutan: 3, ParentKode: "grup.pengaturan"},
	{Kode: "pengaturan.pengguna", Label: "Manajemen Pengguna", Path: strPtr("/pengaturan/pengguna"), Ikon: strPtr("user-cog"), Urutan: 4, ParentKode: "grup.pengaturan"},
	{Kode: "profil", Label: "Profil", Path: strPtr("/profil"), Ikon: strPtr("user"), Urutan: 7},
}

func SeedMenus(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ids := make(map[string]uuid.UUID, len(MenuSeedDefinitions))

		for _, def := range MenuSeedDefinitions {
			parentID, err := resolveParentID(ids, def)
			if err != nil {
				return err
			}

			var menu Menu
			result := tx.Where("kode = ?", def.Kode).Limit(1).Find(&menu)
			if result.Error != nil {
				return fmt.Errorf("membaca menu %s: %w", def.Kode, result.Error)
			}
			if result.RowsAffected == 0 {
				menu = Menu{
					ID:       uuid.New(),
					ParentID: parentID,
					Kode:     def.Kode,
					Label:    def.Label,
					Path:     def.Path,
					Ikon:     def.Ikon,
					Urutan:   def.Urutan,
					IsActive: true,
				}
				if err := tx.Create(&menu).Error; err != nil {
					return fmt.Errorf("membuat menu %s: %w", def.Kode, err)
				}
				ids[def.Kode] = menu.ID
				continue
			}

			updates := map[string]any{
				"parent_id": parentID,
				"label":     def.Label,
				"path":      def.Path,
				"ikon":      def.Ikon,
				"urutan":    def.Urutan,
			}
			if err := tx.Model(&menu).Updates(updates).Error; err != nil {
				return fmt.Errorf("memperbarui menu %s: %w", def.Kode, err)
			}
			ids[def.Kode] = menu.ID
		}

		return nil
	})
}

func resolveParentID(ids map[string]uuid.UUID, def MenuSeed) (*uuid.UUID, error) {
	if def.ParentKode == "" {
		return nil, nil
	}
	parentID, ok := ids[def.ParentKode]
	if !ok {
		return nil, fmt.Errorf("menu induk %q untuk %q belum diproses", def.ParentKode, def.Kode)
	}
	return &parentID, nil
}

func strPtr(value string) *string {
	return &value
}
