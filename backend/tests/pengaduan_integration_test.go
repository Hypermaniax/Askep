//go:build integration

package tests

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/pengaduan"
	"askep/backend/internal/modules/rbac"
	"github.com/google/uuid"
)

func pengaduanHasField(body map[string]any, field string) bool {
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

func TestPengaduanIntegration(t *testing.T) {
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
	asramaA := createAsrama("Asrama Pengaduan A")
	asramaB := createAsrama("Asrama Pengaduan B")
	asramaAUUID := uuidMust(t, asramaA)
	asramaBUUID := uuidMust(t, asramaB)
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}

	createKamar := func(header map[string]string, kode string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": 4}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA1 := createKamar(headerA, "A-01")
	kamarA2 := createKamar(headerA, "A-02")
	kamarB1 := createKamar(headerB, "B-01")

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
	pengelolaAID := register("pengelola-pengaduan-a@test.local", "Pengelola A")
	pengelolaBID := register("pengelola-pengaduan-b@test.local", "Pengelola B")
	wargaAID := register("warga-pengaduan-a@test.local", "Warga A")
	viewerAID := register("viewer-pengaduan-a@test.local", "Viewer A")
	pengelolaAEmail := "pengelola-pengaduan-a@test.local"
	pengelolaBEmail := "pengelola-pengaduan-b@test.local"
	wargaAEmail := "warga-pengaduan-a@test.local"
	viewerAEmail := "viewer-pengaduan-a@test.local"

	var roleA rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaAUUID, "pengelola").First(&roleA).Error; err != nil {
		t.Fatalf("membaca role pengelola A: %v", err)
	}
	var roleB rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaBUUID, "pengelola").First(&roleB).Error; err != nil {
		t.Fatalf("membaca role pengelola B: %v", err)
	}
	var roleWarga rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaAUUID, "warga").First(&roleWarga).Error; err != nil {
		t.Fatalf("membaca role warga A: %v", err)
	}
	var menuPengaduan rbac.Menu
	if err := env.db.Where("kode = ?", "pengaduan").First(&menuPengaduan).Error; err != nil {
		t.Fatalf("membaca menu pengaduan: %v", err)
	}
	roleView := rbac.Role{ID: uuid.New(), AsramaID: &asramaAUUID, Nama: "View Pengaduan", Slug: "view-pengaduan"}
	if err := env.db.Create(&roleView).Error; err != nil {
		t.Fatalf("membuat role view pengaduan: %v", err)
	}
	if err := env.db.Create(&rbac.RoleMenu{RoleID: roleView.ID, MenuID: menuPengaduan.ID, CanView: true}).Error; err != nil {
		t.Fatalf("grant view pengaduan: %v", err)
	}
	assign := func(asramaID, roleID uuid.UUID, userID string) {
		entry := rbac.UserRole{ID: uuid.New(), UserID: uuidMust(t, userID), AsramaID: &asramaID, RoleID: roleID}
		if err := env.db.Create(&entry).Error; err != nil {
			t.Fatalf("assign role pengaduan: %v", err)
		}
	}
	assign(asramaAUUID, roleA.ID, pengelolaAID)
	assign(asramaBUUID, roleB.ID, pengelolaBID)
	assign(asramaAUUID, roleWarga.ID, wargaAID)
	assign(asramaAUUID, roleView.ID, viewerAID)
	pengelolaAUUID := uuidMust(t, pengelolaAID)

	png := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, []byte("foto-pengaduan-png")...)
	jpeg := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, []byte("foto-pengaduan-jpeg")...)

	use(pengelolaAEmail, "rahasia12345")
	status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/pengaduan", map[string]any{
		"judul": "  Lampu Mati  ", "kategori": " Listrik ", "deskripsi": "  Lampu kamar mati  ",
	}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat pengaduan A1 status=%d body=%v", status, body)
	}
	item1 := dataMap(t, body)
	item1ID := item1["id"].(string)
	item1UUID := uuidMust(t, item1ID)
	if item1["asrama_id"] != asramaA || item1["asrama_nama"] != "Asrama Pengaduan A" || item1["judul"] != "Lampu Mati" ||
		item1["kategori"] != "Listrik" || item1["deskripsi"] != "Lampu kamar mati" || item1["status"] != "baru" ||
		item1["tanggapan"] != nil || item1["kamar_id"] != nil || item1["kamar_kode"] != "" || item1["foto_url"] != nil ||
		item1["dilaporkan_oleh"] != pengelolaAID || item1["dilaporkan_oleh_nama"] != "Pengelola A" ||
		item1["ditangani_oleh"] != nil || item1["ditangani_oleh_nama"] != "" {
		t.Fatalf("respons buat pengaduan A1 tidak sesuai: %v", item1)
	}
	item1Raw, _ := json.Marshal(item1)
	if strings.Contains(string(item1Raw), "foto_path") || strings.Contains(string(item1Raw), "password") {
		t.Fatalf("respons pengaduan membocorkan field internal: %s", item1Raw)
	}

	invalidCreate := []map[string]any{
		{},
		{"judul": "   ", "kategori": "Listrik", "deskripsi": "Mati"},
		{"judul": "Lampu", "kategori": "   ", "deskripsi": "Mati"},
		{"judul": "Lampu", "kategori": "Listrik", "deskripsi": "   "},
		{"judul": "Lampu", "kategori": "Listrik", "deskripsi": "Mati", "kamar_id": "bukan-uuid"},
	}
	for _, payload := range invalidCreate {
		status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengaduan", payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("create invalid %v status=%d body=%v", payload, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengaduan", map[string]any{
		"judul": "Kamar B", "kategori": "Listrik", "deskripsi": "Mati", "kamar_id": kamarB1,
	}, headerA)
	if status != http.StatusUnprocessableEntity || !pengaduanHasField(body, "kamar_id") {
		t.Fatalf("kamar asrama lain saat create harus 422 kamar_id: status=%d body=%v", status, body)
	}
	var countA int64
	if err := env.db.Model(&pengaduan.Pengaduan{}).Where("asrama_id = ?", asramaAUUID).Count(&countA).Error; err != nil || countA != 1 {
		t.Fatalf("create invalid tidak boleh menyimpan data: count=%d err=%v", countA, err)
	}

	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pengaduan", map[string]string{
		"judul": "Keran Bocor", "kategori": "Air", "deskripsi": "Keran bocor di kamar", "kamar_id": kamarA1,
	}, map[string]multipartFile{"foto": {filename: "../../foto-keran.png", data: png}}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat pengaduan multipart A2 status=%d body=%v", status, body)
	}
	item2 := dataMap(t, body)
	item2ID := item2["id"].(string)
	item2UUID := uuidMust(t, item2ID)
	wantFotoURL := "/api/v1/pengaduan/" + item2ID + "/foto"
	if item2["kamar_id"] != kamarA1 || item2["kamar_kode"] != "A-01" || item2["foto_url"] != wantFotoURL {
		t.Fatalf("respons pengaduan A2 tidak sesuai: %v", item2)
	}
	item2Raw, _ := json.Marshal(item2)
	if strings.Contains(string(item2Raw), "foto_path") || strings.Contains(string(item2Raw), "foto-keran") || strings.Contains(string(item2Raw), "..") {
		t.Fatalf("respons pengaduan A2 membocorkan path/nama file: %s", item2Raw)
	}
	var stored2 pengaduan.Pengaduan
	if err := env.db.Where("id = ?", item2UUID).First(&stored2).Error; err != nil || stored2.FotoPath == nil {
		t.Fatalf("foto_path A2 tidak tersimpan: %+v err=%v", stored2, err)
	}
	relFoto2 := *stored2.FotoPath
	if !strings.HasPrefix(relFoto2, "pengaduan/"+asramaA+"/") || strings.Contains(relFoto2, "..") || strings.Contains(relFoto2, "foto-keran") {
		t.Fatalf("path foto A2 tidak aman: %q", relFoto2)
	}
	absFoto2 := filepath.Join(env.cfg.UploadDir, filepath.FromSlash(relFoto2))
	if _, err := os.Stat(absFoto2); err != nil {
		t.Fatalf("file foto A2 tidak ada di volume privat: %v", err)
	}

	// Pengaduan asrama B untuk isolasi.
	use(pengelolaBEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengaduan", map[string]any{
		"judul": "Pintu B", "kategori": "Fasilitas", "deskripsi": "Pintu asrama B",
	}, headerB)
	if status != http.StatusCreated {
		t.Fatalf("buat pengaduan B status=%d body=%v", status, body)
	}
	itemBID := dataMap(t, body)["id"].(string)

	// Warga tidak punya akses menu/endpoint pengaduan.
	use(wargaAEmail, "rahasia12345")
	wargaRequests := []struct {
		method string
		path   string
		body   map[string]any
	}{
		{http.MethodGet, "/api/v1/pengaduan", nil},
		{http.MethodGet, "/api/v1/pengaduan/" + item1ID, nil},
		{http.MethodGet, "/api/v1/pengaduan/" + item2ID + "/foto", nil},
		{http.MethodPost, "/api/v1/pengaduan", map[string]any{"judul": "Warga", "kategori": "Lainnya", "deskripsi": "Tidak boleh"}},
		{http.MethodPatch, "/api/v1/pengaduan/" + item1ID, map[string]any{"judul": "Ubah"}},
		{http.MethodPatch, "/api/v1/pengaduan/" + item1ID + "/status", map[string]any{"status": "diproses"}},
		{http.MethodPatch, "/api/v1/pengaduan/" + item1ID + "/tanggapan", map[string]any{"tanggapan": "x"}},
		{http.MethodDelete, "/api/v1/pengaduan/" + item1ID, nil},
	}
	for _, req := range wargaRequests {
		status, body, _ = env.doJSON(t, req.method, req.path, req.body, headerA)
		if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
			t.Fatalf("warga %s %s harus 403: status=%d body=%v", req.method, req.path, status, body)
		}
	}
	status, _ = env.doMultipart(t, http.MethodPost, "/api/v1/pengaduan/"+item1ID+"/foto", nil, map[string]multipartFile{"foto": {filename: "foto.png", data: png}}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga upload foto harus 403, dapat %d", status)
	}

	// Role view-only: boleh lihat/detail/unduh, tidak boleh mutasi.
	use(viewerAEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("viewer list harus 200: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan/"+item1ID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("viewer detail harus 200: status=%d body=%v", status, body)
	}
	status, respHeader, downloadRaw := pengaduanDownload(t, env, "/api/v1/pengaduan/"+item2ID+"/foto", headerA)
	if status != http.StatusOK || respHeader.Get("Content-Type") != "image/png" || string(downloadRaw) != string(png) {
		t.Fatalf("viewer unduh foto harus 200 png: status=%d content-type=%q", status, respHeader.Get("Content-Type"))
	}
	for _, req := range []struct {
		method string
		path   string
		body   map[string]any
	}{
		{http.MethodPost, "/api/v1/pengaduan", map[string]any{"judul": "X", "kategori": "Y", "deskripsi": "Z"}},
		{http.MethodPatch, "/api/v1/pengaduan/" + item1ID, map[string]any{"judul": "X"}},
		{http.MethodPatch, "/api/v1/pengaduan/" + item1ID + "/status", map[string]any{"status": "diproses"}},
		{http.MethodDelete, "/api/v1/pengaduan/" + item1ID, nil},
	} {
		status, body, _ = env.doJSON(t, req.method, req.path, req.body, headerA)
		if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
			t.Fatalf("viewer %s %s harus 403: status=%d body=%v", req.method, req.path, status, body)
		}
	}
	status, _ = env.doMultipart(t, http.MethodPost, "/api/v1/pengaduan/"+item2ID+"/foto", nil, map[string]multipartFile{"foto": {filename: "foto.png", data: png}}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("viewer upload foto harus 403, dapat %d", status)
	}

	// Foto privat: tanpa login 401, tidak ada route publik, header keamanan benar.
	savedJar := env.client.Jar
	env.client.Jar = nil
	status, _, _ = pengaduanDownload(t, env, "/api/v1/pengaduan/"+item2ID+"/foto", headerA)
	if status != http.StatusUnauthorized {
		t.Fatalf("unduh foto tanpa login harus 401, dapat %d", status)
	}
	status, _, _ = pengaduanDownload(t, env, "/api/v1/public/pengaduan/"+item2ID+"/foto", nil)
	if status != http.StatusNotFound {
		t.Fatalf("route foto publik harus tidak ada (404), dapat %d", status)
	}
	env.client.Jar = savedJar

	// Isolasi asrama B: tidak boleh lihat/mutasi data A.
	use(pengelolaBEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan/"+item2ID, nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("B lihat detail A harus 403: status=%d body=%v", status, body)
	}
	status, _, _ = pengaduanDownload(t, env, "/api/v1/pengaduan/"+item2ID+"/foto", headerB)
	if status != http.StatusForbidden {
		t.Fatalf("B unduh foto A harus 403, dapat %d", status)
	}
	for _, req := range []struct {
		method string
		path   string
		body   map[string]any
	}{
		{http.MethodPatch, "/api/v1/pengaduan/" + item2ID, map[string]any{"judul": "Hack"}},
		{http.MethodPatch, "/api/v1/pengaduan/" + item2ID + "/status", map[string]any{"status": "selesai"}},
		{http.MethodPatch, "/api/v1/pengaduan/" + item2ID + "/tanggapan", map[string]any{"tanggapan": "Hack"}},
		{http.MethodDelete, "/api/v1/pengaduan/" + item2ID, nil},
	} {
		status, body, _ = env.doJSON(t, req.method, req.path, req.body, headerB)
		if status != http.StatusForbidden {
			t.Fatalf("B %s %s harus 403: status=%d body=%v", req.method, req.path, status, body)
		}
	}
	status, _ = env.doMultipart(t, http.MethodPost, "/api/v1/pengaduan/"+item2ID+"/foto", nil, map[string]multipartFile{"foto": {filename: "foto.png", data: png}}, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("B upload foto A harus 403, dapat %d", status)
	}
	status, _ = env.doMultipart(t, http.MethodDelete, "/api/v1/pengaduan/"+item2ID+"/foto", nil, nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("B hapus foto A harus 403, dapat %d", status)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan", nil, headerB)
	if status != http.StatusOK {
		t.Fatalf("B list harus 200: status=%d body=%v", status, body)
	}
	bItems := __pengaduanItems(t, body)
	if len(bItems) != 1 || bItems[0]["id"] != itemBID {
		t.Fatalf("B list harus hanya data B: %v", bItems)
	}

	// Super Admin sesuai konteks: tanpa header = semua asrama (baca), dengan header = asrama aktif.
	use(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super list semua status=%d body=%v", status, body)
	}
	superItems := __pengaduanItems(t, body)
	seen := map[string]bool{}
	for _, raw := range superItems {
		seen[raw["id"].(string)] = true
	}
	if !seen[item1ID] || !seen[item2ID] || !seen[itemBID] {
		t.Fatalf("super semua asrama harus memuat A dan B: %v", seen)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan/"+itemBID, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super detail tanpa header harus 200: status=%d body=%v", status, body)
	}
	status, _, _ = pengaduanDownload(t, env, "/api/v1/pengaduan/"+item2ID+"/foto", nil)
	if status != http.StatusOK {
		t.Fatalf("super unduh foto tanpa header harus 200, dapat %d", status)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("super list konteks A status=%d body=%v", status, body)
	}
	ctxAItems := __pengaduanItems(t, body)
	for _, item := range ctxAItems {
		if item["id"] == itemBID {
			t.Fatalf("super konteks A tidak boleh melihat data B: %v", item)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan/"+itemBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("super konteks A lihat detail B harus 403: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengaduan", map[string]any{
		"judul": "Tanpa Asrama", "kategori": "Lainnya", "deskripsi": "Tidak boleh",
	}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("super tulis tanpa asrama harus 400: status=%d body=%v", status, body)
	}

	// Edit pengaduan A1 (validasi & ganti kamar).
	use(pengelolaAEmail, "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID, map[string]any{
		"judul": "  Lampu Kamar Mati  ", "kategori": "Listrik", "deskripsi": "  Sudah dicek  ", "kamar_id": kamarA2,
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("edit pengaduan A1 status=%d body=%v", status, body)
	}
	updatedItem1 := dataMap(t, body)
	if updatedItem1["judul"] != "Lampu Kamar Mati" || updatedItem1["deskripsi"] != "Sudah dicek" || updatedItem1["kamar_id"] != kamarA2 || updatedItem1["kamar_kode"] != "A-02" {
		t.Fatalf("hasil edit A1 tidak sesuai: %v", updatedItem1)
	}
	for _, payload := range []map[string]any{
		{"judul": "   "},
		{"kategori": " "},
		{"deskripsi": ""},
		{"kamar_id": "bukan-uuid"},
		{"kamar_id": kamarB1},
	} {
		status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID, payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("edit invalid %v status=%d body=%v", payload, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID, map[string]any{"kamar_id": nil}, headerA)
	if status != http.StatusOK || dataMap(t, body)["kamar_id"] != nil || dataMap(t, body)["kamar_kode"] != "" {
		t.Fatalf("clear kamar A1 gagal: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID, map[string]any{"kamar_id": kamarA1}, headerA)
	if status != http.StatusOK || dataMap(t, body)["kamar_id"] != kamarA1 {
		t.Fatalf("set kamar A1 gagal: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID, map[string]any{}, headerA)
	if status != http.StatusOK {
		t.Fatalf("edit kosong harus 200: status=%d body=%v", status, body)
	}

	// Ubah status & tanggapan.
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID+"/status", map[string]any{
		"status": "diproses", "tanggapan": "  Teknisi sudah dihubungi  ",
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("ubah status diproses status=%d body=%v", status, body)
	}
	statusData := dataMap(t, body)
	if statusData["status"] != "diproses" || statusData["tanggapan"] != "Teknisi sudah dihubungi" || statusData["ditangani_oleh"] != pengelolaAID || statusData["ditangani_oleh_nama"] != "Pengelola A" {
		t.Fatalf("hasil status diproses tidak sesuai: %v", statusData)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID+"/status", map[string]any{"status": "open"}, headerA)
	if status != http.StatusUnprocessableEntity || !pengaduanHasField(body, "status") {
		t.Fatalf("status invalid harus 422 status: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID+"/status", map[string]any{"status": "selesai"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "selesai" || dataMap(t, body)["tanggapan"] != "Teknisi sudah dihubungi" {
		t.Fatalf("ubah status selesai gagal: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID+"/tanggapan", map[string]any{"tanggapan": "  Sudah diganti  "}, headerA)
	if status != http.StatusOK || dataMap(t, body)["tanggapan"] != "Sudah diganti" || dataMap(t, body)["status"] != "selesai" {
		t.Fatalf("ubah tanggapan gagal: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID+"/tanggapan", map[string]any{}, headerA)
	if status != http.StatusUnprocessableEntity || !pengaduanHasField(body, "tanggapan") {
		t.Fatalf("tanggapan kosong/absent harus 422 tanggapan: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID+"/tanggapan", map[string]any{"tanggapan": ""}, headerA)
	if status != http.StatusOK || dataMap(t, body)["tanggapan"] != nil {
		t.Fatalf("clear tanggapan gagal: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID+"/status", map[string]any{"status": "baru"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "baru" || dataMap(t, body)["ditangani_oleh"] != nil || dataMap(t, body)["ditangani_oleh_nama"] != "" {
		t.Fatalf("status baru harus reset penangan: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item1ID+"/status", map[string]any{"status": "ditolak", "tanggapan": ""}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "ditolak" || dataMap(t, body)["ditangani_oleh"] != pengelolaAID || dataMap(t, body)["tanggapan"] != nil {
		t.Fatalf("status ditolak gagal: status=%d body=%v", status, body)
	}

	// Foto: unduh, ganti, validasi MIME/ukuran, hapus.
	status, respHeader, downloadRaw = pengaduanDownload(t, env, "/api/v1/pengaduan/"+item2ID+"/foto", headerA)
	if status != http.StatusOK || respHeader.Get("Content-Type") != "image/png" || respHeader.Get("X-Content-Type-Options") != "nosniff" || respHeader.Get("Cache-Control") != "private, no-store" || string(downloadRaw) != string(png) {
		t.Fatalf("unduh foto A2 tidak sesuai: status=%d header=%v", status, respHeader)
	}
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pengaduan/"+item2ID+"/foto", nil, map[string]multipartFile{"foto": {filename: "../../ganti-keran.jpg", data: jpeg}}, headerA)
	if status != http.StatusOK {
		t.Fatalf("ganti foto A2 status=%d body=%v", status, body)
	}
	if dataMap(t, body)["foto_url"] != wantFotoURL {
		t.Fatalf("foto_url setelah ganti salah: %v", dataMap(t, body))
	}
	if _, err := os.Stat(absFoto2); !os.IsNotExist(err) {
		t.Fatalf("foto lama A2 harus dihapus: err=%v", err)
	}
	var stored2After pengaduan.Pengaduan
	if err := env.db.Where("id = ?", item2UUID).First(&stored2After).Error; err != nil || stored2After.FotoPath == nil || *stored2After.FotoPath == relFoto2 {
		t.Fatalf("foto A2 baru tidak tersimpan: %+v err=%v", stored2After, err)
	}
	status, respHeader, downloadRaw = pengaduanDownload(t, env, "/api/v1/pengaduan/"+item2ID+"/foto", headerA)
	if status != http.StatusOK || respHeader.Get("Content-Type") != "image/jpeg" || string(downloadRaw) != string(jpeg) {
		t.Fatalf("unduh foto A2 pengganti tidak sesuai: status=%d content-type=%q", status, respHeader.Get("Content-Type"))
	}
	for _, file := range []multipartFile{
		{filename: "palsu.jpg", data: []byte("bukan gambar")},
		{filename: "dokumen.jpg", data: []byte("%PDF-1.4 isi")},
	} {
		status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pengaduan/"+item1ID+"/foto", nil, map[string]multipartFile{"foto": file}, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("upload %s harus 422: status=%d body=%v", file.filename, status, body)
		}
	}
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pengaduan/"+item1ID+"/foto", nil, nil, headerA)
	if status != http.StatusUnprocessableEntity || !pengaduanHasField(body, "foto") {
		t.Fatalf("upload tanpa file harus 422 foto: status=%d body=%v", status, body)
	}
	largePng := append(append([]byte{}, png...), make([]byte, 5<<20)...)
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pengaduan/"+item1ID+"/foto", nil, map[string]multipartFile{"foto": {filename: "besar.png", data: largePng}}, headerA)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("upload >5MB harus 422: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengaduan/"+item1ID+"/foto", map[string]any{}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("upload non-multipart harus 422: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan/"+item1ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["foto_url"] != nil {
		t.Fatalf("foto A1 tidak boleh berubah setelah upload invalid: status=%d body=%v", status, body)
	}
	var stored2BeforeDelete pengaduan.Pengaduan
	if err := env.db.Where("id = ?", item2UUID).First(&stored2BeforeDelete).Error; err != nil || stored2BeforeDelete.FotoPath == nil {
		t.Fatalf("membaca path foto A2 sebelum hapus: %v", err)
	}
	absFoto2Delete := filepath.Join(env.cfg.UploadDir, filepath.FromSlash(*stored2BeforeDelete.FotoPath))
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/pengaduan/"+item2ID+"/foto", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["foto_url"] != nil {
		t.Fatalf("hapus foto A2 gagal: status=%d body=%v", status, body)
	}
	if _, err := os.Stat(absFoto2Delete); !os.IsNotExist(err) {
		t.Fatalf("file foto A2 harus terhapus: err=%v", err)
	}
	status, _, _ = pengaduanDownload(t, env, "/api/v1/pengaduan/"+item2ID+"/foto", headerA)
	if status != http.StatusNotFound {
		t.Fatalf("unduh foto yang dihapus harus 404, dapat %d", status)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/pengaduan/"+item2ID+"/foto", nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("hapus foto kedua harus 404: status=%d body=%v", status, body)
	}

	// Tambah item A3 untuk filter kategori/pencarian.
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengaduan", map[string]any{
		"judul": "Fasilitas Umum", "kategori": "Fasilitas", "deskripsi": "Bangku rusak di aula",
	}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat pengaduan A3 status=%d body=%v", status, body)
	}
	item3ID := dataMap(t, body)["id"].(string)
	item3UUID := uuidMust(t, item3ID)

	wib := time.FixedZone("WIB", 7*60*60)
	updateCreated := func(id uuid.UUID, ts time.Time) {
		t.Helper()
		if err := env.db.Model(&pengaduan.Pengaduan{}).Where("id = ?", id).UpdateColumn("created_at", ts.UTC()).Error; err != nil {
			t.Fatalf("update created_at fixture: %v", err)
		}
	}
	updateCreated(item1UUID, time.Date(2026, 12, 28, 10, 0, 0, 0, wib))
	updateCreated(item2UUID, time.Date(2026, 12, 29, 0, 30, 0, 0, wib))
	updateCreated(item3UUID, time.Date(2026, 12, 29, 23, 30, 0, 0, wib))

	listPending := func(query string) []map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/pengaduan"+query, nil, headerA)
		if status != http.StatusOK {
			t.Fatalf("list %s status=%d body=%v", query, status, body)
		}
		return __pengaduanItems(t, body)
	}
	checkList := func(query string, wantIDs ...string) {
		t.Helper()
		items := listPending(query)
		if len(items) != len(wantIDs) {
			t.Fatalf("list %s jumlah=%d want=%d items=%v", query, len(items), len(wantIDs), items)
		}
		got := map[string]bool{}
		for _, raw := range items {
			got[raw["id"].(string)] = true
		}
		for _, want := range wantIDs {
			if !got[want] {
				t.Fatalf("list %s tidak memuat %s: %v", query, want, got)
			}
		}
	}
	checkList("?status=baru", item2ID, item3ID)
	checkList("?status=ditolak", item1ID)
	checkList("?kategori=listrik", item1ID)
	checkList("?kategori=air", item2ID)
	checkList("?kamar_id="+kamarA1, item1ID, item2ID)
	checkList("?kamar_id=" + kamarA2)
	checkList("?q=keran", item2ID)
	checkList("?q=BANGKU", item3ID)
	checkList("?q=tidak-ada")
	checkList("?tanggal_dari=2026-12-29&tanggal_sampai=2026-12-29", item2ID, item3ID)
	checkList("?tanggal_dari=2026-12-28&tanggal_sampai=2026-12-28", item1ID)
	checkList("?tanggal_dari=2026-12-30")
	checkList("?status=baru&kategori=fasilitas&q=fasilitas", item3ID)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan?page=1&per_page=1", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("pagination status=%d body=%v", status, body)
	}
	pageData := dataMap(t, body)
	pageItems := __pengaduanItems(t, body)
	if len(pageItems) != 1 || pageData["meta"].(map[string]any)["total"].(float64) < 3 || pageData["meta"].(map[string]any)["per_page"].(float64) != 1 {
		t.Fatalf("pagination salah: %v", pageData)
	}
	if pageItems[0]["id"] != item3ID {
		t.Fatalf("urutan terbaru harus A3: %v", pageItems[0])
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan?page=2&per_page=1", nil, headerA)
	if status != http.StatusOK || __pengaduanItems(t, body)[0]["id"] != item2ID {
		t.Fatalf("halaman 2 harus A2: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan?per_page=500", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["meta"].(map[string]any)["per_page"].(float64) != 100 {
		t.Fatalf("per_page harus dibatasi 100: status=%d body=%v", status, body)
	}
	for _, query := range []string{"?status=open", "?kamar_id=bukan-uuid", "?tanggal_dari=29-12-2026", "?tanggal_sampai=2026-13-01", "?tanggal_dari=2026-12-30&tanggal_sampai=2026-12-29"} {
		status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan"+query, nil, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("filter invalid %s harus 422: status=%d body=%v", query, status, body)
		}
	}

	// Ubah status + tanggapan lewat PATCH umum juga didukung.
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item3ID, map[string]any{
		"status": "diproses", "tanggapan": "Sedang ditangani",
	}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "diproses" || dataMap(t, body)["tanggapan"] != "Sedang ditangani" || dataMap(t, body)["ditangani_oleh"] != pengelolaAID {
		t.Fatalf("PATCH umum status+tanggapan gagal: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pengaduan/"+item3ID, map[string]any{"status": "open"}, headerA)
	if status != http.StatusUnprocessableEntity || !pengaduanHasField(body, "status") {
		t.Fatalf("PATCH umum status invalid harus 422 status: status=%d body=%v", status, body)
	}

	// Hapus pengaduan (termasuk file foto) & 404 setelahnya.
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pengaduan/"+item2ID+"/foto", nil, map[string]multipartFile{"foto": {filename: "hapus.png", data: png}}, headerA)
	if status != http.StatusOK {
		t.Fatalf("upload foto sebelum hapus A2 status=%d body=%v", status, body)
	}
	var stored2Delete pengaduan.Pengaduan
	if err := env.db.Where("id = ?", item2UUID).First(&stored2Delete).Error; err != nil || stored2Delete.FotoPath == nil {
		t.Fatalf("membaca path foto A2 sebelum delete: %v", err)
	}
	absFoto2Delete = filepath.Join(env.cfg.UploadDir, filepath.FromSlash(*stored2Delete.FotoPath))
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/pengaduan/"+item2ID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["deleted"] != true || dataMap(t, body)["id"] != item2ID {
		t.Fatalf("hapus pengaduan A2 gagal: status=%d body=%v", status, body)
	}
	if _, err := os.Stat(absFoto2Delete); !os.IsNotExist(err) {
		t.Fatalf("file foto A2 harus ikut terhapus: err=%v", err)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan/"+item2ID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("detail A2 setelah hapus harus 404: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/pengaduan/"+item2ID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("hapus A2 kedua harus 404: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengaduan/bukan-uuid", nil, headerA)
	if status != http.StatusBadRequest {
		t.Fatalf("ID invalid harus 400: status=%d body=%v", status, body)
	}

	// Audit event create/update/status/delete, tanpa isi file/PII.
	var logs []audit.Log
	if err := env.db.Where("entitas = ? AND asrama_id = ?", "pengaduan", asramaAUUID).Find(&logs).Error; err != nil {
		t.Fatalf("membaca audit pengaduan A: %v", err)
	}
	actions := map[string]int{}
	for i := range logs {
		entry := logs[i]
		actions[entry.Aksi]++
		if entry.UserID == nil || *entry.UserID != pengelolaAUUID {
			t.Fatalf("aktor audit pengaduan A salah: %+v", entry)
		}
		rawDetail, _ := json.Marshal(entry.Detail)
		for _, forbidden := range []string{"Lampu Kamar Mati", "Sudah dicek", "Teknisi sudah dihubungi", "Sudah diganti", "foto_path", "foto-keran", "ganti-keran", "pengelola-pengaduan-a@test.local", "Warga A"} {
			if strings.Contains(string(rawDetail), forbidden) {
				t.Fatalf("detail audit %s membocorkan %q: %s", entry.Aksi, forbidden, rawDetail)
			}
		}
	}
	for _, action := range []string{"pengaduan.create", "pengaduan.update", "pengaduan.status", "pengaduan.delete"} {
		if actions[action] == 0 {
			t.Fatalf("audit event %s tidak tercatat: %v", action, actions)
		}
	}
	// Gunakan sesi super untuk membaca audit.
	use(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/audit-logs?entitas=pengaduan", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super baca audit pengaduan status=%d body=%v", status, body)
	}
	auditRaw, _ := json.Marshal(body)
	for _, forbidden := range []string{"Lampu Kamar Mati", "Sudah dicek", "Teknisi sudah dihubungi", "foto-keran", "ganti-keran", "pengelola-pengaduan-a@test.local"} {
		if strings.Contains(string(auditRaw), forbidden) {
			t.Fatalf("respons audit API membocorkan %q: %s", forbidden, auditRaw)
		}
	}
}

func __pengaduanItems(t *testing.T, body map[string]any) []map[string]any {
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

func pengaduanDownload(t *testing.T, env *testEnvironment, path string, headers map[string]string) (int, http.Header, []byte) {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, env.server.URL+path, nil)
	if err != nil {
		t.Fatalf("membuat request unduh: %v", err)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := env.client.Do(request)
	if err != nil {
		t.Fatalf("request unduh %s: %v", path, err)
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("membaca unduhan: %v", err)
	}
	return response.StatusCode, response.Header, raw
}
