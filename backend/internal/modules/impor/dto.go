package impor

import (
	"strings"

	"github.com/google/uuid"
)

type ImportResult struct {
	Jenis       string     `json:"jenis"`
	JumlahBaris int        `json:"jumlah_baris"`
	Sukses      int        `json:"sukses"`
	Gagal       int        `json:"gagal"`
	Errors      []RowError `json:"errors"`
}

type ExportFile struct {
	Data        []byte
	Filename    string
	ContentType string
	JumlahBaris int
}

type ExportWargaFilter struct {
	Status  string
	KamarID *uuid.UUID
	Q       string
	Format  string
}

type ExportInventarisFilter struct {
	KamarID  *uuid.UUID
	Lokasi   string
	Kategori string
	Kondisi  string
	Q        string
	Sort     string
	Format   string
}

func validFormat(format string) string {
	normalized := strings.ToLower(strings.TrimSpace(format))
	if normalized == "" {
		return FormatXLSX
	}
	if normalized != FormatXLSX && normalized != FormatCSV {
		return ""
	}
	return normalized
}
