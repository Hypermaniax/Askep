package laporan

import (
	"strconv"
	"time"

	"askep/backend/internal/export"
)

func documentHeader(judul, lingkup string, asrama *AsramaInfo, filter Filter, dibuatPada time.Time) export.Document {
	scopeLabel := "Semua Asrama"
	if asrama != nil {
		scopeLabel = "Asrama " + asrama.Nama
	}
	return export.Document{
		Judul: judul,
		Subjudul: []string{
			"Lingkup: " + scopeLabel,
			"Filter: " + formatFilterSummary(filter),
			"Dibuat: " + dibuatPada.In(jakartaLocation).Format("02-01-2006 15:04 WIB"),
		},
	}
}

func formatWaktu(value time.Time) string {
	return value.In(jakartaLocation).Format("2006-01-02 15:04")
}

func formatWaktuPtr(value *time.Time) string {
	if value == nil {
		return "-"
	}
	return formatWaktu(*value)
}

func dash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}

func intString(value int) string {
	return strconv.Itoa(value)
}

func int64String(value int64) string {
	return strconv.FormatInt(value, 10)
}

func buildPenghuniDocument(report *PenghuniReport) export.Document {
	doc := documentHeader("Laporan Penghuni", report.Lingkup, report.Asrama, report.Filter, report.DibuatPada)
	doc.Ringkasan = []export.Ringkasan{
		{Label: "Total Penghuni", Nilai: intString(report.Ringkasan.Total)},
		{Label: "Penghuni Aktif", Nilai: intString(report.Ringkasan.Aktif)},
		{Label: "Penghuni Keluar", Nilai: intString(report.Ringkasan.MovedOut)},
	}
	rows := make([][]any, 0, len(report.Daftar))
	for _, row := range report.Daftar {
		rows = append(rows, []any{
			row.Nama, row.Email, dash(row.NoHP), dash(row.AsalDaerah), dash(row.JenisKelamin),
			row.StatusPelajar, dash(row.AsramaNama), dash(row.KamarKode), row.Status,
			formatWaktu(row.CheckInAt), formatWaktuPtr(row.CheckOutAt),
		})
	}
	doc.Tabel = []export.Tabel{{
		Nama: "Daftar Penghuni",
		Kolom: []string{
			"Nama", "Email", "No HP", "Asal Daerah", "L/P", "Status Pelajar",
			"Asrama", "Kamar", "Status", "Check-in", "Check-out",
		},
		Baris: rows,
	}}
	return doc
}

func buildKeuanganDocument(report *KeuanganReport) export.Document {
	doc := documentHeader("Laporan Keuangan", report.Lingkup, report.Asrama, report.Filter, report.DibuatPada)
	doc.Ringkasan = []export.Ringkasan{
		{Label: "Total Tagihan", Nilai: int64String(report.Ringkasan.TotalTagihan)},
		{Label: "Total Terbayar", Nilai: int64String(report.Ringkasan.TotalTerbayar)},
		{Label: "Total Belum Lunas", Nilai: int64String(report.Ringkasan.TotalBelumLunas)},
		{Label: "Jumlah Tagihan", Nilai: intString(report.Ringkasan.JumlahTagihan)},
		{Label: "Jumlah Tagihan Lunas", Nilai: intString(report.Ringkasan.JumlahTagihanLunas)},
		{Label: "Jumlah Tagihan Belum Lunas", Nilai: intString(report.Ringkasan.JumlahTagihanBelumLunas)},
	}
	for _, item := range report.Ringkasan.StatusVerifikasi {
		doc.Ringkasan = append(doc.Ringkasan,
			export.Ringkasan{Label: "Pembayaran " + item.Status + " (jumlah)", Nilai: intString(item.Jumlah)},
			export.Ringkasan{Label: "Pembayaran " + item.Status + " (nominal)", Nilai: int64String(item.Nominal)},
		)
	}
	tagihanRows := make([][]any, 0, len(report.DaftarTagihan))
	for _, row := range report.DaftarTagihan {
		tagihanRows = append(tagihanRows, []any{
			dash(row.AsramaNama), row.NamaPenghuni, dash(row.KamarKode), row.Periode,
			row.Nominal, row.JatuhTempo, row.Status,
		})
	}
	pembayaranRows := make([][]any, 0, len(report.DaftarPembayaran))
	for _, row := range report.DaftarPembayaran {
		pembayaranRows = append(pembayaranRows, []any{
			dash(row.AsramaNama), row.NamaPenghuni, row.Periode, row.Nominal, row.Status,
			dash(row.CatatanVerifikasi), formatWaktu(row.DibuatPada), formatWaktuPtr(row.DiverifikasiPada),
		})
	}
	doc.Tabel = []export.Tabel{
		{
			Nama:  "Daftar Tagihan",
			Kolom: []string{"Asrama", "Penghuni", "Kamar", "Periode", "Nominal", "Jatuh Tempo", "Status"},
			Baris: tagihanRows,
		},
		{
			Nama:  "Daftar Pembayaran",
			Kolom: []string{"Asrama", "Penghuni", "Periode", "Nominal", "Status", "Catatan Verifikasi", "Dibuat", "Diverifikasi"},
			Baris: pembayaranRows,
		},
	}
	return doc
}

func buildInventarisDocument(report *InventarisReport) export.Document {
	doc := documentHeader("Laporan Inventaris", report.Lingkup, report.Asrama, report.Filter, report.DibuatPada)
	doc.Ringkasan = []export.Ringkasan{
		{Label: "Total Item", Nilai: int64String(report.Ringkasan.TotalItem)},
		{Label: "Baris Inventaris", Nilai: intString(report.Ringkasan.JumlahBaris)},
		{Label: "Kondisi Baik", Nilai: int64String(report.Ringkasan.Baik)},
		{Label: "Kondisi Rusak Ringan", Nilai: int64String(report.Ringkasan.RusakRingan)},
		{Label: "Kondisi Rusak Berat", Nilai: int64String(report.Ringkasan.RusakBerat)},
	}
	rows := make([][]any, 0, len(report.Daftar))
	for _, row := range report.Daftar {
		rows = append(rows, []any{
			dash(row.AsramaNama), row.Lokasi, row.Nama, row.Kategori, row.Jumlah, row.Kondisi, dash(row.Catatan),
		})
	}
	doc.Tabel = []export.Tabel{{
		Nama:  "Daftar Inventaris",
		Kolom: []string{"Asrama", "Lokasi", "Nama", "Kategori", "Jumlah", "Kondisi", "Catatan"},
		Baris: rows,
	}}
	return doc
}

func buildAbsensiDocument(report *AbsensiReport) export.Document {
	doc := documentHeader("Laporan Absensi Kegiatan", report.Lingkup, report.Asrama, report.Filter, report.DibuatPada)
	doc.Ringkasan = []export.Ringkasan{
		{Label: "Jumlah Kegiatan", Nilai: intString(report.Ringkasan.JumlahKegiatan)},
		{Label: "Total Hadir", Nilai: intString(report.Ringkasan.TotalHadir)},
		{Label: "Total Izin", Nilai: intString(report.Ringkasan.TotalIzin)},
		{Label: "Total Sakit", Nilai: intString(report.Ringkasan.TotalSakit)},
		{Label: "Total Alpa", Nilai: intString(report.Ringkasan.TotalAlpa)},
		{Label: "Total Absensi", Nilai: intString(report.Ringkasan.TotalAbsensi)},
	}
	rekapRows := make([][]any, 0, len(report.Rekap))
	for _, row := range report.Rekap {
		rekapRows = append(rekapRows, []any{
			dash(row.AsramaNama), row.KegiatanNama, row.Tanggal, row.WaktuMulai,
			row.Hadir, row.Izin, row.Sakit, row.Alpa, row.Total,
		})
	}
	attendanceRows := make([][]any, 0, len(report.DaftarHadir))
	for _, row := range report.DaftarHadir {
		attendanceRows = append(attendanceRows, []any{
			dash(row.AsramaNama), row.KegiatanNama, row.Tanggal, row.Nama, row.Status, formatWaktu(row.DicatatAt),
		})
	}
	doc.Tabel = []export.Tabel{
		{
			Nama:  "Rekap Kegiatan",
			Kolom: []string{"Asrama", "Kegiatan", "Tanggal", "Waktu Mulai", "Hadir", "Izin", "Sakit", "Alpa", "Total"},
			Baris: rekapRows,
		},
		{
			Nama:  "Daftar Hadir",
			Kolom: []string{"Asrama", "Kegiatan", "Tanggal", "Nama", "Status", "Dicatat"},
			Baris: attendanceRows,
		},
	}
	return doc
}

func buildTamuDocument(report *TamuReport) export.Document {
	doc := documentHeader("Laporan Buku Tamu", report.Lingkup, report.Asrama, report.Filter, report.DibuatPada)
	doc.Ringkasan = []export.Ringkasan{
		{Label: "Total Tamu", Nilai: intString(report.Ringkasan.TotalTamu)},
		{Label: "Masih Di Dalam", Nilai: intString(report.Ringkasan.MasihDiDalam)},
		{Label: "Sudah Keluar", Nilai: intString(report.Ringkasan.SudahKeluar)},
	}
	rows := make([][]any, 0, len(report.Daftar))
	for _, row := range report.Daftar {
		rows = append(rows, []any{
			dash(row.AsramaNama), row.Nama, dash(row.NoHP), dash(row.Asal), row.Tujuan,
			dash(row.WargaDituju), formatWaktu(row.WaktuMasuk), formatWaktuPtr(row.WaktuKeluar), dash(row.Catatan),
		})
	}
	doc.Tabel = []export.Tabel{{
		Nama:  "Daftar Tamu",
		Kolom: []string{"Asrama", "Nama", "No HP", "Asal", "Tujuan", "Warga Dituju", "Waktu Masuk", "Waktu Keluar", "Catatan"},
		Baris: rows,
	}}
	return doc
}
