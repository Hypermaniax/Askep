//go:build integration

package tests

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/peminjaman"
	"askep/backend/internal/modules/rbac"
	"github.com/google/uuid"
)

func peminjamanHasField(body map[string]any, field string) bool {
	errorObject, ok := body["error"].(map[string]any)
	if !ok {
		return false
	}
	details, _ := errorObject["details"].([]any)
	for _, raw := range details {
		detail, ok := raw.(map[string]any)
		if ok && detail["field"] == field {
			return true
		}
	}
	return false
}

func peminjamanItems(t *testing.T, body map[string]any) []map[string]any {
	t.Helper()
	data := dataMap(t, body)
	rawItems, ok := data["items"].([]any)
	if !ok {
		t.Fatalf("items bukan array: %v", data)
	}
	items := make([]map[string]any, 0, len(rawItems))
	for _, raw := range rawItems {
		item, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("item bukan objek: %v", raw)
		}
		items = append(items, item)
	}
	return items
}

func peminjamanIDs(t *testing.T, body map[string]any) []string {
	t.Helper()
	items := peminjamanItems(t, body)
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item["id"].(string))
	}
	return ids
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func peminjamanBentrokIDs(t *testing.T, data map[string]any) []string {
	t.Helper()
	raw, ok := data["bentrok"].([]any)
	if !ok {
		t.Fatalf("bentrok bukan array: %v", data)
	}
	ids := make([]string, 0, len(raw))
	for _, entry := range raw {
		item, ok := entry.(map[string]any)
		if !ok {
			t.Fatalf("bentrok bukan objek: %v", entry)
		}
		ids = append(ids, item["id"].(string))
	}
	return ids
}

func TestPeminjamanAreaIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	jars := map[string]http.CookieJar{}
	use := func(email, password string) {
		t.Helper()
		if jar, ok := jars[email]; ok {
			env.client.Jar = jar
			return
		}
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatalf("membuat cookie jar: %v", err)
		}
		env.client.Jar = jar
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": email, "password": password}, nil)
		if status != http.StatusOK {
			t.Fatalf("login %s status=%d body=%v", email, status, body)
		}
		jars[email] = jar
	}
	use(testSuperAdminEmail, testSuperAdminPassword)

	createAsrama := func(nama string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas", map[string]any{
			"nama": nama, "jenis": "putra", "alamat": "Batam", "wajib_status_pelajar": false,
			"pendaftaran_dibuka": true, "dokumen_wajib": []string{},
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("buat asrama %s status=%d body=%v", nama, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	asramaA := createAsrama("Asrama Peminjaman A")
	asramaB := createAsrama("Asrama Peminjaman B")
	asramaAUUID := uuidMust(t, asramaA)
	asramaBUUID := uuidMust(t, asramaB)
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}

	createKamar := func(header map[string]string, kode string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": 5}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA := createKamar(headerA, "A-01")
	kamarB := createKamar(headerB, "B-01")

	register := func(email, nama string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": nama, "email": email, "password": "rahasia12345", "no_hp": "081200000000",
			"jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	pengelolaAID := register("pengelola-peminjaman-a@test.local", "Pengelola A")
	pengelolaBID := register("pengelola-peminjaman-b@test.local", "Pengelola B")
	wargaAID := register("warga-peminjaman-a@test.local", "Warga A")
	wargaBID := register("warga-peminjaman-b@test.local", "Warga B")
	pengelolaAEmail := "pengelola-peminjaman-a@test.local"
	pengelolaBEmail := "pengelola-peminjaman-b@test.local"
	wargaAEmail := "warga-peminjaman-a@test.local"
	wargaBEmail := "warga-peminjaman-b@test.local"
	pengelolaAUUID := uuidMust(t, pengelolaAID)

	var roleA, roleB rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaAUUID, "pengelola").First(&roleA).Error; err != nil {
		t.Fatalf("membaca role pengelola A: %v", err)
	}
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaBUUID, "pengelola").First(&roleB).Error; err != nil {
		t.Fatalf("membaca role pengelola B: %v", err)
	}
	assign := func(asramaID, roleID uuid.UUID, userID string) {
		entry := rbac.UserRole{ID: uuid.New(), UserID: uuidMust(t, userID), AsramaID: &asramaID, RoleID: roleID}
		if err := env.db.Create(&entry).Error; err != nil {
			t.Fatalf("assign role peminjaman: %v", err)
		}
	}
	assign(asramaAUUID, roleA.ID, pengelolaAID)
	assign(asramaBUUID, roleB.ID, pengelolaBID)

	use(testSuperAdminEmail, testSuperAdminPassword)
	checkIn := func(userID, kamarID string, header map[string]string) {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+userID+"/check-in", map[string]any{"kamar_id": kamarID}, header)
		if status != http.StatusOK {
			t.Fatalf("check-in %s status=%d body=%v", userID, status, body)
		}
	}
	checkIn(wargaAID, kamarA, headerA)
	checkIn(wargaBID, kamarB, headerB)

	var superUser auth.User
	if err := env.db.Where("email = ?", testSuperAdminEmail).First(&superUser).Error; err != nil {
		t.Fatalf("membaca super admin: %v", err)
	}
	var wargaRole rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaAUUID, "warga").First(&wargaRole).Error; err != nil {
		t.Fatalf("membaca role warga A: %v", err)
	}
	var menuPeminjaman rbac.Menu
	if err := env.db.Where("kode = ?", "peminjaman_area").First(&menuPeminjaman).Error; err != nil {
		t.Fatalf("membaca menu peminjaman area: %v", err)
	}
	readWargaGrant := func() rbac.RoleMenu {
		var grant rbac.RoleMenu
		if err := env.db.Where("role_id = ? AND menu_id = ?", wargaRole.ID, menuPeminjaman.ID).First(&grant).Error; err != nil {
			t.Fatalf("membaca grant warga peminjaman: %v", err)
		}
		return grant
	}
	if grant := readWargaGrant(); !grant.CanView || grant.CanManage {
		t.Fatalf("warga default harus can_view saja: %+v", grant)
	}

	use(pengelolaAEmail, "rahasia12345")
	createArea := func(header map[string]string, payload map[string]any) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/area", payload, header)
		if status != http.StatusCreated {
			t.Fatalf("buat area %v status=%d body=%v", payload["nama"], status, body)
		}
		return dataMap(t, body)
	}
	listAreas := func(query string, header map[string]string) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/area"+query, nil, header)
		if status != http.StatusOK {
			t.Fatalf("list area %q status=%d body=%v", query, status, body)
		}
		return dataMap(t, body)
	}
	area1 := createArea(headerA, map[string]any{
		"nama": "  Lapangan  ", "jenis": "  Lapangan  ", "kapasitas": 100, "catatan": "  Outdoor  ",
	})
	area1ID := area1["id"].(string)
	area1UUID := uuidMust(t, area1ID)
	if area1["asrama_id"] != asramaA || area1["asrama_nama"] != "Asrama Peminjaman A" ||
		area1["nama"] != "Lapangan" || area1["jenis"] != "Lapangan" || area1["kapasitas"].(float64) != 100 ||
		area1["catatan"] != "Outdoor" || area1["is_active"] != true {
		t.Fatalf("area1 tidak sesuai: %v", area1)
	}
	for _, key := range []string{"user_id", "role_id", "email", "password"} {
		if _, exists := area1[key]; exists {
			t.Fatalf("respons area tidak boleh memuat %q: %v", key, area1)
		}
	}
	area2 := createArea(headerA, map[string]any{"nama": "Aula", "jenis": "aula", "kapasitas": 50, "is_active": true})
	area2ID := area2["id"].(string)
	area3 := createArea(headerA, map[string]any{"nama": "Ruang", "jenis": "ruang"})
	area3ID := area3["id"].(string)
	if area3["kapasitas"] != nil {
		t.Fatalf("kapasitas area3 harus null: %v", area3)
	}
	areaInactive := createArea(headerA, map[string]any{"nama": "Gudang", "jenis": "ruang", "is_active": false})
	areaInactiveID := areaInactive["id"].(string)
	areaInactiveUUID := uuidMust(t, areaInactiveID)
	if areaInactive["is_active"] != false {
		t.Fatalf("areaInactive harus nonaktif: %v", areaInactive)
	}

	use(pengelolaBEmail, "rahasia12345")
	areaB := createArea(headerB, map[string]any{"nama": "Lapangan B", "jenis": "lapangan", "kapasitas": 200})
	areaBID := areaB["id"].(string)

	use(pengelolaAEmail, "rahasia12345")
	invalidAreas := []struct {
		payload map[string]any
		field   string
	}{
		{map[string]any{"jenis": "aula"}, "nama"},
		{map[string]any{"nama": "   ", "jenis": "aula"}, "nama"},
		{map[string]any{"nama": strings.Repeat("a", 121), "jenis": "aula"}, "nama"},
		{map[string]any{"nama": "Aula"}, "jenis"},
		{map[string]any{"nama": "Aula", "jenis": "   "}, "jenis"},
		{map[string]any{"nama": "Aula", "jenis": strings.Repeat("j", 41)}, "jenis"},
		{map[string]any{"nama": "Aula", "jenis": "aula", "kapasitas": 0}, "kapasitas"},
		{map[string]any{"nama": "Aula", "jenis": "aula", "kapasitas": -1}, "kapasitas"},
		{map[string]any{"nama": "Aula", "jenis": "aula", "kapasitas": "banyak"}, "kapasitas"},
		{map[string]any{"nama": "Aula", "jenis": "aula", "catatan": strings.Repeat("c", 5001)}, "catatan"},
	}
	for _, tc := range invalidAreas {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/area", tc.payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" || !peminjamanHasField(body, tc.field) {
			t.Fatalf("validasi area %v harus 422 field %s: status=%d body=%v", tc.payload, tc.field, status, body)
		}
	}
	var areaCount int64
	env.db.Model(&peminjaman.Area{}).Where("asrama_id = ?", asramaAUUID).Count(&areaCount)
	if areaCount != 4 {
		t.Fatalf("create area invalid tidak boleh menambah data: %d", areaCount)
	}

	areaList := listAreas("", headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": areaList}); strings.Join(ids, ",") != strings.Join([]string{area2ID, areaInactiveID, area1ID, area3ID}, ",") {
		t.Fatalf("urutan list area salah: %v", ids)
	}
	if meta := areaList["meta"].(map[string]any); meta["total"].(float64) != 4 || meta["page"].(float64) != 1 || meta["per_page"].(float64) != 20 {
		t.Fatalf("meta list area salah: %v", meta)
	}
	if items := peminjamanItems(t, map[string]any{"data": areaList}); len(items) != 4 {
		t.Fatalf("jumlah area A salah: %v", items)
	}
	jenisFilter := listAreas("?jenis=LAPANGAN", headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": jenisFilter}); len(ids) != 1 || ids[0] != area1ID {
		t.Fatalf("filter jenis area salah: %v", ids)
	}
	inactiveFilter := listAreas("?is_active=false", headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": inactiveFilter}); len(ids) != 1 || ids[0] != areaInactiveID {
		t.Fatalf("filter is_active=false salah: %v", ids)
	}
	activeFilter := listAreas("?is_active=true", headerA)
	if items := peminjamanItems(t, map[string]any{"data": activeFilter}); len(items) != 3 {
		t.Fatalf("filter is_active=true salah: %v", items)
	}
	areaPage2 := listAreas("?page=2&per_page=2", headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": areaPage2}); len(ids) != 2 || ids[0] != area1ID || ids[1] != area3ID {
		t.Fatalf("pagination area salah: %v", ids)
	}
	if meta := areaPage2["meta"].(map[string]any); meta["page"].(float64) != 2 || meta["per_page"].(float64) != 2 || meta["total"].(float64) != 4 {
		t.Fatalf("meta pagination area salah: %v", meta)
	}
	if capped := listAreas("?per_page=500", headerA); capped["meta"].(map[string]any)["per_page"].(float64) != 100 {
		t.Fatalf("per_page area harus maks 100: %v", capped["meta"])
	}

	areaReadCases := []struct {
		name   string
		email  string
		path   string
		header map[string]string
		status int
	}{
		{name: "warga A list area", email: wargaAEmail, path: "/api/v1/area", header: headerA, status: http.StatusOK},
		{name: "warga B list area", email: wargaBEmail, path: "/api/v1/area", header: headerB, status: http.StatusOK},
		{name: "pengelola A list area B", email: pengelolaAEmail, path: "/api/v1/area", header: headerB, status: http.StatusForbidden},
		{name: "pengelola B list area A", email: pengelolaBEmail, path: "/api/v1/area", header: headerA, status: http.StatusForbidden},
		{name: "pengelola A detail area B", email: pengelolaAEmail, path: "/api/v1/area/" + areaBID, header: headerA, status: http.StatusForbidden},
		{name: "warga A detail area A", email: wargaAEmail, path: "/api/v1/area/" + area1ID, header: headerA, status: http.StatusOK},
		{name: "warga B detail area A", email: wargaBEmail, path: "/api/v1/area/" + area1ID, header: headerB, status: http.StatusForbidden},
		{name: "area id invalid", email: pengelolaAEmail, path: "/api/v1/area/bukan-uuid", header: headerA, status: http.StatusBadRequest},
		{name: "area tidak ada", email: pengelolaAEmail, path: "/api/v1/area/11111111-1111-1111-1111-111111111111", header: headerA, status: http.StatusNotFound},
	}
	for _, tc := range areaReadCases {
		t.Run(tc.name, func(t *testing.T) {
			use(tc.email, "rahasia12345")
			status, body, _ := env.doJSON(t, http.MethodGet, tc.path, nil, tc.header)
			if status != tc.status {
				t.Fatalf("status=%d want=%d body=%v", status, tc.status, body)
			}
		})
	}
	use(wargaBEmail, "rahasia12345")
	if items := peminjamanItems(t, map[string]any{"data": listAreas("", headerB)}); len(items) != 1 || items[0]["id"] != areaBID {
		t.Fatalf("warga B hanya boleh lihat area B: %v", items)
	}

	use(pengelolaAEmail, "rahasia12345")
	status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/area/"+area2ID, map[string]any{
		"nama": "  Aula Besar  ", "jenis": " aula ", "kapasitas": 80, "catatan": "  Indoor  ", "is_active": true,
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("update area2 status=%d body=%v", status, body)
	}
	area2Updated := dataMap(t, body)
	if area2Updated["nama"] != "Aula Besar" || area2Updated["jenis"] != "aula" || area2Updated["kapasitas"].(float64) != 80 ||
		area2Updated["catatan"] != "Indoor" || area2Updated["is_active"] != true {
		t.Fatalf("update area2 tidak sesuai: %v", area2Updated)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/area/"+area2ID, map[string]any{"kapasitas": nil, "catatan": ""}, headerA)
	if status != http.StatusOK {
		t.Fatalf("clear area2 status=%d body=%v", status, body)
	}
	area2Cleared := dataMap(t, body)
	if area2Cleared["kapasitas"] != nil || area2Cleared["catatan"] != "" || area2Cleared["nama"] != "Aula Besar" {
		t.Fatalf("clear area2 salah: %v", area2Cleared)
	}
	invalidAreaUpdates := []struct {
		payload map[string]any
		field   string
	}{
		{map[string]any{"nama": "   "}, "nama"},
		{map[string]any{"nama": strings.Repeat("a", 121)}, "nama"},
		{map[string]any{"jenis": "   "}, "jenis"},
		{map[string]any{"jenis": strings.Repeat("j", 41)}, "jenis"},
		{map[string]any{"kapasitas": 0}, "kapasitas"},
		{map[string]any{"kapasitas": "x"}, "kapasitas"},
		{map[string]any{"catatan": strings.Repeat("c", 5001)}, "catatan"},
	}
	for _, tc := range invalidAreaUpdates {
		status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/area/"+area2ID, tc.payload, headerA)
		if status != http.StatusUnprocessableEntity || !peminjamanHasField(body, tc.field) {
			t.Fatalf("validasi update area %v harus 422 field %s: status=%d body=%v", tc.payload, tc.field, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/area/"+areaBID, map[string]any{"nama": "Hack"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A ubah area B harus 403: status=%d body=%v", status, body)
	}

	// Warga hanya read-only: seluruh mutasi area ditolak.
	use(wargaAEmail, "rahasia12345")
	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodPost, "/api/v1/area", map[string]any{"nama": "Hack", "jenis": "x"}},
		{http.MethodPatch, "/api/v1/area/" + area1ID, map[string]any{"nama": "Hack"}},
		{http.MethodDelete, "/api/v1/area/" + area1ID, nil},
	} {
		status, body, _ := env.doJSON(t, req.method, req.path, req.payload, headerA)
		if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
			t.Fatalf("mutasi area warga %s harus 403: status=%d body=%v", req.method, status, body)
		}
	}

	// Super Admin: baca semua asrama, konteks dibatasi, tulis wajib header asrama.
	use(testSuperAdminEmail, testSuperAdminPassword)
	superAreas := listAreas("", nil)
	if meta := superAreas["meta"].(map[string]any); meta["total"].(float64) != 5 {
		t.Fatalf("super area semua asrama harus 5: %v", meta)
	}
	if meta := listAreas("", headerA)["meta"].(map[string]any); meta["total"].(float64) != 4 {
		t.Fatalf("super area konteks A harus 4: %v", meta)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/area/"+area3ID, map[string]any{"catatan": "Ruang serbaguna"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["catatan"] != "Ruang serbaguna" {
		t.Fatalf("super update area konteks A status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/area/"+areaBID, map[string]any{"nama": "Hack"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("super konteks A ubah area B harus 403: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/area/"+areaBID, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super detail area semua asrama status=%d body=%v", status, body)
	}
	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodPost, "/api/v1/area", map[string]any{"nama": "Tanpa Asrama", "jenis": "x"}},
		{http.MethodPatch, "/api/v1/area/" + area1ID, map[string]any{"nama": "Tanpa Asrama"}},
		{http.MethodDelete, "/api/v1/area/" + areaInactiveID, nil},
	} {
		status, body, _ := env.doJSON(t, req.method, req.path, req.payload, nil)
		if status != http.StatusBadRequest {
			t.Fatalf("super tulis area tanpa asrama %s harus 400: status=%d body=%v", req.method, status, body)
		}
	}

	// Peminjaman area.
	use(pengelolaAEmail, "rahasia12345")
	listPeminjaman := func(query string, header map[string]string) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/peminjaman-area"+query, nil, header)
		if status != http.StatusOK {
			t.Fatalf("list peminjaman %q status=%d body=%v", query, status, body)
		}
		return dataMap(t, body)
	}
	createPeminjaman := func(header map[string]string, payload map[string]any, query string) (int, map[string]any) {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/peminjaman-area"+query, payload, header)
		if status != http.StatusCreated && status != http.StatusOK {
			t.Fatalf("buat peminjaman %v status=%d body=%v", payload["peminjam_nama"], status, body)
		}
		return status, dataMap(t, body)
	}
	peminjamanCount := func() int64 {
		var count int64
		if err := env.db.Model(&peminjaman.PeminjamanArea{}).Where("asrama_id = ?", asramaAUUID).Count(&count).Error; err != nil {
			t.Fatalf("hitung peminjaman A: %v", err)
		}
		return count
	}
	basePeminjaman := func(areaID string, tanggal, mulai, selesai string, extra map[string]any) map[string]any {
		payload := map[string]any{
			"area_id": areaID, "tanggal": tanggal, "jam_mulai": mulai, "jam_selesai": selesai,
			"peminjam_nama": "Peminjam", "keperluan": "Keperluan",
		}
		for key, value := range extra {
			payload[key] = value
		}
		return payload
	}

	status, p1 := createPeminjaman(headerA, basePeminjaman(area1ID, " 2026-12-20 ", " 08:00 ", "10:00", map[string]any{
		"peminjam_nama": "  Andi  ", "warga_id": wargaAID, "keperluan": "  Latihan  ", "catatan": "  Bawa bola  ",
	}), "")
	if status != http.StatusCreated {
		t.Fatalf("buat p1 harus 201: %d", status)
	}
	p1ID := p1["id"].(string)
	p1UUID := uuidMust(t, p1ID)
	if p1["asrama_id"] != asramaA || p1["asrama_nama"] != "Asrama Peminjaman A" || p1["area_id"] != area1ID ||
		p1["area_nama"] != "Lapangan" || p1["tanggal"] != "2026-12-20" || p1["jam_mulai"] != "08:00" ||
		p1["jam_selesai"] != "10:00" || p1["peminjam_nama"] != "Andi" || p1["warga_id"] != wargaAID ||
		p1["warga_nama"] != "Warga A" || p1["keperluan"] != "Latihan" || p1["status"] != "dijadwalkan" ||
		p1["catatan"] != "Bawa bola" || p1["created_by"] != pengelolaAID || p1["pembuat_nama"] != "Pengelola A" ||
		p1["butuh_konfirmasi"] != false {
		t.Fatalf("p1 tidak sesuai: %v", p1)
	}
	if ids := peminjamanBentrokIDs(t, p1); len(ids) != 0 {
		t.Fatalf("p1 bentrok harus kosong: %v", ids)
	}
	for _, key := range []string{"email", "no_hp", "warga_email"} {
		if _, exists := p1[key]; exists {
			t.Fatalf("respons peminjaman tidak boleh memuat %q: %v", key, p1)
		}
	}
	if strings.Contains(mustJSON(t, p1), wargaAEmail) || strings.Contains(mustJSON(t, p1), "081200000000") {
		t.Fatalf("respons peminjaman membocorkan PII: %v", p1)
	}

	status, p2 := createPeminjaman(headerA, basePeminjaman(area1ID, "2026-12-20", "10:00", "12:00", map[string]any{
		"peminjam_nama": "Budi", "keperluan": "Rapat",
	}), "")
	if status != http.StatusCreated {
		t.Fatalf("p2 buat harus 201: %d body=%v", status, p2)
	}
	p2ID := p2["id"].(string)

	// p3 overlap dengan p1 dan p2: tanpa confirm = peringatan, tidak disimpan.
	countBeforeWarning := peminjamanCount()
	warningStatus, warning := createPeminjaman(headerA, basePeminjaman(area1ID, "2026-12-20", "09:00", "11:00", map[string]any{
		"peminjam_nama": "Citra", "keperluan": "Latihan pagi",
	}), "")
	if warningStatus != http.StatusOK || warning["butuh_konfirmasi"] != true || warning["id"] != nil {
		t.Fatalf("peringatan bentrok p3 tidak sesuai: status=%d data=%v", warningStatus, warning)
	}
	if ids := peminjamanBentrokIDs(t, warning); len(ids) != 2 || !containsString(ids, p1ID) || !containsString(ids, p2ID) {
		t.Fatalf("daftar bentrok p3 salah: %v", ids)
	}
	if after := peminjamanCount(); after != countBeforeWarning {
		t.Fatalf("peringatan tanpa confirm tidak boleh menyimpan: before=%d after=%d", countBeforeWarning, after)
	}
	confirmStatus, p3 := createPeminjaman(headerA, basePeminjaman(area1ID, "2026-12-20", "09:00", "11:00", map[string]any{
		"peminjam_nama": "Citra", "keperluan": "Latihan pagi",
	}), "?confirm=true")
	if confirmStatus != http.StatusCreated || p3["butuh_konfirmasi"] != false || p3["id"] == nil {
		t.Fatalf("p3 confirm=true harus tersimpan: status=%d data=%v", confirmStatus, p3)
	}
	p3ID := p3["id"].(string)
	if ids := peminjamanBentrokIDs(t, p3); len(ids) != 2 || !containsString(ids, p1ID) || !containsString(ids, p2ID) {
		t.Fatalf("bentrok p3 setelah confirm salah: %v", ids)
	}

	status, p4 := createPeminjaman(headerA, basePeminjaman(area2ID, "2026-12-20", "09:00", "10:30", map[string]any{
		"peminjam_nama": "Dedi", "keperluan": "Rapat",
	}), "")
	if status != http.StatusCreated {
		t.Fatalf("p4 buat harus 201: %d body=%v", status, p4)
	}
	p4ID := p4["id"].(string)
	p4UUID := uuidMust(t, p4ID)
	if ids := peminjamanBentrokIDs(t, p4); len(ids) != 0 {
		t.Fatalf("area berbeda tidak boleh bentrok: %v", ids)
	}

	// Peminjaman dibatalkan tidak dihitung bentrok.
	status, pX := createPeminjaman(headerA, basePeminjaman(area1ID, "2026-12-20", "14:00", "15:00", map[string]any{
		"peminjam_nama": "Eka", "keperluan": "Latihan",
	}), "")
	if status != http.StatusCreated {
		t.Fatalf("pX buat harus 201: %d body=%v", status, pX)
	}
	pXID := pX["id"].(string)
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+pXID, map[string]any{"status": "dibatalkan"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "dibatalkan" {
		t.Fatalf("batalkan pX via PATCH status=%d body=%v", status, body)
	}
	status, pY := createPeminjaman(headerA, basePeminjaman(area1ID, "2026-12-20", "14:30", "15:30", map[string]any{
		"peminjam_nama": "Fajar", "keperluan": "Rapat",
	}), "")
	if status != http.StatusCreated || len(peminjamanBentrokIDs(t, pY)) != 0 {
		t.Fatalf("overlap dengan dibatalkan tidak boleh bentrok: status=%d data=%v", status, pY)
	}
	pYID := pY["id"].(string)
	if pYID == "" {
		t.Fatal("pY id kosong")
	}

	// Peminjaman selesai juga tidak dihitung bentrok.
	status, pDone := createPeminjaman(headerA, basePeminjaman(area1ID, "2026-12-20", "16:00", "17:00", map[string]any{
		"peminjam_nama": "Gita", "keperluan": "Latihan",
	}), "")
	if status != http.StatusCreated {
		t.Fatalf("pDone buat harus 201: %d body=%v", status, pDone)
	}
	pDoneID := pDone["id"].(string)
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+pDoneID, map[string]any{"status": "selesai"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "selesai" {
		t.Fatalf("selesaikan pDone status=%d body=%v", status, body)
	}
	status, pZ := createPeminjaman(headerA, basePeminjaman(area1ID, "2026-12-20", "16:30", "17:30", map[string]any{
		"peminjam_nama": "Hadi", "keperluan": "Rapat",
	}), "")
	if status != http.StatusCreated || len(peminjamanBentrokIDs(t, pZ)) != 0 {
		t.Fatalf("overlap dengan selesai tidak boleh bentrok: status=%d data=%v", status, pZ)
	}

	status, pNextDay := createPeminjaman(headerA, basePeminjaman(area1ID, "2026-12-21", "08:00", "09:00", map[string]any{
		"peminjam_nama": "Iwan", "keperluan": "Latihan",
	}), "")
	if status != http.StatusCreated {
		t.Fatalf("pNextDay buat harus 201: %d body=%v", status, pNextDay)
	}
	pNextDayID := pNextDay["id"].(string)

	use(pengelolaBEmail, "rahasia12345")
	status, pB := createPeminjaman(headerB, basePeminjaman(areaBID, "2026-12-20", "08:00", "10:00", map[string]any{
		"peminjam_nama": "Warga B", "warga_id": wargaBID, "keperluan": "Rapat B",
	}), "")
	if status != http.StatusCreated {
		t.Fatalf("pB buat harus 201: %d body=%v", status, pB)
	}
	pBID := pB["id"].(string)

	use(pengelolaAEmail, "rahasia12345")
	invalidPeminjaman := []struct {
		payload map[string]any
		field   string
	}{
		{map[string]any{"tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y"}, "area_id"},
		{map[string]any{"area_id": "bukan-uuid", "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y"}, "area_id"},
		{map[string]any{"area_id": "11111111-1111-1111-1111-111111111111", "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y"}, "area_id"},
		{map[string]any{"area_id": areaBID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y"}, "area_id"},
		{map[string]any{"area_id": areaInactiveID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y"}, "area_id"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y", "warga_id": "bukan-uuid"}, "warga_id"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y", "warga_id": wargaBID}, "warga_id"},
		{map[string]any{"area_id": area1ID, "tanggal": "invalid", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y"}, "tanggal"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "25:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y"}, "jam_mulai"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "invalid", "peminjam_nama": "X", "keperluan": "Y"}, "jam_selesai"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "09:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y"}, "jam_selesai"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "10:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y"}, "jam_selesai"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "keperluan": "Y"}, "peminjam_nama"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "   ", "keperluan": "Y"}, "peminjam_nama"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": strings.Repeat("p", 121), "keperluan": "Y"}, "peminjam_nama"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X"}, "keperluan"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "   "}, "keperluan"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": strings.Repeat("k", 5001)}, "keperluan"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y", "status": "menunggu"}, "status"},
		{map[string]any{"area_id": area1ID, "tanggal": "2026-12-20", "jam_mulai": "08:00", "jam_selesai": "09:00", "peminjam_nama": "X", "keperluan": "Y", "catatan": strings.Repeat("c", 5001)}, "catatan"},
	}
	beforeInvalid := peminjamanCount()
	for _, tc := range invalidPeminjaman {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/peminjaman-area", tc.payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" || !peminjamanHasField(body, tc.field) {
			t.Fatalf("validasi peminjaman %v harus 422 field %s: status=%d body=%v", tc.payload, tc.field, status, body)
		}
	}
	if after := peminjamanCount(); after != beforeInvalid {
		t.Fatalf("create invalid tidak boleh menambah peminjaman: before=%d after=%d", beforeInvalid, after)
	}

	// List/filter/pagination.
	totalA := peminjamanCount()
	if totalA != 9 {
		t.Fatalf("jumlah peminjaman A awal harus 9, dapat %d", totalA)
	}
	allList := listPeminjaman("", headerA)
	if meta := allList["meta"].(map[string]any); meta["total"].(float64) != float64(totalA) {
		t.Fatalf("total list A salah: %v want %d", meta, totalA)
	}
	allItems := peminjamanItems(t, map[string]any{"data": allList})
	if len(allItems) != 9 || allItems[0]["id"] != p1ID {
		t.Fatalf("urutan awal list A salah: %d first=%v", len(allItems), allItems[0]["id"])
	}
	for i, raw := range allItems {
		item := raw
		if item["asrama_id"] != asramaA {
			t.Fatalf("list A memuat asrama lain: %v", item)
		}
		if i > 0 {
			prev := allItems[i-1]
			prevKey := prev["tanggal"].(string) + " " + prev["jam_mulai"].(string)
			key := item["tanggal"].(string) + " " + item["jam_mulai"].(string)
			if key < prevKey {
				t.Fatalf("urutan list A tidak kronologis: %s sebelum %s", prevKey, key)
			}
		}
	}

	dateList := listPeminjaman("?tanggal=2026-12-20", headerA)
	if meta := dateList["meta"].(map[string]any); meta["total"].(float64) != 8 {
		t.Fatalf("filter tanggal exact salah: %v", meta)
	}
	rangeList := listPeminjaman("?tanggal_dari=2026-12-21&tanggal_sampai=2026-12-21", headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": rangeList}); len(ids) != 1 || ids[0] != pNextDayID {
		t.Fatalf("filter rentang tanggal salah: %v", ids)
	}
	canceledList := listPeminjaman("?status=dibatalkan", headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": canceledList}); len(ids) != 1 || ids[0] != pXID {
		t.Fatalf("filter status dibatalkan salah: %v", ids)
	}
	doneList := listPeminjaman("?status=selesai", headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": doneList}); len(ids) != 1 || ids[0] != pDoneID {
		t.Fatalf("filter status selesai salah: %v", ids)
	}
	areaFilterList := listPeminjaman("?area_id="+area2ID, headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": areaFilterList}); len(ids) != 1 || ids[0] != p4ID {
		t.Fatalf("filter area salah: %v", ids)
	}
	qBawa := listPeminjaman("?q=bawa", headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": qBawa}); len(ids) != 1 || ids[0] != p1ID {
		t.Fatalf("pencarian catatan salah: %v", ids)
	}
	qLatihan := listPeminjaman("?q=latihan", headerA)
	qIDs := peminjamanIDs(t, map[string]any{"data": qLatihan})
	if len(qIDs) != 5 || !containsString(qIDs, p1ID) || !containsString(qIDs, p3ID) || !containsString(qIDs, pNextDayID) {
		t.Fatalf("pencarian keperluan salah: %v", qIDs)
	}
	combined := listPeminjaman("?tanggal=2026-12-20&area_id="+area1ID+"&status=dijadwalkan&q=andi", headerA)
	if ids := peminjamanIDs(t, map[string]any{"data": combined}); len(ids) != 1 || ids[0] != p1ID {
		t.Fatalf("filter gabungan salah: %v", ids)
	}
	page1 := listPeminjaman("?page=1&per_page=2", headerA)
	page2 := listPeminjaman("?page=2&per_page=2", headerA)
	page1IDs := peminjamanIDs(t, map[string]any{"data": page1})
	page2IDs := peminjamanIDs(t, map[string]any{"data": page2})
	if len(page1IDs) != 2 || len(page2IDs) != 2 || page1IDs[0] == page2IDs[0] {
		t.Fatalf("pagination peminjaman salah: %v %v", page1IDs, page2IDs)
	}
	if meta := page1["meta"].(map[string]any); meta["page"].(float64) != 1 || meta["per_page"].(float64) != 2 || meta["total"].(float64) != float64(totalA) {
		t.Fatalf("meta pagination peminjaman salah: %v", meta)
	}
	if capped := listPeminjaman("?per_page=500", headerA); capped["meta"].(map[string]any)["per_page"].(float64) != 100 {
		t.Fatalf("per_page peminjaman harus maks 100: %v", capped["meta"])
	}
	invalidFilters := []struct {
		query string
		field string
	}{
		{"?status=menunggu", "status"},
		{"?tanggal=invalid", "tanggal"},
		{"?tanggal_dari=invalid", "tanggal_dari"},
		{"?tanggal_sampai=invalid", "tanggal_sampai"},
		{"?tanggal_dari=2026-12-22&tanggal_sampai=2026-12-21", "tanggal_sampai"},
		{"?area_id=bukan-uuid", "area_id"},
	}
	for _, tc := range invalidFilters {
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/peminjaman-area"+tc.query, nil, headerA)
		if status != http.StatusUnprocessableEntity || !peminjamanHasField(body, tc.field) {
			t.Fatalf("filter invalid %s harus 422 field %s: status=%d body=%v", tc.query, tc.field, status, body)
		}
	}

	// Warga read-only melihat seluruh jadwal asramanya.
	use(wargaAEmail, "rahasia12345")
	wargaList := listPeminjaman("", headerA)
	if meta := wargaList["meta"].(map[string]any); meta["total"].(float64) != float64(totalA) {
		t.Fatalf("warga A harus melihat seluruh jadwal asrama: %v", meta)
	}
	wargaItems := peminjamanItems(t, map[string]any{"data": wargaList})
	if len(wargaItems) != int(totalA) || wargaItems[0]["id"] != p1ID {
		t.Fatalf("list warga A salah: %v", wargaItems[0])
	}
	rawWarga := mustJSON(t, wargaList)
	if strings.Contains(rawWarga, wargaAEmail) || strings.Contains(rawWarga, "081200000000") {
		t.Fatalf("list warga membocorkan PII: %s", rawWarga)
	}
	use(wargaBEmail, "rahasia12345")
	wargaBList := listPeminjaman("", headerB)
	if ids := peminjamanIDs(t, map[string]any{"data": wargaBList}); len(ids) != 1 || ids[0] != pBID {
		t.Fatalf("warga B hanya boleh lihat jadwal B: %v", ids)
	}

	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodPost, "/api/v1/peminjaman-area", basePeminjaman(area1ID, "2026-12-30", "08:00", "09:00", nil)},
		{http.MethodPatch, "/api/v1/peminjaman-area/" + p1ID, map[string]any{"catatan": "Hack"}},
		{http.MethodDelete, "/api/v1/peminjaman-area/" + p1ID, nil},
	} {
		status, body, _ := env.doJSON(t, req.method, req.path, req.payload, headerA)
		if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
			t.Fatalf("mutasi peminjaman warga %s harus 403: status=%d body=%v", req.method, status, body)
		}
	}

	peminjamanReadCases := []struct {
		name   string
		email  string
		path   string
		header map[string]string
		status int
	}{
		{name: "warga A list B", email: wargaAEmail, path: "/api/v1/peminjaman-area", header: headerB, status: http.StatusForbidden},
		{name: "warga A tanpa asrama", email: wargaAEmail, path: "/api/v1/peminjaman-area", header: nil, status: http.StatusBadRequest},
		{name: "pengelola A list B", email: pengelolaAEmail, path: "/api/v1/peminjaman-area", header: headerB, status: http.StatusForbidden},
		{name: "pengelola A detail B", email: pengelolaAEmail, path: "/api/v1/peminjaman-area/" + pBID, header: headerA, status: http.StatusForbidden},
		{name: "warga A detail B", email: wargaAEmail, path: "/api/v1/peminjaman-area/" + pBID, header: headerA, status: http.StatusForbidden},
		{name: "warga B detail A", email: wargaBEmail, path: "/api/v1/peminjaman-area/" + p1ID, header: headerB, status: http.StatusForbidden},
		{name: "warga A detail A", email: wargaAEmail, path: "/api/v1/peminjaman-area/" + p1ID, header: headerA, status: http.StatusOK},
		{name: "warga B detail B", email: wargaBEmail, path: "/api/v1/peminjaman-area/" + pBID, header: headerB, status: http.StatusOK},
		{name: "id invalid", email: pengelolaAEmail, path: "/api/v1/peminjaman-area/bukan-uuid", header: headerA, status: http.StatusBadRequest},
		{name: "id tidak ada", email: pengelolaAEmail, path: "/api/v1/peminjaman-area/11111111-1111-1111-1111-111111111111", header: headerA, status: http.StatusNotFound},
	}
	for _, tc := range peminjamanReadCases {
		t.Run(tc.name, func(t *testing.T) {
			use(tc.email, "rahasia12345")
			status, body, _ := env.doJSON(t, http.MethodGet, tc.path, nil, tc.header)
			if status != tc.status {
				t.Fatalf("status=%d want=%d body=%v", status, tc.status, body)
			}
		})
	}

	use(pengelolaAEmail, "rahasia12345")
	savedJar := env.client.Jar
	env.client.Jar = nil
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/peminjaman-area", nil, headerA)
	if status != http.StatusUnauthorized {
		t.Fatalf("tanpa login list peminjaman harus 401: status=%d body=%v", status, body)
	}
	publicResp, err := env.client.Get(env.server.URL + "/api/v1/public/peminjaman-area")
	if err != nil {
		t.Fatalf("request endpoint publik peminjaman: %v", err)
	}
	_ = publicResp.Body.Close()
	if publicResp.StatusCode != http.StatusNotFound {
		t.Fatalf("tidak boleh ada endpoint publik peminjaman: status=%d", publicResp.StatusCode)
	}
	env.client.Jar = savedJar

	// Update: non-schedule field, no-op, conflict warning + confirm, self exclusion.
	countItemAudit := func(entitas string, id uuid.UUID) int64 {
		var count int64
		if err := env.db.Model(&audit.Log{}).Where("entitas = ? AND entitas_id = ?", entitas, id).Count(&count).Error; err != nil {
			t.Fatalf("hitung audit %s: %v", entitas, err)
		}
		return count
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+p4ID, map[string]any{
		"peminjam_nama": "  Dedi Update  ", "warga_id": wargaAID, "keperluan": "  Rapat Besar  ", "catatan": "  Catatan Baru  ",
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("update p4 status=%d body=%v", status, body)
	}
	p4Updated := dataMap(t, body)
	if p4Updated["peminjam_nama"] != "Dedi Update" || p4Updated["warga_id"] != wargaAID || p4Updated["warga_nama"] != "Warga A" ||
		p4Updated["keperluan"] != "Rapat Besar" || p4Updated["catatan"] != "Catatan Baru" ||
		p4Updated["butuh_konfirmasi"] != false || len(peminjamanBentrokIDs(t, p4Updated)) != 0 {
		t.Fatalf("update p4 tidak sesuai: %v", p4Updated)
	}
	auditBeforeNoop := countItemAudit("peminjaman_area", p4UUID)
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+p4ID, map[string]any{}, headerA)
	if status != http.StatusOK {
		t.Fatalf("patch kosong p4 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+p4ID, map[string]any{
		"peminjam_nama": "Dedi Update", "warga_id": wargaAID, "keperluan": "Rapat Besar", "catatan": "Catatan Baru",
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("patch no-op p4 status=%d body=%v", status, body)
	}
	if after := countItemAudit("peminjaman_area", p4UUID); after != auditBeforeNoop {
		t.Fatalf("patch tanpa perubahan tidak boleh menambah audit: before=%d after=%d", auditBeforeNoop, after)
	}

	// p2 diubah ke 09:30-10:30 -> bentrok p1/p3; p2 sendiri tidak masuk daftar bentrok.
	confirmUpdateWarning, updateWarning := func() (int, map[string]any) {
		status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+p2ID, map[string]any{
			"jam_mulai": "09:30", "jam_selesai": "10:30",
		}, headerA)
		return status, dataMap(t, body)
	}()
	if confirmUpdateWarning != http.StatusOK || updateWarning["butuh_konfirmasi"] != true || updateWarning["id"] != nil {
		t.Fatalf("update bentrok p2 harus peringatan: status=%d data=%v", confirmUpdateWarning, updateWarning)
	}
	warningIDs := peminjamanBentrokIDs(t, updateWarning)
	if len(warningIDs) != 2 || !containsString(warningIDs, p1ID) || !containsString(warningIDs, p3ID) || containsString(warningIDs, p2ID) {
		t.Fatalf("bentrok update p2 salah: %v", warningIDs)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/peminjaman-area/"+p2ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["jam_mulai"] != "10:00" || dataMap(t, body)["jam_selesai"] != "12:00" {
		t.Fatalf("p2 tidak boleh berubah saat peringatan: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+p2ID+"?confirm=true", map[string]any{
		"jam_mulai": "09:30", "jam_selesai": "10:30",
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("update p2 confirm=true status=%d body=%v", status, body)
	}
	p2Confirmed := dataMap(t, body)
	if p2Confirmed["jam_mulai"] != "09:30" || p2Confirmed["jam_selesai"] != "10:30" || p2Confirmed["butuh_konfirmasi"] != false {
		t.Fatalf("update p2 confirm tidak sesuai: %v", p2Confirmed)
	}
	confirmedBentrok := peminjamanBentrokIDs(t, p2Confirmed)
	if len(confirmedBentrok) != 2 || containsString(confirmedBentrok, p2ID) {
		t.Fatalf("bentrok p2 confirm salah: %v", confirmedBentrok)
	}

	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+p1ID, map[string]any{"warga_id": nil}, headerA)
	if status != http.StatusOK || dataMap(t, body)["warga_id"] != nil || dataMap(t, body)["warga_nama"] != "" {
		t.Fatalf("clear warga p1 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+p4ID, map[string]any{"area_id": area3ID}, headerA)
	if status != http.StatusOK || dataMap(t, body)["area_id"] != area3ID || dataMap(t, body)["area_nama"] != "Ruang" {
		t.Fatalf("pindah area p4 status=%d body=%v", status, body)
	}

	invalidUpdates := []struct {
		payload map[string]any
		field   string
	}{
		{map[string]any{"area_id": nil}, "area_id"},
		{map[string]any{"area_id": "bukan-uuid"}, "area_id"},
		{map[string]any{"area_id": areaBID}, "area_id"},
		{map[string]any{"area_id": areaInactiveID}, "area_id"},
		{map[string]any{"tanggal": "invalid"}, "tanggal"},
		{map[string]any{"jam_mulai": "25:00"}, "jam_mulai"},
		{map[string]any{"jam_selesai": "invalid"}, "jam_selesai"},
		{map[string]any{"jam_mulai": "11:00"}, "jam_selesai"},
		{map[string]any{"peminjam_nama": "   "}, "peminjam_nama"},
		{map[string]any{"peminjam_nama": strings.Repeat("p", 121)}, "peminjam_nama"},
		{map[string]any{"warga_id": "bukan-uuid"}, "warga_id"},
		{map[string]any{"warga_id": "11111111-1111-1111-1111-111111111111"}, "warga_id"},
		{map[string]any{"warga_id": wargaBID}, "warga_id"},
		{map[string]any{"keperluan": "   "}, "keperluan"},
		{map[string]any{"keperluan": strings.Repeat("k", 5001)}, "keperluan"},
		{map[string]any{"status": "menunggu"}, "status"},
		{map[string]any{"catatan": strings.Repeat("c", 5001)}, "catatan"},
	}
	for _, tc := range invalidUpdates {
		status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+p4ID, tc.payload, headerA)
		if status != http.StatusUnprocessableEntity || !peminjamanHasField(body, tc.field) {
			t.Fatalf("validasi update peminjaman %v harus 422 field %s: status=%d body=%v", tc.payload, tc.field, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+pBID, map[string]any{"catatan": "Hack"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A ubah pB harus 403: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/peminjaman-area/"+p1ID, map[string]any{"catatan": "Hack"}, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola B ubah p1 harus 403: status=%d body=%v", status, body)
	}

	// Cancel via DELETE: soft cancel, idempoten, tidak menghapus baris.
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/peminjaman-area", basePeminjaman(area1ID, "2026-12-23", "08:00", "09:00", map[string]any{
		"peminjam_nama": "Joko", "keperluan": "Latihan",
	}), headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat pCancel2 status=%d body=%v", status, body)
	}
	pCancel2ID := dataMap(t, body)["id"].(string)
	pCancel2UUID := uuidMust(t, pCancel2ID)
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/peminjaman-area/"+pCancel2ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "dibatalkan" || dataMap(t, body)["butuh_konfirmasi"] != false {
		t.Fatalf("cancel pCancel2 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/peminjaman-area/"+pCancel2ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "dibatalkan" {
		t.Fatalf("pCancel2 harus tetap ada: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/peminjaman-area/"+pCancel2ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "dibatalkan" {
		t.Fatalf("cancel pCancel2 kedua status=%d body=%v", status, body)
	}

	// Super Admin: semuanya baca, konteks dibatasi, tulis wajib header.
	use(testSuperAdminEmail, testSuperAdminPassword)
	superAll := listPeminjaman("", nil)
	totalAll := peminjamanCount() + 1
	if meta := superAll["meta"].(map[string]any); meta["total"].(float64) != float64(totalAll) {
		t.Fatalf("super semua asrama total salah: %v want %d", meta, totalAll)
	}
	if meta := listPeminjaman("", headerA)["meta"].(map[string]any); meta["total"].(float64) != float64(peminjamanCount()) {
		t.Fatalf("super konteks A total salah: %v", meta)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/peminjaman-area/"+pBID, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super detail pB semua asrama status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/peminjaman-area/"+pBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("super konteks A detail pB harus 403: status=%d body=%v", status, body)
	}
	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodPost, "/api/v1/peminjaman-area", basePeminjaman(area1ID, "2026-12-25", "08:00", "09:00", nil)},
		{http.MethodPatch, "/api/v1/peminjaman-area/" + p1ID, map[string]any{"catatan": "Tanpa Asrama"}},
		{http.MethodDelete, "/api/v1/peminjaman-area/" + p1ID, nil},
	} {
		status, body, _ := env.doJSON(t, req.method, req.path, req.payload, nil)
		if status != http.StatusBadRequest {
			t.Fatalf("super tulis peminjaman tanpa asrama %s harus 400: status=%d body=%v", req.method, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/peminjaman-area", basePeminjaman(area2ID, "2026-12-25", "08:00", "09:00", map[string]any{
		"peminjam_nama": "Peminjam Super", "keperluan": "Cek",
	}), headerA)
	if status != http.StatusCreated {
		t.Fatalf("super buat peminjaman konteks A status=%d body=%v", status, body)
	}
	pSuper := dataMap(t, body)
	pSuperUUID := uuidMust(t, pSuper["id"].(string))
	if pSuper["asrama_id"] != asramaA || pSuper["created_by"] != superUser.ID.String() || pSuper["pembuat_nama"] != "Super Admin" ||
		pSuper["butuh_konfirmasi"] != false || len(peminjamanBentrokIDs(t, pSuper)) != 0 {
		t.Fatalf("pSuper tidak sesuai: %v", pSuper)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/peminjaman-area", basePeminjaman(area2ID, "2026-12-26", "08:00", "09:00", nil), headerB)
	if status != http.StatusUnprocessableEntity || !peminjamanHasField(body, "area_id") {
		t.Fatalf("super konteks B pakai area A harus 422 area_id: status=%d body=%v", status, body)
	}

	// Area delete: tanpa riwayat dihapus; berriwayat dinonaktifkan.
	use(pengelolaAEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/area/"+areaInactiveID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("hapus areaInactive status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/area/"+areaInactiveID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("areaInactive setelah hapus harus 404: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/area/"+area1ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["is_active"] != false {
		t.Fatalf("nonaktifkan area1 berriwayat status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/area/"+area1ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["is_active"] != false {
		t.Fatalf("area1 berriwayat harus tetap ada nonaktif: status=%d body=%v", status, body)
	}
	if ids := peminjamanIDs(t, map[string]any{"data": listAreas("?is_active=false", headerA)}); len(ids) != 1 || ids[0] != area1ID {
		t.Fatalf("filter area nonaktif setelah delete salah: %v", ids)
	}

	// RBAC tidak berubah.
	if grant := readWargaGrant(); !grant.CanView || grant.CanManage {
		t.Fatalf("grant warga peminjaman berubah: %+v", grant)
	}

	// Audit event dan detail tanpa PII.
	assertAudit := func(entitas string, id uuid.UUID, action string, actor uuid.UUID) {
		t.Helper()
		var entry audit.Log
		if err := env.db.Where("entitas = ? AND entitas_id = ? AND aksi = ?", entitas, id, action).Order("created_at ASC").First(&entry).Error; err != nil {
			t.Fatalf("audit %s %s untuk %s tidak ditemukan: %v", entitas, action, id, err)
		}
		if entry.AsramaID == nil || *entry.AsramaID != asramaAUUID || entry.UserID == nil || *entry.UserID != actor {
			t.Fatalf("audit %s %s aktor/asrama salah: %+v", entitas, action, entry)
		}
	}
	assertAudit("area", area1UUID, "area.create", pengelolaAUUID)
	assertAudit("area", uuidMust(t, area2ID), "area.update", pengelolaAUUID)
	assertAudit("area", uuidMust(t, area3ID), "area.update", superUser.ID)
	assertAudit("area", area1UUID, "area.deactivate", pengelolaAUUID)
	assertAudit("area", areaInactiveUUID, "area.delete", pengelolaAUUID)
	assertAudit("peminjaman_area", p1UUID, "peminjaman.create", pengelolaAUUID)
	assertAudit("peminjaman_area", p4UUID, "peminjaman.update", pengelolaAUUID)
	assertAudit("peminjaman_area", uuidMust(t, pXID), "peminjaman.cancel", pengelolaAUUID)
	assertAudit("peminjaman_area", pCancel2UUID, "peminjaman.cancel", pengelolaAUUID)
	assertAudit("peminjaman_area", pSuperUUID, "peminjaman.create", superUser.ID)
	var cancelCount int64
	env.db.Model(&audit.Log{}).Where("entitas = ? AND entitas_id = ? AND aksi = ?", "peminjaman_area", pCancel2UUID, "peminjaman.cancel").Count(&cancelCount)
	if cancelCount != 1 {
		t.Fatalf("cancel idempoten tidak boleh menambah audit: %d", cancelCount)
	}

	var areaLogs, peminjamanLogs []audit.Log
	if err := env.db.Where("entitas = ? AND asrama_id = ?", "area", asramaAUUID).Find(&areaLogs).Error; err != nil {
		t.Fatalf("membaca audit area A: %v", err)
	}
	if err := env.db.Where("entitas = ? AND asrama_id = ?", "peminjaman_area", asramaAUUID).Find(&peminjamanLogs).Error; err != nil {
		t.Fatalf("membaca audit peminjaman A: %v", err)
	}
	forbiddenValues := []string{
		"Andi", "Budi", "Citra", "Dedi", "Dedi Update", "Eka", "Fajar", "Gita", "Hadi", "Iwan", "Joko", "Peminjam Super",
		"Latihan", "Rapat", "Rapat Besar", "Latihan pagi", "Bawa bola", "Catatan Baru", "Rapat B",
		"Lapangan", "Aula Besar", "Ruang", "Gudang",
		"081200000000", pengelolaAEmail, pengelolaBEmail, wargaAEmail, wargaBEmail,
	}
	areaActions := map[string]int{}
	for i := range areaLogs {
		entry := areaLogs[i]
		areaActions[entry.Aksi]++
		rawDetail, _ := json.Marshal(entry.Detail)
		for _, forbidden := range forbiddenValues {
			if strings.Contains(string(rawDetail), forbidden) {
				t.Fatalf("detail audit %s membocorkan %q: %s", entry.Aksi, forbidden, rawDetail)
			}
		}
	}
	for _, action := range []string{"area.create", "area.update", "area.deactivate", "area.delete"} {
		if areaActions[action] == 0 {
			t.Fatalf("audit area %s tidak tercatat: %v", action, areaActions)
		}
	}
	peminjamanActions := map[string]int{}
	for i := range peminjamanLogs {
		entry := peminjamanLogs[i]
		peminjamanActions[entry.Aksi]++
		rawDetail, _ := json.Marshal(entry.Detail)
		for _, forbidden := range forbiddenValues {
			if strings.Contains(string(rawDetail), forbidden) {
				t.Fatalf("detail audit %s membocorkan %q: %s", entry.Aksi, forbidden, rawDetail)
			}
		}
	}
	for _, action := range []string{"peminjaman.create", "peminjaman.update", "peminjaman.cancel"} {
		if peminjamanActions[action] == 0 {
			t.Fatalf("audit peminjaman %s tidak tercatat: %v", action, peminjamanActions)
		}
	}
	use(testSuperAdminEmail, testSuperAdminPassword)
	for _, entitas := range []string{"area", "peminjaman_area"} {
		status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/audit-logs?entitas="+entitas, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("super baca audit %s status=%d body=%v", entitas, status, body)
		}
		auditRaw := mustJSON(t, body)
		for _, forbidden := range forbiddenValues {
			if strings.Contains(auditRaw, forbidden) {
				t.Fatalf("respons audit API %s membocorkan %q: %s", entitas, forbidden, auditRaw)
			}
		}
	}
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal JSON: %v", err)
	}
	return string(raw)
}
