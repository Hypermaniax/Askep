//go:build integration

package tests

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/audit"
)

func TestTamuIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	login := func(email, password string) {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": email, "password": password}, nil)
		if status != http.StatusOK {
			t.Fatalf("login %s status=%d body=%v", email, status, body)
		}
	}
	login(testSuperAdminEmail, testSuperAdminPassword)
	createAsrama := func(nama string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas", map[string]any{
			"nama": nama, "jenis": "putra", "alamat": "Batam", "wajib_status_pelajar": false,
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("buat asrama %s status=%d body=%v", nama, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	asramaA := createAsrama("Asrama Tamu A")
	asramaB := createAsrama("Asrama Tamu B")
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}
	createKamar := func(header map[string]string, kode string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": 5}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA1 := createKamar(headerA, "A1")
	kamarB1 := createKamar(headerB, "B1")
	register := func(email string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": email, "email": email, "password": "rahasia12345", "jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	u1 := register("tamu-warga1@test.local")
	u2 := register("tamu-warga2@test.local")
	u3 := register("tamu-warga3@test.local")
	checkIn := func(userID, kamarID string, header map[string]string) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+userID+"/check-in", map[string]any{"kamar_id": kamarID}, header)
		if status != http.StatusOK {
			t.Fatalf("check-in %s status=%d body=%v", userID, status, body)
		}
	}
	checkIn(u1, kamarA1, headerA)
	checkIn(u2, kamarA1, headerA)
	checkIn(u3, kamarB1, headerB)
	assignPengelola := func(asramaID, userID string, header map[string]string) {
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/asramas/"+asramaID+"/roles", nil, header)
		if status != http.StatusOK {
			t.Fatalf("list role status=%d body=%v", status, body)
		}
		var roleID string
		for _, raw := range body["data"].([]any) {
			role := raw.(map[string]any)
			if role["slug"] == "pengelola" {
				roleID = role["id"].(string)
			}
		}
		if roleID == "" {
			t.Fatal("role pengelola tidak ditemukan")
		}
		status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/roles/"+roleID+"/anggota", map[string]any{"user_id": userID}, header)
		if status != http.StatusOK {
			t.Fatalf("assign pengelola status=%d body=%v", status, body)
		}
	}
	pengelolaA := register("tamu-pengelola-a@test.local")
	pengelolaB := register("tamu-pengelola-b@test.local")
	assignPengelola(asramaA, pengelolaA, headerA)
	assignPengelola(asramaB, pengelolaB, headerB)

	parseResponseTime := func(value any) time.Time {
		t.Helper()
		raw, ok := value.(string)
		if !ok {
			t.Fatalf("waktu bukan string: %v", value)
		}
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			t.Fatalf("parse waktu %q: %v", raw, err)
		}
		return parsed
	}
	options := func(header map[string]string) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/tamu/warga", nil, header)
		if status != http.StatusOK {
			t.Fatalf("opsi warga status=%d body=%v", status, body)
		}
		return dataMap(t, body)
	}
	wargaOptionsA := options(headerA)
	itemsA := wargaOptionsA["items"].([]any)
	if len(itemsA) != 2 {
		t.Fatalf("opsi warga A harus 2: %v", itemsA)
	}
	for _, raw := range itemsA {
		item := raw.(map[string]any)
		if item["user_id"] == u3 || item["asrama_id"] != asramaA || item["asrama_nama"] != "Asrama Tamu A" || item["kamar_kode"] != "A1" {
			t.Fatalf("opsi warga A tidak sesuai: %v", item)
		}
	}
	optionsAll := options(nil)
	itemsAll := optionsAll["items"].([]any)
	if len(itemsAll) != 3 {
		t.Fatalf("opsi warga super semua asrama harus 3: %v", itemsAll)
	}

	createTamu := func(header map[string]string, payload map[string]any) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/tamu", payload, header)
		if status != http.StatusCreated {
			t.Fatalf("buat tamu %v status=%d body=%v", payload["nama"], status, body)
		}
		return dataMap(t, body)
	}
	nowBefore := time.Now().UTC().Add(-2 * time.Minute)
	t0 := createTamu(headerA, map[string]any{
		"nama": "Tamu Default", "no_hp": "081200000000", "asal": "Batam", "tujuan": "Kunjungan singkat",
	})
	nowAfter := time.Now().UTC().Add(2 * time.Minute)
	defaultMasuk := parseResponseTime(t0["waktu_masuk"])
	if defaultMasuk.Before(nowBefore) || defaultMasuk.After(nowAfter) {
		t.Fatalf("waktu masuk default tidak wajar: %v", defaultMasuk)
	}
	if t0["asrama_id"] != asramaA || t0["asrama_nama"] != "Asrama Tamu A" || t0["warga_id"] != nil || t0["warga_nama"] != "" || t0["waktu_keluar"] != nil || t0["pencatat_nama"] != "Super Admin" {
		t.Fatalf("respons tamu default tidak sesuai: %v", t0)
	}

	t1 := createTamu(headerA, map[string]any{
		"nama": "Andi", "no_hp": "+62 812-3456-7890", "asal": "Batam", "tujuan": "Menjenguk anak",
		"warga_id": u1, "waktu_masuk": "2025-01-15T23:30:00+07:00", "catatan": "Bawa makanan",
	})
	t1ID := t1["id"].(string)
	if t1["warga_id"] != u1 || t1["warga_nama"] != "tamu-warga1@test.local" || t1["no_hp"] != "+62 812-3456-7890" {
		t.Fatalf("respons tamu t1 tidak sesuai: %v", t1)
	}
	if !parseResponseTime(t1["waktu_masuk"]).Equal(time.Date(2025, 1, 15, 16, 30, 0, 0, time.UTC)) {
		t.Fatalf("waktu masuk t1 tidak dikonversi UTC: %v", t1["waktu_masuk"])
	}
	t2 := createTamu(headerA, map[string]any{
		"nama": "Budi Santoso", "no_hp": "08123456789", "asal": "Tanjungpinang", "tujuan": "Rapat pengurus",
		"waktu_masuk": "2025-01-16T00:30:00+07:00",
	})
	t2ID := t2["id"].(string)
	t3 := createTamu(headerA, map[string]any{
		"nama": "Citra", "no_hp": "085612345678", "asal": "Medan", "tujuan": "Mengantar kerabat",
		"warga_id": u2, "waktu_masuk": "2025-01-16T12:00:00+07:00",
	})
	if t3["warga_id"] != u2 {
		t.Fatalf("respons tamu t3 tidak sesuai: %v", t3)
	}
	tB := createTamu(headerB, map[string]any{
		"nama": "Tamu B", "no_hp": "081299999999", "asal": "Jakarta", "tujuan": "Kunjungan B",
		"waktu_masuk": "2025-01-16T08:00:00+07:00",
	})
	tBID := tB["id"].(string)

	invalidCreate := []struct {
		name    string
		header  map[string]string
		payload map[string]any
		status  int
	}{
		{"tanpa nama", headerA, map[string]any{"no_hp": "08123456789", "asal": "Batam", "tujuan": "X"}, http.StatusUnprocessableEntity},
		{"no hp huruf", headerA, map[string]any{"nama": "X", "no_hp": "abc", "asal": "Batam", "tujuan": "X"}, http.StatusUnprocessableEntity},
		{"no hp pendek", headerA, map[string]any{"nama": "X", "no_hp": "0812345", "asal": "Batam", "tujuan": "X"}, http.StatusUnprocessableEntity},
		{"keluar lebih awal", headerA, map[string]any{"nama": "X", "no_hp": "08123456789", "asal": "Batam", "tujuan": "X", "waktu_masuk": "2025-01-16T10:00:00+07:00", "waktu_keluar": "2025-01-16T09:59:00+07:00"}, http.StatusUnprocessableEntity},
		{"waktu masuk invalid", headerA, map[string]any{"nama": "X", "no_hp": "08123456789", "asal": "Batam", "tujuan": "X", "waktu_masuk": "bukan-waktu"}, http.StatusUnprocessableEntity},
		{"warga asrama lain", headerA, map[string]any{"nama": "X", "no_hp": "08123456789", "asal": "Batam", "tujuan": "X", "warga_id": u3}, http.StatusUnprocessableEntity},
		{"warga tidak dikenal", headerA, map[string]any{"nama": "X", "no_hp": "08123456789", "asal": "Batam", "tujuan": "X", "warga_id": "11111111-1111-1111-1111-111111111111"}, http.StatusUnprocessableEntity},
		{"super tanpa asrama", nil, map[string]any{"nama": "X", "no_hp": "08123456789", "asal": "Batam", "tujuan": "X"}, http.StatusBadRequest},
	}
	for _, tc := range invalidCreate {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/tamu", tc.payload, tc.header)
		if status != tc.status {
			t.Fatalf("create invalid %s status=%d body=%v", tc.name, status, body)
		}
	}

	status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+t1ID, map[string]any{"waktu_keluar": "2025-01-15T23:00:00+07:00"}, headerA)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("keluar lebih awal saat update status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+t1ID, map[string]any{"waktu_keluar": "2025-01-15T23:50:00+07:00", "catatan": "Sudah keluar"}, headerA)
	if status != http.StatusOK {
		t.Fatalf("isi waktu keluar status=%d body=%v", status, body)
	}
	t1Updated := dataMap(t, body)
	if !parseResponseTime(t1Updated["waktu_keluar"]).Equal(time.Date(2025, 1, 15, 16, 50, 0, 0, time.UTC)) || t1Updated["catatan"] != "Sudah keluar" {
		t.Fatalf("hasil update waktu keluar tidak sesuai: %v", t1Updated)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+t1ID, map[string]any{"waktu_masuk": "2025-01-16T00:10:00+07:00"}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("ubah masuk melewati keluar status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+t1ID, map[string]any{"warga_id": nil, "catatan": "Catatan baru"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["warga_id"] != nil || dataMap(t, body)["warga_nama"] != "" || dataMap(t, body)["catatan"] != "Catatan baru" {
		t.Fatalf("hapus warga dituju status=%d body=%v", status, body)
	}
	invalidPatch := []struct {
		name    string
		payload map[string]any
	}{
		{"no hp invalid", map[string]any{"no_hp": "12ab"}},
		{"nama spasi", map[string]any{"nama": "   "}},
		{"warga asrama lain", map[string]any{"warga_id": u3}},
		{"waktu masuk invalid", map[string]any{"waktu_masuk": "xx"}},
	}
	for _, tc := range invalidPatch {
		status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+t1ID, tc.payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("patch invalid %s status=%d body=%v", tc.name, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+t1ID, map[string]any{"waktu_keluar": nil}, headerA)
	if status != http.StatusOK || dataMap(t, body)["waktu_keluar"] != nil {
		t.Fatalf("hapus waktu keluar status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+t1ID, map[string]any{"waktu_keluar": "2025-01-15T23:50:00+07:00"}, headerA)
	if status != http.StatusOK {
		t.Fatalf("isi ulang waktu keluar status=%d body=%v", status, body)
	}

	listTamu := func(query string, header map[string]string) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/tamu"+query, nil, header)
		if status != http.StatusOK {
			t.Fatalf("list tamu %q status=%d body=%v", query, status, body)
		}
		return dataMap(t, body)
	}
	allA := listTamu("", headerA)
	allAItems := allA["items"].([]any)
	if len(allAItems) != 4 || allA["meta"].(map[string]any)["total"].(float64) != 4 {
		t.Fatalf("list tamu A harus 4: %v", allA)
	}
	for _, raw := range allAItems {
		item := raw.(map[string]any)
		if item["asrama_id"] != asramaA {
			t.Fatalf("list tamu A bocor asrama lain: %v", item)
		}
	}
	if allAItems[0].(map[string]any)["id"] != t0["id"] {
		t.Fatalf("urutan default harus waktu masuk terbaru: %v", allAItems)
	}
	day16 := listTamu("?tanggal_dari=2025-01-16&tanggal_sampai=2025-01-16", headerA)
	if len(day16["items"].([]any)) != 2 {
		t.Fatalf("filter tanggal 16 WIB harus 2 (t2 & t3, bukan t1 UTC tanggal 16): %v", day16)
	}
	day15 := listTamu("?tanggal_dari=2025-01-15&tanggal_sampai=2025-01-15", headerA)
	if len(day15["items"].([]any)) != 1 || day15["items"].([]any)[0].(map[string]any)["id"] != t1ID {
		t.Fatalf("filter tanggal 15 WIB harus t1: %v", day15)
	}
	if search := listTamu("?q=tanjung", headerA); len(search["items"].([]any)) != 1 || search["items"].([]any)[0].(map[string]any)["id"] != t2ID {
		t.Fatalf("pencarian asal case-insensitive gagal: %v", search)
	}
	if search := listTamu("?q=08123456789", headerA); len(search["items"].([]any)) != 1 || search["items"].([]any)[0].(map[string]any)["id"] != t2ID {
		t.Fatalf("pencarian no HP gagal: %v", search)
	}
	if search := listTamu("?q=RAPAT", headerA); len(search["items"].([]any)) != 1 || search["items"].([]any)[0].(map[string]any)["id"] != t2ID {
		t.Fatalf("pencarian tujuan case-insensitive gagal: %v", search)
	}
	paged := listTamu("?per_page=2&page=2", headerA)
	if len(paged["items"].([]any)) != 2 || paged["meta"].(map[string]any)["total"].(float64) != 4 || paged["meta"].(map[string]any)["page"].(float64) != 2 {
		t.Fatalf("pagination tamu tidak sesuai: %v", paged)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tamu?tanggal_dari=2025-01-16&tanggal_sampai=2025-01-15", nil, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("rentang tanggal terbalik status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tamu?tanggal_dari=16-01-2025", nil, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("format tanggal invalid status=%d body=%v", status, body)
	}
	allSuper := listTamu("", nil)
	if len(allSuper["items"].([]any)) != 5 || allSuper["meta"].(map[string]any)["total"].(float64) != 5 {
		t.Fatalf("super semua asrama harus 5 tamu: %v", allSuper)
	}
	if detail := func(id string, header map[string]string) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/tamu/"+id, nil, header)
		if status != http.StatusOK {
			t.Fatalf("detail tamu status=%d body=%v", status, body)
		}
		return dataMap(t, body)
	}; detail(t1ID, headerA)["id"] != t1ID {
		t.Fatal("detail tamu A tidak sesuai")
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tamu/"+tBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("lihat tamu B via A status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+tBID, map[string]any{"catatan": "X"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("ubah tamu B via A status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tamu/11111111-1111-1111-1111-111111111111", nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("tamu tidak ada status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tamu/bukan-uuid", nil, headerA)
	if status != http.StatusBadRequest {
		t.Fatalf("id tamu invalid status=%d body=%v", status, body)
	}

	savedJar := env.client.Jar
	env.client.Jar = nil
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tamu", nil, headerA)
	env.client.Jar = savedJar
	if status != http.StatusUnauthorized {
		t.Fatalf("tanpa login status=%d body=%v", status, body)
	}
	login("tamu-warga1@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tamu", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tidak boleh lihat buku tamu status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/tamu", map[string]any{"nama": "X", "no_hp": "08123456789", "asal": "Batam", "tujuan": "X"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tidak boleh catat tamu status=%d body=%v", status, body)
	}

	login("tamu-pengelola-a@test.local", "rahasia12345")
	if listed := listTamu("", headerA); len(listed["items"].([]any)) != 4 {
		t.Fatalf("pengelola A harus lihat 4 tamu: %v", listed)
	}
	if opts := options(headerA)["items"].([]any); len(opts) != 2 {
		t.Fatalf("pengelola A opsi warga harus 2: %v", opts)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tamu/"+tBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A lihat tamu B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+tBID, map[string]any{"catatan": "X"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A ubah tamu B status=%d body=%v", status, body)
	}
	t4 := createTamu(headerA, map[string]any{
		"nama": "Tamu Pengelola", "no_hp": "081277777777", "asal": "Karimun", "tujuan": "Diskusi",
		"waktu_masuk": "2025-01-14T10:00:00+07:00",
	})
	t4ID := t4["id"].(string)
	if t4["pencatat_nama"] != "tamu-pengelola-a@test.local" {
		t.Fatalf("pencatat tamu pengelola tidak sesuai: %v", t4)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/tamu/"+t4ID, map[string]any{"catatan": "Selesai"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["catatan"] != "Selesai" {
		t.Fatalf("pengelola A update tamu status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/tamu", map[string]any{"nama": "X", "no_hp": "08123456789", "asal": "Batam", "tujuan": "X"}, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A buat tamu di asrama B status=%d body=%v", status, body)
	}
	login(testSuperAdminEmail, testSuperAdminPassword)
	if listed := listTamu("", headerA); len(listed["items"].([]any)) != 5 {
		t.Fatalf("super A harus lihat 5 tamu: %v", listed)
	}

	var createAudit, updateAudit int64
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "tamu.create").Count(&createAudit).Error; err != nil {
		t.Fatalf("hitung audit create: %v", err)
	}
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "tamu.update").Count(&updateAudit).Error; err != nil {
		t.Fatalf("hitung audit update: %v", err)
	}
	if createAudit != 6 || updateAudit != 5 {
		t.Fatalf("audit tamu create=%d update=%d", createAudit, updateAudit)
	}
	var logs []audit.Log
	if err := env.db.Where("entitas = ?", "tamu").Find(&logs).Error; err != nil {
		t.Fatalf("membaca audit tamu: %v", err)
	}
	for _, entry := range logs {
		raw, err := json.Marshal(entry.Detail)
		if err != nil {
			t.Fatalf("marshal detail audit: %v", err)
		}
		for _, forbidden := range []string{"08123456789", "812-3456-7890", "Menjenguk anak", "Rapat pengurus", "Catatan baru", "Selesai"} {
			if strings.Contains(string(raw), forbidden) {
				t.Fatalf("audit tamu memuat data pribadi %q: %s", forbidden, string(raw))
			}
		}
	}
}
