package pelanggaran

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

func TestParseTanggal(t *testing.T) {
	parsed, text, err := parseTanggal(" 2026-12-20 ", "tanggal")
	if err != nil || text != "2026-12-20" || parsed.Format("2006-01-02") != "2026-12-20" {
		t.Fatalf("parse tanggal salah: parsed=%v text=%q err=%v", parsed, text, err)
	}
	for _, value := range []string{"", "  ", "29-12-2026", "2026-13-40", "2026-02-30"} {
		_, _, err := parseTanggal(value, "tanggal")
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) || validationErr.Field != "tanggal" {
			t.Fatalf("tanggal %q harus error field tanggal: %v", value, err)
		}
	}
}

func TestNormalizeCreateRequest(t *testing.T) {
	userID := uuid.New()
	valid := CreateRequest{
		UserID: " " + userID.String() + " ", Jenis: "  Terlambat  ",
		Tanggal: " 2026-12-20 ", Deskripsi: "  Terlambat kembali  ", Sanksi: strPtr("  Teguran  "),
	}
	normalized, err := normalizeCreateRequest(valid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if normalized.userID != userID || normalized.jenis != "Terlambat" || normalized.tanggalText != "2026-12-20" ||
		normalized.deskripsi != "Terlambat kembali" || normalized.sanksi == nil || *normalized.sanksi != "Teguran" {
		t.Fatalf("normalisasi create salah: %+v", normalized)
	}
	emptySanksi := valid
	emptySanksi.Sanksi = strPtr("   ")
	normalizedEmpty, err := normalizeCreateRequest(emptySanksi)
	if err != nil || normalizedEmpty.sanksi != nil {
		t.Fatalf("sanksi kosong harus nil: %+v err=%v", normalizedEmpty, err)
	}
	tests := []struct {
		name  string
		req   CreateRequest
		field string
	}{
		{name: "user kosong", req: CreateRequest{UserID: " ", Jenis: "Terlambat", Tanggal: "2026-12-20", Deskripsi: "x"}, field: "user_id"},
		{name: "user invalid", req: CreateRequest{UserID: "bukan-uuid", Jenis: "Terlambat", Tanggal: "2026-12-20", Deskripsi: "x"}, field: "user_id"},
		{name: "jenis kosong", req: CreateRequest{UserID: userID.String(), Jenis: " ", Tanggal: "2026-12-20", Deskripsi: "x"}, field: "jenis"},
		{name: "jenis panjang", req: CreateRequest{UserID: userID.String(), Jenis: strings.Repeat("a", 121), Tanggal: "2026-12-20", Deskripsi: "x"}, field: "jenis"},
		{name: "tanggal kosong", req: CreateRequest{UserID: userID.String(), Jenis: "Terlambat", Tanggal: " ", Deskripsi: "x"}, field: "tanggal"},
		{name: "tanggal invalid", req: CreateRequest{UserID: userID.String(), Jenis: "Terlambat", Tanggal: "2026-12-40", Deskripsi: "x"}, field: "tanggal"},
		{name: "deskripsi kosong", req: CreateRequest{UserID: userID.String(), Jenis: "Terlambat", Tanggal: "2026-12-20", Deskripsi: " "}, field: "deskripsi"},
		{name: "deskripsi panjang", req: CreateRequest{UserID: userID.String(), Jenis: "Terlambat", Tanggal: "2026-12-20", Deskripsi: strings.Repeat("x", 5001)}, field: "deskripsi"},
		{name: "sanksi panjang", req: CreateRequest{UserID: userID.String(), Jenis: "Terlambat", Tanggal: "2026-12-20", Deskripsi: "x", Sanksi: strPtr(strings.Repeat("s", 5001))}, field: "sanksi"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizeCreateRequest(tc.req)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, want field %q", err, tc.field)
			}
		})
	}
}

func TestNormalizeFilter(t *testing.T) {
	filter, err := normalizeFilter(Filter{
		Jenis: "  Terlambat ", Q: "  RAHASIA ", TanggalDari: "2026-12-20", TanggalSampai: "2026-12-25",
		Page: 0, PerPage: 500,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filter.Page != 1 || filter.PerPage != 100 || filter.Jenis != "terlambat" || filter.Q != "rahasia" ||
		filter.TanggalDari != "2026-12-20" || filter.TanggalSampai != "2026-12-25" {
		t.Fatalf("normalisasi filter salah: %+v", filter)
	}
	defaults, err := normalizeFilter(Filter{})
	if err != nil || defaults.Page != 1 || defaults.PerPage != 20 {
		t.Fatalf("default pagination salah: %+v err=%v", defaults, err)
	}
	for _, tc := range []struct {
		name   string
		filter Filter
		field  string
	}{
		{name: "dari invalid", filter: Filter{TanggalDari: "20-12-2026"}, field: "tanggal_dari"},
		{name: "sampai invalid", filter: Filter{TanggalSampai: "2026-13-01"}, field: "tanggal_sampai"},
		{name: "terbalik", filter: Filter{TanggalDari: "2026-12-26", TanggalSampai: "2026-12-25"}, field: "tanggal_sampai"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizeFilter(tc.filter)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, want field %q", err, tc.field)
			}
		})
	}
}

func TestOptionalStringUnmarshal(t *testing.T) {
	var value OptionalString
	if err := json.Unmarshal([]byte(`"  Teguran  "`), &value); err != nil || !value.Set || value.Value == nil || *value.Value != "  Teguran  " || value.Invalid {
		t.Fatalf("string salah: %+v err=%v", value, err)
	}
	var nullValue OptionalString
	if err := json.Unmarshal([]byte(`null`), &nullValue); err != nil || !nullValue.Set || nullValue.Value != nil || nullValue.Invalid {
		t.Fatalf("null salah: %+v err=%v", nullValue, err)
	}
	for _, raw := range []string{`123`, `true`, `{}`} {
		var invalid OptionalString
		if err := json.Unmarshal([]byte(raw), &invalid); err != nil || !invalid.Set || !invalid.Invalid || invalid.Value != nil {
			t.Fatalf("input %s salah: %+v err=%v", raw, invalid, err)
		}
	}
}

func TestToResponse(t *testing.T) {
	id := uuid.New()
	userID := uuid.New()
	now := time.Now().UTC()
	item := &Pelanggaran{
		ID: id, AsramaID: uuid.New(), Asrama: &asrama.Asrama{Nama: "Asrama A"},
		UserID: userID, User: &auth.User{Nama: "Warga A", Email: "warga@test.local", NoHP: "081200000000"},
		Jenis: "Terlambat", Tanggal: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Deskripsi: "Terlambat kembali", Sanksi: strPtr("Teguran"),
		DicatatOleh: uuid.New(), Pencatat: &auth.User{Nama: "Pengelola A"},
		CreatedAt: now, UpdatedAt: now,
	}
	response := toResponse(item)
	if response.ID != id || response.AsramaNama != "Asrama A" || response.UserID != userID ||
		response.WargaNama != "Warga A" || response.Jenis != "Terlambat" || response.Tanggal != "2026-12-20" ||
		response.Deskripsi != "Terlambat kembali" || response.Sanksi == nil || *response.Sanksi != "Teguran" ||
		response.DicatatOlehNama != "Pengelola A" {
		t.Fatalf("response salah: %+v", response)
	}
	raw, _ := json.Marshal(response)
	for _, forbidden := range []string{"warga@test.local", "081200000000", "email", "no_hp"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("response membocorkan %q: %s", forbidden, raw)
		}
	}
}

func strPtr(value string) *string { return &value }
