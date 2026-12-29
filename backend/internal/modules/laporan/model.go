package laporan

import (
	"errors"
	"strings"
)

const (
	JenisPenghuni   = "penghuni"
	JenisKeuangan   = "keuangan"
	JenisInventaris = "inventaris"
	JenisAbsensi    = "absensi"
	JenisTamu       = "tamu"

	LingkupAsrama      = "asrama"
	LingkupSemuaAsrama = "semua_asrama"

	auditAksiExport   = "laporan.export"
	auditEntitasLapor = "laporan"
)

var (
	ErrNotFound  = errors.New("jenis laporan tidak ditemukan")
	ErrForbidden = errors.New("akses laporan tidak diizinkan")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func IsValidJenis(jenis string) bool {
	switch jenis {
	case JenisPenghuni, JenisKeuangan, JenisInventaris, JenisAbsensi, JenisTamu:
		return true
	default:
		return false
	}
}

func normalizeJenis(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func formatFilterSummary(filter Filter) string {
	parts := make([]string, 0, 5)
	if filter.Periode != "" {
		parts = append(parts, "periode="+filter.Periode)
	}
	if filter.Status != "" {
		parts = append(parts, "status="+filter.Status)
	}
	if filter.TanggalDari != "" {
		parts = append(parts, "tanggal_dari="+filter.TanggalDari)
	}
	if filter.TanggalSampai != "" {
		parts = append(parts, "tanggal_sampai="+filter.TanggalSampai)
	}
	if filter.Kondisi != "" {
		parts = append(parts, "kondisi="+filter.Kondisi)
	}
	if filter.KegiatanID != "" {
		parts = append(parts, "kegiatan_id="+filter.KegiatanID)
	}
	if len(parts) == 0 {
		return "Semua data"
	}
	return strings.Join(parts, ", ")
}
