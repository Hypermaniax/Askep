package struktur

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/middleware"
	"askep/backend/internal/modules/asrama"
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

func TestOptionalStringUnmarshal(t *testing.T) {
	var value OptionalString
	if err := json.Unmarshal([]byte(`"  Bendahara  "`), &value); err != nil || !value.Set || value.Value == nil || *value.Value != "  Bendahara  " || value.Invalid {
		t.Fatalf("string salah: %+v err=%v", value, err)
	}
	var nullValue OptionalString
	if err := json.Unmarshal([]byte(`null`), &nullValue); err != nil || !nullValue.Set || nullValue.Value != nil || nullValue.Invalid {
		t.Fatalf("null salah: %+v err=%v", nullValue, err)
	}
	for _, raw := range []string{`123`, `true`, `{}`, `[]`} {
		var invalid OptionalString
		if err := json.Unmarshal([]byte(raw), &invalid); err != nil || !invalid.Set || !invalid.Invalid || invalid.Value != nil {
			t.Fatalf("input %s salah: %+v err=%v", raw, invalid, err)
		}
	}
}

func TestNormalizeCreateRequest(t *testing.T) {
	normalized, err := normalizeCreateRequest(CreateRequest{
		Jabatan: "  Ketua  ", Nama: "  Andi  ", Urutan: 2,
		Periode: OptionalString{Set: true, Value: strPtr(" 2026/2027 ")},
		Kontak:  OptionalString{Set: true, Value: strPtr(" 081234567890 ")},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if normalized.jabatan != "Ketua" || normalized.nama != "Andi" || normalized.urutan != 2 ||
		normalized.periode == nil || *normalized.periode != "2026/2027" ||
		normalized.kontak == nil || *normalized.kontak != "081234567890" {
		t.Fatalf("normalisasi create salah: %+v", normalized)
	}
	blankOptional, err := normalizeCreateRequest(CreateRequest{
		Jabatan: "Ketua", Nama: "Andi",
		Periode: OptionalString{Set: true, Value: strPtr("   ")},
		Kontak:  OptionalString{Set: true, Value: nil},
	})
	if err != nil || blankOptional.periode != nil || blankOptional.kontak != nil {
		t.Fatalf("opsional kosong harus nil: %+v err=%v", blankOptional, err)
	}
	tests := []struct {
		name  string
		req   CreateRequest
		field string
	}{
		{name: "jabatan kosong", req: CreateRequest{Jabatan: " ", Nama: "Andi"}, field: "jabatan"},
		{name: "jabatan panjang", req: CreateRequest{Jabatan: strings.Repeat("a", 101), Nama: "Andi"}, field: "jabatan"},
		{name: "nama kosong", req: CreateRequest{Jabatan: "Ketua", Nama: " "}, field: "nama"},
		{name: "nama panjang", req: CreateRequest{Jabatan: "Ketua", Nama: strings.Repeat("a", 121)}, field: "nama"},
		{name: "urutan negatif", req: CreateRequest{Jabatan: "Ketua", Nama: "Andi", Urutan: -1}, field: "urutan"},
		{name: "periode invalid", req: CreateRequest{Jabatan: "Ketua", Nama: "Andi", Periode: OptionalString{Set: true, Invalid: true}}, field: "periode"},
		{name: "periode panjang", req: CreateRequest{Jabatan: "Ketua", Nama: "Andi", Periode: OptionalString{Set: true, Value: strPtr(strings.Repeat("p", 101))}}, field: "periode"},
		{name: "kontak invalid", req: CreateRequest{Jabatan: "Ketua", Nama: "Andi", Kontak: OptionalString{Set: true, Invalid: true}}, field: "kontak"},
		{name: "kontak panjang", req: CreateRequest{Jabatan: "Ketua", Nama: "Andi", Kontak: OptionalString{Set: true, Value: strPtr(strings.Repeat("k", 101))}}, field: "kontak"},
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

func TestBuildUpdatePlan(t *testing.T) {
	item := &StrukturOrganisasi{
		Jabatan: "Ketua", Nama: "Andi", Periode: strPtr("2026/2027"),
		Kontak: strPtr("081234567890"), Urutan: 1,
	}
	empty, err := buildUpdatePlan(item, UpdateRequest{})
	if err != nil || len(empty.updates) != 0 || len(empty.fields) != 0 {
		t.Fatalf("request kosong harus tanpa perubahan: %+v err=%v", empty, err)
	}
	noop, err := buildUpdatePlan(item, UpdateRequest{
		Jabatan: strPtr("  Ketua "), Nama: strPtr("Andi "), Urutan: intPtr(1),
		Periode: OptionalString{Set: true, Value: strPtr(" 2026/2027 ")},
		Kontak:  OptionalString{Set: true, Value: strPtr(" 081234567890 ")},
	})
	if err != nil || len(noop.updates) != 0 || len(noop.fields) != 0 {
		t.Fatalf("nilai sama harus tanpa perubahan: %+v err=%v", noop, err)
	}
	plan, err := buildUpdatePlan(item, UpdateRequest{
		Jabatan: strPtr("  Sekretaris "), Nama: strPtr(" Budi "), Urutan: intPtr(2),
		Periode: OptionalString{Set: true, Value: strPtr(" 2027/2028 ")},
		Kontak:  OptionalString{Set: true, Value: nil},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.updates["jabatan"] != "Sekretaris" || plan.updates["nama"] != "Budi" || plan.updates["urutan"] != 2 ||
		plan.updates["periode"] == nil || *(plan.updates["periode"].(*string)) != "2027/2028" {
		t.Fatalf("update plan salah: %+v", plan.updates)
	}
	if value, ok := plan.updates["kontak"]; !ok || value != (*string)(nil) {
		t.Fatalf("kontak harus dikosongkan: %+v", plan.updates)
	}
	if strings.Join(plan.fields, ",") != "jabatan,kontak,nama,periode,urutan" {
		t.Fatalf("fields salah: %v", plan.fields)
	}
	clearPlan, err := buildUpdatePlan(item, UpdateRequest{
		Periode: OptionalString{Set: true, Value: nil},
		Kontak:  OptionalString{Set: true, Value: strPtr("   ")},
	})
	if err != nil || len(clearPlan.fields) != 2 || clearPlan.updates["periode"] != (*string)(nil) || clearPlan.updates["kontak"] != (*string)(nil) {
		t.Fatalf("clear opsional salah: %+v err=%v", clearPlan, err)
	}

	tests := []struct {
		name  string
		req   UpdateRequest
		field string
	}{
		{name: "jabatan kosong", req: UpdateRequest{Jabatan: strPtr("   ")}, field: "jabatan"},
		{name: "jabatan panjang", req: UpdateRequest{Jabatan: strPtr(strings.Repeat("a", 101))}, field: "jabatan"},
		{name: "nama kosong", req: UpdateRequest{Nama: strPtr("   ")}, field: "nama"},
		{name: "nama panjang", req: UpdateRequest{Nama: strPtr(strings.Repeat("a", 121))}, field: "nama"},
		{name: "urutan negatif", req: UpdateRequest{Urutan: intPtr(-1)}, field: "urutan"},
		{name: "periode invalid", req: UpdateRequest{Periode: OptionalString{Set: true, Invalid: true}}, field: "periode"},
		{name: "periode panjang", req: UpdateRequest{Periode: OptionalString{Set: true, Value: strPtr(strings.Repeat("p", 101))}}, field: "periode"},
		{name: "kontak invalid", req: UpdateRequest{Kontak: OptionalString{Set: true, Invalid: true}}, field: "kontak"},
		{name: "kontak panjang", req: UpdateRequest{Kontak: OptionalString{Set: true, Value: strPtr(strings.Repeat("k", 101))}}, field: "kontak"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildUpdatePlan(item, tc.req)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, want field %q", err, tc.field)
			}
		})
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
	if checker.menu != "struktur_organisasi" || checker.aksi != middleware.AksiManage {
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
	allAsrama := middleware.AsramaContext{UserID: uuid.New(), AllAsrama: true, IsSuperAdmin: true}
	if err := service.requireManager(context.Background(), allAsrama); !errors.Is(err, ErrForbidden) {
		t.Fatalf("mode semua asrama tidak boleh menulis: %v", err)
	}
	noAsrama := middleware.AsramaContext{UserID: uuid.New()}
	if err := service.requireManager(context.Background(), noAsrama); !errors.Is(err, ErrForbidden) {
		t.Fatalf("tanpa asrama tidak boleh menulis: %v", err)
	}
	superChecker := &fakeChecker{}
	superService := &Service{checker: superChecker}
	superActive := middleware.AsramaContext{UserID: uuid.New(), AsramaID: &asramaID, IsSuperAdmin: true}
	if err := superService.requireManager(context.Background(), superActive); err != nil || superChecker.calls != 0 {
		t.Fatalf("super admin aktif harus boleh tanpa cek menu: err=%v calls=%d", err, superChecker.calls)
	}
	if !canRead(middleware.AsramaContext{AllAsrama: true, IsSuperAdmin: true}, asramaID) {
		t.Fatal("super semua asrama harus bisa baca")
	}
	if canRead(middleware.AsramaContext{AllAsrama: true}, asramaID) {
		t.Fatal("non-super semua asrama tidak boleh baca")
	}
	if !canRead(active, asramaID) || canRead(active, uuid.New()) {
		t.Fatal("scope baca asrama salah")
	}
	if canRead(middleware.AsramaContext{}, asramaID) {
		t.Fatal("tanpa asrama tidak boleh baca")
	}
}

func TestNormalizePage(t *testing.T) {
	page, perPage := normalizePage(0, 0)
	if page != 1 || perPage != 20 {
		t.Fatalf("default pagination salah: %d %d", page, perPage)
	}
	page, perPage = normalizePage(-2, 500)
	if page != 1 || perPage != 100 {
		t.Fatalf("batas pagination salah: %d %d", page, perPage)
	}
	page, perPage = normalizePage(3, 15)
	if page != 3 || perPage != 15 {
		t.Fatalf("pagination valid salah: %d %d", page, perPage)
	}
}

func TestToResponse(t *testing.T) {
	id := uuid.New()
	asramaID := uuid.New()
	now := time.Now().UTC()
	item := &StrukturOrganisasi{
		ID: id, AsramaID: asramaID, Asrama: &asrama.Asrama{Nama: "Asrama A"},
		Jabatan: "Ketua", Nama: "Andi", Periode: strPtr("2026/2027"),
		Kontak: strPtr("081234567890"), Urutan: 1, CreatedAt: now, UpdatedAt: now,
	}
	response := toResponse(item)
	if response.ID != id || response.AsramaID != asramaID || response.AsramaNama != "Asrama A" ||
		response.Jabatan != "Ketua" || response.Nama != "Andi" || response.Periode == nil || *response.Periode != "2026/2027" ||
		response.Kontak == nil || *response.Kontak != "081234567890" || response.Urutan != 1 {
		t.Fatalf("response salah: %+v", response)
	}
	raw, _ := json.Marshal(response)
	for _, forbidden := range []string{"user_id", "role_id", "email", "password", "role_menus"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("response tidak boleh memuat %q: %s", forbidden, raw)
		}
	}
	withoutAsrama := toResponse(&StrukturOrganisasi{ID: id, AsramaID: asramaID})
	if withoutAsrama.AsramaNama != "" || withoutAsrama.Periode != nil || withoutAsrama.Kontak != nil {
		t.Fatalf("response tanpa relasi salah: %+v", withoutAsrama)
	}
}
