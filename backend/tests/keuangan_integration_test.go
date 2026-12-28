//go:build integration

package tests

import (
	"bytes"
	"context"
	"net/http"
	"testing"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/modules/warga"
)

func TestKeuanganIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	login := func(email, password string) {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": email, "password": password}, nil)
		if status != http.StatusOK {
			t.Fatalf("login %s status=%d body=%v", email, status, body)
		}
	}
	login(testSuperAdminEmail, testSuperAdminPassword)
	createAsrama := func(nama, periode string, nominal int64, tgl int) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas", map[string]any{
			"nama": nama, "jenis": "putra", "alamat": "Batam", "iuran_nominal": nominal,
			"periode_tagihan": periode, "tanggal_jatuh_tempo": tgl,
			"wajib_status_pelajar": false,
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("buat asrama %s status=%d body=%v", nama, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	asramaA := createAsrama("Asrama Keuangan A", "bulanan", 50000, 10)
	asramaB := createAsrama("Asrama Keuangan B", "semesteran", 40000, 5)
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}
	createKamar := func(header map[string]string, kode string, kapasitas int) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": kapasitas}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA := createKamar(headerA, "K-A", 5)
	kamarB := createKamar(headerB, "K-B", 5)
	register := func(email string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": email, "email": email, "password": "rahasia12345", "jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	u1 := register("keuangan1@test.local")
	u2 := register("keuangan2@test.local")
	u3 := register("keuangan3@test.local")
	checkIn := func(target, kamarID string, header map[string]string) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+target+"/check-in", map[string]any{"kamar_id": kamarID}, header)
		if status != http.StatusOK {
			t.Fatalf("check-in %s status=%d body=%v", target, status, body)
		}
	}
	checkIn(u1, kamarA, headerA)
	checkIn(u2, kamarB, headerB)
	checkIn(u3, kamarA, headerA)

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("memuat Asia/Jakarta: %v", err)
	}
	now := time.Date(2026, 12, 15, 3, 0, 0, 0, time.UTC)
	created, err := keuangan.GenerateTagihan(context.Background(), env.db, now, loc)
	if err != nil || created != 3 {
		t.Fatalf("generate pertama created=%d err=%v", created, err)
	}
	created, err = keuangan.GenerateTagihan(context.Background(), env.db, now, loc)
	if err != nil || created != 0 {
		t.Fatalf("generate ulang harus idempoten created=%d err=%v", created, err)
	}
	if err := env.db.Model(&asrama.Asrama{}).Where("id = ?", uuidMust(t, asramaA)).Update("iuran_nominal", 60000).Error; err != nil {
		t.Fatalf("ubah iuran asrama: %v", err)
	}
	created, err = keuangan.GenerateTagihan(context.Background(), env.db, now, loc)
	if err != nil || created != 0 {
		t.Fatalf("generate setelah ubah iuran created=%d err=%v", created, err)
	}
	var penghuniU1 warga.Penghuni
	if err := env.db.Where("user_id = ?", uuidMust(t, u1)).First(&penghuniU1).Error; err != nil {
		t.Fatalf("membaca penghuni u1: %v", err)
	}
	var tagihanList []keuangan.Tagihan
	if err := env.db.Where("penghuni_id = ?", penghuniU1.ID).Find(&tagihanList).Error; err != nil {
		t.Fatalf("membaca tagihan u1: %v", err)
	}
	var tagihanA keuangan.Tagihan
	for i := range tagihanList {
		if tagihanList[i].Periode == "2026-12" {
			tagihanA = tagihanList[i]
		}
	}
	if tagihanA.ID.String() == "" || tagihanA.Nominal != 50000 || tagihanA.JatuhTempo.Format("2006-01-02") != "2026-12-10" || tagihanA.Status != keuangan.StatusTagihanUnpaid {
		t.Fatalf("tagihan A tidak sesuai snapshot/periode/jatuh tempo: %+v", tagihanA)
	}
	var penghuniU2 warga.Penghuni
	if err := env.db.Where("user_id = ?", uuidMust(t, u2)).First(&penghuniU2).Error; err != nil {
		t.Fatalf("membaca penghuni u2: %v", err)
	}
	var tagihanB keuangan.Tagihan
	if err := env.db.Where("penghuni_id = ?", penghuniU2.ID).First(&tagihanB).Error; err != nil {
		t.Fatalf("membaca tagihan u2: %v", err)
	}
	if tagihanB.Periode != "2026-S2" || tagihanB.Nominal != 40000 || tagihanB.JatuhTempo.Format("2006-01-02") != "2026-12-05" {
		t.Fatalf("tagihan B tidak sesuai: %+v", tagihanB)
	}

	login("keuangan1@test.local", "rahasia12345")
	status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/tagihan", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("warga lihat tagihan status=%d body=%v", status, body)
	}
	items := dataMap(t, body)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("warga1 harus melihat 1 tagihan miliknya: %v", items)
	}
	tagihanItem := items[0].(map[string]any)
	if tagihanItem["id"] != tagihanA.ID.String() || tagihanItem["nominal"].(float64) != 50000 || tagihanItem["jatuh_tempo"] != "2026-12-10" || tagihanItem["periode"] != "2026-12" {
		t.Fatalf("tagihan warga1 tidak sesuai: %v", tagihanItem)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tagihan", nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("warga1 tidak boleh akses asrama B: status=%d body=%v", status, body)
	}

	png := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, []byte("bukti-pembayaran")...)
	uploadPath := "/api/v1/tagihan/" + tagihanA.ID.String() + "/pembayaran"
	status, body = env.doMultipart(t, http.MethodPost, uploadPath, map[string]string{"catatan": "transfer"}, map[string]multipartFile{"file": {"bukti.txt", []byte("bukan gambar")}}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("upload format salah status=%d body=%v", status, body)
	}
	tooBig := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 5*1024*1024)...)
	status, body = env.doMultipart(t, http.MethodPost, uploadPath, nil, map[string]multipartFile{"file": {"besar.png", tooBig}}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("upload >5MB status=%d body=%v", status, body)
	}
	status, body = env.doMultipart(t, http.MethodPost, uploadPath, map[string]string{"catatan": "transfer"}, map[string]multipartFile{"file": {"bukti.png", png}}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("upload bukti valid status=%d body=%v", status, body)
	}
	payment := dataMap(t, body)
	paymentID := payment["id"].(string)
	if payment["status"] != keuangan.StatusPembayaranPending || payment["tagihan_status"] != keuangan.StatusTagihanPendingVerification || payment["nominal"].(float64) != 50000 || payment["download_url"] != "/api/v1/pembayaran/"+paymentID+"/bukti" {
		t.Fatalf("pembayaran upload tidak sesuai: %v", payment)
	}
	filename, ok := payment["file_path"]
	if ok {
		t.Fatalf("file_path tidak boleh diekspos: %v", filename)
	}
	status, body = env.doMultipart(t, http.MethodPost, uploadPath, nil, map[string]multipartFile{"file": {"bukti.png", png}}, headerA)
	if status != http.StatusConflict || errorCode(body) != "CONFLICT" {
		t.Fatalf("upload ganda saat pending status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tagihan", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["items"].([]any)[0].(map[string]any)["status"] != keuangan.StatusTagihanPendingVerification {
		t.Fatalf("status tagihan setelah upload status=%d body=%v", status, body)
	}

	login("keuangan3@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tagihan", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 1 {
		t.Fatalf("warga3 lihat tagihan status=%d body=%v", status, body)
	}
	status, body = env.doMultipart(t, http.MethodPost, uploadPath, nil, map[string]multipartFile{"file": {"bukti.png", png}}, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga lain upload tagihan orang status=%d body=%v", status, body)
	}
	status, _, _ = env.doRaw(t, http.MethodGet, "/api/v1/pembayaran/"+paymentID+"/bukti", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga lain unduh bukti status=%d", status)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pembayaran", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tidak boleh lihat antrean pembayaran status=%d body=%v", status, body)
	}

	login("keuangan1@test.local", "rahasia12345")
	status, downloadBody, downloadResp := env.doRaw(t, http.MethodGet, "/api/v1/pembayaran/"+paymentID+"/bukti", nil, headerA)
	if status != http.StatusOK || !bytes.Equal(downloadBody, png) || downloadResp.Header.Get("Content-Type") != "image/png" || downloadResp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("unduh bukti pemilik status=%d type=%s body=%q", status, downloadResp.Header.Get("Content-Type"), downloadBody)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pembayaran", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga tidak boleh lihat antrean status=%d body=%v", status, body)
	}

	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pembayaran", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 1 {
		t.Fatalf("antrean pending A status=%d body=%v", status, body)
	}
	status, _, _ = env.doRaw(t, http.MethodGet, "/api/v1/pembayaran/"+paymentID+"/bukti", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("super unduh bukti dengan header A status=%d", status)
	}
	status, _, _ = env.doRaw(t, http.MethodGet, "/api/v1/pembayaran/"+paymentID+"/bukti", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("super mode semua asrama unduh bukti status=%d", status)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pembayaran/"+paymentID+"/reject", map[string]any{}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("reject tanpa catatan status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pembayaran/"+paymentID+"/reject", map[string]any{"catatan": "Nominal tidak sesuai"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != keuangan.StatusPembayaranRejected || dataMap(t, body)["tagihan_status"] != keuangan.StatusTagihanUnpaid || dataMap(t, body)["catatan_verifikasi"] != "Nominal tidak sesuai" {
		t.Fatalf("reject pembayaran status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pembayaran/"+paymentID+"/verify", nil, headerA)
	if status != http.StatusConflict {
		t.Fatalf("verify pembayaran rejected status=%d body=%v", status, body)
	}

	login("keuangan1@test.local", "rahasia12345")
	pdf := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n%%EOF\n")
	status, body = env.doMultipart(t, http.MethodPost, uploadPath, map[string]string{"catatan": "upload ulang"}, map[string]multipartFile{"file": {"bukti.pdf", pdf}}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("upload ulang setelah reject status=%d body=%v", status, body)
	}
	secondPayment := dataMap(t, body)
	secondPaymentID := secondPayment["id"].(string)
	if secondPaymentID == paymentID || secondPayment["status"] != keuangan.StatusPembayaranPending || secondPayment["tagihan_status"] != keuangan.StatusTagihanPendingVerification {
		t.Fatalf("pembayaran baru tidak sesuai: %v", secondPayment)
	}
	_, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tagihan", nil, headerA)
	tagihanAfterUpload := dataMap(t, body)["items"].([]any)[0].(map[string]any)
	if len(tagihanAfterUpload["pembayaran"].([]any)) != 2 {
		t.Fatalf("riwayat pembayaran harus 2: %v", tagihanAfterUpload["pembayaran"])
	}

	login("keuangan2@test.local", "rahasia12345")
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/tagihan/"+tagihanB.ID.String()+"/pembayaran", nil, map[string]multipartFile{"file": {"b.png", png}}, headerB)
	if status != http.StatusCreated {
		t.Fatalf("upload pembayaran B status=%d body=%v", status, body)
	}
	paymentBID := dataMap(t, body)["id"].(string)
	status, _, _ = env.doRaw(t, http.MethodGet, "/api/v1/pembayaran/"+secondPaymentID+"/bukti", nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("warga B unduh bukti A status=%d", status)
	}

	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pembayaran/"+secondPaymentID+"/verify", nil, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("verify mode semua asrama harus minta pilih asrama status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pembayaran/"+paymentBID+"/verify", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("verify pembayaran B via asrama A status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pembayaran/"+secondPaymentID+"/verify", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != keuangan.StatusPembayaranVerified || dataMap(t, body)["tagihan_status"] != keuangan.StatusTagihanPaid || dataMap(t, body)["verified_by"] == nil || dataMap(t, body)["verified_at"] == nil {
		t.Fatalf("verify pembayaran status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pembayaran/"+secondPaymentID+"/verify", nil, headerA)
	if status != http.StatusConflict {
		t.Fatalf("verify ganda status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pembayaran/"+secondPaymentID+"/reject", map[string]any{"catatan": "telat"}, headerA)
	if status != http.StatusConflict {
		t.Fatalf("reject pembayaran verified status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pembayaran", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 0 {
		t.Fatalf("antrean pending A harus kosong setelah verify: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pembayaran?status=verified", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 1 {
		t.Fatalf("filter verified status=%d body=%v", status, body)
	}

	login("keuangan1@test.local", "rahasia12345")
	status, body = env.doMultipart(t, http.MethodPost, uploadPath, nil, map[string]multipartFile{"file": {"bukti.png", png}}, headerA)
	if status != http.StatusConflict {
		t.Fatalf("upload pada tagihan paid status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/tagihan?status=paid", nil, headerA)
	if status != http.StatusOK || len(dataMap(t, body)["items"].([]any)) != 1 {
		t.Fatalf("filter tagihan paid status=%d body=%v", status, body)
	}

	var payments []keuangan.Pembayaran
	if err := env.db.Where("tagihan_id = ?", tagihanA.ID).Find(&payments).Error; err != nil {
		t.Fatalf("membaca pembayaran tersimpan: %v", err)
	}
	if len(payments) != 2 {
		t.Fatalf("pembayaran tidak boleh di-hard-delete, tersimpan=%d", len(payments))
	}
	var auditCount int64
	if err := env.db.Model(&audit.Log{}).Where("aksi IN ?", []string{"pembayaran.upload", "pembayaran.verify", "pembayaran.reject"}).Count(&auditCount).Error; err != nil || auditCount != 5 {
		t.Fatalf("audit keuangan count=%d err=%v", auditCount, err)
	}
	var uploadAudit audit.Log
	if err := env.db.Where("aksi = ?", "pembayaran.upload").First(&uploadAudit).Error; err != nil {
		t.Fatalf("membaca audit upload: %v", err)
	}
	if _, exists := uploadAudit.Detail["file_path"]; exists {
		t.Fatalf("audit tidak boleh memuat file_path: %v", uploadAudit.Detail)
	}
}
