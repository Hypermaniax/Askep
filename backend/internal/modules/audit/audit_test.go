package audit

import (
	"errors"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/middleware"
	"github.com/google/uuid"
)

func TestNormalizeFilterScopeAndDateRange(t *testing.T) {
	asramaA := uuid.New()
	asramaB := uuid.New()
	userID := uuid.New()

	pengelola := middleware.AsramaContext{AsramaID: &asramaA}
	got, err := normalizeFilter(pengelola, Filter{
		From: "2026-12-29", To: "2026-12-29", UserID: userID.String(),
		Aksi: " kamar.create ", Entitas: " kamar ", AsramaID: asramaB.String(),
		Page: 0, PageSize: 500,
	})
	if err != nil {
		t.Fatalf("normalizeFilter() error = %v", err)
	}
	if got.query.AsramaID == nil || *got.query.AsramaID != asramaA {
		t.Fatalf("scope pengelola harus asrama aktif, dapat %v", got.query.AsramaID)
	}
	if got.page != 1 || got.pageSize != 100 {
		t.Fatalf("pagination tidak dinormalisasi: page=%d pageSize=%d", got.page, got.pageSize)
	}
	if got.query.Aksi != "kamar.create" || got.query.Entitas != "kamar" {
		t.Fatalf("filter teks tidak di-trim: %+v", got.query)
	}
	if got.query.UserID == nil || *got.query.UserID != userID {
		t.Fatalf("filter user tidak terpasang: %v", got.query.UserID)
	}
	wib := time.FixedZone("WIB", 7*60*60)
	wantFrom := time.Date(2026, 12, 29, 0, 0, 0, 0, wib).UTC()
	wantTo := time.Date(2026, 12, 30, 0, 0, 0, 0, wib).UTC()
	if got.query.From == nil || !got.query.From.Equal(wantFrom) {
		t.Fatalf("from = %v, mau %v", got.query.From, wantFrom)
	}
	if got.query.To == nil || !got.query.To.Equal(wantTo) {
		t.Fatalf("to = %v, mau %v", got.query.To, wantTo)
	}

	superAll := middleware.AsramaContext{IsSuperAdmin: true, AllAsrama: true}
	got, err = normalizeFilter(superAll, Filter{})
	if err != nil {
		t.Fatalf("normalizeFilter(super all) error = %v", err)
	}
	if got.query.AsramaID != nil {
		t.Fatalf("super all asrama harus tanpa filter asrama, dapat %v", got.query.AsramaID)
	}

	got, err = normalizeFilter(superAll, Filter{AsramaID: asramaB.String()})
	if err != nil {
		t.Fatalf("normalizeFilter(super filter) error = %v", err)
	}
	if got.query.AsramaID == nil || *got.query.AsramaID != asramaB {
		t.Fatalf("super filter asrama tidak dipakai: %v", got.query.AsramaID)
	}

	superHeader := middleware.AsramaContext{IsSuperAdmin: true, AsramaID: &asramaA}
	got, err = normalizeFilter(superHeader, Filter{})
	if err != nil {
		t.Fatalf("normalizeFilter(super header) error = %v", err)
	}
	if got.query.AsramaID == nil || *got.query.AsramaID != asramaA {
		t.Fatalf("super header harus scope asrama aktif: %v", got.query.AsramaID)
	}
	got, err = normalizeFilter(superHeader, Filter{AsramaID: asramaB.String()})
	if err != nil {
		t.Fatalf("normalizeFilter(super header + filter) error = %v", err)
	}
	if got.query.AsramaID == nil || *got.query.AsramaID != asramaB {
		t.Fatalf("super filter asrama eksplisit harus dihormati: %v", got.query.AsramaID)
	}
}

func TestNormalizeFilterValidation(t *testing.T) {
	asramaA := uuid.New()
	pengelola := middleware.AsramaContext{AsramaID: &asramaA}

	cases := []struct {
		name   string
		ac     middleware.AsramaContext
		filter Filter
		field  string
	}{
		{name: "from invalid", ac: pengelola, filter: Filter{From: "29-12-2026"}, field: "from"},
		{name: "to invalid", ac: pengelola, filter: Filter{To: "2026/12/29"}, field: "to"},
		{name: "to before from", ac: pengelola, filter: Filter{From: "2026-12-29", To: "2026-12-28"}, field: "to"},
		{name: "user id invalid", ac: pengelola, filter: Filter{UserID: "bukan-uuid"}, field: "user_id"},
		{name: "asrama id invalid", ac: pengelola, filter: Filter{AsramaID: "bukan-uuid"}, field: "asrama_id"},
		{name: "aksi terlalu panjang", ac: pengelola, filter: Filter{Aksi: strings.Repeat("a", 81)}, field: "aksi"},
		{name: "entitas terlalu panjang", ac: pengelola, filter: Filter{Entitas: strings.Repeat("b", 61)}, field: "entitas"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizeFilter(tc.ac, tc.filter)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, mau ValidationError field %s", err, tc.field)
			}
		})
	}

	if _, err := normalizeFilter(middleware.AsramaContext{}, Filter{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-super tanpa asrama harus ErrForbidden, dapat %v", err)
	}

	got, err := normalizeFilter(pengelola, Filter{Page: 2, PageSize: 0})
	if err != nil || got.page != 2 || got.pageSize != defaultPageSize {
		t.Fatalf("default page size salah: %+v, err=%v", got, err)
	}
}
