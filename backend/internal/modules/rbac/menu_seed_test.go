package rbac

import "testing"

func TestMenuSeedDefinitions(t *testing.T) {
	finalMenus := map[string]string{
		"dashboard":           "/dashboard",
		"pendaftaran":         "/registrations",
		"data_warga":          "/residents",
		"kamar":               "/rooms",
		"inventaris":          "/inventory",
		"buku_tamu":           "/guest-book",
		"struktur_organisasi": "/organization",
		"keuangan.tagihan":    "/finance/bills",
		"keuangan.pembayaran": "/finance/payments",
		"pengumuman":          "/announcements",
		"berita":              "/manage/news",
		"absensi_kegiatan":    "/activity-attendance",
		"pengaduan":           "/complaints",
		"pelanggaran":         "/violations",
		"peminjaman_area":     "/area-bookings",
		"laporan":             "/reports",
		"audit":               "/audit",
		"pengaturan.asrama":   "/settings/dormitories",
		"pengaturan.role":     "/settings/roles",
		"pengaturan.menu":     "/settings/menus",
		"pengaturan.pengguna": "/settings/users",
		"profil":              "/profile",
	}

	seen := make(map[string]struct{}, len(MenuSeedDefinitions))
	groups := 0
	leaves := 0
	seenGroups := make(map[string]struct{})

	for _, def := range MenuSeedDefinitions {
		if _, exists := seen[def.Kode]; exists {
			t.Fatalf("kode menu duplikat: %s", def.Kode)
		}
		seen[def.Kode] = struct{}{}

		if def.Path == nil {
			groups++
			seenGroups[def.Kode] = struct{}{}
			continue
		}

		leaves++
		wantPath, ok := finalMenus[def.Kode]
		if !ok {
			t.Fatalf("menu daun tidak dikenal: %s", def.Kode)
		}
		if *def.Path != wantPath {
			t.Fatalf("path %s = %q, want %q", def.Kode, *def.Path, wantPath)
		}
		if def.ParentKode != "" {
			if _, exists := seenGroups[def.ParentKode]; !exists {
				t.Fatalf("grup induk %q untuk %q tidak valid", def.ParentKode, def.Kode)
			}
		}
	}

	if groups != 5 {
		t.Fatalf("jumlah grup = %d, want 5", groups)
	}
	if leaves != 22 {
		t.Fatalf("jumlah menu daun = %d, want 22", leaves)
	}
	if len(finalMenus) != leaves {
		t.Fatalf("daftar harapan punya %d menu, seed punya %d", len(finalMenus), leaves)
	}
}
