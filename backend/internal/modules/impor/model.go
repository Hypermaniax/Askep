package impor

import (
	"errors"
	"fmt"
)

const (
	JenisWarga      = "warga"
	JenisInventaris = "inventaris"

	FormatXLSX = "xlsx"
	FormatCSV  = "csv"

	MaxFileBytes int64 = 5 << 20
	MaxRows            = 2000

	contentTypeXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	contentTypeCSV  = "text/csv; charset=utf-8"
)

var (
	ErrAsramaRequired = errors.New("asrama aktif wajib dipilih")
	ErrForbidden      = errors.New("aksi impor atau ekspor tidak diizinkan")
	ErrInvalidJenis   = errors.New("jenis impor tidak valid")
	ErrInvalidFormat  = errors.New("format ekspor tidak valid")
	ErrFileTooLarge   = errors.New("ukuran file melebihi batas")
	ErrInvalidFile    = errors.New("file impor tidak valid")
	ErrNotFound       = errors.New("data tidak ditemukan")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type RowError struct {
	Baris   int    `json:"baris"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ImportError struct {
	JumlahBaris int
	Errors      []RowError
}

func (e *ImportError) Error() string {
	return fmt.Sprintf("import gagal: %d baris tidak valid", e.countFailedRows())
}

func (e *ImportError) countFailedRows() int {
	seen := make(map[int]struct{}, len(e.Errors))
	for _, item := range e.Errors {
		seen[item.Baris] = struct{}{}
	}
	return len(seen)
}
