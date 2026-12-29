package pengaduan

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/kamar"
	"askep/backend/internal/storage"
	"github.com/google/uuid"
)

func TestIsValidStatus(t *testing.T) {
	valid := []string{StatusBaru, StatusDiproses, StatusSelesai, StatusDitolak}
	for _, status := range valid {
		if !IsValidStatus(status) {
			t.Fatalf("status %q should be valid", status)
		}
	}
	for _, status := range []string{"", "baru ", "BARU", "open", "pending"} {
		if IsValidStatus(status) {
			t.Fatalf("status %q should be invalid", status)
		}
	}
}

func TestNormalizeCreateRequest(t *testing.T) {
	kamarID := uuid.New()
	rawKamar := kamarID.String()
	empty := "  "
	tooLongJudul := strings.Repeat("a", 161)
	tooLongKategori := strings.Repeat("b", 61)
	tests := []struct {
		name      string
		req       CreateRequest
		wantErr   bool
		field     string
		wantKamar *uuid.UUID
	}{
		{name: "valid tanpa kamar", req: CreateRequest{Judul: "  Lampu Mati ", Kategori: " Listrik ", Deskripsi: "  Mati total  "}},
		{name: "valid dengan kamar", req: CreateRequest{Judul: "Lampu", Kategori: "Listrik", Deskripsi: "Mati", KamarID: &rawKamar}, wantKamar: &kamarID},
		{name: "kamar kosong dianggap tanpa kamar", req: CreateRequest{Judul: "Lampu", Kategori: "Listrik", Deskripsi: "Mati", KamarID: &empty}},
		{name: "judul kosong", req: CreateRequest{Judul: "  ", Kategori: "Listrik", Deskripsi: "Mati"}, wantErr: true, field: "judul"},
		{name: "judul terlalu panjang", req: CreateRequest{Judul: tooLongJudul, Kategori: "Listrik", Deskripsi: "Mati"}, wantErr: true, field: "judul"},
		{name: "kategori kosong", req: CreateRequest{Judul: "Lampu", Kategori: " ", Deskripsi: "Mati"}, wantErr: true, field: "kategori"},
		{name: "kategori terlalu panjang", req: CreateRequest{Judul: "Lampu", Kategori: tooLongKategori, Deskripsi: "Mati"}, wantErr: true, field: "kategori"},
		{name: "deskripsi kosong", req: CreateRequest{Judul: "Lampu", Kategori: "Listrik", Deskripsi: ""}, wantErr: true, field: "deskripsi"},
		{name: "deskripsi terlalu panjang", req: CreateRequest{Judul: "Lampu", Kategori: "Listrik", Deskripsi: strings.Repeat("c", 5001)}, wantErr: true, field: "deskripsi"},
		{name: "kamar bukan uuid", req: CreateRequest{Judul: "Lampu", Kategori: "Listrik", Deskripsi: "Mati", KamarID: strPtr("bukan-uuid")}, wantErr: true, field: "kamar_id"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeCreateRequest(tc.req)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected validation error")
				}
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
					t.Fatalf("error = %v, want field %q", err, tc.field)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.kamarID == nil {
				if tc.wantKamar != nil {
					t.Fatalf("kamarID = nil, want %s", *tc.wantKamar)
				}
			} else if tc.wantKamar == nil || *got.kamarID != *tc.wantKamar {
				t.Fatalf("kamarID = %v, want %v", got.kamarID, tc.wantKamar)
			}
		})
	}

	normalized, err := normalizeCreateRequest(CreateRequest{Judul: "  Lampu Mati ", Kategori: " Listrik ", Deskripsi: "  Mati total  "})
	if err != nil || normalized.judul != "Lampu Mati" || normalized.kategori != "Listrik" || normalized.deskripsi != "Mati total" {
		t.Fatalf("normalisasi trim salah: %+v err=%v", normalized, err)
	}
}

func TestTanggalRange(t *testing.T) {
	from, to, err := tanggalRange(Filter{TanggalDari: "2026-12-29", TanggalSampai: "2026-12-29"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFrom := time.Date(2026, 12, 28, 17, 0, 0, 0, time.UTC)
	wantTo := time.Date(2026, 12, 29, 17, 0, 0, 0, time.UTC)
	if from == nil || !from.Equal(wantFrom) || to == nil || !to.Equal(wantTo) {
		t.Fatalf("range salah: from=%v to=%v", from, to)
	}
	emptyFrom, emptyTo, err := tanggalRange(Filter{})
	if err != nil || emptyFrom != nil || emptyTo != nil {
		t.Fatalf("range kosong salah: from=%v to=%v err=%v", emptyFrom, emptyTo, err)
	}
	for _, tc := range []struct {
		name   string
		filter Filter
		field  string
	}{
		{name: "dari invalid", filter: Filter{TanggalDari: "29-12-2026"}, field: "tanggal_dari"},
		{name: "sampai invalid", filter: Filter{TanggalSampai: "2026-13-01"}, field: "tanggal_sampai"},
		{name: "terbalik", filter: Filter{TanggalDari: "2026-12-30", TanggalSampai: "2026-12-29"}, field: "tanggal_sampai"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := tanggalRange(tc.filter)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, want field %q", err, tc.field)
			}
		})
	}
}

func TestValidateFotoData(t *testing.T) {
	png := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, []byte("isi-png")...)
	jpeg := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, []byte("isi-jpeg")...)
	pdf := []byte("%PDF-1.4 isi-dokumen")
	if err := validateFotoData(png); err != nil {
		t.Fatalf("png valid ditolak: %v", err)
	}
	if err := validateFotoData(jpeg); err != nil {
		t.Fatalf("jpeg valid ditolak: %v", err)
	}
	var validationErr *ValidationError
	if err := validateFotoData([]byte("bukan gambar")); !errors.As(err, &validationErr) || validationErr.Field != "foto" {
		t.Fatalf("teks harus ditolak 422 foto: %v", err)
	}
	if err := validateFotoData(pdf); !errors.As(err, &validationErr) || validationErr.Field != "foto" {
		t.Fatalf("pdf harus ditolak: %v", err)
	}
	if err := validateFotoData(nil); !errors.As(err, &validationErr) || validationErr.Field != "foto" {
		t.Fatalf("file kosong harus ditolak: %v", err)
	}
	large := make([]byte, maxFotoBytes+1)
	copy(large, png)
	if err := validateFotoData(large); !errors.Is(err, storage.ErrFileTooLarge) {
		t.Fatalf("file > 5MB error = %v, want ErrFileTooLarge", err)
	}
}

func TestOptionalUUIDUnmarshal(t *testing.T) {
	validID := uuid.New()
	var valid OptionalUUID
	if err := json.Unmarshal([]byte(`"`+validID.String()+`"`), &valid); err != nil || !valid.Set || valid.Value == nil || *valid.Value != validID || valid.Invalid {
		t.Fatalf("uuid valid salah: %+v err=%v", valid, err)
	}
	var nullValue OptionalUUID
	if err := json.Unmarshal([]byte(`null`), &nullValue); err != nil || !nullValue.Set || nullValue.Value != nil || nullValue.Invalid {
		t.Fatalf("null salah: %+v err=%v", nullValue, err)
	}
	var emptyValue OptionalUUID
	if err := json.Unmarshal([]byte(`"  "`), &emptyValue); err != nil || !emptyValue.Set || emptyValue.Value != nil || emptyValue.Invalid {
		t.Fatalf("string kosong salah: %+v err=%v", emptyValue, err)
	}
	for _, raw := range []string{`"bukan-uuid"`, `123`, `true`} {
		var invalid OptionalUUID
		if err := json.Unmarshal([]byte(raw), &invalid); err != nil || !invalid.Set || !invalid.Invalid || invalid.Value != nil {
			t.Fatalf("input %s salah: %+v err=%v", raw, invalid, err)
		}
	}
}

func TestToResponse(t *testing.T) {
	id := uuid.New()
	pelapor := &auth.User{Nama: "Pengelola A"}
	penangan := &auth.User{Nama: "Pengelola B"}
	now := time.Now().UTC()
	item := &Pengaduan{
		ID: id, AsramaID: uuid.New(), Asrama: &asrama.Asrama{Nama: "Asrama A"},
		Judul: "Lampu mati", Kategori: "listrik", Deskripsi: "Mati", Status: StatusDiproses,
		DilaporkanOleh: uuid.New(), Pelapor: pelapor,
		DitanganiOleh: ptrUUID(uuid.New()), Penangan: penangan,
		CreatedAt: now, UpdatedAt: now,
	}
	response := toResponse(item)
	if response.FotoURL != nil || response.KamarKode != "" || response.AsramaNama != "Asrama A" || response.DilaporkanOlehNama != "Pengelola A" || response.DitanganiOlehNama != "Pengelola B" {
		t.Fatalf("response tanpa foto/kamar salah: %+v", response)
	}
	if response.ID != id || response.Status != StatusDiproses {
		t.Fatalf("field dasar salah: %+v", response)
	}
	foto := "pengaduan/a/b/c.png"
	kamarID := uuid.New()
	item.FotoPath = &foto
	item.KamarID = &kamarID
	item.Kamar = &kamar.Kamar{Kode: "A-01"}
	withFoto := toResponse(item)
	wantURL := "/api/v1/pengaduan/" + id.String() + "/foto"
	if withFoto.FotoURL == nil || *withFoto.FotoURL != wantURL || withFoto.KamarKode != "A-01" {
		t.Fatalf("response dengan foto/kamar salah: %+v", withFoto)
	}
	raw, _ := json.Marshal(withFoto)
	if strings.Contains(string(raw), "foto_path") || strings.Contains(string(raw), foto) {
		t.Fatalf("respons membocorkan foto_path: %s", raw)
	}
}

func strPtr(value string) *string { return &value }

func ptrUUID(id uuid.UUID) *uuid.UUID { return &id }
