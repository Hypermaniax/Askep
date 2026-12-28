//go:build integration

package tests

import (
	"net/http"
	"testing"

	"askep/backend/internal/audit"
)

func TestInventarisIntegration(t *testing.T) {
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
	asramaA := createAsrama("Asrama Inv A")
	asramaB := createAsrama("Asrama Inv B")
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}
	createKamar := func(header map[string]string, kode string, kapasitas int, active bool) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": kapasitas, "is_active": active}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA1 := createKamar(headerA, "A1", 5, true)
	kamarA2 := createKamar(headerA, "A2", 2, true)
	_ = createKamar(headerA, "A3", 2, false)
	kamarB1 := createKamar(headerB, "B1", 2, true)

	status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/inventaris/kamars", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("opsi kamar A status=%d body=%v", status, body)
	}
	options := dataMap(t, body)["items"].([]any)
	if len(options) != 2 {
		t.Fatalf("opsi kamar A harus 2 kamar aktif: %v", options)
	}
	for _, raw := range options {
		item := raw.(map[string]any)
		if item["id"] == kamarB1 || item["kode"] == "A3" || item["asrama_nama"] != "Asrama Inv A" {
			t.Fatalf("opsi kamar A tidak valid: %v", item)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/inventaris/kamars", nil, nil)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 3 {
		t.Fatalf("super semua asrama opsi kamar aktif status=%d body=%v", status, body)
	}

	createInventaris := func(header map[string]string, payload map[string]any) map[string]any {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/inventaris", payload, header)
		if status != http.StatusCreated {
			t.Fatalf("buat inventaris %v status=%d body=%v", payload["nama"], status, body)
		}
		return dataMap(t, body)
	}
	acLobby := createInventaris(headerA, map[string]any{"nama": "AC Lobby", "kategori": "Elektronik", "jumlah": 2, "kondisi": "baik", "catatan": "Pendingin"})
	acID := acLobby["id"].(string)
	if acLobby["kamar_id"] != nil || acLobby["kamar_kode"] != "" || acLobby["asrama_id"] != asramaA || acLobby["asrama_nama"] != "Asrama Inv A" {
		t.Fatalf("inventaris fasilitas umum tidak sesuai: %v", acLobby)
	}
	kasur := createInventaris(headerA, map[string]any{"kamar_id": kamarA1, "nama": "Kasur", "kategori": "Furniture", "jumlah": 4, "kondisi": "baik"})
	if kasur["kamar_id"] != kamarA1 || kasur["kamar_kode"] != "A1" {
		t.Fatalf("inventaris per kamar tidak sesuai: %v", kasur)
	}
	createInventaris(headerA, map[string]any{"kamar_id": kamarA2, "nama": "Lemari", "kategori": "Furniture", "jumlah": 2, "kondisi": "rusak_ringan"})
	createInventaris(headerA, map[string]any{"nama": "Kipas", "kategori": "Elektronik", "jumlah": 1, "kondisi": "rusak_berat"})
	itemB := createInventaris(headerB, map[string]any{"kamar_id": kamarB1, "nama": "Kasur B", "kategori": "Furniture", "jumlah": 1, "kondisi": "baik"})
	itemBID := itemB["id"].(string)

	invalidPayloads := []map[string]any{
		{"nama": "Zero", "kategori": "X", "jumlah": 0, "kondisi": "baik"},
		{"nama": "Bad Kondisi", "kategori": "X", "jumlah": 1, "kondisi": "rusak"},
		{"nama": "", "kategori": "X", "jumlah": 1, "kondisi": "baik"},
		{"nama": "No Kategori", "kategori": "", "jumlah": 1, "kondisi": "baik"},
	}
	for _, payload := range invalidPayloads {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/inventaris", payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("validasi payload %v status=%d body=%v", payload, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/inventaris", map[string]any{"kamar_id": kamarB1, "nama": "Salah Kamar", "kategori": "X", "jumlah": 1, "kondisi": "baik"}, headerA)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("kamar asrama lain harus ditolak status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/inventaris/"+acID, map[string]any{"kondisi": "rusak_ringan", "jumlah": 1, "catatan": "Rusak"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["kondisi"] != "rusak_ringan" || dataMap(t, body)["jumlah"].(float64) != 1 || dataMap(t, body)["catatan"] != "Rusak" {
		t.Fatalf("update inventaris status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/inventaris/"+acID, map[string]any{"jumlah": 0}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("update jumlah 0 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/inventaris/"+acID, map[string]any{"kamar_id": kamarB1}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("update ke kamar asrama lain status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/inventaris/"+acID, map[string]any{"kamar_id": kamarA1}, headerA)
	if status != http.StatusOK || dataMap(t, body)["kamar_id"] != kamarA1 || dataMap(t, body)["kamar_kode"] != "A1" {
		t.Fatalf("pindah inventaris ke kamar status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/inventaris/"+acID, map[string]any{"kamar_id": nil}, headerA)
	if status != http.StatusOK || dataMap(t, body)["kamar_id"] != nil || dataMap(t, body)["kamar_kode"] != "" {
		t.Fatalf("ubah inventaris ke fasilitas umum status=%d body=%v", status, body)
	}

	listInv := func(query string, header map[string]string) map[string]any {
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/inventaris"+query, nil, header)
		if status != http.StatusOK {
			t.Fatalf("list inventaris %q status=%d body=%v", query, status, body)
		}
		return dataMap(t, body)
	}
	all := listInv("", headerA)
	if len(all["items"].([]any)) != 4 || all["meta"].(map[string]any)["total"].(float64) != 4 {
		t.Fatalf("list inventaris A tidak sesuai: %v", all)
	}
	firstNames := []string{}
	for _, raw := range all["items"].([]any) {
		firstNames = append(firstNames, raw.(map[string]any)["nama"].(string))
	}
	if firstNames[0] != "AC Lobby" || firstNames[1] != "Kasur" || firstNames[2] != "Kipas" || firstNames[3] != "Lemari" {
		t.Fatalf("urutan default nama_asc tidak sesuai: %v", firstNames)
	}
	umum := listInv("?lokasi=umum", headerA)
	if len(umum["items"].([]any)) != 2 {
		t.Fatalf("filter lokasi umum harus 2: %v", umum)
	}
	for _, raw := range umum["items"].([]any) {
		if raw.(map[string]any)["kamar_id"] != nil {
			t.Fatalf("filter umum mengembalikan kamar non-null: %v", raw)
		}
	}
	if kamarList := listInv("?lokasi=kamar", headerA); len(kamarList["items"].([]any)) != 2 {
		t.Fatalf("filter lokasi kamar harus 2: %v", kamarList)
	}
	if byKamar := listInv("?kamar_id="+kamarA1, headerA); len(byKamar["items"].([]any)) != 1 {
		t.Fatalf("filter kamar_id harus 1: %v", byKamar)
	}
	if byKondisi := listInv("?kondisi=rusak_ringan", headerA); len(byKondisi["items"].([]any)) != 2 {
		t.Fatalf("filter kondisi harus 2: %v", byKondisi)
	}
	if byKategori := listInv("?kategori=elektronik", headerA); len(byKategori["items"].([]any)) != 2 {
		t.Fatalf("filter kategori case-insensitive harus 2: %v", byKategori)
	}
	if bySearch := listInv("?q=kipas", headerA); len(bySearch["items"].([]any)) != 1 {
		t.Fatalf("pencarian harus 1: %v", bySearch)
	}
	paged := listInv("?per_page=2&page=2", headerA)
	if len(paged["items"].([]any)) != 2 || paged["meta"].(map[string]any)["total"].(float64) != 4 || paged["meta"].(map[string]any)["page"].(float64) != 2 {
		t.Fatalf("pagination tidak sesuai: %v", paged)
	}
	desc := listInv("?sort=nama_desc", headerA)
	if desc["items"].([]any)[0].(map[string]any)["nama"] != "Lemari" {
		t.Fatalf("sort nama_desc tidak sesuai: %v", desc)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/inventaris?kondisi=rusak", nil, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("filter kondisi invalid status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/inventaris/"+itemBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("lihat inventaris asrama B via A status=%d body=%v", status, body)
	}

	register := func(email string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": email, "email": email, "password": "rahasia12345", "jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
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
	pengelolaA := register("pengelola-inv-a@test.local")
	pengelolaB := register("pengelola-inv-b@test.local")
	assignPengelola(asramaA, pengelolaA, headerA)
	assignPengelola(asramaB, pengelolaB, headerB)

	login("pengelola-inv-a@test.local", "rahasia12345")
	if listed := listInv("", headerA); len(listed["items"].([]any)) != 4 {
		t.Fatalf("pengelola A harus lihat 4 item: %v", listed)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/inventaris/"+itemBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A lihat item B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/inventaris/"+itemBID, map[string]any{"jumlah": 9}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A ubah item B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/inventaris/"+itemBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A hapus item B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/inventaris", map[string]any{"nama": "Sapu", "kategori": "Kebersihan", "jumlah": 3, "kondisi": "baik"}, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A buat di asrama B status=%d body=%v", status, body)
	}
	sapu := createInventaris(headerA, map[string]any{"nama": "Sapu", "kategori": "Kebersihan", "jumlah": 3, "kondisi": "baik"})
	sapuID := sapu["id"].(string)
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/inventaris/"+sapuID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["deleted"] != true || dataMap(t, body)["id"] != sapuID {
		t.Fatalf("hapus inventaris status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/inventaris/"+sapuID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("item terhapus harus 404 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/inventaris/kamars", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 2 {
		t.Fatalf("opsi kamar pengelola A status=%d body=%v", status, body)
	}

	login("pengelola-inv-b@test.local", "rahasia12345")
	listedB := listInv("", headerB)
	if len(listedB["items"].([]any)) != 1 || listedB["items"].([]any)[0].(map[string]any)["id"] != itemBID {
		t.Fatalf("pengelola B hanya boleh lihat item B: %v", listedB)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/inventaris/"+acID, nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola B lihat item A status=%d body=%v", status, body)
	}

	warga := register("warga-inv@test.local")
	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/warga/"+warga+"/check-in", map[string]any{"kamar_id": kamarA1}, headerA)
	if status != http.StatusOK {
		t.Fatalf("check-in warga status=%d body=%v", status, body)
	}
	login("warga-inv@test.local", "rahasia12345")
	for _, path := range []string{"/api/v1/inventaris", "/api/v1/inventaris/kamars", "/api/v1/inventaris/" + acID} {
		status, body, _ = env.doJSON(t, http.MethodGet, path, nil, headerA)
		if status != http.StatusForbidden {
			t.Fatalf("warga tanpa menu inventaris GET %s status=%d body=%v", path, status, body)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/inventaris", map[string]any{"nama": "X", "kategori": "Y", "jumlah": 1, "kondisi": "baik"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tanpa menu inventaris POST status=%d body=%v", status, body)
	}

	login(testSuperAdminEmail, testSuperAdminPassword)
	allSuper := listInv("", nil)
	if len(allSuper["items"].([]any)) != 5 || allSuper["meta"].(map[string]any)["total"].(float64) != 5 {
		t.Fatalf("super semua asrama harus lihat 5 item: %v", allSuper)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/inventaris", map[string]any{"nama": "Tanpa Asrama", "kategori": "X", "jumlah": 1, "kondisi": "baik"}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("tulis mode semua asrama harus 400 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/inventaris/"+acID, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super lihat item tanpa header status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/inventaris/"+acID, nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("super konteks B lihat item A harus 403 status=%d body=%v", status, body)
	}
	kipasID := ""
	for _, raw := range listInv("", headerA)["items"].([]any) {
		item := raw.(map[string]any)
		if item["nama"] == "Kipas" {
			kipasID = item["id"].(string)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/inventaris/"+kipasID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["deleted"] != true {
		t.Fatalf("super hapus inventaris status=%d body=%v", status, body)
	}

	var createCount, updateCount, deleteCount int64
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "inventaris.create").Count(&createCount).Error; err != nil {
		t.Fatalf("hitung audit create: %v", err)
	}
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "inventaris.update").Count(&updateCount).Error; err != nil {
		t.Fatalf("hitung audit update: %v", err)
	}
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "inventaris.delete").Count(&deleteCount).Error; err != nil {
		t.Fatalf("hitung audit delete: %v", err)
	}
	if createCount != 6 || updateCount != 3 || deleteCount != 2 {
		t.Fatalf("audit inventaris create=%d update=%d delete=%d", createCount, updateCount, deleteCount)
	}
}
