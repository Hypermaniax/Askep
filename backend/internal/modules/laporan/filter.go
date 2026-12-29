package laporan

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

var jakartaLocation = loadJakartaLocation()

func loadJakartaLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return location
}

type dateRange struct {
	From *time.Time
	To   *time.Time
}

func rejectFields(jenis string, filter Filter, fields ...string) *ValidationError {
	for _, field := range fields {
		value := ""
		switch field {
		case "periode":
			value = filter.Periode
		case "status":
			value = filter.Status
		case "tanggal_dari":
			value = filter.TanggalDari
		case "tanggal_sampai":
			value = filter.TanggalSampai
		case "kondisi":
			value = filter.Kondisi
		case "kegiatan_id":
			value = filter.KegiatanID
		}
		if strings.TrimSpace(value) != "" {
			return &ValidationError{Field: field, Message: "Filter " + field + " tidak didukung untuk laporan " + jenis + "."}
		}
	}
	return nil
}

func validatePeriode(raw string) (string, *dateRange, *ValidationError) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil, nil
	}
	start, err := time.ParseInLocation("2006-01", trimmed, jakartaLocation)
	if err != nil {
		return "", nil, &ValidationError{Field: "periode", Message: "Format periode harus YYYY-MM."}
	}
	from := start.UTC()
	to := start.AddDate(0, 1, 0).UTC()
	return start.Format("2006-01"), &dateRange{From: &from, To: &to}, nil
}

func validateTanggalRange(dariRaw, sampaiRaw string) (string, string, dateRange, *ValidationError) {
	dari := strings.TrimSpace(dariRaw)
	sampai := strings.TrimSpace(sampaiRaw)
	var fromTime, toTime *time.Time
	var fromDate, toDate *time.Time
	if dari != "" {
		parsed, err := time.ParseInLocation("2006-01-02", dari, jakartaLocation)
		if err != nil {
			return "", "", dateRange{}, &ValidationError{Field: "tanggal_dari", Message: "Format tanggal harus YYYY-MM-DD."}
		}
		utc := parsed.UTC()
		fromTime = &utc
		fromDate = &parsed
	}
	if sampai != "" {
		parsed, err := time.ParseInLocation("2006-01-02", sampai, jakartaLocation)
		if err != nil {
			return "", "", dateRange{}, &ValidationError{Field: "tanggal_sampai", Message: "Format tanggal harus YYYY-MM-DD."}
		}
		next := parsed.AddDate(0, 0, 1)
		utc := next.UTC()
		toTime = &utc
		toDate = &parsed
	}
	if fromDate != nil && toDate != nil && fromDate.After(*toDate) {
		return "", "", dateRange{}, &ValidationError{Field: "tanggal_sampai", Message: "Tanggal akhir tidak boleh sebelum tanggal awal."}
	}
	return dari, sampai, dateRange{From: fromTime, To: toTime}, nil
}

func validateKegiatanID(raw string) (string, *uuid.UUID, *ValidationError) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil, nil
	}
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return "", nil, &ValidationError{Field: "kegiatan_id", Message: "Kegiatan ID harus berupa UUID yang valid."}
	}
	return parsed.String(), &parsed, nil
}

func normalizeFilter(jenis string, filter Filter) (Filter, *dateRange, *uuid.UUID, *ValidationError) {
	filter = Filter{
		Periode:       strings.TrimSpace(filter.Periode),
		Status:        strings.ToLower(strings.TrimSpace(filter.Status)),
		TanggalDari:   strings.TrimSpace(filter.TanggalDari),
		TanggalSampai: strings.TrimSpace(filter.TanggalSampai),
		Kondisi:       strings.ToLower(strings.TrimSpace(filter.Kondisi)),
		KegiatanID:    strings.TrimSpace(filter.KegiatanID),
	}
	switch jenis {
	case JenisPenghuni:
		if err := rejectFields(jenis, filter, "tanggal_dari", "tanggal_sampai", "kondisi", "kegiatan_id"); err != nil {
			return Filter{}, nil, nil, err
		}
		periode, periodRange, err := validatePeriode(filter.Periode)
		if err != nil {
			return Filter{}, nil, nil, err
		}
		if filter.Status != "" && filter.Status != "active" && filter.Status != "moved_out" {
			return Filter{}, nil, nil, &ValidationError{Field: "status", Message: "Status harus active atau moved_out."}
		}
		return Filter{Periode: periode, Status: filter.Status}, periodRange, nil, nil
	case JenisKeuangan:
		if err := rejectFields(jenis, filter, "status", "tanggal_dari", "tanggal_sampai", "kondisi", "kegiatan_id"); err != nil {
			return Filter{}, nil, nil, err
		}
		periode, _, err := validatePeriode(filter.Periode)
		if err != nil {
			return Filter{}, nil, nil, err
		}
		return Filter{Periode: periode}, nil, nil, nil
	case JenisInventaris:
		if err := rejectFields(jenis, filter, "periode", "status", "tanggal_dari", "tanggal_sampai", "kegiatan_id"); err != nil {
			return Filter{}, nil, nil, err
		}
		if filter.Kondisi != "" && filter.Kondisi != "baik" && filter.Kondisi != "rusak_ringan" && filter.Kondisi != "rusak_berat" {
			return Filter{}, nil, nil, &ValidationError{Field: "kondisi", Message: "Kondisi harus baik, rusak_ringan, atau rusak_berat."}
		}
		return Filter{Kondisi: filter.Kondisi}, nil, nil, nil
	case JenisAbsensi:
		if err := rejectFields(jenis, filter, "periode", "status", "kondisi"); err != nil {
			return Filter{}, nil, nil, err
		}
		dari, sampai, _, err := validateTanggalRange(filter.TanggalDari, filter.TanggalSampai)
		if err != nil {
			return Filter{}, nil, nil, err
		}
		kegiatanID, parsedID, err := validateKegiatanID(filter.KegiatanID)
		if err != nil {
			return Filter{}, nil, nil, err
		}
		return Filter{TanggalDari: dari, TanggalSampai: sampai, KegiatanID: kegiatanID}, nil, parsedID, nil
	case JenisTamu:
		if err := rejectFields(jenis, filter, "periode", "status", "kondisi", "kegiatan_id"); err != nil {
			return Filter{}, nil, nil, err
		}
		dari, sampai, timestampRange, err := validateTanggalRange(filter.TanggalDari, filter.TanggalSampai)
		if err != nil {
			return Filter{}, nil, nil, err
		}
		return Filter{TanggalDari: dari, TanggalSampai: sampai}, &timestampRange, nil, nil
	default:
		return Filter{}, nil, nil, &ValidationError{Field: "jenis", Message: "Jenis laporan tidak dikenal."}
	}
}
