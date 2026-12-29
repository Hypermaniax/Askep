package export

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func sampleDocument() Document {
	return Document{
		Judul:    "Laporan Penghuni",
		Subjudul: []string{"Lingkup: Asrama Putra", "Dibuat: 29-12-2026 10:00 WIB"},
		Ringkasan: []Ringkasan{
			{Label: "Total", Nilai: "2"},
			{Label: "Total Tagihan", Nilai: "150000"},
		},
		Tabel: []Tabel{
			{
				Nama:  "Daftar Penghuni",
				Kolom: []string{"Nama", "Nominal"},
				Baris: [][]any{
					{"Andi", int64(150000)},
					{"Budi", int64(0)},
				},
			},
			{
				Nama:  "Rekap",
				Kolom: []string{"Status", "Jumlah"},
				Baris: [][]any{{"active", int64(2)}},
			},
		},
	}
}

func TestRenderXLSX(t *testing.T) {
	data, err := Render(FormatXLSX, sampleDocument())
	if err != nil {
		t.Fatalf("Render xlsx: %v", err)
	}
	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("membuka xlsx: %v", err)
	}
	defer func() { _ = file.Close() }()

	sheets := file.GetSheetList()
	if len(sheets) != 3 || sheets[0] != "Ringkasan" || sheets[1] != "Daftar Penghuni" || sheets[2] != "Rekap" {
		t.Fatalf("sheet xlsx tidak sesuai: %v", sheets)
	}
	judul, err := file.GetCellValue("Ringkasan", "A1")
	if err != nil || judul != "Laporan Penghuni" {
		t.Fatalf("judul xlsx = %q, err=%v", judul, err)
	}
	nama, _ := file.GetCellValue("Daftar Penghuni", "A2")
	if nama != "Andi" {
		t.Fatalf("sel A2 = %q", nama)
	}
	nominal, err := file.GetCellValue("Daftar Penghuni", "B2")
	if err != nil || nominal != "150000" {
		t.Fatalf("sel B2 = %q, err=%v", nominal, err)
	}
	totalLabel, _ := file.GetCellValue("Ringkasan", "A7")
	totalValue, _ := file.GetCellValue("Ringkasan", "B7")
	if totalLabel != "Total Tagihan" || totalValue != "150000" {
		t.Fatalf("ringkasan xlsx salah: %q=%q", totalLabel, totalValue)
	}
}

func TestRenderCSV(t *testing.T) {
	data, err := Render(FormatCSV, sampleDocument())
	if err != nil {
		t.Fatalf("Render csv: %v", err)
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("membaca csv: %v", err)
	}
	if len(rows) == 0 || rows[0][0] != "Laporan Penghuni" {
		t.Fatalf("judul csv salah: %v", rows)
	}
	joined := ""
	for _, row := range rows {
		joined += strings.Join(row, "|") + "\n"
	}
	for _, expected := range []string{"Lingkup: Asrama Putra", "Ringkasan|Nilai", "Total Tagihan|150000", "Daftar Penghuni", "Nama|Nominal", "Andi|150000", "Rekap", "Status|Jumlah", "active|2"} {
		if !strings.Contains(joined, expected) {
			t.Fatalf("csv tidak memuat %q:\n%s", expected, joined)
		}
	}
}

func TestRenderPDF(t *testing.T) {
	data, err := Render(FormatPDF, sampleDocument())
	if err != nil {
		t.Fatalf("Render pdf: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("pdf tidak diawali PDF header: %q", data[:min(len(data), 20)])
	}
	if !bytes.Contains(data, []byte("%%EOF")) || len(data) < 200 {
		t.Fatalf("pdf tidak lengkap: len=%d", len(data))
	}
}

func TestRenderPDFEmptyTableAndLongText(t *testing.T) {
	doc := Document{
		Judul: "Laporan Kosong",
		Tabel: []Tabel{
			{Nama: "Kosong", Kolom: []string{"Nama", "Keterangan"}, Baris: nil},
			{Nama: "Panjang", Kolom: []string{"Teks", "Lain"}, Baris: [][]any{{strings.Repeat("x", 200), "é — ü"}}},
		},
	}
	for _, format := range []string{FormatXLSX, FormatCSV, FormatPDF} {
		data, err := Render(format, doc)
		if err != nil || len(data) == 0 {
			t.Fatalf("Render %s gagal: len=%d err=%v", format, len(data), err)
		}
	}
}

func TestRenderInvalidFormat(t *testing.T) {
	if _, err := Render("docx", sampleDocument()); err == nil {
		t.Fatal("format tidak didukung harus error")
	}
}

func TestRenderTemplateXLSX(t *testing.T) {
	data, err := RenderTemplate(Template{
		Sheet:    "Data",
		Kolom:    []string{"nama", "email"},
		Contoh:   []any{"Budi", "budi@example.com"},
		Petunjuk: []string{"Isi mulai baris 2."},
	})
	if err != nil {
		t.Fatalf("RenderTemplate error: %v", err)
	}
	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("template tidak dapat dibuka: %v", err)
	}
	defer func() { _ = file.Close() }()
	sheets := file.GetSheetList()
	if len(sheets) != 3 || sheets[0] != "Data" || sheets[1] != "Contoh" || sheets[2] != "Petunjuk" {
		t.Fatalf("sheet template tidak sesuai: %v", sheets)
	}
	rows, err := file.GetRows("Data")
	if err != nil {
		t.Fatalf("membaca Data: %v", err)
	}
	if len(rows) != 1 || len(rows[0]) != 2 || rows[0][0] != "nama" || rows[0][1] != "email" {
		t.Fatalf("sheet Data harus hanya berisi header, dapat: %v", rows)
	}
	contoh, err := file.GetRows("Contoh")
	if err != nil {
		t.Fatalf("membaca Contoh: %v", err)
	}
	if len(contoh) != 2 || contoh[1][0] != "Budi" || contoh[1][1] != "budi@example.com" {
		t.Fatalf("sheet Contoh tidak sesuai: %v", contoh)
	}
	petunjuk, err := file.GetRows("Petunjuk")
	if err != nil || len(petunjuk) != 1 || petunjuk[0][0] != "Isi mulai baris 2." {
		t.Fatalf("sheet Petunjuk tidak sesuai: %v, err=%v", petunjuk, err)
	}
}

func TestCSVCellSanitizesFormula(t *testing.T) {
	cases := []string{"=cmd()", "+1+1", "-2+3", "@SUM(A1)", "\t=1"}
	for _, value := range cases {
		got := csvCell(value)
		if got != "'"+value {
			t.Fatalf("csvCell(%q)=%q, harus diawali apostrof", value, got)
		}
	}
	if got := csvCell("Budi Santoso"); got != "Budi Santoso" {
		t.Fatalf("nilai biasa berubah: %q", got)
	}
}
