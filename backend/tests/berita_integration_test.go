//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/berita"
	"askep/backend/internal/modules/rbac"
	"github.com/google/uuid"
)

func beritaHasField(body map[string]any, field string) bool {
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

func beritaItems(t *testing.T, body map[string]any) []map[string]any {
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

func TestBeritaIntegration(t *testing.T) {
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
	asramaA := createAsrama("Asrama Berita A")
	asramaB := createAsrama("Asrama Berita B")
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
	pengelolaAID := register("pengelola-berita-a@test.local", "Pengelola Berita A")
	pengelolaBID := register("pengelola-berita-b@test.local", "Pengelola Berita B")
	wargaAID := register("warga-berita-a@test.local", "Warga Berita A")
	wargaBID := register("warga-berita-b@test.local", "Warga Berita B")
	pengelolaAEmail := "pengelola-berita-a@test.local"
	pengelolaBEmail := "pengelola-berita-b@test.local"
	wargaAEmail := "warga-berita-a@test.local"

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
			t.Fatalf("assign role berita: %v", err)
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
	var menuBerita rbac.Menu
	if err := env.db.Where("kode = ?", "berita").First(&menuBerita).Error; err != nil {
		t.Fatalf("membaca menu berita: %v", err)
	}
	var defaultWargaGrant int64
	if err := env.db.Model(&rbac.RoleMenu{}).Where("role_id = ? AND menu_id = ?", wargaRole.ID, menuBerita.ID).Count(&defaultWargaGrant).Error; err != nil {
		t.Fatalf("menghitung grant warga berita: %v", err)
	}
	if defaultWargaGrant != 0 {
		t.Fatalf("warga default tidak boleh punya akses menu berita: %d", defaultWargaGrant)
	}

	use(pengelolaAEmail, "rahasia12345")
	createBerita := func(header map[string]string, payload map[string]any) (int, map[string]any) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/berita", payload, header)
		return status, body
	}
	mustCreateBerita := func(header map[string]string, payload map[string]any) map[string]any {
		t.Helper()
		status, body := createBerita(header, payload)
		if status != http.StatusCreated {
			t.Fatalf("buat berita %v status=%d body=%v", payload["judul"], status, body)
		}
		return dataMap(t, body)
	}
	countBerita := func() int64 {
		var total int64
		if err := env.db.Model(&berita.Berita{}).Count(&total).Error; err != nil {
			t.Fatalf("menghitung berita: %v", err)
		}
		return total
	}

	a1 := mustCreateBerita(headerA, map[string]any{
		"judul": "  Kegiatan Bakti Sosial!  ", "ringkasan": "  Ringkasan pertama  ",
		"isi": "  Isi berita pertama <script>alert(1)</script>  ", "kategori": "  Kegiatan  ",
	})
	a1ID := a1["id"].(string)
	a1UUID := uuidMust(t, a1ID)
	if a1["asrama_id"] != asramaA || a1["asrama_nama"] != "Asrama Berita A" || a1["asrama_jenis"] != "putra" ||
		a1["judul"] != "Kegiatan Bakti Sosial!" || a1["slug"] != "kegiatan-bakti-sosial" ||
		a1["ringkasan"] != "Ringkasan pertama" || a1["isi"] != "Isi berita pertama <script>alert(1)</script>" ||
		a1["kategori"] != "Kegiatan" || a1["is_published"] != false || a1["published_at"] != nil ||
		a1["cover_url"] != nil || a1["created_by"] != pengelolaAID {
		t.Fatalf("berita A1 tidak sesuai: %v", a1)
	}
	for _, forbidden := range []string{"cover_path", "pembuat_nama", "email", "no_hp"} {
		if _, exists := a1[forbidden]; exists {
			t.Fatalf("respons internal tidak boleh memuat %s: %v", forbidden, a1)
		}
	}
	if countBerita() != 1 {
		t.Fatalf("jumlah berita setelah create A1 = %d", countBerita())
	}

	a2 := mustCreateBerita(headerA, map[string]any{
		"judul": "Kegiatan Bakti Sosial!", "isi": "Isi kedua", "kategori": "Prestasi",
	})
	a2ID := a2["id"].(string)
	if a2["slug"] != "kegiatan-bakti-sosial-2" {
		t.Fatalf("slug duplikat A2 tidak sesuai: %v", a2["slug"])
	}

	use(pengelolaBEmail, "rahasia12345")
	b1 := mustCreateBerita(headerB, map[string]any{
		"judul": "Kegiatan Bakti Sosial!", "isi": "Isi berita B", "kategori": "Kegiatan",
	})
	b1ID := b1["id"].(string)
	if b1["slug"] != "kegiatan-bakti-sosial-3" || b1["asrama_id"] != asramaB || b1["asrama_nama"] != "Asrama Berita B" {
		t.Fatalf("slug global/asrama B1 tidak sesuai: %v", b1)
	}

	use(pengelolaAEmail, "rahasia12345")
	beforeInvalid := countBerita()
	invalidPayloads := []struct {
		payload map[string]any
		field   string
	}{
		{map[string]any{"judul": "   ", "isi": "isi valid"}, "judul"},
		{map[string]any{"judul": strings.Repeat("j", 181), "isi": "isi valid"}, "judul"},
		{map[string]any{"judul": "Tanpa Isi"}, "isi"},
		{map[string]any{"judul": "Isi Spasi", "isi": "   "}, "isi"},
		{map[string]any{"judul": "Ringkasan Panjang", "isi": "isi valid", "ringkasan": strings.Repeat("r", 301)}, "ringkasan"},
		{map[string]any{"judul": "Kategori Panjang", "isi": "isi valid", "kategori": strings.Repeat("k", 61)}, "kategori"},
	}
	for _, tc := range invalidPayloads {
		status, body := createBerita(headerA, tc.payload)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" || !beritaHasField(body, tc.field) {
			t.Fatalf("validasi create %v status=%d body=%v", tc.payload, status, body)
		}
	}
	if countBerita() != beforeInvalid {
		t.Fatalf("create invalid menambah baris: %d -> %d", beforeInvalid, countBerita())
	}

	status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/berita/"+a2ID, map[string]any{
		"ringkasan": "  Ringkasan baru  ", "kategori": "  Prestasi  ",
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("update A2 status=%d body=%v", status, body)
	}
	updatedA2 := dataMap(t, body)
	if updatedA2["ringkasan"] != "Ringkasan baru" || updatedA2["kategori"] != "Prestasi" || updatedA2["slug"] != "kegiatan-bakti-sosial-2" {
		t.Fatalf("hasil update A2 tidak sesuai: %v", updatedA2)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/berita/"+a2ID, map[string]any{"slug": "  Berita Khusus! "}, headerA)
	if status != http.StatusOK || dataMap(t, body)["slug"] != "berita-khusus" {
		t.Fatalf("ubah slug A2 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/berita/"+a2ID, map[string]any{"slug": "kegiatan-bakti-sosial"}, headerA)
	if status != http.StatusConflict || errorCode(body) != "CONFLICT" {
		t.Fatalf("slug duplikat harus 409 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/berita/"+a2ID, map[string]any{"slug": "!!!"}, headerA)
	if status != http.StatusUnprocessableEntity || !beritaHasField(body, "slug") {
		t.Fatalf("slug invalid harus 422 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, "/api/v1/berita/"+a2ID, map[string]any{
		"judul": "Judul Diperbarui", "isi": "Isi diperbarui",
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("PUT A2 status=%d body=%v", status, body)
	}
	putA2 := dataMap(t, body)
	if putA2["judul"] != "Judul Diperbarui" || putA2["isi"] != "Isi diperbarui" || putA2["slug"] != "berita-khusus" {
		t.Fatalf("hasil PUT A2 tidak sesuai: %v", putA2)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/berita/"+a2ID, map[string]any{"ringkasan": nil}, headerA)
	if status != http.StatusOK || dataMap(t, body)["ringkasan"] != nil {
		t.Fatalf("clear ringkasan A2 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/berita/"+a2ID, map[string]any{}, headerA)
	if status != http.StatusOK || dataMap(t, body)["slug"] != "berita-khusus" {
		t.Fatalf("no-op PATCH A2 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/berita/"+a2ID, map[string]any{"isi": "   "}, headerA)
	if status != http.StatusUnprocessableEntity || !beritaHasField(body, "isi") {
		t.Fatalf("update isi spasi harus 422 status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/berita/"+b1ID, map[string]any{"judul": "Hack B"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A ubah berita B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita/"+b1ID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A detail berita B status=%d body=%v", status, body)
	}
	status, body = createBerita(headerB, map[string]any{"judul": "Salah Asrama", "isi": "Isi"})
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A buat berita di B status=%d body=%v", status, body)
	}

	png := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, []byte("cover-berita")...)
	coverPath := "/api/v1/berita/" + a1ID + "/cover"
	status, body = env.doMultipart(t, http.MethodPost, coverPath, nil, map[string]multipartFile{"file": {"cover.txt", []byte("bukan gambar")}}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("upload cover bukan gambar status=%d body=%v", status, body)
	}
	status, body = env.doMultipart(t, http.MethodPost, coverPath, nil, map[string]multipartFile{"file": {"cover.pdf", []byte("%PDF-1.4\n1 0 obj\n")}}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("upload cover PDF harus ditolak status=%d body=%v", status, body)
	}
	tooBig := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 5*1024*1024)...)
	status, body = env.doMultipart(t, http.MethodPost, coverPath, nil, map[string]multipartFile{"file": {"besar.png", tooBig}}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("upload cover >5MB status=%d body=%v", status, body)
	}
	status, body = env.doMultipart(t, http.MethodPost, coverPath, nil, map[string]multipartFile{"file": {"../../cover.png", png}}, headerA)
	if status != http.StatusOK || dataMap(t, body)["cover_url"] != coverPath {
		t.Fatalf("upload cover A1 status=%d body=%v", status, body)
	}
	status, coverBytes, coverResp := env.doRaw(t, http.MethodGet, coverPath, nil, headerA)
	if status != http.StatusOK || !bytes.Equal(coverBytes, png) || coverResp.Header.Get("Content-Type") != "image/png" || coverResp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("unduh cover internal status=%d type=%s body=%q", status, coverResp.Header.Get("Content-Type"), coverBytes)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, coverPath, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["cover_url"] != nil {
		t.Fatalf("hapus cover A1 status=%d body=%v", status, body)
	}
	status, _, _ = env.doRaw(t, http.MethodGet, coverPath, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("cover A1 terhapus harus 404: %d", status)
	}
	status, body = env.doMultipart(t, http.MethodPost, coverPath, nil, map[string]multipartFile{"file": {"cover.png", png}}, headerA)
	if status != http.StatusOK {
		t.Fatalf("upload ulang cover A1 status=%d body=%v", status, body)
	}

	publicGet := func(path string) (int, map[string]any) {
		t.Helper()
		request, err := http.NewRequest(http.MethodGet, env.server.URL+path, nil)
		if err != nil {
			t.Fatalf("buat request publik: %v", err)
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatalf("request publik: %v", err)
		}
		defer func() { _ = response.Body.Close() }()
		raw, _ := io.ReadAll(response.Body)
		var decoded map[string]any
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &decoded)
		}
		return response.StatusCode, decoded
	}
	publicCover := func(slug string) (int, []byte, *http.Response) {
		t.Helper()
		request, err := http.NewRequest(http.MethodGet, env.server.URL+"/api/v1/public/berita/"+slug+"/cover", nil)
		if err != nil {
			t.Fatalf("buat request cover publik: %v", err)
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatalf("request cover publik: %v", err)
		}
		defer func() { _ = response.Body.Close() }()
		raw, _ := io.ReadAll(response.Body)
		return response.StatusCode, raw, response
	}

	status, publicBody := publicGet("/api/v1/public/berita")
	if status != http.StatusOK || len(beritaItems(t, publicBody)) != 0 {
		t.Fatalf("publik awal harus kosong status=%d body=%v", status, publicBody)
	}
	if status, _ := publicGet("/api/v1/public/berita/kegiatan-bakti-sosial"); status != http.StatusNotFound {
		t.Fatalf("detail draft publik harus 404: %d", status)
	}
	if status, _, _ := publicCover("kegiatan-bakti-sosial"); status != http.StatusNotFound {
		t.Fatalf("cover draft publik harus 404: %d", status)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/berita/"+a1ID+"/publish", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("publish A1 status=%d body=%v", status, body)
	}
	publishedA1 := dataMap(t, body)
	if publishedA1["is_published"] != true || publishedA1["published_at"] == nil {
		t.Fatalf("publish A1 tidak mengisi published_at: %v", publishedA1)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/berita/"+a1ID+"/publish", nil, headerA)
	if status != http.StatusConflict {
		t.Fatalf("publish ganda harus 409 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/berita/"+a1ID+"/unpublish", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("unpublish A1 status=%d body=%v", status, body)
	}
	unpublishedA1 := dataMap(t, body)
	if unpublishedA1["is_published"] != false || unpublishedA1["published_at"] != nil {
		t.Fatalf("unpublish A1 tidak membersihkan published_at: %v", unpublishedA1)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/berita/"+a1ID+"/unpublish", nil, headerA)
	if status != http.StatusConflict {
		t.Fatalf("unpublish draft harus 409 status=%d body=%v", status, body)
	}
	if status, _ := publicGet("/api/v1/public/berita/kegiatan-bakti-sosial"); status != http.StatusNotFound {
		t.Fatalf("berita unpublish harus 404 di publik: %d", status)
	}
	if status, _, _ := publicCover("kegiatan-bakti-sosial"); status != http.StatusNotFound {
		t.Fatalf("cover berita unpublish harus 404: %d", status)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/berita/"+a1ID+"/publish", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("publish ulang A1 status=%d body=%v", status, body)
	}
	time.Sleep(15 * time.Millisecond)
	use(pengelolaBEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/berita/"+b1ID+"/publish", nil, headerB)
	if status != http.StatusOK {
		t.Fatalf("publish B1 status=%d body=%v", status, body)
	}
	time.Sleep(15 * time.Millisecond)
	use(pengelolaAEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/berita/"+a2ID+"/publish", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("publish A2 status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("list internal A status=%d body=%v", status, body)
	}
	itemsA := beritaItems(t, body)
	if len(itemsA) != 2 {
		t.Fatalf("pengelola A harus melihat 2 berita A: %v", itemsA)
	}
	for _, item := range itemsA {
		if item["asrama_id"] != asramaA {
			t.Fatalf("pengelola A menerima berita asrama lain: %v", item)
		}
	}
	pagedInternal := dataMap(t, env.doJSONOK(t, http.MethodGet, "/api/v1/berita?per_page=1&page=2", nil, headerA))
	if len(pagedInternal["items"].([]any)) != 1 || pagedInternal["meta"].(map[string]any)["total"].(float64) != 2 {
		t.Fatalf("pagination internal tidak sesuai: %v", pagedInternal)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita?kategori=prestasi&q=diperbarui", nil, headerA)
	if status != http.StatusOK || len(beritaItems(t, body)) != 1 || beritaItems(t, body)[0]["id"] != a2ID {
		t.Fatalf("filter internal kategori/q tidak sesuai status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita?status=draft", nil, headerA)
	if status != http.StatusOK || len(beritaItems(t, body)) != 0 {
		t.Fatalf("filter draft internal harus 0 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita?status=arsip", nil, headerA)
	if status != http.StatusUnprocessableEntity || !beritaHasField(body, "status") {
		t.Fatalf("status filter invalid harus 422 status=%d body=%v", status, body)
	}

	status, publicBody = publicGet("/api/v1/public/berita/opsi-filter")
	if status != http.StatusOK {
		t.Fatalf("opsi filter publik status=%d body=%v", status, publicBody)
	}
	filterOptions := dataMap(t, publicBody)
	kategoriOptions, _ := filterOptions["kategori"].([]any)
	if len(kategoriOptions) != 2 || kategoriOptions[0] != "Kegiatan" || kategoriOptions[1] != "Prestasi" {
		t.Fatalf("opsi kategori publik tidak sesuai: %v", filterOptions["kategori"])
	}
	asramaOptions, _ := filterOptions["asrama"].([]any)
	if len(asramaOptions) != 2 {
		t.Fatalf("opsi asrama publik harus 2: %v", filterOptions["asrama"])
	}
	optionNames := map[string]string{}
	for _, raw := range asramaOptions {
		item, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("opsi asrama bukan objek: %v", raw)
		}
		for _, key := range []string{"id", "nama", "jenis"} {
			if _, exists := item[key]; !exists {
				t.Fatalf("opsi asrama tidak memuat %s: %v", key, item)
			}
		}
		for _, forbidden := range []string{"alamat", "dokumen_wajib", "created_at", "updated_at"} {
			if _, exists := item[forbidden]; exists {
				t.Fatalf("opsi asrama tidak boleh memuat %s: %v", forbidden, item)
			}
		}
		optionNames[item["id"].(string)] = item["nama"].(string)
	}
	if optionNames[asramaA] != "Asrama Berita A" || optionNames[asramaB] != "Asrama Berita B" {
		t.Fatalf("opsi asrama publik tidak sesuai: %v", optionNames)
	}

	status, publicBody = publicGet("/api/v1/public/berita")
	if status != http.StatusOK {
		t.Fatalf("public list status=%d body=%v", status, publicBody)
	}
	publicData := dataMap(t, publicBody)
	publicItems := beritaItems(t, publicBody)
	if len(publicItems) != 3 || publicData["meta"].(map[string]any)["total"].(float64) != 3 {
		t.Fatalf("public list harus 3 berita terbit: %v", publicBody)
	}
	expectedSlugs := []string{"berita-khusus", "kegiatan-bakti-sosial-3", "kegiatan-bakti-sosial"}
	for i := range expectedSlugs {
		if publicItems[i]["slug"] != expectedSlugs[i] {
			t.Fatalf("urutan public list = %v, want %v", publicItems[i]["slug"], expectedSlugs)
		}
		for _, key := range []string{"id", "judul", "slug", "ringkasan", "isi", "kategori", "asrama_nama", "asrama_jenis", "published_at", "cover_url"} {
			if _, exists := publicItems[i][key]; !exists {
				t.Fatalf("item publik tidak memuat %s: %v", key, publicItems[i])
			}
		}
		for _, forbidden := range []string{"created_by", "created_at", "updated_at", "cover_path", "asrama_id", "email", "no_hp", "pembuat_nama"} {
			if _, exists := publicItems[i][forbidden]; exists {
				t.Fatalf("item publik tidak boleh memuat %s: %v", forbidden, publicItems[i])
			}
		}
	}
	if publicItems[0]["asrama_nama"] != "Asrama Berita A" || publicItems[0]["cover_url"] != nil ||
		publicItems[1]["asrama_nama"] != "Asrama Berita B" || publicItems[1]["asrama_jenis"] != "putra" ||
		publicItems[2]["asrama_nama"] != "Asrama Berita A" || publicItems[2]["cover_url"] != "/api/v1/public/berita/kegiatan-bakti-sosial/cover" ||
		publicItems[2]["isi"] != "Isi berita pertama <script>alert(1)</script>" {
		t.Fatalf("label/cover/isi publik tidak sesuai: %v", publicItems)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita/"+a1ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["slug"] != "kegiatan-bakti-sosial" {
		t.Fatalf("detail internal A1 setelah publish status=%d body=%v", status, body)
	}
	status, publicBody = publicGet("/api/v1/public/berita?kategori=Prestasi")
	if status != http.StatusOK || len(beritaItems(t, publicBody)) != 1 || beritaItems(t, publicBody)[0]["slug"] != "berita-khusus" {
		t.Fatalf("filter kategori publik tidak sesuai status=%d body=%v", status, publicBody)
	}
	status, publicBody = publicGet("/api/v1/public/berita?asrama_id=" + asramaB)
	if status != http.StatusOK || len(beritaItems(t, publicBody)) != 1 || beritaItems(t, publicBody)[0]["slug"] != "kegiatan-bakti-sosial-3" {
		t.Fatalf("filter asrama publik tidak sesuai status=%d body=%v", status, publicBody)
	}
	status, publicBody = publicGet("/api/v1/public/berita?asrama=" + asramaB + "&kategori=kegiatan")
	if status != http.StatusOK || len(beritaItems(t, publicBody)) != 1 || beritaItems(t, publicBody)[0]["slug"] != "kegiatan-bakti-sosial-3" {
		t.Fatalf("filter gabungan publik tidak sesuai status=%d body=%v", status, publicBody)
	}
	status, publicBody = publicGet("/api/v1/public/berita?page=2&per_page=2")
	if status != http.StatusOK || len(beritaItems(t, publicBody)) != 1 || beritaItems(t, publicBody)[0]["slug"] != "kegiatan-bakti-sosial" ||
		publicBody["data"].(map[string]any)["meta"].(map[string]any)["per_page"].(float64) != 2 {
		t.Fatalf("pagination publik tidak sesuai status=%d body=%v", status, publicBody)
	}
	status, publicBody = publicGet("/api/v1/public/berita?kategori=tidak-ada")
	if status != http.StatusOK || len(beritaItems(t, publicBody)) != 0 || publicBody["data"].(map[string]any)["meta"].(map[string]any)["total"].(float64) != 0 {
		t.Fatalf("filter kosong publik tidak sesuai: %v", publicBody)
	}
	status, publicBody = publicGet("/api/v1/public/berita?asrama_id=bukan-uuid")
	if status != http.StatusUnprocessableEntity || !beritaHasField(publicBody, "asrama_id") {
		t.Fatalf("asrama_id invalid publik harus 422 status=%d body=%v", status, publicBody)
	}

	status, publicBody = publicGet("/api/v1/public/berita/kegiatan-bakti-sosial")
	if status != http.StatusOK {
		t.Fatalf("detail publik A1 status=%d body=%v", status, publicBody)
	}
	publicDetail := dataMap(t, publicBody)
	if publicDetail["judul"] != "Kegiatan Bakti Sosial!" || publicDetail["cover_url"] != "/api/v1/public/berita/kegiatan-bakti-sosial/cover" ||
		publicDetail["asrama_nama"] != "Asrama Berita A" || publicDetail["kategori"] != "Kegiatan" || publicDetail["published_at"] == nil {
		t.Fatalf("detail publik A1 tidak sesuai: %v", publicDetail)
	}
	for _, forbidden := range []string{"created_by", "created_at", "updated_at", "cover_path", "asrama_id", "email", "no_hp", "pembuat_nama"} {
		if _, exists := publicDetail[forbidden]; exists {
			t.Fatalf("detail publik tidak boleh memuat %s: %v", forbidden, publicDetail)
		}
	}
	status, coverBytes, coverResp = publicCover("kegiatan-bakti-sosial")
	if status != http.StatusOK || !bytes.Equal(coverBytes, png) || coverResp.Header.Get("Content-Type") != "image/png" || coverResp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("cover publik A1 status=%d type=%s body=%q", status, coverResp.Header.Get("Content-Type"), coverBytes)
	}
	for _, slug := range []string{"kegiatan-bakti-sosial-3", "tidak-ada"} {
		if status, _, _ := publicCover(slug); status != http.StatusNotFound {
			t.Fatalf("cover publik %s harus 404: %d", slug, status)
		}
	}
	if status, _ := publicGet("/api/v1/public/berita/tidak-ada"); status != http.StatusNotFound {
		t.Fatalf("detail publik tidak ada harus 404: %d", status)
	}
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/public/berita"},
		{http.MethodPatch, "/api/v1/public/berita/kegiatan-bakti-sosial"},
		{http.MethodDelete, "/api/v1/public/berita/kegiatan-bakti-sosial"},
		{http.MethodPost, "/api/v1/public/berita/kegiatan-bakti-sosial/publish"},
	} {
		request, _ := http.NewRequest(tc.method, env.server.URL+tc.path, nil)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatalf("request mutasi publik: %v", err)
		}
		_ = response.Body.Close()
		if response.StatusCode < 400 {
			t.Fatalf("mutasi publik %s %s tidak boleh tersedia: status=%d", tc.method, tc.path, response.StatusCode)
		}
	}

	use(wargaAEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/menus", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("me menus warga status=%d body=%v", status, body)
	}
	menusRaw, _ := json.Marshal(body)
	if strings.Contains(string(menusRaw), "/kelola/berita") {
		t.Fatalf("warga default tidak boleh melihat menu internal berita: %s", menusRaw)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tanpa izin list berita internal harus 403 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/berita", map[string]any{"judul": "Hack", "isi": "Hack"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tanpa izin buat berita harus 403 status=%d body=%v", status, body)
	}

	use(pengelolaAEmail, "rahasia12345")
	draft := mustCreateBerita(headerA, map[string]any{"judul": "Draft Rahasia", "isi": "Isi draft", "kategori": "Internal"})
	draftID := draft["id"].(string)
	draftUUID := uuidMust(t, draftID)
	if draft["slug"] != "draft-rahasia" {
		t.Fatalf("slug draft tidak sesuai: %v", draft)
	}
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/berita/"+draftID+"/cover", nil, map[string]multipartFile{"file": {"cover.png", png}}, headerA)
	if status != http.StatusOK {
		t.Fatalf("upload cover draft status=%d body=%v", status, body)
	}
	if status, _ := publicGet("/api/v1/public/berita/draft-rahasia"); status != http.StatusNotFound {
		t.Fatalf("detail draft harus 404: %d", status)
	}
	if status, _, _ := publicCover("draft-rahasia"); status != http.StatusNotFound {
		t.Fatalf("cover draft harus 404: %d", status)
	}
	var draftRow berita.Berita
	if err := env.db.Where("id = ?", draftUUID).First(&draftRow).Error; err != nil || draftRow.CoverPath == nil {
		t.Fatalf("membaca cover_path draft: err=%v path=%v", err, draftRow.CoverPath)
	}
	draftCoverAbs := filepath.Join(env.cfg.UploadDir, filepath.FromSlash(*draftRow.CoverPath))
	if _, err := os.Stat(draftCoverAbs); err != nil {
		t.Fatalf("file cover draft tidak tersimpan: %v", err)
	}

	grant := rbac.RoleMenu{RoleID: wargaRole.ID, MenuID: menuBerita.ID, CanView: true}
	if err := env.db.Create(&grant).Error; err != nil {
		t.Fatalf("memberi can_view berita ke warga: %v", err)
	}
	use(wargaAEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/menus", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("me menus warga berizin status=%d body=%v", status, body)
	}
	menusRaw, _ = json.Marshal(body)
	if !strings.Contains(string(menusRaw), "/kelola/berita") {
		t.Fatalf("warga berizin should melihat menu internal berita: %s", menusRaw)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("warga can_view list berita status=%d body=%v", status, body)
	}
	wargaItems := beritaItems(t, body)
	if len(wargaItems) != 2 {
		t.Fatalf("warga can_view hanya boleh melihat 2 berita terbit A: %v", wargaItems)
	}
	for _, item := range wargaItems {
		if item["is_published"] != true || item["asrama_id"] != asramaA {
			t.Fatalf("list warga memuat draft/asrama lain: %v", item)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita/"+draftID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("warga can_view detail draft harus 404 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita/"+a1ID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("warga can_view detail terbit status=%d body=%v", status, body)
	}
	status, _, _ = env.doRaw(t, http.MethodGet, "/api/v1/berita/"+a1ID+"/cover", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("warga can_view cover terbit status=%d", status)
	}
	status, _, _ = env.doRaw(t, http.MethodGet, "/api/v1/berita/"+draftID+"/cover", nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("warga can_view cover draft harus 404 status=%d", status)
	}
	for _, tc := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodPatch, "/api/v1/berita/" + a1ID, map[string]any{"judul": "Hack"}},
		{http.MethodDelete, "/api/v1/berita/" + a1ID, nil},
		{http.MethodPost, "/api/v1/berita/" + a1ID + "/publish", nil},
		{http.MethodPost, "/api/v1/berita/" + a1ID + "/cover", nil},
	} {
		status, body, _ = env.doJSON(t, tc.method, tc.path, tc.body, headerA)
		if status != http.StatusForbidden {
			t.Fatalf("warga can_view %s %s harus 403 status=%d body=%v", tc.method, tc.path, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita/"+b1ID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga A detail berita B harus 403 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita", nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("warga A list dengan konteks B harus 403 status=%d body=%v", status, body)
	}

	use(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super list semua berita status=%d body=%v", status, body)
	}
	superItems := beritaItems(t, body)
	if len(superItems) != 4 || dataMap(t, body)["meta"].(map[string]any)["total"].(float64) != 4 {
		t.Fatalf("super tanpa header harus melihat 4 berita semua asrama: %v", body)
	}
	status, _, _ = env.doRaw(t, http.MethodGet, "/api/v1/berita/"+draftID+"/cover", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super tanpa header cover draft status=%d", status)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/berita", map[string]any{"judul": "Super Tanpa Asrama", "isi": "Isi"}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("super tulis tanpa asrama harus 400 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita/"+a1ID, nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("super detail A dengan konteks B harus 403 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/berita/"+a1ID, map[string]any{"judul": "Hack"}, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("super ubah A dengan konteks B harus 403 status=%d body=%v", status, body)
	}
	superA := mustCreateBerita(headerA, map[string]any{"judul": "Berita Super A", "isi": "Isi super A"})
	if superA["asrama_id"] != asramaA || superA["created_by"] != superUUID.String() || superA["slug"] != "berita-super-a" {
		t.Fatalf("berita super A tidak sesuai: %v", superA)
	}
	superB := mustCreateBerita(headerB, map[string]any{"judul": "Berita Super B", "isi": "Isi super B"})
	superBID := superB["id"].(string)
	if superB["asrama_id"] != asramaB || superB["created_by"] != superUUID.String() {
		t.Fatalf("berita super B tidak sesuai: %v", superB)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita/"+draftID, nil, nil)
	if status != http.StatusOK || dataMap(t, body)["slug"] != "draft-rahasia" {
		t.Fatalf("super detail draft status=%d body=%v", status, body)
	}

	use(pengelolaAEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/berita/"+draftID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["deleted"] != true || dataMap(t, body)["id"] != draftID {
		t.Fatalf("hapus draft bercover status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/berita/"+draftID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("berita terhapus harus 404 status=%d body=%v", status, body)
	}
	status, _, _ = env.doRaw(t, http.MethodGet, "/api/v1/berita/"+draftID+"/cover", nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("cover berita terhapus harus 404 status=%d", status)
	}
	if _, err := os.Stat(draftCoverAbs); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("file cover berita terhapus masih ada: %v", err)
	}
	status, _ = publicGet("/api/v1/public/berita/draft-rahasia")
	if status != http.StatusNotFound {
		t.Fatalf("berita terhapus di publik harus 404 status=%d", status)
	}

	var logs []audit.Log
	if err := env.db.Where("entitas = ?", "berita").Order("created_at ASC").Find(&logs).Error; err != nil {
		t.Fatalf("membaca audit berita: %v", err)
	}
	actionCounts := map[string]int{}
	createTargets := map[uuid.UUID]audit.Log{}
	foundCoverUpdate := false
	foundPublishFalse := false
	for i := range logs {
		actionCounts[logs[i].Aksi]++
		if logs[i].Aksi == "berita.create" {
			createTargets[*logs[i].EntitasID] = logs[i]
		}
		if logs[i].Aksi == "berita.update" && logs[i].Detail["cover_changed"] == true {
			foundCoverUpdate = true
			fields, _ := logs[i].Detail["fields"].([]any)
			hasCoverField := false
			for _, raw := range fields {
				if raw == "cover" {
					hasCoverField = true
				}
			}
			if !hasCoverField {
				t.Fatalf("audit cover tidak memuat fields cover: %v", logs[i].Detail)
			}
		}
		if logs[i].Aksi == "berita.unpublish" && logs[i].Detail["is_published"] == false {
			foundPublishFalse = true
		}
		for _, forbidden := range []string{"isi", "ringkasan", "email", "no_hp", "cover_path", "password"} {
			if _, exists := logs[i].Detail[forbidden]; exists {
				t.Fatalf("audit berita tidak boleh memuat %s: %v", forbidden, logs[i].Detail)
			}
		}
	}
	if actionCounts["berita.create"] != 6 || actionCounts["berita.publish"] != 4 || actionCounts["berita.unpublish"] != 1 || actionCounts["berita.delete"] != 1 || actionCounts["berita.update"] != 8 {
		t.Fatalf("jumlah audit berita tidak sesuai: %v", actionCounts)
	}
	if !foundCoverUpdate {
		t.Fatal("audit perubahan cover tidak tercatat")
	}
	if !foundPublishFalse {
		t.Fatal("audit unpublish tidak berisi is_published false")
	}
	createA1 := createTargets[a1UUID]
	if createA1.AsramaID == nil || *createA1.AsramaID != asramaAUUID || createA1.UserID == nil || *createA1.UserID != pengelolaAUUID {
		t.Fatalf("audit create A1 aktor/asrama tidak sesuai: %+v", createA1)
	}
	if createA1.Detail["slug"] != "kegiatan-bakti-sosial" || createA1.Detail["is_published"] != false {
		t.Fatalf("detail audit create A1 tidak sesuai: %v", createA1.Detail)
	}
	superCreate := createTargets[uuidMust(t, superBID)]
	if superCreate.AsramaID == nil || *superCreate.AsramaID != asramaBUUID || superCreate.UserID == nil || *superCreate.UserID != superUUID {
		t.Fatalf("audit create super B aktor/asrama tidak sesuai: %+v", superCreate)
	}
	deleteTarget := createTargets[draftUUID]
	if deleteTarget.EntitasID == nil || *deleteTarget.EntitasID != draftUUID {
		t.Fatal("audit create draft tidak ditemukan")
	}
	deletedLogs := 0
	for i := range logs {
		if logs[i].Aksi == "berita.delete" && logs[i].EntitasID != nil && *logs[i].EntitasID == draftUUID {
			deletedLogs++
		}
	}
	if deletedLogs != 1 {
		t.Fatalf("audit hapus draft tidak sesuai: %d", deletedLogs)
	}

	rateLimited := false
	for i := 0; i < 90; i++ {
		status, body, resp := env.doJSON(t, http.MethodGet, "/api/v1/public/berita", nil, nil)
		if status == http.StatusTooManyRequests {
			if errorCode(body) != "RATE_LIMITED" || resp.Header.Get("Retry-After") == "" {
				t.Fatalf("respons rate limit tidak sesuai: status=%d body=%v retry=%q", status, body, resp.Header.Get("Retry-After"))
			}
			rateLimited = true
			break
		}
	}
	if !rateLimited {
		t.Fatal("rate limit endpoint publik berita tidak tercapai")
	}
}
