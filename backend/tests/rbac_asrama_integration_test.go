//go:build integration

package tests

import (
	"net/http"
	"testing"

	"askep/backend/internal/modules/rbac"
)

func TestAsramaRbacIntegration(t *testing.T) {
	env := newTestEnvironment(t)

	login := func(email, password string) {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": email, "password": password}, nil)
		if status != http.StatusOK {
			t.Fatalf("login %s status=%d body=%v", email, status, body)
		}
	}

	login(testSuperAdminEmail, testSuperAdminPassword)
	asramaPayload := func(nama, jenis string) map[string]any {
		return map[string]any{
			"nama": nama, "jenis": jenis, "alamat": "Batam", "aturan_keanggotaan": "Tertib",
			"iuran_nominal": 150000, "periode_tagihan": "bulanan", "tanggal_jatuh_tempo": 10,
			"wajib_status_pelajar": true, "dokumen_wajib": []string{"ktp"}, "pendaftaran_dibuka": true,
		}
	}
	status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas", asramaPayload("Asrama A", "putra"), nil)
	if status != http.StatusCreated {
		t.Fatalf("buat asrama A status=%d body=%v", status, body)
	}
	asramaA := dataMap(t, body)["id"].(string)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/asramas", asramaPayload("Asrama B", "putri"), nil)
	if status != http.StatusCreated {
		t.Fatalf("buat asrama B status=%d body=%v", status, body)
	}
	asramaB := dataMap(t, body)["id"].(string)
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}

	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/asramas/"+asramaA, map[string]any{"pendaftaran_dibuka": false}, headerA)
	if status != http.StatusOK || dataMap(t, body)["pendaftaran_dibuka"] != false {
		t.Fatalf("update pendaftaran_dibuka status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/asramas", nil, nil)
	if status != http.StatusOK || len(body["data"].([]any)) != 2 {
		t.Fatalf("list asrama super status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/asramas/"+asramaA+"/roles", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("list role A status=%d body=%v", status, body)
	}
	roleID := map[string]string{}
	for _, raw := range body["data"].([]any) {
		item := raw.(map[string]any)
		roleID[item["slug"].(string)] = item["id"].(string)
	}
	if roleID["pengelola"] == "" || roleID["warga"] == "" {
		t.Fatalf("role default tidak lengkap: %v", roleID)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/roles/"+roleID["warga"]+"/menus", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("menu role warga status=%d body=%v", status, body)
	}
	wargaMenus := dataMap(t, body)["menus"].([]any)
	seenWarga := map[string]map[string]any{}
	for _, raw := range wargaMenus {
		item := raw.(map[string]any)
		seenWarga[item["kode"].(string)] = item
	}
	if _, exists := seenWarga["pengaturan.pengguna"]; exists {
		t.Fatal("matriks role asrama tidak boleh memuat pengaturan.pengguna")
	}
	if seenWarga["dashboard"]["can_view"] != true || seenWarga["berita"]["can_manage"] != false || seenWarga["berita"]["can_view"] == true {
		t.Fatalf("default warga tidak sesuai: %v", seenWarga)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/roles/"+roleID["pengelola"]+"/menus", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("menu role pengelola status=%d body=%v", status, body)
	}
	foundBeritaManage := false
	for _, raw := range dataMap(t, body)["menus"].([]any) {
		item := raw.(map[string]any)
		if item["kode"] == "berita" && item["can_view"] == true && item["can_manage"] == true && item["can_import"] == false {
			foundBeritaManage = true
		}
	}
	if !foundBeritaManage {
		t.Fatal("default pengelola harus punya berita view+manage")
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/menus", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("list menu status=%d body=%v", status, body)
	}
	menuID := map[string]string{}
	for _, raw := range body["data"].([]any) {
		item := raw.(map[string]any)
		menuID[item["kode"].(string)] = item["id"].(string)
	}
	if _, exists := menuID["berita"]; !exists {
		t.Fatal("menu berita tidak ditemukan")
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"nama": "Pengguna A", "email": "pengguna-a@test.local", "password": "rahasia12345",
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("register pengguna status=%d body=%v", status, body)
	}
	userID := dataMap(t, body)["id"].(string)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/roles/"+roleID["pengelola"]+"/anggota", map[string]any{"user_id": userID}, headerA)
	if status != http.StatusOK {
		t.Fatalf("assign anggota status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/roles/"+roleID["pengelola"]+"/anggota", nil, headerA)
	if status != http.StatusOK || len(body["data"].([]any)) != 1 {
		t.Fatalf("list anggota pengelola status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/menus/"+menuID["berita"], map[string]any{"is_active": false}, headerA)
	if status != http.StatusOK {
		t.Fatalf("hide berita status=%d body=%v", status, body)
	}
	login("pengguna-a@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/menus", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("me menus pengelola status=%d body=%v", status, body)
	}
	menuData := dataMap(t, body)
	if menuData["asrama_id"] != asramaA || menuData["all_asrama"] != false {
		t.Fatalf("me menus context tidak sesuai: %v", menuData)
	}
	if hasMenuKode(menuData["menus"].([]any), "berita") {
		t.Fatal("menu berita nonaktif masih muncul di /me/menus")
	}
	if !hasMenuKode(menuData["menus"].([]any), "dashboard") || !hasMenuKode(menuData["menus"].([]any), "pengaturan.role") {
		t.Fatalf("menu pengelola tidak lengkap: %v", menuData)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/asramas/"+asramaB+"/roles", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A membaca role B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/menus", nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A memilih asrama B status=%d body=%v", status, body)
	}

	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/menus/"+menuID["berita"], map[string]any{"is_active": true}, headerA)
	if status != http.StatusOK {
		t.Fatalf("restore berita status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/menus/"+menuID["berita"], map[string]any{"is_active": true}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("tulis mode semua asrama status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/asramas/"+asramaA+"/roles", map[string]any{
		"nama": "Keamanan", "slug": "keamanan", "deskripsi": "Role khusus A",
	}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat role kustom status=%d body=%v", status, body)
	}
	customRoleID := dataMap(t, body)["id"].(string)
	status, body, _ = env.doJSON(t, http.MethodPut, "/api/v1/roles/"+customRoleID+"/menus", map[string]any{
		"menus": []map[string]any{{"menu_id": menuID["dashboard"], "can_view": true}},
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("set menu role kustom status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/roles/"+customRoleID, map[string]any{"nama": "Keamanan Malam"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["nama"] != "Keamanan Malam" {
		t.Fatalf("update role kustom status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/roles/"+customRoleID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("hapus role kustom status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/asramas/"+asramaB+"/roles", nil, headerB)
	if status != http.StatusOK {
		t.Fatalf("list role B status=%d body=%v", status, body)
	}
	for _, raw := range body["data"].([]any) {
		if raw.(map[string]any)["slug"] == "keamanan" {
			t.Fatal("role kustom A bocor ke asrama B")
		}
	}

	var superRole rbac.Role
	if err := env.db.Where(&rbac.Role{Slug: rbac.SuperAdminRoleSlug}).Where(map[string]any{"asrama_id": nil}).First(&superRole).Error; err != nil {
		t.Fatalf("membaca super role: %v", err)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/roles/"+roleID["pengelola"]+"/anggota/"+userID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("hapus anggota status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/roles/"+superRole.ID.String(), map[string]any{"nama": "Ubah"}, headerA)
	if status != http.StatusConflict {
		t.Fatalf("ubah super role status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"nama": "Calon Warga", "email": "calon@test.local", "password": "rahasia12345",
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("register calon status=%d body=%v", status, body)
	}
	login("calon@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/menus", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me menus calon status=%d body=%v", status, body)
	}
	calonMenus := dataMap(t, body)["menus"].([]any)
	if !hasMenuKode(calonMenus, "dashboard") || !hasMenuKode(calonMenus, "pendaftaran") || !hasMenuKode(calonMenus, "profil") {
		t.Fatalf("menu calon tidak lengkap: %v", calonMenus)
	}
	if hasMenuKode(calonMenus, "keuangan.tagihan") || hasMenuKode(calonMenus, "pengaturan.asrama") {
		t.Fatalf("calon mendapat menu terlarang: %v", calonMenus)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/menus", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("calon memilih asrama status=%d body=%v", status, body)
	}

	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/menus", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me menus super semua asrama status=%d body=%v", status, body)
	}
	superMenus := dataMap(t, body)
	if superMenus["all_asrama"] != true || !hasMenuKode(superMenus["menus"].([]any), "pengaturan.pengguna") || !hasMenuKode(superMenus["menus"].([]any), "berita") {
		t.Fatalf("menu super tidak lengkap: %v", superMenus)
	}
}

func hasMenuKode(items []any, kode string) bool {
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if item["kode"] == kode {
			return true
		}
		if children, ok := item["children"].([]any); ok && hasMenuKode(children, kode) {
			return true
		}
	}
	return false
}
