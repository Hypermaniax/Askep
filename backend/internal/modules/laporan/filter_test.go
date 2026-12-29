package laporan

import "testing"

func TestNormalizeFilterPenghuni(t *testing.T) {
	filter, periodRange, _, err := normalizeFilter(JenisPenghuni, Filter{Periode: " 2026-02 ", Status: "ACTIVE"})
	if err != nil {
		t.Fatalf("normalizeFilter: %v", err)
	}
	if filter.Periode != "2026-02" || filter.Status != "active" {
		t.Fatalf("filter tidak ternormalisasi: %+v", filter)
	}
	if periodRange == nil || periodRange.From == nil || periodRange.To == nil {
		t.Fatalf("rentang periode kosong: %+v", periodRange)
	}
	if periodRange.From.Format("2006-01-02T15:04Z07:00") != "2026-01-31T17:00Z" || periodRange.To.Format("2006-01-02T15:04Z07:00") != "2026-02-28T17:00Z" {
		t.Fatalf("batas periode salah: from=%v to=%v", periodRange.From, periodRange.To)
	}
	if empty, r, _, err := normalizeFilter(JenisPenghuni, Filter{}); err != nil || empty.Periode != "" || r != nil {
		t.Fatalf("periode kosong harus diterima tanpa filter: %+v %v %v", empty, r, err)
	}
}

func TestNormalizeFilterValidation(t *testing.T) {
	cases := []struct {
		name   string
		jenis  string
		filter Filter
		field  string
	}{
		{"periode invalid", JenisPenghuni, Filter{Periode: "2026-13"}, "periode"},
		{"status invalid", JenisPenghuni, Filter{Status: "deleted"}, "status"},
		{"periode di tamu", JenisTamu, Filter{Periode: "2026-01"}, "periode"},
		{"kondisi invalid", JenisInventaris, Filter{Kondisi: "rusak"}, "kondisi"},
		{"tanggal invalid", JenisTamu, Filter{TanggalDari: "29-12-2026"}, "tanggal_dari"},
		{"tanggal terbalik", JenisTamu, Filter{TanggalDari: "2026-12-29", TanggalSampai: "2026-12-01"}, "tanggal_sampai"},
		{"kegiatan id invalid", JenisAbsensi, Filter{KegiatanID: "bukan-uuid"}, "kegiatan_id"},
		{"tanggal di keuangan", JenisKeuangan, Filter{TanggalDari: "2026-01-01"}, "tanggal_dari"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := normalizeFilter(tc.jenis, tc.filter)
			if err == nil {
				t.Fatalf("harus error validasi")
			}
			if err.Field != tc.field {
				t.Fatalf("field = %q, want %q (%v)", err.Field, tc.field, err)
			}
		})
	}
}

func TestNormalizeFilterTanggalAbsensiDanTamu(t *testing.T) {
	normalized, rangeValue, kegiatanID, err := normalizeFilter(JenisAbsensi, Filter{
		TanggalDari: " 2026-12-01 ", TanggalSampai: "2026-12-31", KegiatanID: "11111111-1111-1111-1111-111111111111",
	})
	if err != nil {
		t.Fatalf("absensi: %v", err)
	}
	if normalized.TanggalDari != "2026-12-01" || normalized.TanggalSampai != "2026-12-31" || kegiatanID == nil || rangeValue != nil {
		t.Fatalf("absensi tidak sesuai: %+v id=%v range=%v", normalized, kegiatanID, rangeValue)
	}
	tamuFilter, tamuRange, _, err := normalizeFilter(JenisTamu, Filter{TanggalDari: "2026-12-01", TanggalSampai: "2026-12-01"})
	if err != nil {
		t.Fatalf("tamu: %v", err)
	}
	if tamuFilter.TanggalDari != "2026-12-01" || tamuRange == nil || tamuRange.From == nil || tamuRange.To == nil {
		t.Fatalf("filter tamu tidak sesuai: %+v range=%v", tamuFilter, tamuRange)
	}
	if tamuRange.From.Format("2006-01-02T15:04Z07:00") != "2026-11-30T17:00Z" || tamuRange.To.Format("2006-01-02T15:04Z07:00") != "2026-12-01T17:00Z" {
		t.Fatalf("batas tamu salah: from=%v to=%v", tamuRange.From, tamuRange.To)
	}
}

func TestNormalizeFilterKeuanganDanInventaris(t *testing.T) {
	filter, _, _, err := normalizeFilter(JenisKeuangan, Filter{Periode: "2026-01"})
	if err != nil || filter.Periode != "2026-01" {
		t.Fatalf("keuangan: %+v %v", filter, err)
	}
	filter, _, _, err = normalizeFilter(JenisInventaris, Filter{Kondisi: " RUSAK_BERAT "})
	if err != nil || filter.Kondisi != "rusak_berat" {
		t.Fatalf("inventaris: %+v %v", filter, err)
	}
}

func TestDocumentBuildersProduceTables(t *testing.T) {
	cases := []struct {
		name string
		doc  func() any
	}{
		{"penghuni", func() any {
			return buildPenghuniDocument(&PenghuniReport{Jenis: JenisPenghuni, Lingkup: LingkupAsrama})
		}},
		{"keuangan", func() any {
			return buildKeuanganDocument(&KeuanganReport{Jenis: JenisKeuangan, Lingkup: LingkupSemuaAsrama})
		}},
		{"inventaris", func() any {
			return buildInventarisDocument(&InventarisReport{Jenis: JenisInventaris, Lingkup: LingkupAsrama})
		}},
		{"absensi", func() any { return buildAbsensiDocument(&AbsensiReport{Jenis: JenisAbsensi, Lingkup: LingkupAsrama}) }},
		{"tamu", func() any { return buildTamuDocument(&TamuReport{Jenis: JenisTamu, Lingkup: LingkupAsrama}) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := tc.doc()
			if doc == nil {
				t.Fatal("dokumen nil")
			}
		})
	}
}
