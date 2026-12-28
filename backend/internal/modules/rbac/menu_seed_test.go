package rbac

import "testing"

func TestMenuSeedDefinitions(t *testing.T) {
	finalMenus := map[string]string{
		"dashboard":           "/dashboard",
		"pendaftaran":         "/pendaftaran",
		"data_warga":          "/data-warga",
		"kamar":               "/kamar",
		"inventaris":          "/inventaris",
		"buku_tamu":           "/buku-tamu",
		"struktur_organisasi": "/struktur-organisasi",
		"keuangan.tagihan":    "/keuangan/tagihan",
		"keuangan.pembayaran": "/keuangan/pembayaran",
		"pengumuman":          "/pengumuman",
		"berita":              "/kelola/berita",
		"absensi_kegiatan":    "/absensi-kegiatan",
		"pengaduan":           "/pengaduan",
		"pelanggaran":         "/pelanggaran",
		"peminjaman_area":     "/peminjaman-area",
		"laporan":             "/laporan",
		"audit":               "/audit",
		"pengaturan.asrama":   "/pengaturan/asrama",
		"pengaturan.role":     "/pengaturan/role",
		"pengaturan.menu":     "/pengaturan/menu",
		"pengaturan.pengguna": "/pengaturan/pengguna",
		"profil":              "/profil",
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
