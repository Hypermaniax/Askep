//go:build integration

package tests

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/pelanggaran"
	"askep/backend/internal/modules/rbac"
	"github.com/google/uuid"
)

func pelanggaranHasField(body map[string]any, field string) bool {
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

func TestPelanggaranIntegration(t *testing.T) {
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
	asramaA := createAsrama("Asrama Pelanggaran A")
	asramaB := createAsrama("Asrama Pelanggaran B")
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
	pengelolaAID := register("pengelola-pelanggaran-a@test.local", "Pengelola A")
	pengelolaBID := register("pengelola-pelanggaran-b@test.local", "Pengelola B")
	wargaA1ID := register("warga-pelanggaran-a1@test.local", "Warga A1")
	wargaA2ID := register("warga-pelanggaran-a2@test.local", "Warga A2")
	wargaB1ID := register("warga-pelanggaran-b1@test.local", "Warga B1")
	wargaBaruID := register("warga-pelanggaran-baru@test.local", "Warga Baru")
	pengelolaAEmail := "pengelola-pelanggaran-a@test.local"
	pengelolaBEmail := "pengelola-pelanggaran-b@test.local"
	wargaA1Email := "warga-pelanggaran-a1@test.local"
	wargaA2Email := "warga-pelanggaran-a2@test.local"
	wargaB1Email := "warga-pelanggaran-b1@test.local"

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
			t.Fatalf("assign role pelanggaran: %v", err)
		}
	}
	assign(asramaAUUID, roleA.ID, pengelolaAID)
	assign(asramaBUUID, roleB.ID, pengelolaBID)
	pengelolaAUUID := uuidMust(t, pengelolaAID)

	// Warga harus aktif sebagai penghuni asrama (check-in sekaligus memberi role warga).
	use(testSuperAdminEmail, testSuperAdminPassword)
	checkIn := func(userID, kamarID string, header map[string]string) {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+userID+"/check-in", map[string]any{"kamar_id": kamarID}, header)
		if status != http.StatusOK {
			t.Fatalf("check-in %s status=%d body=%v", userID, status, body)
		}
	}
	checkIn(wargaA1ID, kamarA, headerA)
	checkIn(wargaA2ID, kamarA, headerA)
	checkIn(wargaB1ID, kamarB, headerB)

	// Pengelola A mencatat dua pelanggaran untuk dua warga A.
	use(pengelolaAEmail, "rahasia12345")
	status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/pelanggaran", map[string]any{
		"user_id": wargaA1ID, "jenis": "  Terlambat  ", "tanggal": " 2026-12-20 ",
		"deskripsi": "  Terlambat kembali  ", "sanksi": "  Teguran  ",
	}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat pelanggaran A1 status=%d body=%v", status, body)
	}
	v1 := dataMap(t, body)
	v1ID := v1["id"].(string)
	v1UUID := uuidMust(t, v1ID)
	if v1["asrama_id"] != asramaA || v1["asrama_nama"] != "Asrama Pelanggaran A" || v1["user_id"] != wargaA1ID ||
		v1["warga_nama"] != "Warga A1" || v1["jenis"] != "Terlambat" || v1["tanggal"] != "2026-12-20" ||
		v1["deskripsi"] != "Terlambat kembali" || v1["sanksi"] != "Teguran" ||
		v1["dicatat_oleh"] != pengelolaAID || v1["dicatat_oleh_nama"] != "Pengelola A" {
		t.Fatalf("respons pelanggaran A1 tidak sesuai: %v", v1)
	}
	v1Raw, _ := json.Marshal(v1)
	for _, forbidden := range []string{"warga-pelanggaran-a1@test.local", "081200000000", `"email"`, `"no_hp"`} {
		if strings.Contains(string(v1Raw), forbidden) {
			t.Fatalf("respons pelanggaran membocorkan %q: %s", forbidden, v1Raw)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pelanggaran", map[string]any{
		"user_id": wargaA2ID, "jenis": "Merokok", "tanggal": "2026-12-25", "deskripsi": "Merokok di kamar",
	}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat pelanggaran A2 status=%d body=%v", status, body)
	}
	v2 := dataMap(t, body)
	v2ID := v2["id"].(string)
	if v2["sanksi"] != nil || v2["warga_nama"] != "Warga A2" {
		t.Fatalf("respons pelanggaran A2 tidak sesuai: %v", v2)
	}

	// Pengelola B mencatat pelanggaran warga B.
	use(pengelolaBEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pelanggaran", map[string]any{
		"user_id": wargaB1ID, "jenis": "Berkelahi", "tanggal": "2026-12-22",
		"deskripsi": "Berkelahi di aula", "sanksi": "Skorsing",
	}, headerB)
	if status != http.StatusCreated {
		t.Fatalf("buat pelanggaran B status=%d body=%v", status, body)
	}
	vBID := dataMap(t, body)["id"].(string)
	vBUUID := uuidMust(t, vBID)

	// Validasi create: user_id wajib/valid/penghuni aktif asrama; field wajib; tanggal valid.
	use(pengelolaAEmail, "rahasia12345")
	invalidCreate := []struct {
		name    string
		payload map[string]any
		field   string
	}{
		{name: "user kosong", payload: map[string]any{"user_id": "  ", "jenis": "Terlambat", "tanggal": "2026-12-20", "deskripsi": "x"}, field: "user_id"},
		{name: "user invalid", payload: map[string]any{"user_id": "bukan-uuid", "jenis": "Terlambat", "tanggal": "2026-12-20", "deskripsi": "x"}, field: "user_id"},
		{name: "warga tanpa penghuni", payload: map[string]any{"user_id": wargaBaruID, "jenis": "Terlambat", "tanggal": "2026-12-20", "deskripsi": "x"}, field: "user_id"},
		{name: "warga asrama lain", payload: map[string]any{"user_id": wargaB1ID, "jenis": "Terlambat", "tanggal": "2026-12-20", "deskripsi": "x"}, field: "user_id"},
		{name: "jenis kosong", payload: map[string]any{"user_id": wargaA1ID, "jenis": "  ", "tanggal": "2026-12-20", "deskripsi": "x"}, field: "jenis"},
		{name: "tanggal invalid", payload: map[string]any{"user_id": wargaA1ID, "jenis": "Terlambat", "tanggal": "2026-13-40", "deskripsi": "x"}, field: "tanggal"},
		{name: "deskripsi kosong", payload: map[string]any{"user_id": wargaA1ID, "jenis": "Terlambat", "tanggal": "2026-12-20", "deskripsi": "  "}, field: "deskripsi"},
	}
	for _, tc := range invalidCreate {
		status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pelanggaran", tc.payload, headerA)
		if status != http.StatusUnprocessableEntity || !pelanggaranHasField(body, tc.field) {
			t.Fatalf("create invalid %s harus 422 %s: status=%d body=%v", tc.name, tc.field, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pelanggaran", map[string]any{
		"jenis": "Tanpa Warga", "tanggal": "2026-12-20", "deskripsi": "x",
	}, headerA)
	if status != http.StatusUnprocessableEntity || !pelanggaranHasField(body, "user_id") {
		t.Fatalf("user_id hilang harus 422 user_id: status=%d body=%v", status, body)
	}
	var countA int64
	if err := env.db.Model(&pelanggaran.Pelanggaran{}).Where("asrama_id = ?", asramaAUUID).Count(&countA).Error; err != nil || countA != 2 {
		t.Fatalf("create invalid tidak boleh menyimpan data: count=%d err=%v", countA, err)
	}

	// List & filter pengelola A: hanya asrama A.
	listOK := func(header map[string]string, path string) []map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, path, nil, header)
		if status != http.StatusOK {
			t.Fatalf("GET %s status=%d body=%v", path, status, body)
		}
		return __pelanggaranItems(t, body)
	}
	listA := listOK(headerA, "/api/v1/pelanggaran")
	if len(listA) != 2 || listA[0]["id"] != v2ID || listA[1]["id"] != v1ID {
		t.Fatalf("list A harus 2 data urut tanggal terbaru: %v", listA)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?user_id="+wargaA1ID); len(items) != 1 || items[0]["id"] != v1ID {
		t.Fatalf("filter user_id A1 salah: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?user_id="+wargaA2ID); len(items) != 1 || items[0]["id"] != v2ID {
		t.Fatalf("filter user_id A2 salah: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?user_id="+wargaB1ID); len(items) != 0 {
		t.Fatalf("filter user B di asrama A harus kosong: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?jenis=TERLAMBAT"); len(items) != 1 || items[0]["id"] != v1ID {
		t.Fatalf("filter jenis case-insensitive salah: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?q=merokok"); len(items) != 1 || items[0]["id"] != v2ID {
		t.Fatalf("pencarian q deskripsi salah: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?q=teguran"); len(items) != 1 || items[0]["id"] != v1ID {
		t.Fatalf("pencarian q sanksi salah: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?q=tidak-ada"); len(items) != 0 {
		t.Fatalf("pencarian kosong harus array kosong: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?tanggal_dari=2026-12-21&tanggal_sampai=2026-12-31"); len(items) != 1 || items[0]["id"] != v2ID {
		t.Fatalf("filter rentang tanggal salah: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?tanggal_dari=2026-12-20&tanggal_sampai=2026-12-20"); len(items) != 1 || items[0]["id"] != v1ID {
		t.Fatalf("filter tanggal tunggal salah: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?tanggal_dari=2026-12-26"); len(items) != 0 {
		t.Fatalf("filter tanggal dari harus kosong: %v", items)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?tanggal_sampai=2026-12-19"); len(items) != 0 {
		t.Fatalf("filter tanggal sampai harus kosong: %v", items)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran?page=1&per_page=1", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("pagination A status=%d body=%v", status, body)
	}
	pageData := dataMap(t, body)
	pageItems := __pelanggaranItems(t, body)
	if len(pageItems) != 1 || pageItems[0]["id"] != v2ID || pageData["meta"].(map[string]any)["total"].(float64) != 2 || pageData["meta"].(map[string]any)["per_page"].(float64) != 1 {
		t.Fatalf("pagination A salah: %v", pageData)
	}
	if items := listOK(headerA, "/api/v1/pelanggaran?page=2&per_page=1"); len(items) != 1 || items[0]["id"] != v1ID {
		t.Fatalf("halaman 2 A salah: %v", items)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran?page_size=1", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["meta"].(map[string]any)["per_page"].(float64) != 1 {
		t.Fatalf("alias page_size salah: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran?per_page=500", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["meta"].(map[string]any)["per_page"].(float64) != 100 {
		t.Fatalf("per_page harus dibatasi 100: status=%d body=%v", status, body)
	}
	for _, query := range []string{"?user_id=bukan-uuid", "?tanggal_dari=20-12-2026", "?tanggal_sampai=2026-13-01", "?tanggal_dari=2026-12-25&tanggal_sampai=2026-12-20"} {
		status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran"+query, nil, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("filter invalid %s harus 422: status=%d body=%v", query, status, body)
		}
	}

	// Isolasi B: list/detail/mutasi asrama A ditolak; create target A ditolak validasi.
	use(pengelolaBEmail, "rahasia12345")
	listB := listOK(headerB, "/api/v1/pelanggaran")
	if len(listB) != 1 || listB[0]["id"] != vBID {
		t.Fatalf("list B harus hanya data B: %v", listB)
	}
	if items := listOK(headerB, "/api/v1/pelanggaran?user_id="+wargaA1ID); len(items) != 0 {
		t.Fatalf("B filter warga A harus kosong: %v", items)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran/"+v1ID, nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("B lihat detail A harus 403: status=%d body=%v", status, body)
	}
	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodPatch, "/api/v1/pelanggaran/" + v1ID, map[string]any{"jenis": "Hack"}},
		{http.MethodDelete, "/api/v1/pelanggaran/" + v1ID, nil},
	} {
		status, body, _ = env.doJSON(t, req.method, req.path, req.payload, headerB)
		if status != http.StatusForbidden {
			t.Fatalf("B %s %s harus 403: status=%d body=%v", req.method, req.path, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pelanggaran", map[string]any{
		"user_id": wargaA1ID, "jenis": "Lintas", "tanggal": "2026-12-23", "deskripsi": "x",
	}, headerB)
	if status != http.StatusUnprocessableEntity || !pelanggaranHasField(body, "user_id") {
		t.Fatalf("B catat pelanggaran warga A harus 422 user_id: status=%d body=%v", status, body)
	}
	use(pengelolaAEmail, "rahasia12345")
	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodGet, "/api/v1/pelanggaran/" + vBID, nil},
		{http.MethodPatch, "/api/v1/pelanggaran/" + vBID, map[string]any{"jenis": "Hack"}},
		{http.MethodDelete, "/api/v1/pelanggaran/" + vBID, nil},
	} {
		status, body, _ = env.doJSON(t, req.method, req.path, req.payload, headerA)
		if status != http.StatusForbidden {
			t.Fatalf("A %s %s harus 403: status=%d body=%v", req.method, req.path, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran/bukan-uuid", nil, headerA)
	if status != http.StatusBadRequest {
		t.Fatalf("ID invalid harus 400: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran/"+uuid.NewString(), nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("ID tidak ada harus 404: status=%d body=%v", status, body)
	}

	// Warga A1: list/saya hanya miliknya; filter user_id lain diabaikan; mutasi 403.
	use(wargaA1Email, "rahasia12345")
	for _, path := range []string{
		"/api/v1/pelanggaran",
		"/api/v1/pelanggaran?user_id=" + wargaA2ID,
		"/api/v1/pelanggaran?user_id=" + wargaB1ID,
		"/api/v1/pelanggaran/saya",
		"/api/v1/pelanggaran/saya?user_id=" + wargaA2ID,
	} {
		items := listOK(headerA, path)
		if len(items) != 1 || items[0]["id"] != v1ID || items[0]["user_id"] != wargaA1ID {
			t.Fatalf("warga A1 %s harus hanya miliknya: %v", path, items)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran/"+v1ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["user_id"] != wargaA1ID {
		t.Fatalf("warga A1 detail miliknya harus 200: status=%d body=%v", status, body)
	}
	for _, path := range []string{"/api/v1/pelanggaran/" + v2ID, "/api/v1/pelanggaran/" + vBID} {
		status, body, _ = env.doJSON(t, http.MethodGet, path, nil, headerA)
		if status != http.StatusForbidden {
			t.Fatalf("warga A1 lihat %s harus 403: status=%d body=%v", path, status, body)
		}
	}
	for _, req := range []struct {
		method  string
		path    string
		payload map[string]any
	}{
		{http.MethodPost, "/api/v1/pelanggaran", map[string]any{"user_id": wargaA1ID, "jenis": "Palsu", "tanggal": "2026-12-24", "deskripsi": "x"}},
		{http.MethodPatch, "/api/v1/pelanggaran/" + v1ID, map[string]any{"jenis": "Ubah"}},
		{http.MethodDelete, "/api/v1/pelanggaran/" + v1ID, nil},
	} {
		status, body, _ = env.doJSON(t, req.method, req.path, req.payload, headerA)
		if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
			t.Fatalf("warga A1 %s %s harus 403: status=%d body=%v", req.method, req.path, status, body)
		}
	}
	var stillV1 pelanggaran.Pelanggaran
	if err := env.db.Where("id = ?", v1UUID).First(&stillV1).Error; err != nil || stillV1.Jenis != "Terlambat" {
		t.Fatalf("pelanggaran A1 tidak boleh berubah oleh warga: %+v err=%v", stillV1, err)
	}

	// Warga A2 hanya melihat miliknya.
	use(wargaA2Email, "rahasia12345")
	itemsA2 := listOK(headerA, "/api/v1/pelanggaran")
	if len(itemsA2) != 1 || itemsA2[0]["id"] != v2ID || itemsA2[0]["user_id"] != wargaA2ID {
		t.Fatalf("warga A2 harus hanya melihat miliknya: %v", itemsA2)
	}
	itemsA2Saya := listOK(headerA, "/api/v1/pelanggaran/saya")
	if len(itemsA2Saya) != 1 || itemsA2Saya[0]["id"] != v2ID {
		t.Fatalf("warga A2 /saya salah: %v", itemsA2Saya)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran/"+v1ID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga A2 lihat milik A1 harus 403: status=%d body=%v", status, body)
	}

	// Warga B1 hanya melihat miliknya di asrama B; asrama A ditolak middleware.
	use(wargaB1Email, "rahasia12345")
	itemsB1 := listOK(headerB, "/api/v1/pelanggaran")
	if len(itemsB1) != 1 || itemsB1[0]["id"] != vBID || itemsB1[0]["user_id"] != wargaB1ID {
		t.Fatalf("warga B1 harus hanya melihat miliknya: %v", itemsB1)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran/"+v1ID, nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("warga B1 lihat pelanggaran A1 harus 403: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga B1 tanpa keanggotaan A harus 403: status=%d body=%v", status, body)
	}

	// Super Admin: semua asrama baca; konteks asrama aktif dibatasi; tulis tanpa asrama 400.
	use(testSuperAdminEmail, testSuperAdminPassword)
	allItems := listOK(nil, "/api/v1/pelanggaran")
	if len(allItems) != 3 {
		t.Fatalf("super semua asrama harus melihat 3 data: %v", allItems)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran/"+vBID, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super detail tanpa header harus 200: status=%d body=%v", status, body)
	}
	ctxA := listOK(headerA, "/api/v1/pelanggaran")
	if len(ctxA) != 2 {
		t.Fatalf("super konteks A harus hanya 2 data A: %v", ctxA)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran/"+vBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("super konteks A lihat data B harus 403: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pelanggaran", map[string]any{
		"user_id": wargaA1ID, "jenis": "Tanpa Asrama", "tanggal": "2026-12-24", "deskripsi": "x",
	}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("super tulis tanpa asrama harus 400: status=%d body=%v", status, body)
	}

	// Edit pengelola A.
	use(pengelolaAEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pelanggaran/"+v1ID, map[string]any{
		"user_id": wargaA2ID, "jenis": "Terlambat Kembali", "tanggal": "2026-12-21",
		"deskripsi": "Diperbarui", "sanksi": "Teguran tertulis",
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("edit pelanggaran A1 status=%d body=%v", status, body)
	}
	updatedV1 := dataMap(t, body)
	if updatedV1["user_id"] != wargaA2ID || updatedV1["warga_nama"] != "Warga A2" || updatedV1["jenis"] != "Terlambat Kembali" ||
		updatedV1["tanggal"] != "2026-12-21" || updatedV1["deskripsi"] != "Diperbarui" || updatedV1["sanksi"] != "Teguran tertulis" ||
		updatedV1["dicatat_oleh"] != pengelolaAID || updatedV1["dicatat_oleh_nama"] != "Pengelola A" {
		t.Fatalf("hasil edit A1 tidak sesuai: %v", updatedV1)
	}
	for _, tc := range []struct {
		name    string
		payload map[string]any
		field   string
	}{
		{name: "user invalid", payload: map[string]any{"user_id": "bukan-uuid"}, field: "user_id"},
		{name: "user asrama lain", payload: map[string]any{"user_id": wargaB1ID}, field: "user_id"},
		{name: "user tanpa penghuni", payload: map[string]any{"user_id": wargaBaruID}, field: "user_id"},
		{name: "jenis kosong", payload: map[string]any{"jenis": "  "}, field: "jenis"},
		{name: "tanggal invalid", payload: map[string]any{"tanggal": "2026-12-40"}, field: "tanggal"},
		{name: "deskripsi kosong", payload: map[string]any{"deskripsi": " "}, field: "deskripsi"},
		{name: "sanksi tipe salah", payload: map[string]any{"sanksi": 123}, field: "sanksi"},
	} {
		status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pelanggaran/"+v1ID, tc.payload, headerA)
		if status != http.StatusUnprocessableEntity || !pelanggaranHasField(body, tc.field) {
			t.Fatalf("edit invalid %s harus 422 %s: status=%d body=%v", tc.name, tc.field, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pelanggaran/"+v1ID, map[string]any{"sanksi": nil}, headerA)
	if status != http.StatusOK || dataMap(t, body)["sanksi"] != nil {
		t.Fatalf("clear sanksi via null gagal: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pelanggaran/"+v1ID, map[string]any{"sanksi": "Teguran tertulis"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["sanksi"] != "Teguran tertulis" {
		t.Fatalf("set sanksi kembali gagal: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pelanggaran/"+v1ID, map[string]any{}, headerA)
	if status != http.StatusOK {
		t.Fatalf("edit kosong harus 200: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pelanggaran/bukan-uuid", map[string]any{"jenis": "X"}, headerA)
	if status != http.StatusBadRequest {
		t.Fatalf("edit ID invalid harus 400: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pelanggaran/"+uuid.NewString(), map[string]any{"jenis": "X"}, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("edit ID tidak ada harus 404: status=%d body=%v", status, body)
	}

	// Hapus pelanggaran A2; data asrama B tetap; hapus kedua 404.
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/pelanggaran/"+v2ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["deleted"] != true || dataMap(t, body)["id"] != v2ID {
		t.Fatalf("hapus pelanggaran A2 gagal: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pelanggaran/"+v2ID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("detail A2 setelah hapus harus 404: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/pelanggaran/"+v2ID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("hapus A2 kedua harus 404: status=%d body=%v", status, body)
	}
	var stillVB pelanggaran.Pelanggaran
	if err := env.db.Where("id = ?", vBUUID).First(&stillVB).Error; err != nil {
		t.Fatalf("pelanggaran B tidak boleh terhapus: %v", err)
	}

	// Audit event create/update/delete tanpa PII/isi berlebih.
	var logs []audit.Log
	if err := env.db.Where("entitas = ? AND asrama_id = ?", "pelanggaran", asramaAUUID).Find(&logs).Error; err != nil {
		t.Fatalf("membaca audit pelanggaran A: %v", err)
	}
	actions := map[string]int{}
	for i := range logs {
		entry := logs[i]
		actions[entry.Aksi]++
		if entry.UserID == nil || *entry.UserID != pengelolaAUUID {
			t.Fatalf("aktor audit pelanggaran A salah: %+v", entry)
		}
		rawDetail, _ := json.Marshal(entry.Detail)
		for _, forbidden := range []string{
			"Terlambat", "Merokok", "Warga A", "Teguran", "Diperbarui", "Terlambat kembali",
			"warga-pelanggaran-a1@test.local", "081200000000", "Berkelahi", "Skorsing",
		} {
			if strings.Contains(string(rawDetail), forbidden) {
				t.Fatalf("detail audit %s membocorkan %q: %s", entry.Aksi, forbidden, rawDetail)
			}
		}
	}
	for _, action := range []string{"pelanggaran.create", "pelanggaran.update", "pelanggaran.delete"} {
		if actions[action] == 0 {
			t.Fatalf("audit event %s tidak tercatat: %v", action, actions)
		}
	}
	use(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/audit-logs?entitas=pelanggaran", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super baca audit pelanggaran status=%d body=%v", status, body)
	}
	auditRaw, _ := json.Marshal(body)
	for _, forbidden := range []string{"Terlambat", "Merokok", "Warga A", "Teguran", "warga-pelanggaran-a1@test.local", "Skorsing"} {
		if strings.Contains(string(auditRaw), forbidden) {
			t.Fatalf("respons audit API membocorkan %q: %s", forbidden, auditRaw)
		}
	}
	_ = stillV1
}

func __pelanggaranItems(t *testing.T, body map[string]any) []map[string]any {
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
