package impor

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func buildTestXLSX(t *testing.T, rows [][]string, formulaCell string) []byte {
	t.Helper()
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()
	if err := file.SetSheetName("Sheet1", "Data"); err != nil {
		t.Fatalf("rename sheet: %v", err)
	}
	for rowIndex, row := range rows {
		for colIndex, value := range row {
			cell, _ := excelize.CoordinatesToCellName(colIndex+1, rowIndex+1)
			if err := file.SetCellValue("Data", cell, value); err != nil {
				t.Fatalf("set cell: %v", err)
			}
		}
	}
	if formulaCell != "" {
		if err := file.SetCellFormula("Data", formulaCell, "1+1"); err != nil {
			t.Fatalf("set formula: %v", err)
		}
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		t.Fatalf("write xlsx: %v", err)
	}
	return buffer.Bytes()
}

func TestParseCSVWarga(t *testing.T) {
	data := []byte("\ufeffNama,Email,No_HP,Jenis_Kelamin,Asal_Daerah,Status_Pelajar,Kamar_Kode\nBudi,budi@example.com,08123,L,Batam,mahasiswa,A1\n\nSiti,siti@example.com,08124,P,Bintan,pelajar,\n")
	rows, err := parseFile("warga.csv", data, wargaColumns)
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("harus 2 baris data, dapat %d", len(rows))
	}
	if rows[0].Baris != 2 || rows[0].Values["nama"] != "Budi" || rows[0].Values["kamar_kode"] != "A1" {
		t.Fatalf("baris pertama tidak sesuai: %+v", rows[0])
	}
	if rows[1].Baris != 3 || rows[1].Values["kamar_kode"] != "" {
		t.Fatalf("baris kedua harus mempertahankan nomor baris fisik: %+v", rows[1])
	}
}

func TestParseCSVErrors(t *testing.T) {
	cases := []struct {
		name string
		file string
		data []byte
		want string
	}{
		{name: "format salah", file: "warga.txt", data: []byte("nama,email"), want: "Format file"},
		{name: "header kurang", file: "warga.csv", data: []byte("nama,email\nBudi,budi@example.com\n"), want: "Kolom wajib tidak ditemukan"},
		{name: "tanpa data", file: "warga.csv", data: []byte("nama,email,no_hp,jenis_kelamin,asal_daerah,status_pelajar,kamar_kode\n"), want: "tidak memiliki baris data"},
		{name: "utf8 rusak", file: "warga.csv", data: []byte{0xff, 0xfe, 0x00}, want: "UTF-8"},
		{name: "bukan xlsx", file: "warga.xlsx", data: []byte("bukan zip"), want: "bukan XLSX"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseFile(tc.file, tc.data, wargaColumns)
			if err == nil {
				t.Fatal("harus error")
			}
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("harus ValidationError, dapat %T: %v", err, err)
			}
			if !strings.Contains(validationErr.Message, tc.want) {
				t.Fatalf("pesan %q tidak mengandung %q", validationErr.Message, tc.want)
			}
		})
	}
}

func TestParseCSVTooManyRows(t *testing.T) {
	var builder strings.Builder
	builder.WriteString("nama,email,no_hp,jenis_kelamin,asal_daerah,status_pelajar,kamar_kode\n")
	for i := 0; i <= MaxRows; i++ {
		fmt.Fprintf(&builder, "Warga %d,warga%d@example.com,0812,L,Batam,mahasiswa,\n", i, i)
	}
	_, err := parseFile("warga.csv", []byte(builder.String()), wargaColumns)
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || !strings.Contains(validationErr.Message, "2000") {
		t.Fatalf("harus ditolak karena batas baris, dapat: %v", err)
	}
}

func TestParseXLSXValidAndFormulaRejected(t *testing.T) {
	valid := buildTestXLSX(t, [][]string{
		{"nama", "email", "no_hp", "jenis_kelamin", "asal_daerah", "status_pelajar", "kamar_kode"},
		{"Budi", "budi@example.com", "08123", "L", "Batam", "mahasiswa", "A1"},
	}, "")
	rows, err := parseFile("warga.xlsx", valid, wargaColumns)
	if err != nil {
		t.Fatalf("parse XLSX valid: %v", err)
	}
	if len(rows) != 1 || rows[0].Values["email"] != "budi@example.com" {
		t.Fatalf("hasil parse XLSX tidak sesuai: %+v", rows)
	}

	formula := buildTestXLSX(t, [][]string{
		{"nama", "email", "no_hp", "jenis_kelamin", "asal_daerah", "status_pelajar", "kamar_kode"},
		{"Budi", "budi@example.com", "08123", "L", "Batam", "mahasiswa", "A1"},
	}, "B2")
	_, err = parseFile("warga.xlsx", formula, wargaColumns)
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || !strings.Contains(validationErr.Message, "formula") {
		t.Fatalf("xlsx berformula harus ditolak, dapat: %v", err)
	}
}

func TestParseXLSXMacroRejected(t *testing.T) {
	valid := buildTestXLSX(t, [][]string{
		{"nama", "email", "no_hp", "jenis_kelamin", "asal_daerah", "status_pelajar", "kamar_kode"},
		{"Budi", "budi@example.com", "08123", "L", "Batam", "mahasiswa", "A1"},
	}, "")
	reader, err := zip.NewReader(bytes.NewReader(valid), int64(len(valid)))
	if err != nil {
		t.Fatalf("membaca zip xlsx: %v", err)
	}
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range reader.File {
		if err := copyZipEntry(writer, entry); err != nil {
			t.Fatalf("menyalin entry zip: %v", err)
		}
	}
	macro, err := writer.Create("xl/vbaProject.bin")
	if err != nil {
		t.Fatalf("menambah macro: %v", err)
	}
	if _, err := macro.Write([]byte("macro")); err != nil {
		t.Fatalf("menulis macro: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("menutup zip: %v", err)
	}
	_, err = parseFile("warga.xlsx", buffer.Bytes(), wargaColumns)
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || !strings.Contains(validationErr.Message, "makro") {
		t.Fatalf("xlsx bermakro harus ditolak, dapat: %v", err)
	}
}

func copyZipEntry(writer *zip.Writer, entry *zip.File) error {
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	target, err := writer.Create(entry.Name)
	if err != nil {
		return err
	}
	_, err = io.Copy(target, source)
	return err
}

func TestTemplateWargaAndInventaris(t *testing.T) {
	for _, jenis := range []string{JenisWarga, JenisInventaris} {
		data, filename, err := renderTemplate(jenis)
		if err != nil {
			t.Fatalf("renderTemplate %s: %v", jenis, err)
		}
		if !strings.HasPrefix(filename, "template-impor-"+jenis) {
			t.Fatalf("nama file template tidak sesuai: %s", filename)
		}
		file, err := excelize.OpenReader(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("buka template %s: %v", jenis, err)
		}
		sheets := file.GetSheetList()
		if len(sheets) != 3 || sheets[0] != "Data" {
			_ = file.Close()
			t.Fatalf("sheet template %s tidak sesuai: %v", jenis, sheets)
		}
		rows, err := file.GetRows("Data")
		if err != nil || len(rows) != 1 {
			_ = file.Close()
			t.Fatalf("sheet Data %s harus hanya header: rows=%v err=%v", jenis, rows, err)
		}
		contoh, err := file.GetRows("Contoh")
		if err != nil || len(contoh) != 2 {
			_ = file.Close()
			t.Fatalf("sheet Contoh %s harus berisi 1 baris contoh: rows=%v err=%v", jenis, contoh, err)
		}
		_ = file.Close()

		expected := wargaColumns
		if jenis == JenisInventaris {
			expected = inventarisColumns
		}
		if _, err := parseFile(filename, data, expected); err == nil {
			t.Fatalf("template %s tanpa data harus ditolak saat diimpor", jenis)
		}
	}

	if _, _, err := renderTemplate("lain"); !errors.Is(err, ErrInvalidJenis) {
		t.Fatalf("jenis tak dikenal harus ErrInvalidJenis, dapat: %v", err)
	}
}
