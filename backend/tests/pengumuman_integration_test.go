//go:build integration

package tests

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"

	"askep/backend/internal/audit"
)

func TestPengumumanIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	jars := map[string]http.CookieJar{}
	as := func(email, password string) {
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
	as(testSuperAdminEmail, testSuperAdminPassword)
	createAsrama := func(nama string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas", map[string]any{
			"nama": nama, "jenis": "putra", "alamat": "Batam", "wajib_status_pelajar": false,
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("buat asrama %s status=%d body=%v", nama, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	asramaA := createAsrama("Asrama Pengumuman A")
	asramaB := createAsrama("Asrama Pengumuman B")
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}
	createKamar := func(header map[string]string, kode string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": 5}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA := createKamar(headerA, "A1")
	kamarB := createKamar(headerB, "B1")
	register := func(email string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": email, "email": email, "password": "rahasia12345", "jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	wargaA := register("pengumuman-warga-a@test.local")
	wargaB := register("pengumuman-warga-b@test.local")
	checkIn := func(userID, kamarID string, header map[string]string) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+userID+"/check-in", map[string]any{"kamar_id": kamarID}, header)
		if status != http.StatusOK {
			t.Fatalf("check-in %s status=%d body=%v", userID, status, body)
		}
	}
	checkIn(wargaA, kamarA, headerA)
	checkIn(wargaB, kamarB, headerB)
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
	pengelolaA := register("pengumuman-pengelola-a@test.local")
	pengelolaB := register("pengumuman-pengelola-b@test.local")
	assignPengelola(asramaA, pengelolaA, headerA)
	assignPengelola(asramaB, pengelolaB, headerB)

	createPengumuman := func(header map[string]string, payload map[string]any) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/pengumuman", payload, header)
		if status != http.StatusCreated {
			t.Fatalf("buat pengumuman %v status=%d body=%v", payload["judul"], status, body)
		}
		return dataMap(t, body)
	}
	listPengumuman := func(query string, header map[string]string) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/pengumuman"+query, nil, header)
		if status != http.StatusOK {
			t.Fatalf("list pengumuman %q status=%d body=%v", query, status, body)
		}
		return dataMap(t, body)
	}
	itemIDs := func(data map[string]any) []string {
		t.Helper()
		ids := []string{}
		for _, raw := range data["items"].([]any) {
			ids = append(ids, raw.(map[string]any)["id"].(string))
		}
		return ids
	}
	hasID := func(ids []string, id string) bool {
		for _, value := range ids {
			if value == id {
				return true
			}
		}
		return false
	}

	draft1 := createPengumuman(headerA, map[string]any{"judul": "Kerja Bakti", "isi": "MARKER_ISI_AWAL"})
	draft1ID := draft1["id"].(string)
	if draft1["is_published"] != false || draft1["published_at"] != nil || draft1["asrama_nama"] != "Asrama Pengumuman A" || draft1["pembuat_nama"] != "Super Admin" {
		t.Fatalf("draft1 tidak sesuai: %v", draft1)
	}
	draft2 := createPengumuman(headerA, map[string]any{"judul": "Info Iuran", "isi": "MARKER_ISI_RAHASIA"})
	draft2ID := draft2["id"].(string)
	draftB := createPengumuman(headerB, map[string]any{"judul": "Pengumuman B", "isi": "MARKER_ISI_B"})
	draftBID := draftB["id"].(string)
	as("pengumuman-pengelola-a@test.local", "rahasia12345")
	draft3 := createPengumuman(headerA, map[string]any{"judul": "Libur", "isi": "MARKER_ISI_LIBUR"})
	draft3ID := draft3["id"].(string)
	if draft3["pembuat_nama"] != "pengumuman-pengelola-a@test.local" {
		t.Fatalf("pembuat draft3 tidak sesuai: %v", draft3)
	}

	invalidCreate := []map[string]any{
		{"isi": "Tanpa judul"},
		{"judul": "Tanpa isi"},
		{"judul": "   ", "isi": "Isi"},
		{"judul": "X", "isi": "   "},
		{"judul": strings.Repeat("a", 161), "isi": "Isi"},
	}
	for _, payload := range invalidCreate {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/pengumuman", payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("validasi create %v status=%d body=%v", payload, status, body)
		}
	}
	status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/pengumuman/"+draft1ID, map[string]any{"judul": "Kerja Bakti Update", "isi": "MARKER_ISI_BARU"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["judul"] != "Kerja Bakti Update" || dataMap(t, body)["isi"] != "MARKER_ISI_BARU" {
		t.Fatalf("update draft1 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengumuman/"+draft1ID, map[string]any{"judul": "   "}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("update judul spasi status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengumuman/"+draftBID, map[string]any{"judul": "Hack"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A ubah pengumuman B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengumuman/11111111-1111-1111-1111-111111111111", map[string]any{"judul": "X"}, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("update pengumuman tidak ada status=%d body=%v", status, body)
	}

	as("pengumuman-warga-a@test.local", "rahasia12345")
	if list := listPengumuman("", headerA); len(list["items"].([]any)) != 0 || list["meta"].(map[string]any)["total"].(float64) != 0 {
		t.Fatalf("warga A awal tidak boleh lihat draft: %v", list)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman/"+draft1ID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("warga lihat detail draft harus 404 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman", map[string]any{"judul": "X", "isi": "Y"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga buat pengumuman status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengumuman/"+draft1ID, map[string]any{"judul": "X"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga ubah pengumuman status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/pengumuman/"+draft1ID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga hapus pengumuman status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman/"+draft1ID+"/publish", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga publish pengumuman status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman", nil, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("warga tanpa X-Asrama-Id status=%d body=%v", status, body)
	}

	as("pengumuman-pengelola-a@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman/"+draft1ID+"/publish", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["is_published"] != true || dataMap(t, body)["published_at"] == nil {
		t.Fatalf("publish draft1 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman/"+draft1ID+"/publish", nil, headerA)
	if status != http.StatusConflict || errorCode(body) != "CONFLICT" {
		t.Fatalf("publish ganda status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman/"+draft2ID+"/unpublish", nil, headerA)
	if status != http.StatusConflict || errorCode(body) != "CONFLICT" {
		t.Fatalf("unpublish draft status=%d body=%v", status, body)
	}

	as("pengumuman-warga-a@test.local", "rahasia12345")
	if list := listPengumuman("", headerA); len(list["items"].([]any)) != 1 || list["items"].([]any)[0].(map[string]any)["id"] != draft1ID {
		t.Fatalf("warga A setelah publish draft1 harus lihat 1 terbit: %v", list)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman/"+draft1ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["judul"] != "Kerja Bakti Update" {
		t.Fatalf("warga baca detail terbit status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman/"+draft2ID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("warga baca draft2 harus 404 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman/"+draftBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga A baca pengumuman B status=%d body=%v", status, body)
	}

	as("pengumuman-pengelola-a@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman/"+draft1ID+"/unpublish", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["is_published"] != false || dataMap(t, body)["published_at"] != nil {
		t.Fatalf("unpublish draft1 status=%d body=%v", status, body)
	}
	as("pengumuman-warga-a@test.local", "rahasia12345")
	if list := listPengumuman("", headerA); len(list["items"].([]any)) != 0 {
		t.Fatalf("warga A setelah unpublish harus lihat 0: %v", list)
	}
	as("pengumuman-pengelola-a@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman/"+draft1ID+"/publish", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("publish ulang draft1 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman/"+draft2ID+"/publish", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("publish draft2 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman/"+draft3ID+"/publish", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("publish draft3 status=%d body=%v", status, body)
	}
	as("pengumuman-warga-a@test.local", "rahasia12345")
	if list := listPengumuman("", headerA); len(list["items"].([]any)) != 3 {
		t.Fatalf("warga A setelah 3 publish harus lihat 3: %v", list)
	}
	as("pengumuman-pengelola-a@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/pengumuman/"+draft3ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["deleted"] != true {
		t.Fatalf("hapus draft3 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman/"+draft3ID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("detail pengumuman terhapus status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/pengumuman/"+draftBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("hapus pengumuman B via A status=%d body=%v", status, body)
	}
	as("pengumuman-warga-a@test.local", "rahasia12345")
	finalWarga := listPengumuman("", headerA)
	wargaIDs := itemIDs(finalWarga)
	if len(wargaIDs) != 2 || !hasID(wargaIDs, draft1ID) || !hasID(wargaIDs, draft2ID) || hasID(wargaIDs, draftBID) {
		t.Fatalf("list warga A final harus 2 terbit A: %v", finalWarga)
	}
	for _, raw := range finalWarga["items"].([]any) {
		if raw.(map[string]any)["is_published"] != true {
			t.Fatalf("warga menerima non-terbit: %v", raw)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman/bukan-uuid", nil, headerA)
	if status != http.StatusBadRequest {
		t.Fatalf("id invalid status=%d body=%v", status, body)
	}

	as(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman/"+draftBID+"/publish", nil, headerB)
	if status != http.StatusOK {
		t.Fatalf("super publish pengumuman B status=%d body=%v", status, body)
	}
	as("pengumuman-warga-b@test.local", "rahasia12345")
	if list := listPengumuman("", headerB); len(list["items"].([]any)) != 1 || list["items"].([]any)[0].(map[string]any)["id"] != draftBID {
		t.Fatalf("warga B harus lihat 1 pengumuman B: %v", list)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman/"+draft1ID, nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("warga B baca pengumuman A status=%d body=%v", status, body)
	}

	as(testSuperAdminEmail, testSuperAdminPassword)
	draftSuper := createPengumuman(headerA, map[string]any{"judul": "Draft Super", "isi": "MARKER_ISI_DRAFT"})
	draftSuperID := draftSuper["id"].(string)
	allSuper := listPengumuman("", nil)
	if len(allSuper["items"].([]any)) != 4 || allSuper["meta"].(map[string]any)["total"].(float64) != 4 {
		t.Fatalf("super semua asrama harus lihat 4 pengumuman: %v", allSuper)
	}
	superIDs := itemIDs(allSuper)
	if !hasID(superIDs, draftSuperID) || !hasID(superIDs, draftBID) {
		t.Fatalf("super semua asrama tidak memuat draftSuper/pengumuman B: %v", superIDs)
	}
	// Pengumuman B sudah terbit di list super; draftSuper tetap draft.
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman/"+draftSuperID, nil, nil)
	if status != http.StatusOK || dataMap(t, body)["is_published"] != false {
		t.Fatalf("super detail draft tanpa header status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengumuman", map[string]any{"judul": "Tidak Boleh", "isi": "X"}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("super tanpa header tidak boleh menulis status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengumuman/"+draftSuperID, map[string]any{"judul": "X"}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("super tanpa header tidak boleh update status=%d body=%v", status, body)
	}
	paged := listPengumuman("?per_page=2&page=2", nil)
	if len(paged["items"].([]any)) != 2 || paged["meta"].(map[string]any)["page"].(float64) != 2 || paged["meta"].(map[string]any)["total"].(float64) != 4 {
		t.Fatalf("pagination pengumuman tidak sesuai: %v", paged)
	}
	if listA := listPengumuman("", headerA); len(listA["items"].([]any)) != 3 {
		t.Fatalf("super A harus lihat 3 pengumuman A: %v", listA)
	}

	as("pengumuman-warga-a@test.local", "rahasia12345")
	if list := listPengumuman("", headerA); len(list["items"].([]any)) != 2 {
		t.Fatalf("draft super tidak boleh terlihat warga A: %v", list)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman/"+draftSuperID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("warga baca draftSuper harus 404 status=%d body=%v", status, body)
	}

	savedJar := env.client.Jar
	env.client.Jar = nil
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengumuman", nil, headerA)
	env.client.Jar = savedJar
	if status != http.StatusUnauthorized {
		t.Fatalf("tanpa login status=%d body=%v", status, body)
	}

	expectedAudit := map[string]int64{
		"pengumuman.create":    5,
		"pengumuman.update":    1,
		"pengumuman.publish":   5,
		"pengumuman.unpublish": 1,
		"pengumuman.delete":    1,
	}
	for aksi, expected := range expectedAudit {
		var count int64
		if err := env.db.Model(&audit.Log{}).Where("aksi = ?", aksi).Count(&count).Error; err != nil {
			t.Fatalf("hitung audit %s: %v", aksi, err)
		}
		if count != expected {
			t.Fatalf("audit %s=%d, harus %d", aksi, count, expected)
		}
	}
	var logs []audit.Log
	if err := env.db.Where("entitas = ?", "pengumuman").Find(&logs).Error; err != nil {
		t.Fatalf("membaca audit pengumuman: %v", err)
	}
	for _, entry := range logs {
		raw, err := json.Marshal(entry.Detail)
		if err != nil {
			t.Fatalf("marshal detail audit: %v", err)
		}
		for _, marker := range []string{"MARKER_ISI_AWAL", "MARKER_ISI_RAHASIA", "MARKER_ISI_BARU", "MARKER_ISI_LIBUR", "MARKER_ISI_DRAFT"} {
			if strings.Contains(string(raw), marker) {
				t.Fatalf("audit pengumuman memuat isi %q: %s", marker, string(raw))
			}
		}
	}
}
