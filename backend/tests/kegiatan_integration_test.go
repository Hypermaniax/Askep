//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"askep/backend/internal/audit"
)

func TestKegiatanIntegration(t *testing.T) {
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
	asramaA := createAsrama("Asrama Kegiatan A")
	asramaB := createAsrama("Asrama Kegiatan B")
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}
	createKamar := func(header map[string]string, kode string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": 5}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA := createKamar(headerA, "K-A")
	kamarB := createKamar(headerB, "K-B")
	register := func(email string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": email, "email": email, "password": "rahasia12345", "jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	u1 := register("kegiatan1@test.local")
	u2 := register("kegiatan2@test.local")
	u3 := register("kegiatan3@test.local")
	u4 := register("kegiatan4@test.local")
	checkIn := func(target, kamarID string, header map[string]string) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+target+"/check-in", map[string]any{"kamar_id": kamarID}, header)
		if status != http.StatusOK {
			t.Fatalf("check-in %s status=%d body=%v", target, status, body)
		}
	}
	checkIn(u1, kamarA, headerA)
	checkIn(u2, kamarA, headerA)
	checkIn(u3, kamarB, headerB)

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("memuat Asia/Jakarta: %v", err)
	}
	todayTime := time.Now().In(loc)
	dateOffset := func(days int) string { return todayTime.AddDate(0, 0, days).Format("2006-01-02") }
	today := dateOffset(0)
	future1 := dateOffset(1)
	future3 := dateOffset(3)
	future5 := dateOffset(5)
	past5 := dateOffset(-5)

	createKegiatan := func(header map[string]string, payload map[string]any) map[string]any {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kegiatan", payload, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kegiatan %v status=%d body=%v", payload["nama"], status, body)
		}
		return dataMap(t, body)
	}
	yasinan := createKegiatan(headerA, map[string]any{
		"nama": "Yasinan", "deskripsi": "Doa bersama", "tanggal": today,
		"waktu_mulai": "19:30", "waktu_selesai": "21:00", "lokasi": "Aula",
	})
	yasinanID := yasinan["id"].(string)
	if yasinan["tampil_di_publik"] != false || yasinan["waktu_mulai"] != "19:30" || yasinan["waktu_selesai"] != "21:00" || yasinan["lokasi"] != "Aula" || yasinan["cover_url"] != nil || yasinan["asrama_nama"] != "Asrama Kegiatan A" {
		t.Fatalf("kegiatan default tidak sesuai: %v", yasinan)
	}
	pengajian := createKegiatan(headerA, map[string]any{
		"nama": "Pengajian Publik", "deskripsi": "Kajian rutin", "tanggal": future5,
		"waktu_mulai": "08:00", "lokasi": "Masjid", "tampil_di_publik": true,
	})
	pengajianID := pengajian["id"].(string)
	rapat := createKegiatan(headerA, map[string]any{
		"nama": "Rapat Internal", "tanggal": future1, "waktu_mulai": "09:00",
	})
	rapatID := rapat["id"].(string)
	lomba := createKegiatan(headerA, map[string]any{
		"nama": "Lomba Lampau", "tanggal": past5, "waktu_mulai": "10:00", "tampil_di_publik": true,
	})
	lombaID := lomba["id"].(string)
	tanpaCover := createKegiatan(headerA, map[string]any{
		"nama": "Tanpa Cover", "tanggal": future1, "waktu_mulai": "10:00", "tampil_di_publik": true,
	})
	tanpaCoverID := tanpaCover["id"].(string)
	kegiatanB := createKegiatan(headerB, map[string]any{
		"nama": "Kegiatan B", "tanggal": future3, "waktu_mulai": "09:00", "tampil_di_publik": true,
	})
	kegiatanBID := kegiatanB["id"].(string)

	invalidPayloads := []map[string]any{
		{"nama": "Waktu Salah", "tanggal": today, "waktu_mulai": "19:00", "waktu_selesai": "18:00"},
		{"nama": "Tanggal Salah", "tanggal": "2026-13-40", "waktu_mulai": "19:00"},
		{"nama": "", "tanggal": today, "waktu_mulai": "19:00"},
		{"nama": "Tanpa Mulai", "tanggal": today},
		{"nama": "Format Jam Salah", "tanggal": today, "waktu_mulai": "25:00"},
	}
	for _, payload := range invalidPayloads {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kegiatan", payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("validasi kegiatan %v status=%d body=%v", payload, status, body)
		}
	}

	status, body, _ := env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+yasinanID, map[string]any{
		"nama": "Yasinan Malam", "tampil_di_publik": true, "lokasi": "Masjid", "waktu_selesai": "21:30",
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("update kegiatan status=%d body=%v", status, body)
	}
	updatedYasinan := dataMap(t, body)
	if updatedYasinan["nama"] != "Yasinan Malam" || updatedYasinan["tampil_di_publik"] != true || updatedYasinan["lokasi"] != "Masjid" || updatedYasinan["waktu_selesai"] != "21:30" {
		t.Fatalf("hasil update kegiatan tidak sesuai: %v", updatedYasinan)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+yasinanID, map[string]any{"waktu_selesai": "18:00"}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("update selesai < mulai status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+yasinanID, map[string]any{"waktu_mulai": "22:00"}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("update mulai > selesai status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+yasinanID, map[string]any{"waktu_selesai": ""}, headerA)
	if status != http.StatusOK || dataMap(t, body)["waktu_selesai"] != nil {
		t.Fatalf("clear waktu_selesai status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+yasinanID, map[string]any{"waktu_selesai": "21:30"}, headerA)
	if status != http.StatusOK {
		t.Fatalf("set kembali waktu_selesai status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+yasinanID, map[string]any{"tampil_di_publik": false}, headerA)
	if status != http.StatusOK || dataMap(t, body)["tampil_di_publik"] != false {
		t.Fatalf("toggle publik false status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+yasinanID, map[string]any{"tampil_di_publik": true}, headerA)
	if status != http.StatusOK || dataMap(t, body)["tampil_di_publik"] != true {
		t.Fatalf("toggle publik true status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+kegiatanBID, map[string]any{"nama": "Ubah B"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("update kegiatan B via A status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/kegiatan/"+kegiatanBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("hapus kegiatan B via A status=%d body=%v", status, body)
	}

	png := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, []byte("cover-kegiatan")...)
	coverPath := "/api/v1/kegiatan/" + yasinanID + "/cover"
	status, body = env.doMultipart(t, http.MethodPost, coverPath, nil, map[string]multipartFile{"file": {"cover.txt", []byte("bukan gambar")}}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("upload cover format salah status=%d body=%v", status, body)
	}
	tooBig := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 5*1024*1024)...)
	status, body = env.doMultipart(t, http.MethodPost, coverPath, nil, map[string]multipartFile{"file": {"besar.png", tooBig}}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("upload cover >5MB status=%d body=%v", status, body)
	}
	for _, pair := range []struct {
		id      string
		header  map[string]string
		payload []byte
	}{
		{yasinanID, headerA, png},
		{rapatID, headerA, png},
		{lombaID, headerA, png},
		{pengajianID, headerA, png},
	} {
		status, body = env.doMultipart(t, http.MethodPost, "/api/v1/kegiatan/"+pair.id+"/cover", nil, map[string]multipartFile{"file": {"cover.png", pair.payload}}, pair.header)
		if status != http.StatusOK {
			t.Fatalf("upload cover %s status=%d body=%v", pair.id, status, body)
		}
	}
	if dataMap(t, body)["cover_url"] != "/api/v1/kegiatan/"+pengajianID+"/cover" {
		t.Fatalf("cover_url internal tidak sesuai: %v", body)
	}
	status, coverBytes, coverResp := env.doRaw(t, http.MethodGet, coverPath, nil, headerA)
	if status != http.StatusOK || !bytes.Equal(coverBytes, png) || coverResp.Header.Get("Content-Type") != "image/png" || coverResp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("unduh cover internal status=%d type=%s body=%q", status, coverResp.Header.Get("Content-Type"), coverBytes)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan/"+yasinanID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("detail kegiatan manager status=%d body=%v", status, body)
	}
	detail := dataMap(t, body)
	rekap := detail["rekap"].(map[string]any)
	if rekap["total_warga"].(float64) != 2 || rekap["jumlah_belum_ditandai"].(float64) != 2 || len(rekap["belum_ditandai"].([]any)) != 2 {
		t.Fatalf("rekap awal tidak sesuai: %v", rekap)
	}
	wargaList := detail["warga"].([]any)
	if len(wargaList) != 2 {
		t.Fatalf("daftar warga absensi harus 2 penghuni aktif: %v", wargaList)
	}
	for _, raw := range wargaList {
		item := raw.(map[string]any)
		if item["user_id"] == u3 || item["user_id"] == u4 || item["status"] != nil {
			t.Fatalf("warga absensi tidak sesuai: %v", item)
		}
	}
	absensiPath := func(kegiatanID, userID string) string {
		return "/api/v1/kegiatan/" + kegiatanID + "/absensi/" + userID
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(yasinanID, u1), map[string]any{"status": "hadir"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "hadir" || dataMap(t, body)["user_id"] != u1 {
		t.Fatalf("upsert absensi hadir status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(yasinanID, u1), map[string]any{"status": "izin"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "izin" {
		t.Fatalf("upsert absensi ubah status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(yasinanID, u2), map[string]any{"status": "sakit"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "sakit" {
		t.Fatalf("upsert absensi sakit status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(yasinanID, u4), map[string]any{"status": "hadir"}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("absen pengguna bukan warga aktif status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(yasinanID, u3), map[string]any{"status": "hadir"}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("absen warga asrama lain status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(yasinanID, u1), map[string]any{"status": "bolos"}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("absen status invalid status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(kegiatanBID, u3), map[string]any{"status": "hadir"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("absen kegiatan B via asrama A status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/kegiatan/"+yasinanID+"/cover", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["cover_url"] != nil {
		t.Fatalf("hapus cover status=%d body=%v", status, body)
	}
	status, _, _ = env.doRaw(t, http.MethodGet, coverPath, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("cover terhapus harus 404 status=%d", status)
	}
	status, body = env.doMultipart(t, http.MethodPost, coverPath, nil, map[string]multipartFile{"file": {"cover.png", png}}, headerA)
	if status != http.StatusOK {
		t.Fatalf("upload ulang cover status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan/"+yasinanID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("detail setelah absensi status=%d body=%v", status, body)
	}
	detail = dataMap(t, body)
	rekap = detail["rekap"].(map[string]any)
	if rekap["hadir"].(float64) != 0 || rekap["izin"].(float64) != 1 || rekap["sakit"].(float64) != 1 || rekap["belum_ditandai"].([]any) == nil || rekap["jumlah_belum_ditandai"].(float64) != 0 {
		t.Fatalf("rekap setelah absensi tidak sesuai: %v", rekap)
	}
	if len(detail["absensi"].([]any)) != 2 {
		t.Fatalf("daftar absensi harus 2: %v", detail["absensi"])
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(yasinanID, u2), map[string]any{"status": "alpa"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "alpa" {
		t.Fatalf("upsert absensi alpa status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan/"+yasinanID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("detail setelah alpa status=%d body=%v", status, body)
	}
	rekapAlpa := dataMap(t, body)["rekap"].(map[string]any)
	if rekapAlpa["alpa"].(float64) != 1 || rekapAlpa["hadir"].(float64) != 0 || rekapAlpa["izin"].(float64) != 1 || rekapAlpa["sakit"].(float64) != 0 {
		t.Fatalf("rekap alpa tidak sesuai: %v", rekapAlpa)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(yasinanID, u2), map[string]any{"status": "hadir"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "hadir" {
		t.Fatalf("upsert absensi hadir u2 status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan/"+yasinanID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("detail akhir setelah absensi status=%d body=%v", status, body)
	}
	finalDetail := dataMap(t, body)
	finalRekap := finalDetail["rekap"].(map[string]any)
	if finalRekap["hadir"].(float64) != 1 || finalRekap["izin"].(float64) != 1 || finalRekap["sakit"].(float64) != 0 || finalRekap["alpa"].(float64) != 0 || finalRekap["jumlah_belum_ditandai"].(float64) != 0 {
		t.Fatalf("rekap akhir tidak sesuai: %v", finalRekap)
	}
	if len(finalDetail["absensi"].([]any)) != 2 {
		t.Fatalf("daftar absensi akhir harus 2: %v", finalDetail["absensi"])
	}

	login("kegiatan1@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("warga list kegiatan status=%d body=%v", status, body)
	}
	wargaItems := dataMap(t, body)["items"].([]any)
	if len(wargaItems) != 5 {
		t.Fatalf("warga A harus lihat 5 kegiatan A: %v", len(wargaItems))
	}
	for _, raw := range wargaItems {
		item := raw.(map[string]any)
		if item["asrama_id"] != asramaA {
			t.Fatalf("warga A menerima kegiatan asrama lain: %v", item)
		}
		if _, exists := item["rekap"]; exists {
			t.Fatalf("list warga tidak boleh berisi rekap: %v", item)
		}
		if item["id"] == yasinanID && item["kehadiran_saya"] != "izin" {
			t.Fatalf("kehadiran_saya Yasinan harus izin: %v", item)
		}
		if item["id"] != yasinanID && item["kehadiran_saya"] != nil {
			t.Fatalf("kehadiran_saya kegiatan lain harus null: %v", item)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan/"+yasinanID, nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("warga detail kegiatan status=%d body=%v", status, body)
	}
	wargaDetail := dataMap(t, body)
	if wargaDetail["kehadiran_saya"] != "izin" {
		t.Fatalf("detail warga kehadiran_saya=%v", wargaDetail["kehadiran_saya"])
	}
	for _, forbiddenKey := range []string{"rekap", "warga", "absensi", "created_by"} {
		if _, exists := wargaDetail[forbiddenKey]; exists {
			t.Fatalf("detail warga tidak boleh memuat %s: %v", forbiddenKey, wargaDetail)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan/"+kegiatanBID, nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga A detail kegiatan B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(yasinanID, u1), map[string]any{"status": "hadir"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tidak boleh menandai kehadiran status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+yasinanID, map[string]any{"nama": "Hack"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tidak boleh ubah kegiatan status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/kegiatan", map[string]any{"nama": "Hack", "tanggal": today, "waktu_mulai": "10:00"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tidak boleh buat kegiatan status=%d body=%v", status, body)
	}

	login("kegiatan3@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan", nil, headerB)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 1 || dataMap(t, body)["items"].([]any)[0].(map[string]any)["id"] != kegiatanBID {
		t.Fatalf("warga B hanya lihat kegiatan B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan/"+yasinanID, nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("warga B detail kegiatan A status=%d body=%v", status, body)
	}

	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan/"+kegiatanBID+"/cover", nil, headerA)
	if status != http.StatusNotFound && status != http.StatusForbidden {
		t.Fatalf("cover kegiatan B via asrama A harus ditolak status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan?q=Yasinan", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 1 {
		t.Fatalf("filter q kegiatan status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan?tanggal_dari="+future1+"&tanggal_sampai="+future3, nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 2 {
		t.Fatalf("filter tanggal kegiatan status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan?tampil_di_publik=true", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 4 {
		t.Fatalf("filter publik kegiatan status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan?tanggal_dari=bukan-tanggal", nil, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("filter tanggal invalid status=%d body=%v", status, body)
	}
	paged := dataMap(t, env.doJSONOK(t, http.MethodGet, "/api/v1/kegiatan?per_page=1&page=2", nil, headerA))
	if len(paged["items"].([]any)) != 1 || paged["meta"].(map[string]any)["total"].(float64) != 5 {
		t.Fatalf("pagination kegiatan tidak sesuai: %v", paged)
	}
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/kegiatan/"+yasinanID, nil, headerA)
	if status != http.StatusConflict {
		t.Fatalf("hapus kegiatan berabsensi harus 409 status=%d body=%v", status, body)
	}

	pengelolaA := register("pengelola-kegiatan-a@test.local")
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
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/roles/"+pengelolaRoleID+"/anggota", map[string]any{"user_id": pengelolaA}, headerA)
	if status != http.StatusOK {
		t.Fatalf("assign pengelola A status=%d body=%v", status, body)
	}
	login("pengelola-kegiatan-a@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/kegiatan/"+kegiatanBID, map[string]any{"nama": "Hack B"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A ubah kegiatan B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, absensiPath(kegiatanBID, u3), map[string]any{"status": "hadir"}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A absen kegiatan B status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/kegiatan", map[string]any{"nama": "Salah Asrama", "tanggal": today, "waktu_mulai": "10:00"}, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A buat di asrama B status=%d body=%v", status, body)
	}
	hapus := createKegiatan(headerA, map[string]any{"nama": "Akan Dihapus", "tanggal": past5, "waktu_mulai": "11:00"})
	hapusID := hapus["id"].(string)
	status, body, _ = env.doJSON(t, http.MethodDelete, "/api/v1/kegiatan/"+hapusID, nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["deleted"] != true {
		t.Fatalf("hapus kegiatan tanpa absensi status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan/"+hapusID, nil, headerA)
	if status != http.StatusNotFound {
		t.Fatalf("kegiatan terhapus harus 404 status=%d body=%v", status, body)
	}

	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/kegiatan?q=Yasinan", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 1 {
		t.Fatalf("filter q setelah update status=%d body=%v", status, body)
	}

	publicList := func(query string) (int, map[string]any) {
		request, err := http.NewRequest(http.MethodGet, env.server.URL+"/api/v1/public/kegiatan"+query, nil)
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
			_ = jsonUnmarshal(raw, &decoded)
		}
		return response.StatusCode, decoded
	}
	status, publicBody := publicList("")
	if status != http.StatusOK {
		t.Fatalf("public list status=%d body=%v", status, publicBody)
	}
	publicData := publicBody["data"].(map[string]any)
	publicItems := publicData["items"].([]any)
	if len(publicItems) != 4 {
		t.Fatalf("public list harus 4 kegiatan publik mendatang: %v", publicItems)
	}
	names := make([]string, 0, len(publicItems))
	for _, raw := range publicItems {
		item := raw.(map[string]any)
		names = append(names, item["nama"].(string))
		if item["asrama_nama"] == "" {
			t.Fatalf("public item harus berlabel asrama: %v", item)
		}
		for _, forbiddenKey := range []string{"created_by", "absensi", "user_id", "email", "cover_path", "tampil_di_publik"} {
			if _, exists := item[forbiddenKey]; exists {
				t.Fatalf("public item tidak boleh memuat %s: %v", forbiddenKey, item)
			}
		}
	}
	expectedNames := []string{"Yasinan Malam", "Tanpa Cover", "Kegiatan B", "Pengajian Publik"}
	for i := range expectedNames {
		if names[i] != expectedNames[i] {
			t.Fatalf("urutan public list = %v, want %v", names, expectedNames)
		}
	}
	if publicItems[3].(map[string]any)["cover_url"] != "/api/v1/public/kegiatan/"+pengajianID+"/cover" || publicItems[3].(map[string]any)["asrama_nama"] != "Asrama Kegiatan A" {
		t.Fatalf("public cover_url/label tidak sesuai: %v", publicItems[3])
	}
	if publicItems[2].(map[string]any)["asrama_nama"] != "Asrama Kegiatan B" {
		t.Fatalf("label asrama B tidak sesuai: %v", publicItems[2])
	}
	status, publicBody = publicList("?page=2&per_page=2")
	if status != http.StatusOK || len(publicBody["data"].(map[string]any)["items"].([]any)) != 2 || publicBody["data"].(map[string]any)["items"].([]any)[0].(map[string]any)["nama"] != "Kegiatan B" {
		t.Fatalf("pagination publik tidak sesuai: %v", publicBody)
	}
	request, _ := http.NewRequest(http.MethodGet, env.server.URL+"/api/v1/public/kegiatan/"+pengajianID+"/cover", nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("request cover publik: %v", err)
	}
	coverPublic, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || !bytes.Equal(coverPublic, png) || response.Header.Get("Content-Type") != "image/png" || response.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("cover publik status=%d type=%s body=%q", response.StatusCode, response.Header.Get("Content-Type"), coverPublic)
	}
	for _, id := range []string{rapatID, lombaID, tanpaCoverID, "00000000-0000-0000-0000-000000000000", "bukan-uuid"} {
		request, _ := http.NewRequest(http.MethodGet, env.server.URL+"/api/v1/public/kegiatan/"+id+"/cover", nil)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatalf("request cover non-publik: %v", err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("cover non-publik %s harus 404: status=%d", id, response.StatusCode)
		}
	}
	request, _ = http.NewRequest(http.MethodPost, env.server.URL+"/api/v1/public/kegiatan", nil)
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("request mutasi publik: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode < 400 {
		t.Fatalf("mutasi publik tidak boleh tersedia: status=%d", response.StatusCode)
	}

	rateLimited := false
	for i := 0; i < 70; i++ {
		status, body, resp := env.doJSON(t, http.MethodGet, "/api/v1/public/kegiatan", nil, nil)
		if status == http.StatusTooManyRequests {
			if errorCode(body) != "RATE_LIMITED" || resp.Header.Get("Retry-After") == "" {
				t.Fatalf("respons rate limit tidak sesuai: status=%d body=%v retry=%q", status, body, resp.Header.Get("Retry-After"))
			}
			rateLimited = true
			break
		}
	}
	if !rateLimited {
		t.Fatal("rate limit endpoint publik tidak tercapai")
	}

	var createAudit, updateAudit, deleteAudit, absensiAudit int64
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "kegiatan.create").Count(&createAudit).Error; err != nil {
		t.Fatalf("hitung audit create: %v", err)
	}
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "kegiatan.update").Count(&updateAudit).Error; err != nil {
		t.Fatalf("hitung audit update: %v", err)
	}
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "kegiatan.delete").Count(&deleteAudit).Error; err != nil {
		t.Fatalf("hitung audit delete: %v", err)
	}
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "absensi.upsert").Count(&absensiAudit).Error; err != nil {
		t.Fatalf("hitung audit absensi: %v", err)
	}
	if createAudit != 7 || deleteAudit != 1 || absensiAudit != 5 || updateAudit < 5 {
		t.Fatalf("audit kegiatan create=%d update=%d delete=%d absensi=%d", createAudit, updateAudit, deleteAudit, absensiAudit)
	}
	var updates []audit.Log
	if err := env.db.Where("aksi = ?", "kegiatan.update").Find(&updates).Error; err != nil {
		t.Fatalf("membaca audit update: %v", err)
	}
	foundToggle := false
	for i := range updates {
		if _, exists := updates[i].Detail["previous_tampil_di_publik"]; exists {
			foundToggle = true
		}
	}
	if !foundToggle {
		t.Fatal("audit perubahan tampil_di_publik tidak tercatat")
	}
}

func jsonUnmarshal(raw []byte, target any) error {
	return json.Unmarshal(raw, target)
}

func (e *testEnvironment) doJSONOK(t *testing.T, method, path string, payload any, headers map[string]string) map[string]any {
	t.Helper()
	status, body, _ := e.doJSON(t, method, path, payload, headers)
	if status != http.StatusOK {
		t.Fatalf("%s %s status=%d body=%v", method, path, status, body)
	}
	return body
}
