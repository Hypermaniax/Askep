package peminjaman

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/middleware"
	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

type fakeChecker struct {
	allow bool
	err   error
	menu  string
	aksi  string
	calls int
}

func (f *fakeChecker) CheckPermission(_ context.Context, _ middleware.AsramaContext, menuKode, aksi string) (bool, error) {
	f.calls++
	f.menu = menuKode
	f.aksi = aksi
	return f.allow, f.err
}

func strPtr(value string) *string { return &value }
func intPtr(value int) *int       { return &value }

func TestOptionalTypesUnmarshal(t *testing.T) {
	id := uuid.New()
	var validUUID OptionalUUID
	if err := json.Unmarshal([]byte(`"`+id.String()+`"`), &validUUID); err != nil || !validUUID.Set || validUUID.Value == nil || *validUUID.Value != id || validUUID.Invalid {
		t.Fatalf("uuid valid salah: %+v err=%v", validUUID, err)
	}
	var nullUUID OptionalUUID
	if err := json.Unmarshal([]byte(`null`), &nullUUID); err != nil || !nullUUID.Set || nullUUID.Value != nil || nullUUID.Invalid {
		t.Fatalf("uuid null salah: %+v err=%v", nullUUID, err)
	}
	var emptyUUID OptionalUUID
	if err := json.Unmarshal([]byte(`"   "`), &emptyUUID); err != nil || !emptyUUID.Set || emptyUUID.Value != nil || emptyUUID.Invalid {
		t.Fatalf("uuid kosong salah: %+v err=%v", emptyUUID, err)
	}
	for _, raw := range []string{`123`, `"bukan-uuid"`, `true`} {
		var invalid OptionalUUID
		if err := json.Unmarshal([]byte(raw), &invalid); err != nil || !invalid.Set || !invalid.Invalid || invalid.Value != nil {
			t.Fatalf("uuid %s salah: %+v err=%v", raw, invalid, err)
		}
	}
	var validInt OptionalInt
	if err := json.Unmarshal([]byte(`50`), &validInt); err != nil || !validInt.Set || validInt.Value == nil || *validInt.Value != 50 || validInt.Invalid {
		t.Fatalf("int valid salah: %+v err=%v", validInt, err)
	}
	var nullInt OptionalInt
	if err := json.Unmarshal([]byte(`null`), &nullInt); err != nil || !nullInt.Set || nullInt.Value != nil || nullInt.Invalid {
		t.Fatalf("int null salah: %+v err=%v", nullInt, err)
	}
	for _, raw := range []string{`1.5`, `"10"`, `true`, `{}`} {
		var invalid OptionalInt
		if err := json.Unmarshal([]byte(raw), &invalid); err != nil || !invalid.Set || !invalid.Invalid || invalid.Value != nil {
			t.Fatalf("int %s salah: %+v err=%v", raw, invalid, err)
		}
	}
}

func TestTanggalJamParsing(t *testing.T) {
	parsed, text, err := parseTanggal(" 2026-12-20 ", "tanggal")
	if err != nil || text != "2026-12-20" || parsed.Format("2006-01-02") != "2026-12-20" {
		t.Fatalf("parse tanggal salah: parsed=%v text=%q err=%v", parsed, text, err)
	}
	for _, value := range []string{"", "  ", "29-12-2026", "2026-02-30"} {
		_, _, err := parseTanggal(value, "tanggal")
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) || validationErr.Field != "tanggal" {
			t.Fatalf("tanggal %q harus error field tanggal: %v", value, err)
		}
	}
	for _, tc := range []struct {
		input string
		want  string
	}{{" 08:30 ", "08:30"}, {"08:30:45", "08:30"}, {"23:59", "23:59"}} {
		got, err := parseJam(tc.input, "jam_mulai")
		if err != nil || got != tc.want {
			t.Fatalf("parseJam(%q) = %q, %v; want %q", tc.input, got, err, tc.want)
		}
	}
	for _, value := range []string{"", "  ", "25:00", "08.30"} {
		_, err := parseJam(value, "jam_mulai")
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) || validationErr.Field != "jam_mulai" {
			t.Fatalf("jam %q harus error field jam_mulai: %v", value, err)
		}
	}
	if err := validateJamRange("08:00", "10:00"); err != nil {
		t.Fatalf("range valid error: %v", err)
	}
	for _, pair := range [][2]string{{"10:00", "10:00"}, {"10:00", "09:59"}} {
		err := validateJamRange(pair[0], pair[1])
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) || validationErr.Field != "jam_selesai" {
			t.Fatalf("range %v harus error field jam_selesai: %v", pair, err)
		}
	}
}

func TestNormalizeCreateAreaRequest(t *testing.T) {
	normalized, err := normalizeCreateAreaRequest(CreateAreaRequest{
		Nama: "  Lapangan  ", Jenis: "  Lapangan ", Kapasitas: OptionalInt{Set: true, Value: intPtr(100)},
		Catatan: "  Outdoor  ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if normalized.nama != "Lapangan" || normalized.jenis != "Lapangan" || normalized.kapasitas == nil || *normalized.kapasitas != 100 ||
		normalized.catatan != "Outdoor" || !normalized.isActive {
		t.Fatalf("normalisasi area salah: %+v", normalized)
	}
	explicitFalse := CreateAreaRequest{Nama: "Aula", Jenis: "aula", IsActive: boolPtr(false)}
	normalizedFalse, err := normalizeCreateAreaRequest(explicitFalse)
	if err != nil || normalizedFalse.isActive || normalizedFalse.kapasitas != nil {
		t.Fatalf("is_active false / kapasitas null salah: %+v err=%v", normalizedFalse, err)
	}
	tests := []struct {
		name  string
		req   CreateAreaRequest
		field string
	}{
		{name: "nama kosong", req: CreateAreaRequest{Nama: " ", Jenis: "aula"}, field: "nama"},
		{name: "nama panjang", req: CreateAreaRequest{Nama: strings.Repeat("a", 121), Jenis: "aula"}, field: "nama"},
		{name: "jenis kosong", req: CreateAreaRequest{Nama: "Aula", Jenis: " "}, field: "jenis"},
		{name: "jenis panjang", req: CreateAreaRequest{Nama: "Aula", Jenis: strings.Repeat("j", 41)}, field: "jenis"},
		{name: "kapasitas invalid", req: CreateAreaRequest{Nama: "Aula", Jenis: "aula", Kapasitas: OptionalInt{Set: true, Invalid: true}}, field: "kapasitas"},
		{name: "kapasitas nol", req: CreateAreaRequest{Nama: "Aula", Jenis: "aula", Kapasitas: OptionalInt{Set: true, Value: intPtr(0)}}, field: "kapasitas"},
		{name: "kapasitas negatif", req: CreateAreaRequest{Nama: "Aula", Jenis: "aula", Kapasitas: OptionalInt{Set: true, Value: intPtr(-1)}}, field: "kapasitas"},
		{name: "catatan panjang", req: CreateAreaRequest{Nama: "Aula", Jenis: "aula", Catatan: strings.Repeat("c", 5001)}, field: "catatan"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizeCreateAreaRequest(tc.req)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, want field %q", err, tc.field)
			}
		})
	}
}

func TestBuildAreaUpdatePlan(t *testing.T) {
	item := &Area{Nama: "Lapangan", Jenis: "lapangan", Kapasitas: intPtr(50), Catatan: "Outdoor", IsActive: true}
	empty, err := buildAreaUpdatePlan(item, UpdateAreaRequest{})
	if err != nil || len(empty.updates) != 0 || len(empty.fields) != 0 {
		t.Fatalf("request kosong harus tanpa perubahan: %+v err=%v", empty, err)
	}
	noop, err := buildAreaUpdatePlan(item, UpdateAreaRequest{
		Nama: strPtr(" Lapangan "), Jenis: strPtr("lapangan"), Kapasitas: OptionalInt{Set: true, Value: intPtr(50)},
		Catatan: strPtr("Outdoor "), IsActive: boolPtr(true),
	})
	if err != nil || len(noop.updates) != 0 || len(noop.fields) != 0 {
		t.Fatalf("nilai sama harus tanpa perubahan: %+v err=%v", noop, err)
	}
	plan, err := buildAreaUpdatePlan(item, UpdateAreaRequest{
		Nama: strPtr(" Aula "), Jenis: strPtr(" aula "), Kapasitas: OptionalInt{Set: true, Value: intPtr(80)},
		Catatan: strPtr(" Indoor "), IsActive: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.updates["nama"] != "Aula" || plan.updates["jenis"] != "aula" || plan.updates["kapasitas"] != 80 ||
		plan.updates["catatan"] != "Indoor" || plan.updates["is_active"] != false {
		t.Fatalf("update plan area salah: %+v", plan.updates)
	}
	if strings.Join(plan.fields, ",") != "catatan,is_active,jenis,kapasitas,nama" {
		t.Fatalf("fields area salah: %v", plan.fields)
	}
	clearPlan, err := buildAreaUpdatePlan(item, UpdateAreaRequest{Kapasitas: OptionalInt{Set: true, Value: nil}})
	if err != nil || len(clearPlan.fields) != 1 || clearPlan.fields[0] != "kapasitas" || clearPlan.updates["kapasitas"] != nil {
		t.Fatalf("clear kapasitas salah: %+v err=%v", clearPlan, err)
	}
	tests := []struct {
		name  string
		req   UpdateAreaRequest
		field string
	}{
		{name: "nama kosong", req: UpdateAreaRequest{Nama: strPtr(" ")}, field: "nama"},
		{name: "nama panjang", req: UpdateAreaRequest{Nama: strPtr(strings.Repeat("a", 121))}, field: "nama"},
		{name: "jenis kosong", req: UpdateAreaRequest{Jenis: strPtr(" ")}, field: "jenis"},
		{name: "jenis panjang", req: UpdateAreaRequest{Jenis: strPtr(strings.Repeat("j", 41))}, field: "jenis"},
		{name: "kapasitas invalid", req: UpdateAreaRequest{Kapasitas: OptionalInt{Set: true, Invalid: true}}, field: "kapasitas"},
		{name: "kapasitas nol", req: UpdateAreaRequest{Kapasitas: OptionalInt{Set: true, Value: intPtr(0)}}, field: "kapasitas"},
		{name: "catatan panjang", req: UpdateAreaRequest{Catatan: strPtr(strings.Repeat("c", 5001))}, field: "catatan"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildAreaUpdatePlan(item, tc.req)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, want field %q", err, tc.field)
			}
		})
	}
}

func TestNormalizeCreatePeminjaman(t *testing.T) {
	areaID := uuid.New()
	wargaID := uuid.New()
	normalized, err := normalizeCreatePeminjaman(CreatePeminjamanRequest{
		AreaID: OptionalUUID{Set: true, Value: &areaID}, Tanggal: " 2026-12-20 ",
		JamMulai: " 08:00 ", JamSelesai: "10:00:00", PeminjamNama: "  Andi  ",
		WargaID: OptionalUUID{Set: true, Value: &wargaID}, Keperluan: "  Latihan  ",
		Catatan: "  Bawa bola  ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if normalized.areaID != areaID || normalized.tanggalText != "2026-12-20" || normalized.jamMulai != "08:00" ||
		normalized.jamSelesai != "10:00" || normalized.peminjamNama != "Andi" || normalized.wargaID == nil ||
		*normalized.wargaID != wargaID || normalized.keperluan != "Latihan" || normalized.status != StatusDijadwalkan ||
		normalized.catatan != "Bawa bola" {
		t.Fatalf("normalisasi create peminjaman salah: %+v", normalized)
	}
	withoutOptional, err := normalizeCreatePeminjaman(CreatePeminjamanRequest{
		AreaID: OptionalUUID{Set: true, Value: &areaID}, Tanggal: "2026-12-20",
		JamMulai: "08:00", JamSelesai: "10:00", PeminjamNama: "Andi", Keperluan: "Latihan",
		Status: strPtr(" DIJADWALKAN "),
	})
	if err != nil || withoutOptional.wargaID != nil || withoutOptional.status != StatusDijadwalkan {
		t.Fatalf("opsional/status default salah: %+v err=%v", withoutOptional, err)
	}
	base := func() CreatePeminjamanRequest {
		return CreatePeminjamanRequest{
			AreaID: OptionalUUID{Set: true, Value: &areaID}, Tanggal: "2026-12-20",
			JamMulai: "08:00", JamSelesai: "10:00", PeminjamNama: "Andi", Keperluan: "Latihan",
		}
	}
	tests := []struct {
		name   string
		mutate func(*CreatePeminjamanRequest)
		field  string
	}{
		{name: "area kosong", mutate: func(r *CreatePeminjamanRequest) { r.AreaID = OptionalUUID{} }, field: "area_id"},
		{name: "area null", mutate: func(r *CreatePeminjamanRequest) { r.AreaID = OptionalUUID{Set: true} }, field: "area_id"},
		{name: "area invalid", mutate: func(r *CreatePeminjamanRequest) { r.AreaID = OptionalUUID{Set: true, Invalid: true} }, field: "area_id"},
		{name: "tanggal kosong", mutate: func(r *CreatePeminjamanRequest) { r.Tanggal = " " }, field: "tanggal"},
		{name: "tanggal invalid", mutate: func(r *CreatePeminjamanRequest) { r.Tanggal = "2026-02-30" }, field: "tanggal"},
		{name: "jam mulai invalid", mutate: func(r *CreatePeminjamanRequest) { r.JamMulai = "25:00" }, field: "jam_mulai"},
		{name: "jam selesai kosong", mutate: func(r *CreatePeminjamanRequest) { r.JamSelesai = " " }, field: "jam_selesai"},
		{name: "jam selesai sama", mutate: func(r *CreatePeminjamanRequest) { r.JamSelesai = r.JamMulai }, field: "jam_selesai"},
		{name: "jam selesai sebelum", mutate: func(r *CreatePeminjamanRequest) { r.JamSelesai = "07:59" }, field: "jam_selesai"},
		{name: "peminjam kosong", mutate: func(r *CreatePeminjamanRequest) { r.PeminjamNama = " " }, field: "peminjam_nama"},
		{name: "peminjam panjang", mutate: func(r *CreatePeminjamanRequest) { r.PeminjamNama = strings.Repeat("p", 121) }, field: "peminjam_nama"},
		{name: "warga invalid", mutate: func(r *CreatePeminjamanRequest) { r.WargaID = OptionalUUID{Set: true, Invalid: true} }, field: "warga_id"},
		{name: "keperluan kosong", mutate: func(r *CreatePeminjamanRequest) { r.Keperluan = " " }, field: "keperluan"},
		{name: "keperluan panjang", mutate: func(r *CreatePeminjamanRequest) { r.Keperluan = strings.Repeat("k", 5001) }, field: "keperluan"},
		{name: "status invalid", mutate: func(r *CreatePeminjamanRequest) { r.Status = strPtr("menunggu") }, field: "status"},
		{name: "status kosong", mutate: func(r *CreatePeminjamanRequest) { r.Status = strPtr(" ") }, field: "status"},
		{name: "catatan panjang", mutate: func(r *CreatePeminjamanRequest) { r.Catatan = strings.Repeat("c", 5001) }, field: "catatan"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := base()
			tc.mutate(&req)
			_, err := normalizeCreatePeminjaman(req)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, want field %q", err, tc.field)
			}
		})
	}
}

func TestBuildPeminjamanUpdatePlan(t *testing.T) {
	areaID := uuid.New()
	otherAreaID := uuid.New()
	wargaID := uuid.New()
	tanggal := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	item := &PeminjamanArea{
		ID: uuid.New(), AsramaID: uuid.New(), AreaID: areaID, Tanggal: tanggal,
		JamMulai: "08:00", JamSelesai: "10:00", PeminjamNama: "Andi",
		WargaID: &wargaID, Keperluan: "Latihan", Status: StatusDijadwalkan, Catatan: "Awal",
	}
	empty, err := buildPeminjamanUpdatePlan(item, UpdatePeminjamanRequest{})
	if err != nil || len(empty.updates) != 0 || len(empty.fields) != 0 || empty.scheduleChanged {
		t.Fatalf("request kosong harus tanpa perubahan: %+v err=%v", empty, err)
	}
	noop, err := buildPeminjamanUpdatePlan(item, UpdatePeminjamanRequest{
		AreaID: OptionalUUID{Set: true, Value: &areaID}, Tanggal: strPtr("2026-12-20"),
		JamMulai: strPtr(" 08:00 "), JamSelesai: strPtr("10:00:00"), PeminjamNama: strPtr(" Andi "),
		WargaID: OptionalUUID{Set: true, Value: &wargaID}, Keperluan: strPtr("Latihan "), Status: strPtr("dijadwalkan"),
		Catatan: strPtr(" Awal "),
	})
	if err != nil || len(noop.updates) != 0 || len(noop.fields) != 0 || noop.scheduleChanged {
		t.Fatalf("nilai sama harus tanpa perubahan: %+v err=%v", noop, err)
	}
	plan, err := buildPeminjamanUpdatePlan(item, UpdatePeminjamanRequest{
		AreaID: OptionalUUID{Set: true, Value: &otherAreaID}, Tanggal: strPtr("2026-12-21"),
		JamMulai: strPtr("09:00"), JamSelesai: strPtr("11:30"), PeminjamNama: strPtr(" Budi "),
		WargaID: OptionalUUID{Set: true, Value: nil}, Keperluan: strPtr(" Rapat "), Status: strPtr("selesai"),
		Catatan: strPtr(" Selesai "),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !plan.areaChanged || !plan.wargaChanged || !plan.scheduleChanged || plan.areaID != otherAreaID || plan.wargaID != nil ||
		plan.tanggalText != "2026-12-21" || plan.jamMulai != "09:00" || plan.jamSelesai != "11:30" || plan.status != StatusSelesai {
		t.Fatalf("update plan peminjaman salah: %+v", plan)
	}
	if plan.updates["area_id"] != otherAreaID || plan.updates["tanggal"] != time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC) ||
		plan.updates["jam_mulai"] != "09:00" || plan.updates["jam_selesai"] != "11:30" || plan.updates["peminjam_nama"] != "Budi" ||
		plan.updates["keperluan"] != "Rapat" || plan.updates["status"] != StatusSelesai || plan.updates["catatan"] != "Selesai" {
		t.Fatalf("updates peminjaman salah: %+v", plan.updates)
	}
	if value, ok := plan.updates["warga_id"]; !ok || value != nil {
		t.Fatalf("warga_id harus dikosongkan: %+v", plan.updates)
	}
	if strings.Join(plan.fields, ",") != "area_id,catatan,jam_mulai,jam_selesai,keperluan,peminjam_nama,status,tanggal,warga_id" {
		t.Fatalf("fields peminjaman salah: %v", plan.fields)
	}
	statusPlan, err := buildPeminjamanUpdatePlan(item, UpdatePeminjamanRequest{Status: strPtr("dibatalkan")})
	if err != nil || !statusPlan.scheduleChanged || statusPlan.status != StatusDibatalkan {
		t.Fatalf("status plan salah: %+v err=%v", statusPlan, err)
	}
	invalidCases := []struct {
		name  string
		req   UpdatePeminjamanRequest
		field string
	}{
		{name: "area null", req: UpdatePeminjamanRequest{AreaID: OptionalUUID{Set: true}}, field: "area_id"},
		{name: "area invalid", req: UpdatePeminjamanRequest{AreaID: OptionalUUID{Set: true, Invalid: true}}, field: "area_id"},
		{name: "tanggal invalid", req: UpdatePeminjamanRequest{Tanggal: strPtr("20-12-2026")}, field: "tanggal"},
		{name: "jam mulai invalid", req: UpdatePeminjamanRequest{JamMulai: strPtr("25:00")}, field: "jam_mulai"},
		{name: "jam selesai invalid", req: UpdatePeminjamanRequest{JamSelesai: strPtr("xx:xx")}, field: "jam_selesai"},
		{name: "range terbalik", req: UpdatePeminjamanRequest{JamMulai: strPtr("11:00")}, field: "jam_selesai"},
		{name: "peminjam kosong", req: UpdatePeminjamanRequest{PeminjamNama: strPtr(" ")}, field: "peminjam_nama"},
		{name: "peminjam panjang", req: UpdatePeminjamanRequest{PeminjamNama: strPtr(strings.Repeat("p", 121))}, field: "peminjam_nama"},
		{name: "warga invalid", req: UpdatePeminjamanRequest{WargaID: OptionalUUID{Set: true, Invalid: true}}, field: "warga_id"},
		{name: "keperluan kosong", req: UpdatePeminjamanRequest{Keperluan: strPtr(" ")}, field: "keperluan"},
		{name: "keperluan panjang", req: UpdatePeminjamanRequest{Keperluan: strPtr(strings.Repeat("k", 5001))}, field: "keperluan"},
		{name: "status invalid", req: UpdatePeminjamanRequest{Status: strPtr("menunggu")}, field: "status"},
		{name: "status kosong", req: UpdatePeminjamanRequest{Status: strPtr(" ")}, field: "status"},
		{name: "catatan panjang", req: UpdatePeminjamanRequest{Catatan: strPtr(strings.Repeat("c", 5001))}, field: "catatan"},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildPeminjamanUpdatePlan(item, tc.req)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, want field %q", err, tc.field)
			}
		})
	}
}

func TestNormalizeFilters(t *testing.T) {
	filter, err := normalizePeminjamanFilter(PeminjamanFilter{
		Tanggal: " 2026-12-20 ", TanggalDari: "2026-12-20", TanggalSampai: "2026-12-25",
		Status: " DIJADWALKAN ", Q: "  LATIHAN ", Page: 0, PerPage: 500,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filter.Page != 1 || filter.PerPage != 100 || filter.Tanggal != "2026-12-20" ||
		filter.TanggalDari != "2026-12-20" || filter.TanggalSampai != "2026-12-25" ||
		filter.Status != StatusDijadwalkan || filter.Q != "latihan" {
		t.Fatalf("normalisasi filter peminjaman salah: %+v", filter)
	}
	defaults, err := normalizePeminjamanFilter(PeminjamanFilter{})
	if err != nil || defaults.Page != 1 || defaults.PerPage != 20 {
		t.Fatalf("default pagination salah: %+v err=%v", defaults, err)
	}
	invalidFilters := []struct {
		name   string
		filter PeminjamanFilter
		field  string
	}{
		{name: "tanggal invalid", filter: PeminjamanFilter{Tanggal: "20-12-2026"}, field: "tanggal"},
		{name: "dari invalid", filter: PeminjamanFilter{TanggalDari: "2026-13-01"}, field: "tanggal_dari"},
		{name: "sampai invalid", filter: PeminjamanFilter{TanggalSampai: "2026-02-30"}, field: "tanggal_sampai"},
		{name: "terbalik", filter: PeminjamanFilter{TanggalDari: "2026-12-26", TanggalSampai: "2026-12-25"}, field: "tanggal_sampai"},
		{name: "status invalid", filter: PeminjamanFilter{Status: "menunggu"}, field: "status"},
	}
	for _, tc := range invalidFilters {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizePeminjamanFilter(tc.filter)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, want field %q", err, tc.field)
			}
		})
	}
	areaFilter := normalizeAreaFilter(AreaFilter{Jenis: " LAPANGAN ", Page: 0, PerPage: 0})
	if areaFilter.Jenis != "lapangan" || areaFilter.Page != 1 || areaFilter.PerPage != 20 {
		t.Fatalf("normalisasi filter area salah: %+v", areaFilter)
	}
}

func TestRequireManagerAndScope(t *testing.T) {
	asramaID := uuid.New()
	active := middleware.AsramaContext{UserID: uuid.New(), AsramaID: &asramaID}
	checker := &fakeChecker{allow: true}
	service := &Service{checker: checker}
	if err := service.requireManager(context.Background(), active); err != nil {
		t.Fatalf("manager diizinkan: %v", err)
	}
	if checker.menu != menuKode || checker.aksi != middleware.AksiManage {
		t.Fatalf("cek izin salah: menu=%q aksi=%q", checker.menu, checker.aksi)
	}
	checker.allow = false
	if err := service.requireManager(context.Background(), active); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-manager harus ErrForbidden: %v", err)
	}
	checker.err = errors.New("db rusak")
	if err := service.requireManager(context.Background(), active); err == nil || errors.Is(err, ErrForbidden) {
		t.Fatalf("error checker harus diteruskan: %v", err)
	}
	if err := service.requireManager(context.Background(), middleware.AsramaContext{AllAsrama: true, IsSuperAdmin: true}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("mode semua asrama tidak boleh menulis: %v", err)
	}
	if err := service.requireManager(context.Background(), middleware.AsramaContext{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("tanpa asrama tidak boleh menulis: %v", err)
	}
	if scope, err := readScope(middleware.AsramaContext{AllAsrama: true, IsSuperAdmin: true}); err != nil || scope != nil {
		t.Fatalf("super semua asrama harus scope nil: %v %v", scope, err)
	}
	if _, err := readScope(middleware.AsramaContext{AllAsrama: true}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-super semua asrama harus ErrForbidden: %v", err)
	}
	if _, err := readScope(middleware.AsramaContext{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("tanpa asrama harus ErrForbidden: %v", err)
	}
	if scope, err := readScope(active); err != nil || scope == nil || *scope != asramaID {
		t.Fatalf("scope asrama salah: %v %v", scope, err)
	}
	if !canRead(middleware.AsramaContext{AllAsrama: true, IsSuperAdmin: true}, asramaID) || canRead(middleware.AsramaContext{AllAsrama: true}, asramaID) {
		t.Fatal("canRead semua asrama salah")
	}
	if !canRead(active, asramaID) || canRead(active, uuid.New()) || canRead(middleware.AsramaContext{}, asramaID) {
		t.Fatal("canRead asrama salah")
	}
}

func TestResponsesAndMutationJSON(t *testing.T) {
	id := uuid.New()
	asramaID := uuid.New()
	areaID := uuid.New()
	wargaID := uuid.New()
	now := time.Now().UTC()
	item := &PeminjamanArea{
		ID: id, AsramaID: asramaID, Asrama: &asrama.Asrama{Nama: "Asrama A"},
		AreaID: areaID, Area: &Area{Nama: "Lapangan"},
		Tanggal:  time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		JamMulai: "08:00:00", JamSelesai: "10:00:00", PeminjamNama: "Andi",
		WargaID: &wargaID, Warga: &auth.User{Nama: "Warga A", Email: "warga@test.local", NoHP: "081200000000"},
		Keperluan: "Latihan", Status: StatusDijadwalkan, Catatan: "Catatan",
		CreatedBy: uuid.New(), Pembuat: &auth.User{Nama: "Pengelola A", Email: "pengelola@test.local"},
		CreatedAt: now, UpdatedAt: now,
	}
	response := toPeminjamanResponse(item)
	if response.ID != id || response.AsramaNama != "Asrama A" || response.AreaNama != "Lapangan" ||
		response.Tanggal != "2026-12-20" || response.JamMulai != "08:00" || response.JamSelesai != "10:00" ||
		response.WargaNama != "Warga A" || response.PembuatNama != "Pengelola A" {
		t.Fatalf("response peminjaman salah: %+v", response)
	}
	raw, _ := json.Marshal(response)
	for _, forbidden := range []string{"warga@test.local", "pengelola@test.local", "081200000000", "email", "no_hp", "password"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("response membocorkan %q: %s", forbidden, raw)
		}
	}
	warningRaw, _ := json.Marshal(PeminjamanMutationResponse{
		Bentrok:         []BentrokResponse{{ID: uuid.New(), AreaNama: "Lapangan", JamMulai: "08:00", JamSelesai: "10:00"}},
		ButuhKonfirmasi: true,
	})
	var warning map[string]any
	if err := json.Unmarshal(warningRaw, &warning); err != nil {
		t.Fatalf("marshal warning: %v", err)
	}
	if warning["butuh_konfirmasi"] != true || len(warning["bentrok"].([]any)) != 1 {
		t.Fatalf("warning JSON salah: %v", warning)
	}
	if _, exists := warning["id"]; exists {
		t.Fatalf("warning tidak boleh memuat id: %v", warning)
	}
	successRaw, _ := json.Marshal(PeminjamanMutationResponse{
		PeminjamanResponse: &response, Bentrok: make([]BentrokResponse, 0), ButuhKonfirmasi: false,
	})
	var success map[string]any
	if err := json.Unmarshal(successRaw, &success); err != nil {
		t.Fatalf("marshal success: %v", err)
	}
	if success["id"] != id.String() || success["butuh_konfirmasi"] != false || len(success["bentrok"].([]any)) != 0 {
		t.Fatalf("success JSON salah: %v", success)
	}
	if emptyBentrok, _ := json.Marshal(toBentrokResponses(nil)); string(emptyBentrok) != "[]" {
		t.Fatalf("bentrok kosong harus []: %s", emptyBentrok)
	}
	area := &Area{ID: id, AsramaID: asramaID, Asrama: &asrama.Asrama{Nama: "Asrama A"}, Nama: "Lapangan", Jenis: "lapangan", Kapasitas: intPtr(50), IsActive: true}
	areaResponse := toAreaResponse(area)
	if areaResponse.AsramaNama != "Asrama A" || areaResponse.Kapasitas == nil || *areaResponse.Kapasitas != 50 || !areaResponse.IsActive {
		t.Fatalf("response area salah: %+v", areaResponse)
	}
}

func boolPtr(value bool) *bool { return &value }
