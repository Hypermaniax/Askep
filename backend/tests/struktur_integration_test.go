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
	"askep/backend/internal/modules/rbac"
	"askep/backend/internal/modules/struktur"
	"github.com/google/uuid"
)

func strukturHasField(body map[string]any, field string) bool {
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

func strukturItems(t *testing.T, body map[string]any) []map[string]any {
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

func strukturItemIDs(t *testing.T, body map[string]any) []string {
	t.Helper()
	items := strukturItems(t, body)
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item["id"].(string))
	}
	return ids
}

func TestStrukturOrganisasiIntegration(t *testing.T) {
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
	asramaA := createAsrama("Asrama Struktur A")
	asramaB := createAsrama("Asrama Struktur B")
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
	pengelolaAID := register("pengelola-struktur-a@test.local", "Pengelola A")
	pengelolaBID := register("pengelola-struktur-b@test.local", "Pengelola B")
	wargaAID := register("warga-struktur-a@test.local", "Warga A")
	wargaBID := register("warga-struktur-b@test.local", "Warga B")
	pengelolaAEmail := "pengelola-struktur-a@test.local"
	pengelolaBEmail := "pengelola-struktur-b@test.local"
	wargaAEmail := "warga-struktur-a@test.local"
	wargaBEmail := "warga-struktur-b@test.local"

	var roleA rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaAUUID, "pengelola").First(&roleA).Error; err != nil {
		t.Fatalf("membaca role pengelola A: %v", err)
	}
	var roleB rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaBUUID, "pengelola").First(&roleB).Error; err != nil {
		t.Fatalf("membaca role pengelola B: %v", err)
	}
	assign := func(asramaID, roleID uuid.UUID, userID string) {
		entry := rbac.UserRole{ID: uuid.New(), UserID: uuidMust(t, userID), AsramaID: &asramaID, RoleID: roleID}
		if err := env.db.Create(&entry).Error; err != nil {
			t.Fatalf("assign role struktur: %v", err)
		}
	}
	assign(asramaAUUID, roleA.ID, pengelolaAID)
	assign(asramaBUUID, roleB.ID, pengelolaBID)
	pengelolaAUUID := uuidMust(t, pengelolaAID)
	var superUser auth.User
	if err := env.db.Where("email = ?", testSuperAdminEmail).First(&superUser).Error; err != nil {
		t.Fatalf("membaca super admin: %v", err)
	}
	superUUID := superUser.ID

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

	var wargaRole rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaAUUID, "warga").First(&wargaRole).Error; err != nil {
		t.Fatalf("membaca role warga A: %v", err)
	}
	var menuStruktur rbac.Menu
	if err := env.db.Where("kode = ?", "struktur_organisasi").First(&menuStruktur).Error; err != nil {
		t.Fatalf("membaca menu struktur: %v", err)
	}
	readWargaGrant := func() rbac.RoleMenu {
		var grant rbac.RoleMenu
		if err := env.db.Where("role_id = ? AND menu_id = ?", wargaRole.ID, menuStruktur.ID).First(&grant).Error; err != nil {
			t.Fatalf("membaca grant warga struktur: %v", err)
		}
		return grant
	}
	if grant := readWargaGrant(); !grant.CanView || grant.CanManage {
		t.Fatalf("warga default harus can_view saja: %+v", grant)
	}

	var rolesBefore, menusBefore, roleMenusBefore, userRolesBefore int64
	env.db.Model(&rbac.Role{}).Count(&rolesBefore)
	env.db.Model(&rbac.Menu{}).Count(&menusBefore)
	env.db.Model(&rbac.RoleMenu{}).Count(&roleMenusBefore)
	env.db.Model(&rbac.UserRole{}).Count(&userRolesBefore)

	use(pengelolaAEmail, "rahasia12345")
	createStruktur := func(header map[string]string, payload map[string]any) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/struktur-organisasi", payload, header)
		if status != http.StatusCreated {
			t.Fatalf("buat struktur %v status=%d body=%v", payload["jabatan"], status, body)
		}
		return dataMap(t, body)
	}
	listStruktur := func(query string, header map[string]string) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/struktur-organisasi"+query, nil, header)
		if status != http.StatusOK {
			t.Fatalf("list struktur %q status=%d body=%v", query, status, body)
		}
		return dataMap(t, body)
	}

	item1 := createStruktur(headerA, map[string]any{
		"jabatan": "  Bendahara  ", "nama": "  Siti  ", "periode": " 2026/2027 ",
		"kontak": " 081200000001 ", "urutan": 2,
	})
	item1ID := item1["id"].(string)
	item1UUID := uuidMust(t, item1ID)
	if item1["asrama_id"] != asramaA || item1["asrama_nama"] != "Asrama Struktur A" ||
		item1["jabatan"] != "Bendahara" || item1["nama"] != "Siti" ||
		item1["periode"] != "2026/2027" || item1["kontak"] != "081200000001" || item1["urutan"].(float64) != 2 {
		t.Fatalf("item1 tidak sesuai: %v", item1)
	}
	for _, key := range []string{"user_id", "role_id", "menu_id", "email", "password"} {
		if _, exists := item1[key]; exists {
			t.Fatalf("respons struktur tidak boleh memuat %q: %v", key, item1)
		}
	}
	item2 := createStruktur(headerA, map[string]any{"jabatan": "Ketua", "nama": "Andi", "urutan": 1})
	item2ID := item2["id"].(string)
	if item2["periode"] != nil || item2["kontak"] != nil {
		t.Fatalf("opsional item2 harus null: %v", item2)
	}
	item3 := createStruktur(headerA, map[string]any{"jabatan": "Sekretaris", "nama": "Budi", "periode": nil, "kontak": "   ", "urutan": 1})
	item3ID := item3["id"].(string)
	if item3["periode"] != nil || item3["kontak"] != nil {
		t.Fatalf("opsional item3 harus null: %v", item3)
	}
	item4 := createStruktur(headerA, map[string]any{"jabatan": "Anggota", "nama": "Citra", "periode": "2026/2027", "urutan": 3})
	item4ID := item4["id"].(string)
	item4UUID := uuidMust(t, item4ID)

	use(pengelolaBEmail, "rahasia12345")
	itemB := createStruktur(headerB, map[string]any{"jabatan": "Ketua", "nama": "Warga B", "kontak": "089900000002", "urutan": 1})
	itemBID := itemB["id"].(string)
	itemBUUID := uuidMust(t, itemBID)
	// asrama_id dari body diabaikan; data selalu masuk asrama aktif.
	itemB2 := createStruktur(headerB, map[string]any{
		"asrama_id": asramaA, "jabatan": "Sekretaris", "nama": "Warga B2", "urutan": 2,
	})
	itemB2ID := itemB2["id"].(string)
	if itemB2["asrama_id"] != asramaB || itemB2["asrama_nama"] != "Asrama Struktur B" {
		t.Fatalf("asrama_id body harus diabaikan: %v", itemB2)
	}

	use(pengelolaAEmail, "rahasia12345")
	invalidCreate := []struct {
		payload map[string]any
		field   string
	}{
		{map[string]any{"nama": "Tanpa Jabatan"}, "jabatan"},
		{map[string]any{"jabatan": "   ", "nama": "Nama"}, "jabatan"},
		{map[string]any{"jabatan": strings.Repeat("j", 101), "nama": "Nama"}, "jabatan"},
		{map[string]any{"jabatan": "Ketua"}, "nama"},
		{map[string]any{"jabatan": "Ketua", "nama": "   "}, "nama"},
		{map[string]any{"jabatan": "Ketua", "nama": strings.Repeat("n", 121)}, "nama"},
		{map[string]any{"jabatan": "Ketua", "nama": "Nama", "urutan": -1}, "urutan"},
		{map[string]any{"jabatan": "Ketua", "nama": "Nama", "periode": 123}, "periode"},
		{map[string]any{"jabatan": "Ketua", "nama": "Nama", "kontak": true}, "kontak"},
		{map[string]any{"jabatan": "Ketua", "nama": "Nama", "periode": strings.Repeat("p", 101)}, "periode"},
		{map[string]any{"jabatan": "Ketua", "nama": "Nama", "kontak": strings.Repeat("k", 101)}, "kontak"},
	}
	for _, tc := range invalidCreate {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/struktur-organisasi", tc.payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" || !strukturHasField(body, tc.field) {
			t.Fatalf("validasi create %v harus 422 field %s: status=%d body=%v", tc.payload, tc.field, status, body)
		}
	}
	var totalA int64
	env.db.Model(&struktur.StrukturOrganisasi{}).Where("asrama_id = ?", asramaAUUID).Count(&totalA)
	if totalA != 4 {
		t.Fatalf("create invalid tidak boleh menambah data: total=%d", totalA)
	}

	list := listStruktur("", headerA)
	if len(strukturItems(t, map[string]any{"data": list})) != 4 {
		t.Fatalf("jumlah item A salah: %v", list)
	}
	if ids := strukturItemIDs(t, map[string]any{"data": list}); strings.Join(ids, ",") != strings.Join([]string{item2ID, item3ID, item1ID, item4ID}, ",") {
		t.Fatalf("urutan list A salah: %v", ids)
	}
	if meta := list["meta"].(map[string]any); meta["page"].(float64) != 1 || meta["per_page"].(float64) != 20 || meta["total"].(float64) != 4 {
		t.Fatalf("meta list A salah: %v", meta)
	}
	page2 := listStruktur("?page=2&per_page=2", headerA)
	if ids := strukturItemIDs(t, map[string]any{"data": page2}); strings.Join(ids, ",") != strings.Join([]string{item1ID, item4ID}, ",") {
		t.Fatalf("pagination A salah: %v", ids)
	}
	if meta := page2["meta"].(map[string]any); meta["page"].(float64) != 2 || meta["per_page"].(float64) != 2 || meta["total"].(float64) != 4 {
		t.Fatalf("meta pagination A salah: %v", meta)
	}
	capped := listStruktur("?per_page=500", headerA)
	if capped["meta"].(map[string]any)["per_page"].(float64) != 100 {
		t.Fatalf("per_page harus maks 100: %v", capped["meta"])
	}
	for _, raw := range strukturItems(t, map[string]any{"data": list}) {
		item := raw
		if item["asrama_id"] != asramaA || item["asrama_nama"] != "Asrama Struktur A" {
			t.Fatalf("list A memuat asrama lain: %v", item)
		}
	}

	use(wargaAEmail, "rahasia12345")
	wargaList := listStruktur("", headerA)
	if len(strukturItems(t, map[string]any{"data": wargaList})) != 4 {
		t.Fatalf("warga A harus melihat struktur asramanya: %v", wargaList)
	}
	wargaItems := strukturItems(t, map[string]any{"data": wargaList})
	if wargaItems[2]["kontak"] != "081200000001" {
		t.Fatalf("warga A harus melihat kontak pengurus asramanya: %v", wargaItems)
	}
	use(wargaBEmail, "rahasia12345")
	wargaBList := listStruktur("", headerB)
	if ids := strukturItemIDs(t, map[string]any{"data": wargaBList}); strings.Join(ids, ",") != strings.Join([]string{itemBID, itemB2ID}, ",") {
		t.Fatalf("warga B hanya boleh lihat struktur B: %v", ids)
	}

	// Isolasi baca & detail lintas asrama.
	readCases := []struct {
		name   string
		email  string
		method string
		path   string
		header map[string]string
		status int
	}{
		{name: "warga A list B", email: wargaAEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi", header: headerB, status: http.StatusForbidden},
		{name: "warga A tanpa asrama", email: wargaAEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi", header: nil, status: http.StatusBadRequest},
		{name: "pengelola A list B", email: pengelolaAEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi", header: headerB, status: http.StatusForbidden},
		{name: "pengelola B list A", email: pengelolaBEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi", header: headerA, status: http.StatusForbidden},
		{name: "pengelola A detail B", email: pengelolaAEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi/" + itemBID, header: headerA, status: http.StatusForbidden},
		{name: "warga A detail B", email: wargaAEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi/" + itemBID, header: headerA, status: http.StatusForbidden},
		{name: "warga B detail A", email: wargaBEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi/" + item1ID, header: headerB, status: http.StatusForbidden},
		{name: "warga A detail A", email: wargaAEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi/" + item1ID, header: headerA, status: http.StatusOK},
		{name: "warga B detail B", email: wargaBEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi/" + itemBID, header: headerB, status: http.StatusOK},
		{name: "pengelola A detail A", email: pengelolaAEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi/" + item1ID, header: headerA, status: http.StatusOK},
		{name: "id invalid", email: pengelolaAEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi/bukan-uuid", header: headerA, status: http.StatusBadRequest},
		{name: "id tidak ada", email: pengelolaAEmail, method: http.MethodGet, path: "/api/v1/struktur-organisasi/11111111-1111-1111-1111-111111111111", header: headerA, status: http.StatusNotFound},
	}
	for _, tc := range readCases {
		t.Run(tc.name, func(t *testing.T) {
			use(tc.email, "rahasia12345")
			status, body, _ := env.doJSON(t, tc.method, tc.path, nil, tc.header)
			if status != tc.status {
				t.Fatalf("status=%d want=%d body=%v", status, tc.status, body)
			}
		})
	}

	savedJar := env.client.Jar
	env.client.Jar = nil
	status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/struktur-organisasi", nil, headerA)
	if status != http.StatusUnauthorized {
		t.Fatalf("tanpa login harus 401: status=%d body=%v", status, body)
	}
	publicResp, err := env.client.Get(env.server.URL + "/api/v1/public/struktur-organisasi")
	if err != nil {
		t.Fatalf("request endpoint publik struktur: %v", err)
	}
	_ = publicResp.Body.Close()
	if publicResp.StatusCode != http.StatusNotFound {
		t.Fatalf("tidak boleh ada endpoint publik struktur: status=%d", publicResp.StatusCode)
	}
	env.client.Jar = savedJar

	// Warga hanya read-only: seluruh mutasi ditolak 403.
	use(wargaAEmail, "rahasia12345")
	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodPost, "/api/v1/struktur-organisasi", map[string]any{"jabatan": "Ketua", "nama": "Hack"}},
		{http.MethodPatch, "/api/v1/struktur-organisasi/" + item1ID, map[string]any{"nama": "Hack"}},
		{http.MethodDelete, "/api/v1/struktur-organisasi/" + item1ID, nil},
	} {
		status, body, _ := env.doJSON(t, req.method, req.path, req.payload, headerA)
		if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
			t.Fatalf("mutasi warga %s %s harus 403: status=%d body=%v", req.method, req.path, status, body)
		}
	}

	// Pengelola B tidak bisa mengubah/menghapus data A.
	use(pengelolaBEmail, "rahasia12345")
	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodPatch, "/api/v1/struktur-organisasi/" + item1ID, map[string]any{"nama": "Hack"}},
		{http.MethodDelete, "/api/v1/struktur-organisasi/" + item1ID, nil},
	} {
		status, body, _ := env.doJSON(t, req.method, req.path, req.payload, headerB)
		if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
			t.Fatalf("mutasi lintas asrama %s %s harus 403: status=%d body=%v", req.method, req.path, status, body)
		}
	}

	use(pengelolaAEmail, "rahasia12345")
	countItem1Audit := func() int64 {
		var count int64
		if err := env.db.Model(&audit.Log{}).Where("entitas = ? AND entitas_id = ?", "struktur_organisasi", item1UUID).Count(&count).Error; err != nil {
			t.Fatalf("hitung audit item1: %v", err)
		}
		return count
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/"+item1ID, map[string]any{
		"jabatan": "  Sekretaris  ", "nama": "  Siti Aminah  ", "periode": " 2027/2028 ",
		"kontak": " 081299999999 ", "urutan": 4,
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("update item1 status=%d body=%v", status, body)
	}
	updated := dataMap(t, body)
	if updated["jabatan"] != "Sekretaris" || updated["nama"] != "Siti Aminah" || updated["periode"] != "2027/2028" ||
		updated["kontak"] != "081299999999" || updated["urutan"].(float64) != 4 {
		t.Fatalf("update item1 tidak sesuai: %v", updated)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/"+item1ID, map[string]any{
		"periode": nil, "kontak": "   ",
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("clear opsional status=%d body=%v", status, body)
	}
	cleared := dataMap(t, body)
	if cleared["periode"] != nil || cleared["kontak"] != nil || cleared["nama"] != "Siti Aminah" {
		t.Fatalf("clear opsional salah: %v", cleared)
	}
	auditBeforeNoop := countItem1Audit()
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/"+item1ID, map[string]any{}, headerA)
	if status != http.StatusOK {
		t.Fatalf("patch kosong status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/"+item1ID, map[string]any{"nama": "Siti Aminah"}, headerA)
	if status != http.StatusOK {
		t.Fatalf("patch nilai sama status=%d body=%v", status, body)
	}
	if afterNoop := countItem1Audit(); afterNoop != auditBeforeNoop {
		t.Fatalf("patch tanpa perubahan tidak boleh menambah audit: before=%d after=%d", auditBeforeNoop, afterNoop)
	}

	invalidUpdate := []struct {
		payload map[string]any
		field   string
	}{
		{map[string]any{"jabatan": "   "}, "jabatan"},
		{map[string]any{"jabatan": strings.Repeat("j", 101)}, "jabatan"},
		{map[string]any{"nama": "   "}, "nama"},
		{map[string]any{"nama": strings.Repeat("n", 121)}, "nama"},
		{map[string]any{"urutan": -1}, "urutan"},
		{map[string]any{"periode": 123}, "periode"},
		{map[string]any{"kontak": true}, "kontak"},
		{map[string]any{"periode": strings.Repeat("p", 101)}, "periode"},
		{map[string]any{"kontak": strings.Repeat("k", 101)}, "kontak"},
	}
	for _, tc := range invalidUpdate {
		status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/"+item1ID, tc.payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" || !strukturHasField(body, tc.field) {
			t.Fatalf("validasi update %v harus 422 field %s: status=%d body=%v", tc.payload, tc.field, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/"+item4ID, map[string]any{"nama": "Citra Lestari"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["nama"] != "Citra Lestari" {
		t.Fatalf("update item4 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/"+itemBID, map[string]any{"nama": "Hack"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A ubah item B harus 403: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/11111111-1111-1111-1111-111111111111", map[string]any{"nama": "X"}, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("update tidak ada harus 404: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/bukan-uuid", map[string]any{"nama": "X"}, headerA)
	if status != http.StatusBadRequest {
		t.Fatalf("update id invalid harus 400: status=%d body=%v", status, body)
	}

	// Super Admin: baca semua asrama tanpa header; dengan header dibatasi; tulis wajib asrama.
	use(testSuperAdminEmail, testSuperAdminPassword)
	superList := listStruktur("", nil)
	if meta := superList["meta"].(map[string]any); meta["total"].(float64) != 6 {
		t.Fatalf("super semua asrama harus melihat 6 item: %v", superList["meta"])
	}
	superListA := listStruktur("", headerA)
	if meta := superListA["meta"].(map[string]any); meta["total"].(float64) != 4 {
		t.Fatalf("super konteks A harus melihat 4 item: %v", superListA["meta"])
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/struktur-organisasi/"+itemBID, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super detail semua asrama status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/struktur-organisasi/"+itemBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("super konteks A detail B harus 403: status=%d body=%v", status, body)
	}
	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodPost, "/api/v1/struktur-organisasi", map[string]any{"jabatan": "Ketua", "nama": "Tanpa Asrama"}},
		{http.MethodPatch, "/api/v1/struktur-organisasi/" + item1ID, map[string]any{"nama": "Tanpa Asrama"}},
		{http.MethodDelete, "/api/v1/struktur-organisasi/" + item1ID, nil},
	} {
		status, body, _ := env.doJSON(t, req.method, req.path, req.payload, nil)
		if status != http.StatusBadRequest {
			t.Fatalf("super tulis tanpa asrama %s harus 400: status=%d body=%v", req.method, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/struktur-organisasi/"+item2ID, map[string]any{"jabatan": "Ketua Umum"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["jabatan"] != "Ketua Umum" {
		t.Fatalf("super tulis dengan asrama harus berhasil: status=%d body=%v", status, body)
	}

	use(pengelolaAEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/struktur-organisasi/"+item4ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["deleted"] != true || dataMap(t, body)["id"] != item4ID {
		t.Fatalf("hapus item4 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/struktur-organisasi/"+item4ID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("detail item4 setelah hapus harus 404: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/struktur-organisasi/"+item4ID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("hapus item4 kedua harus 404: status=%d body=%v", status, body)
	}
	var stillB struktur.StrukturOrganisasi
	if err := env.db.Where("id = ?", itemBUUID).First(&stillB).Error; err != nil {
		t.Fatalf("item B tidak boleh terhapus: %v", err)
	}
	if after := listStruktur("", headerA); len(strukturItems(t, map[string]any{"data": after})) != 3 {
		t.Fatalf("list A setelah hapus harus 3 item: %v", after)
	}

	// Struktur tidak terhubung RBAC dan tidak mengubah izin.
	var rolesAfter, menusAfter, roleMenusAfter, userRolesAfter int64
	env.db.Model(&rbac.Role{}).Count(&rolesAfter)
	env.db.Model(&rbac.Menu{}).Count(&menusAfter)
	env.db.Model(&rbac.RoleMenu{}).Count(&roleMenusAfter)
	env.db.Model(&rbac.UserRole{}).Count(&userRolesAfter)
	if rolesAfter != rolesBefore || menusAfter != menusBefore || roleMenusAfter != roleMenusBefore || userRolesAfter != userRolesBefore {
		t.Fatalf("struktur tidak boleh mengubah RBAC: roles %d->%d menus %d->%d role_menus %d->%d user_roles %d->%d",
			rolesBefore, rolesAfter, menusBefore, menusAfter, roleMenusBefore, roleMenusAfter, userRolesBefore, userRolesAfter)
	}
	var jabatanRoles int64
	env.db.Model(&rbac.Role{}).Where("nama IN ?", []string{"Ketua", "Sekretaris", "Bendahara", "Ketua Umum"}).Count(&jabatanRoles)
	if jabatanRoles != 0 {
		t.Fatalf("jabatan struktur tidak boleh membuat role: %d", jabatanRoles)
	}
	if grant := readWargaGrant(); !grant.CanView || grant.CanManage {
		t.Fatalf("grant warga struktur berubah: %+v", grant)
	}
	for _, column := range []string{"user_id", "role_id", "menu_id"} {
		if env.db.Migrator().HasColumn(&struktur.StrukturOrganisasi{}, column) {
			t.Fatalf("tabel struktur tidak boleh punya kolom %s", column)
		}
	}

	// Audit create/update/delete: aktor, asrama, dan detail tanpa PII.
	assertAudit := func(entitasID uuid.UUID, action string, actor uuid.UUID) {
		t.Helper()
		var entry audit.Log
		if err := env.db.Where("entitas = ? AND entitas_id = ? AND aksi = ?", "struktur_organisasi", entitasID, action).Order("created_at ASC").First(&entry).Error; err != nil {
			t.Fatalf("audit %s untuk %s tidak ditemukan: %v", action, entitasID, err)
		}
		if entry.AsramaID == nil || *entry.AsramaID != asramaAUUID || entry.UserID == nil || *entry.UserID != actor {
			t.Fatalf("audit %s aktor/asrama salah: %+v", action, entry)
		}
	}
	assertAudit(item1UUID, "struktur.create", pengelolaAUUID)
	assertAudit(item1UUID, "struktur.update", pengelolaAUUID)
	assertAudit(item4UUID, "struktur.create", pengelolaAUUID)
	assertAudit(item4UUID, "struktur.delete", pengelolaAUUID)
	assertAudit(uuidMust(t, item2ID), "struktur.update", superUUID)

	var logs []audit.Log
	if err := env.db.Where("entitas = ? AND asrama_id = ?", "struktur_organisasi", asramaAUUID).Find(&logs).Error; err != nil {
		t.Fatalf("membaca audit struktur A: %v", err)
	}
	actions := map[string]int{}
	forbiddenValues := []string{
		"Siti", "Siti Aminah", "Andi", "Budi", "Citra", "Citra Lestari",
		"081200000001", "081299999999", "089900000002",
		"2026/2027", "2027/2028", "Bendahara", "Sekretaris", "Ketua Umum", "Anggota",
		"pengelola-struktur-a@test.local", "warga-struktur-a@test.local",
	}
	for i := range logs {
		entry := logs[i]
		actions[entry.Aksi]++
		rawDetail, _ := json.Marshal(entry.Detail)
		for _, forbidden := range forbiddenValues {
			if strings.Contains(string(rawDetail), forbidden) {
				t.Fatalf("detail audit %s membocorkan %q: %s", entry.Aksi, forbidden, rawDetail)
			}
		}
	}
	for _, action := range []string{"struktur.create", "struktur.update", "struktur.delete"} {
		if actions[action] == 0 {
			t.Fatalf("audit event %s tidak tercatat: %v", action, actions)
		}
	}
	use(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/audit-logs?entitas=struktur_organisasi", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super baca audit struktur status=%d body=%v", status, body)
	}
	auditRaw, _ := json.Marshal(body)
	for _, forbidden := range forbiddenValues {
		if strings.Contains(string(auditRaw), forbidden) {
			t.Fatalf("respons audit API membocorkan %q: %s", forbidden, auditRaw)
		}
	}
}
