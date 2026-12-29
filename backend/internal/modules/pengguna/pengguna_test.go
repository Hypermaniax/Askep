package pengguna

import (
	"errors"
	"strings"
	"testing"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/rbac"
	"github.com/google/uuid"
)

func TestGenerateTemporaryPassword(t *testing.T) {
	seen := make(map[string]struct{})
	for i := 0; i < 20; i++ {
		password, err := generateTemporaryPassword()
		if err != nil {
			t.Fatalf("generateTemporaryPassword() error = %v", err)
		}
		if len(password) != temporaryPasswordLength {
			t.Fatalf("panjang password = %d, mau %d", len(password), temporaryPasswordLength)
		}
		for _, char := range password {
			if !strings.ContainsRune(temporaryPasswordAlphabet, char) {
				t.Fatalf("karakter %q di luar alphabet", char)
			}
		}
		if _, duplicate := seen[password]; duplicate {
			t.Fatalf("password duplikat: %q", password)
		}
		seen[password] = struct{}{}
	}
}

func TestValidateCreate(t *testing.T) {
	input, err := validateCreate(CreateRequest{
		Nama: "  Budi Santoso  ", Email: "  Budi@Test.Local ", NoHP: " 08123 ",
		JenisKelamin: "l", AsalDaerah: " Batam ",
	})
	if err != nil {
		t.Fatalf("validateCreate() error = %v", err)
	}
	if input.Nama != "Budi Santoso" || input.Email != "budi@test.local" || input.NoHP != "08123" ||
		input.JenisKelamin != "L" || input.AsalDaerah != "Batam" || input.StatusPelajar != "lainnya" {
		t.Fatalf("normalisasi input salah: %+v", input)
	}

	cases := []struct {
		name  string
		req   CreateRequest
		field string
	}{
		{name: "nama kosong", req: CreateRequest{Nama: " ", Email: "a@test.local"}, field: "nama"},
		{name: "nama terlalu panjang", req: CreateRequest{Nama: strings.Repeat("a", 121), Email: "a@test.local"}, field: "nama"},
		{name: "email kosong", req: CreateRequest{Nama: "Budi"}, field: "email"},
		{name: "email invalid", req: CreateRequest{Nama: "Budi", Email: "bukan-email"}, field: "email"},
		{name: "email terlalu panjang", req: CreateRequest{Nama: "Budi", Email: strings.Repeat("a", 150) + "@test.local"}, field: "email"},
		{name: "no hp terlalu panjang", req: CreateRequest{Nama: "Budi", Email: "a@test.local", NoHP: strings.Repeat("1", 31)}, field: "no_hp"},
		{name: "jenis kelamin invalid", req: CreateRequest{Nama: "Budi", Email: "a@test.local", JenisKelamin: "X"}, field: "jenis_kelamin"},
		{name: "asal terlalu panjang", req: CreateRequest{Nama: "Budi", Email: "a@test.local", AsalDaerah: strings.Repeat("a", 101)}, field: "asal_daerah"},
		{name: "status invalid", req: CreateRequest{Nama: "Budi", Email: "a@test.local", StatusPelajar: "dosen"}, field: "status_pelajar"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validateCreate(tc.req)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tc.field {
				t.Fatalf("error = %v, mau ValidationError field %s", err, tc.field)
			}
		})
	}
}

func TestNormalizeFilter(t *testing.T) {
	asramaID := uuid.New()
	roleID := uuid.New()
	active := false
	got, err := normalizeFilter(Filter{
		Q: "  Budi  ", IsActive: &active, AsramaID: " " + asramaID.String() + " ",
		RoleID: roleID.String(), Page: 0, PerPage: 500,
	})
	if err != nil {
		t.Fatalf("normalizeFilter() error = %v", err)
	}
	if got.Q != "Budi" || got.IsActive == nil || *got.IsActive != false {
		t.Fatalf("filter teks/aktif salah: %+v", got)
	}
	if got.AsramaID != asramaID.String() || got.RoleID != roleID.String() {
		t.Fatalf("filter UUID salah: %+v", got)
	}
	if got.Page != 1 || got.PerPage != 100 {
		t.Fatalf("pagination salah: page=%d perPage=%d", got.Page, got.PerPage)
	}

	for field, filter := range map[string]Filter{
		"asrama_id": {AsramaID: "bukan-uuid"},
		"role_id":   {RoleID: "bukan-uuid"},
		"q":         {Q: strings.Repeat("a", 101)},
	} {
		_, err := normalizeFilter(filter)
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) || validationErr.Field != field {
			t.Fatalf("filter %s error = %v", field, err)
		}
	}
}

func TestToResponseMembershipAndSuperAdmin(t *testing.T) {
	user := &auth.User{ID: uuid.New(), Nama: "Budi", Email: "budi@test.local", IsActive: true}
	asramaID := uuid.New()
	roleID := uuid.New()
	memberships := []rbac.UserRole{
		{
			UserID: user.ID, AsramaID: &asramaID, RoleID: roleID,
			Asrama: &asrama.Asrama{ID: asramaID, Nama: "Asrama A"},
			Role:   &rbac.Role{ID: roleID, Nama: "Pengelola", Slug: "pengelola", AsramaID: &asramaID},
		},
	}
	response := toResponse(user, memberships)
	if response.IsSuperAdmin {
		t.Fatal("pengelola tidak boleh ditandai super admin")
	}
	if len(response.Keanggotaan) != 1 || response.Keanggotaan[0].AsramaNama == "" || response.Keanggotaan[0].RoleNama != "Pengelola" {
		t.Fatalf("keanggotaan salah: %+v", response.Keanggotaan)
	}

	superMembership := []rbac.UserRole{{
		UserID: user.ID, RoleID: roleID,
		Role: &rbac.Role{ID: roleID, Nama: "Super Admin", Slug: rbac.SuperAdminRoleSlug, IsLocked: true},
	}}
	superResponse := toResponse(user, superMembership)
	if !superResponse.IsSuperAdmin {
		t.Fatal("assignment global super_admin harus ditandai")
	}
	if superResponse.Keanggotaan[0].AsramaID != nil || superResponse.Keanggotaan[0].AsramaNama != "" {
		t.Fatalf("keanggotaan global salah: %+v", superResponse.Keanggotaan[0])
	}
}
