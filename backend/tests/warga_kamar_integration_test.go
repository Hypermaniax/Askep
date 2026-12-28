//go:build integration

package tests

import (
	"net/http"
	"testing"

	"askep/backend/internal/modules/rbac"
	"askep/backend/internal/modules/warga"
)

func TestWargaKamarIntegration(t *testing.T) {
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
	asramaA := createAsrama("Asrama Warga A")
	asramaB := createAsrama("Asrama Warga B")
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}
	createKamar := func(header map[string]string, kode string, kapasitas int) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": kapasitas}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA1 := createKamar(headerA, "A1", 2)
	kamarA2 := createKamar(headerA, "A2", 1)
	kamarA3 := createKamar(headerA, "A3", 1)
	kamarB1 := createKamar(headerB, "B1", 1)
	status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": "A1", "kapasitas": 1}, headerA)
	if status != http.StatusConflict {
		t.Fatalf("kode kamar duplikat status=%d body=%v", status, body)
	}

	registerUser := func(email string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": email, "email": email, "password": "rahasia12345", "jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	u1 := registerUser("warga1@test.local")
	u2 := registerUser("warga2@test.local")
	u3 := registerUser("warga3@test.local")

	checkIn := func(target, kamarID string, header map[string]string) (int, map[string]any, *http.Response) {
		return env.doJSON(t, http.MethodPost, "/api/v1/warga/"+target+"/check-in", map[string]any{"kamar_id": kamarID}, header)
	}
	status, body, _ = checkIn(u1, kamarA1, headerA)
	if status != http.StatusOK {
		t.Fatalf("check-in u1 status=%d body=%v", status, body)
	}
	p1 := dataMap(t, body)
	p1ID := p1["id"].(string)
	if p1["kamar_kode"] != "A1" || p1["status"] != "active" || p1["kamar_id"] != kamarA1 {
		t.Fatalf("hasil check-in tidak sesuai: %v", p1)
	}
	status, body, _ = checkIn(u2, kamarA1, headerA)
	if status != http.StatusOK {
		t.Fatalf("check-in u2 status=%d body=%v", status, body)
	}
	p2ID := dataMap(t, body)["id"].(string)
	status, body, _ = checkIn(u3, kamarA1, headerA)
	if status != http.StatusConflict {
		t.Fatalf("check-in kamar penuh status=%d body=%v", status, body)
	}
	status, body, _ = checkIn(u3, kamarA2, headerA)
	if status != http.StatusOK {
		t.Fatalf("check-in u3 A2 status=%d body=%v", status, body)
	}
	status, body, _ = checkIn(u1, kamarA3, headerA)
	if status != http.StatusConflict {
		t.Fatalf("check-in ganda status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/warga?status=active&q=warga1", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["meta"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("list warga filter status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/warga", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 3 {
		t.Fatalf("list warga status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/warga/"+p1ID+"/pindah-kamar", map[string]any{"kamar_tujuan_id": kamarA2}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("pindah tanpa alasan status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/warga/"+p1ID+"/pindah-kamar", map[string]any{"kamar_tujuan_id": kamarA1, "alasan": "Tes"}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("pindah ke kamar sama status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/warga/"+p1ID+"/pindah-kamar", map[string]any{"kamar_tujuan_id": kamarA2, "alasan": "Kamar penuh"}, headerA)
	if status != http.StatusConflict {
		t.Fatalf("pindah ke kamar penuh status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/warga/"+p1ID+"/pindah-kamar", map[string]any{"kamar_tujuan_id": kamarB1, "alasan": "Asrama lain"}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("pindah lintas asrama status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/warga/"+p1ID+"/pindah-kamar", map[string]any{"kamar_tujuan_id": kamarA3, "alasan": "Dekat pintu"}, headerA)
	if status != http.StatusOK {
		t.Fatalf("pindah kamar valid status=%d body=%v", status, body)
	}
	moved := dataMap(t, body)
	if moved["kamar_id"] != kamarA3 || len(moved["riwayat_mutasi"].([]any)) != 1 {
		t.Fatalf("hasil pindah kamar tidak sesuai: %v", moved)
	}
	riwayat := moved["riwayat_mutasi"].([]any)[0].(map[string]any)
	if riwayat["kamar_asal_kode"] != "A1" || riwayat["kamar_tujuan_kode"] != "A3" || riwayat["alasan"] != "Dekat pintu" || riwayat["nama_pelaku"] != "Super Admin" {
		t.Fatalf("riwayat mutasi tidak sesuai: %v", riwayat)
	}
	var mutasiCount int64
	if err := env.db.Model(&warga.MutasiKamar{}).Count(&mutasiCount).Error; err != nil || mutasiCount != 1 {
		t.Fatalf("mutasi tersimpan=%d err=%v", mutasiCount, err)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/warga/"+p1ID+"/check-out", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "moved_out" || dataMap(t, body)["check_out_at"] == nil {
		t.Fatalf("check-out status=%d body=%v", status, body)
	}
	u5 := registerUser("warga5@test.local")
	status, body, _ = checkIn(u5, kamarA3, headerA)
	if status != http.StatusOK {
		t.Fatalf("check-in slot dilepas status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/warga/"+p2ID+"/status", map[string]any{"is_active": false}, headerA)
	if status != http.StatusOK || dataMap(t, body)["is_active"] != false {
		t.Fatalf("nonaktifkan warga status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "warga2@test.local", "password": "rahasia12345"}, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("login warga nonaktif status=%d body=%v", status, body)
	}
	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/warga/"+p2ID+"/status", map[string]any{"is_active": true}, headerA)
	if status != http.StatusOK || dataMap(t, body)["is_active"] != true {
		t.Fatalf("aktifkan warga status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/kamars/"+kamarA1, nil, headerA)
	if status != http.StatusConflict {
		t.Fatalf("hapus kamar berpenghuni status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/warga/"+p2ID+"/check-out", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("check-out u2 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/kamars/"+kamarA1, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["is_active"] != false {
		t.Fatalf("nonaktifkan kamar berriwayat status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kamars/"+kamarA1, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["is_active"] != false {
		t.Fatalf("kamar berriwayat harus tetap ada: status=%d body=%v", status, body)
	}

	pengelola := registerUser("pengelola@test.local")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/asramas/"+asramaA+"/roles", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("list role A status=%d body=%v", status, body)
	}
	var pengelolaRoleID string
	for _, raw := range body["data"].([]any) {
		role := raw.(map[string]any)
		if role["slug"] == "pengelola" {
			pengelolaRoleID = role["id"].(string)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/roles/"+pengelolaRoleID+"/anggota", map[string]any{"user_id": pengelola}, headerA)
	if status != http.StatusOK {
		t.Fatalf("assign pengelola status=%d body=%v", status, body)
	}
	login("pengelola@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kamars/"+kamarB1, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A lihat kamar B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/warga", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("pengelola A list warga status=%d body=%v", status, body)
	}
	foundRole := false
	var assignment rbac.UserRole
	if err := env.db.Where(&rbac.UserRole{UserID: uuidMust(t, u1), AsramaID: ptrUUID(uuidMust(t, asramaA))}).Preload("Role").First(&assignment).Error; err == nil && assignment.Role != nil && assignment.Role.Slug == "warga" {
		foundRole = true
	}
	if !foundRole {
		t.Fatal("check-in langsung harus menetapkan role warga")
	}
}
