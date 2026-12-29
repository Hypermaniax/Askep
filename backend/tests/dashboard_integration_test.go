//go:build integration

package tests

import (
	"net/http"
	"net/http/cookiejar"
	"testing"
	"time"

	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kegiatan"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
)

func TestDashboardIntegration(t *testing.T) {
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
			"syarat_asal_daerah": "Batam", "pendaftaran_dibuka": true, "dokumen_wajib": []string{},
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("buat asrama %s status=%d body=%v", nama, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	asramaA := createAsrama("Asrama Dash A")
	asramaB := createAsrama("Asrama Dash B")
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}
	createKamar := func(header map[string]string, kode string, kapasitas int, active bool) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": kapasitas, "is_active": active}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA1 := createKamar(headerA, "A1", 2, true)
	kamarA2 := createKamar(headerA, "A2", 1, true)
	_ = createKamar(headerA, "A3", 5, false)
	kamarB1 := createKamar(headerB, "B1", 4, true)
	register := func(email string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": email, "email": email, "password": "rahasia12345", "jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	wargaA1 := register("dash-warga-a1@test.local")
	wargaA2 := register("dash-warga-a2@test.local")
	wargaA3 := register("dash-warga-a3@test.local")
	wargaB1 := register("dash-warga-b1@test.local")
	checkIn := func(userID, kamarID string, header map[string]string) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+userID+"/check-in", map[string]any{"kamar_id": kamarID}, header)
		if status != http.StatusOK {
			t.Fatalf("check-in %s status=%d body=%v", userID, status, body)
		}
	}
	checkIn(wargaA1, kamarA1, headerA)
	checkIn(wargaA2, kamarA1, headerA)
	checkIn(wargaA3, kamarA2, headerA)
	checkIn(wargaB1, kamarB1, headerB)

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
	pengelolaA := register("dash-pengelola-a@test.local")
	pengelolaB := register("dash-pengelola-b@test.local")
	assignPengelola(asramaA, pengelolaA, headerA)
	assignPengelola(asramaB, pengelolaB, headerB)

	status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/menus", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("list menu status=%d body=%v", status, body)
	}
	var dashboardMenuID string
	for _, raw := range body["data"].([]any) {
		item := raw.(map[string]any)
		if item["kode"] == "dashboard" {
			dashboardMenuID = item["id"].(string)
		}
	}
	if dashboardMenuID == "" {
		t.Fatal("menu dashboard tidak ditemukan")
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/asramas/"+asramaA+"/roles", map[string]any{
		"nama": "Hanya Dashboard", "slug": "hanya_dashboard",
	}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat role hanya dashboard status=%d body=%v", status, body)
	}
	dashboardRoleID := dataMap(t, body)["id"].(string)
	status, body, _ = env.doJSON(t, http.MethodPut, "/api/v1/roles/"+dashboardRoleID+"/menus", map[string]any{
		"menus": []map[string]any{{"menu_id": dashboardMenuID, "can_view": true}},
	}, headerA)
	if status != http.StatusOK {
		t.Fatalf("set menu role dashboard status=%d body=%v", status, body)
	}
	dashOnly := register("dash-only@test.local")
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/roles/"+dashboardRoleID+"/anggota", map[string]any{"user_id": dashOnly}, headerA)
	if status != http.StatusOK {
		t.Fatalf("assign role dashboard status=%d body=%v", status, body)
	}

	findPenghuni := func(asramaID, userID string) warga.Penghuni {
		t.Helper()
		var item warga.Penghuni
		if err := env.db.Where("asrama_id = ? AND user_id = ? AND status = ?", uuidMust(t, asramaID), uuidMust(t, userID), warga.StatusPenghuniAktif).First(&item).Error; err != nil {
			t.Fatalf("membaca penghuni %s: %v", userID, err)
		}
		return item
	}
	pA1 := findPenghuni(asramaA, wargaA1)
	pA2 := findPenghuni(asramaA, wargaA2)
	pA3 := findPenghuni(asramaA, wargaA3)
	pB1 := findPenghuni(asramaB, wargaB1)
	var superUser auth.User
	if err := env.db.Where("email = ?", testSuperAdminEmail).First(&superUser).Error; err != nil {
		t.Fatalf("membaca super admin: %v", err)
	}
	dueDate := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	tagihanA1Unpaid := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), PenghuniID: pA1.ID, Periode: "2026-01", Nominal: 100000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanUnpaid}
	tagihanA1Paid := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), PenghuniID: pA1.ID, Periode: "2026-02", Nominal: 100000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanPaid}
	tagihanA2Unpaid := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), PenghuniID: pA2.ID, Periode: "2026-01", Nominal: 100000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanUnpaid}
	tagihanA2Pending := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), PenghuniID: pA2.ID, Periode: "2026-02", Nominal: 100000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanPendingVerification}
	tagihanA3Unpaid := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), PenghuniID: pA3.ID, Periode: "2026-01", Nominal: 100000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanUnpaid}
	tagihanB1Pending := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaB), PenghuniID: pB1.ID, Periode: "2026-01", Nominal: 100000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanPendingVerification}
	if err := env.db.Create(&[]keuangan.Tagihan{tagihanA1Unpaid, tagihanA1Paid, tagihanA2Unpaid, tagihanA2Pending, tagihanA3Unpaid, tagihanB1Pending}).Error; err != nil {
		t.Fatalf("membuat tagihan dashboard: %v", err)
	}
	pembayaran := []keuangan.Pembayaran{
		{ID: uuid.New(), TagihanID: tagihanA1Unpaid.ID, Nominal: 100000, FilePath: "a1", NamaAsli: "a1.png", Mime: "image/png", UkuranBytes: 1, Status: keuangan.StatusPembayaranPending},
		{ID: uuid.New(), TagihanID: tagihanA2Pending.ID, Nominal: 100000, FilePath: "a2", NamaAsli: "a2.png", Mime: "image/png", UkuranBytes: 1, Status: keuangan.StatusPembayaranPending},
		{ID: uuid.New(), TagihanID: tagihanA3Unpaid.ID, Nominal: 100000, FilePath: "a3", NamaAsli: "a3.png", Mime: "image/png", UkuranBytes: 1, Status: keuangan.StatusPembayaranVerified},
		{ID: uuid.New(), TagihanID: tagihanB1Pending.ID, Nominal: 100000, FilePath: "b1", NamaAsli: "b1.png", Mime: "image/png", UkuranBytes: 1, Status: keuangan.StatusPembayaranPending},
		{ID: uuid.New(), TagihanID: tagihanB1Pending.ID, Nominal: 100000, FilePath: "b2", NamaAsli: "b2.png", Mime: "image/png", UkuranBytes: 1, Status: keuangan.StatusPembayaranRejected},
	}
	if err := env.db.Create(&pembayaran).Error; err != nil {
		t.Fatalf("membuat pembayaran dashboard: %v", err)
	}
	inventarisItems := []inventaris.Inventaris{
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Kasur A", Kategori: "Furniture", Jumlah: 1, Kondisi: inventaris.KondisiBaik},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Lemari A", Kategori: "Furniture", Jumlah: 1, Kondisi: inventaris.KondisiRusakRingan},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Kipas A", Kategori: "Elektronik", Jumlah: 1, Kondisi: inventaris.KondisiRusakBerat},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaB), Nama: "Kasur B", Kategori: "Furniture", Jumlah: 1, Kondisi: inventaris.KondisiRusakRingan},
	}
	if err := env.db.Create(&inventarisItems).Error; err != nil {
		t.Fatalf("membuat inventaris dashboard: %v", err)
	}
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("memuat Asia/Jakarta: %v", err)
	}
	nowLocal := time.Now().In(loc)
	today := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, loc)
	kegiatanItems := []kegiatan.Kegiatan{
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Kegiatan A Hari Ini", Tanggal: today, WaktuMulai: "10:00", CreatedBy: superUser.ID},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Kegiatan A Nanti", Tanggal: today.AddDate(0, 0, 2), WaktuMulai: "10:00", CreatedBy: superUser.ID},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Kegiatan A Lampau", Tanggal: today.AddDate(0, 0, -1), WaktuMulai: "10:00", CreatedBy: superUser.ID},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaB), Nama: "Kegiatan B Nanti", Tanggal: today.AddDate(0, 0, 1), WaktuMulai: "10:00", CreatedBy: superUser.ID},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaB), Nama: "Kegiatan B Lampau", Tanggal: today.AddDate(0, 0, -2), WaktuMulai: "10:00", CreatedBy: superUser.ID},
	}
	if err := env.db.Create(&kegiatanItems).Error; err != nil {
		t.Fatalf("membuat kegiatan dashboard: %v", err)
	}

	submitPendaftaran := func(email, asramaID, catatan string) (string, string) {
		t.Helper()
		userID := register(email)
		as(email, "rahasia12345")
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/pendaftaran", map[string]any{
			"asrama_id": asramaID, "alamat": "Batam Centre", "catatan": catatan,
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("submit pendaftaran %s status=%d body=%v", email, status, body)
		}
		return userID, dataMap(t, body)["id"].(string)
	}
	_, _ = submitPendaftaran("dash-calon-pending-a@test.local", asramaA, "Tolong diterima A")
	_, _ = submitPendaftaran("dash-calon-pending-b@test.local", asramaB, "Tolong diterima B")
	_, rejectedPendaftaranID := submitPendaftaran("dash-calon-rejected@test.local", asramaA, "Akan ditolak")
	register("dash-calon-none@test.local")

	as("dash-calon-pending-a@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/dashboard", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("dashboard calon pending A status=%d body=%v", status, body)
	}
	calonDash := dataMap(t, body)
	if calonDash["mode"] != "calon_warga" {
		t.Fatalf("mode calon pending A salah: %v", calonDash)
	}
	calonPendaftaran := calonDash["pendaftaran"].(map[string]any)
	if calonPendaftaran["status"] != "pending" || calonPendaftaran["asrama_id"] != asramaA || calonPendaftaran["asrama_nama"] != "Asrama Dash A" || calonPendaftaran["catatan"] != "Tolong diterima A" {
		t.Fatalf("status calon pending A salah: %v", calonPendaftaran)
	}
	if _, exists := calonDash["ringkasan"]; exists {
		t.Fatalf("dashboard calon tidak boleh memuat ringkasan: %v", calonDash)
	}
	if _, exists := calonDash["asrama"]; exists {
		t.Fatalf("dashboard calon tidak boleh memuat asrama: %v", calonDash)
	}

	as("dash-calon-none@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/dashboard", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["mode"] != "calon_warga" {
		t.Fatalf("dashboard calon tanpa pendaftaran status=%d body=%v", status, body)
	}
	if _, exists := dataMap(t, body)["pendaftaran"]; exists {
		t.Fatalf("calon tanpa pendaftaran tidak boleh memuat pendaftaran: %v", dataMap(t, body))
	}

	as(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pendaftaran/"+rejectedPendaftaranID+"/reject", map[string]any{"alasan_penolakan": "Dokumen kurang"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "rejected" {
		t.Fatalf("reject pendaftaran calon status=%d body=%v", status, body)
	}
	as("dash-calon-rejected@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/dashboard", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("dashboard calon rejected status=%d body=%v", status, body)
	}
	rejectedDash := dataMap(t, body)
	if rejectedDash["mode"] != "calon_warga" {
		t.Fatalf("mode calon rejected salah: %v", rejectedDash)
	}
	rejectedStatus := rejectedDash["pendaftaran"].(map[string]any)
	if rejectedStatus["status"] != "rejected" || rejectedStatus["alasan_penolakan"] != "Dokumen kurang" || rejectedStatus["catatan"] != "Akan ditolak" {
		t.Fatalf("status calon rejected salah: %v", rejectedStatus)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/dashboard", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("calon rejected pilih asrama status=%d body=%v", status, body)
	}

	assertNum := func(ringkasan map[string]any, key string, expected float64, label string) {
		t.Helper()
		value, exists := ringkasan[key]
		if !exists {
			t.Fatalf("%s: metric %s tidak ada: %v", label, key, ringkasan)
		}
		number, ok := value.(float64)
		if !ok || number != expected {
			t.Fatalf("%s: metric %s=%v, harus %v", label, key, value, expected)
		}
	}
	assertAbsent := func(ringkasan map[string]any, label string, keys ...string) {
		t.Helper()
		for _, key := range keys {
			if _, exists := ringkasan[key]; exists {
				t.Fatalf("%s: metric %s tidak boleh ada: %v", label, key, ringkasan)
			}
		}
	}
	assertRingkasanA := func(ringkasan map[string]any, label string) {
		t.Helper()
		if len(ringkasan) != 11 {
			t.Fatalf("%s: jumlah metric harus 11: %v", label, ringkasan)
		}
		assertNum(ringkasan, "pendaftaran_pending", 1, label)
		assertNum(ringkasan, "penghuni_aktif", 3, label)
		assertNum(ringkasan, "kamar_aktif", 2, label)
		assertNum(ringkasan, "kamar_terpakai", 2, label)
		assertNum(ringkasan, "kapasitas_kamar", 3, label)
		assertNum(ringkasan, "penghuni_berkamar", 3, label)
		assertNum(ringkasan, "tagihan_belum_lunas", 4, label)
		if ringkasan["cakupan_tagihan"] != "asrama" {
			t.Fatalf("%s: cakupan_tagihan=%v", label, ringkasan["cakupan_tagihan"])
		}
		assertNum(ringkasan, "pembayaran_pending", 2, label)
		assertNum(ringkasan, "inventaris_rusak", 2, label)
		assertNum(ringkasan, "kegiatan_terdekat", 2, label)
	}
	assertRingkasanB := func(ringkasan map[string]any, label string) {
		t.Helper()
		if len(ringkasan) != 11 {
			t.Fatalf("%s: jumlah metric harus 11: %v", label, ringkasan)
		}
		assertNum(ringkasan, "pendaftaran_pending", 1, label)
		assertNum(ringkasan, "penghuni_aktif", 1, label)
		assertNum(ringkasan, "kamar_aktif", 1, label)
		assertNum(ringkasan, "kamar_terpakai", 1, label)
		assertNum(ringkasan, "kapasitas_kamar", 4, label)
		assertNum(ringkasan, "penghuni_berkamar", 1, label)
		assertNum(ringkasan, "tagihan_belum_lunas", 1, label)
		if ringkasan["cakupan_tagihan"] != "asrama" {
			t.Fatalf("%s: cakupan_tagihan=%v", label, ringkasan["cakupan_tagihan"])
		}
		assertNum(ringkasan, "pembayaran_pending", 1, label)
		assertNum(ringkasan, "inventaris_rusak", 1, label)
		assertNum(ringkasan, "kegiatan_terdekat", 1, label)
	}
	getDashboard := func(header map[string]string, expectedStatus int) map[string]any {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/dashboard", nil, header)
		if status != expectedStatus {
			t.Fatalf("dashboard %v status=%d body=%v", header, status, body)
		}
		if expectedStatus != http.StatusOK {
			return nil
		}
		return dataMap(t, body)
	}

	as(testSuperAdminEmail, testSuperAdminPassword)
	dashA := getDashboard(headerA, http.StatusOK)
	if dashA["mode"] != "asrama" {
		t.Fatalf("mode dashboard A salah: %v", dashA)
	}
	infoA := dashA["asrama"].(map[string]any)
	if infoA["id"] != asramaA || infoA["nama"] != "Asrama Dash A" || infoA["jenis"] != "putra" {
		t.Fatalf("info asrama A salah: %v", infoA)
	}
	assertRingkasanA(dashA["ringkasan"].(map[string]any), "super A")
	dashB := getDashboard(headerB, http.StatusOK)
	if dashB["mode"] != "asrama" {
		t.Fatalf("mode dashboard B salah: %v", dashB)
	}
	infoB := dashB["asrama"].(map[string]any)
	if infoB["id"] != asramaB || infoB["nama"] != "Asrama Dash B" {
		t.Fatalf("info asrama B salah: %v", infoB)
	}
	assertRingkasanB(dashB["ringkasan"].(map[string]any), "super B")

	dashAll := getDashboard(nil, http.StatusOK)
	if dashAll["mode"] != "semua_asrama" {
		t.Fatalf("mode dashboard semua asrama salah: %v", dashAll)
	}
	if _, exists := dashAll["asrama"]; exists {
		t.Fatalf("mode semua asrama tidak boleh memuat asrama tunggal: %v", dashAll)
	}
	perAsrama := dashAll["per_asrama"].([]any)
	if len(perAsrama) != 2 {
		t.Fatalf("per_asrama harus 2: %v", perAsrama)
	}
	firstPer := perAsrama[0].(map[string]any)
	secondPer := perAsrama[1].(map[string]any)
	if firstPer["asrama"].(map[string]any)["id"] != asramaA || secondPer["asrama"].(map[string]any)["id"] != asramaB {
		t.Fatalf("urutan per_asrama salah: %v", perAsrama)
	}
	assertRingkasanA(firstPer["ringkasan"].(map[string]any), "per_asrama A")
	assertRingkasanB(secondPer["ringkasan"].(map[string]any), "per_asrama B")
	aggregate := dashAll["ringkasan"].(map[string]any)
	if len(aggregate) != 11 {
		t.Fatalf("aggregate metric harus 11: %v", aggregate)
	}
	assertNum(aggregate, "pendaftaran_pending", 2, "aggregate")
	assertNum(aggregate, "penghuni_aktif", 4, "aggregate")
	assertNum(aggregate, "kamar_aktif", 3, "aggregate")
	assertNum(aggregate, "kamar_terpakai", 3, "aggregate")
	assertNum(aggregate, "kapasitas_kamar", 7, "aggregate")
	assertNum(aggregate, "penghuni_berkamar", 4, "aggregate")
	assertNum(aggregate, "tagihan_belum_lunas", 5, "aggregate")
	if aggregate["cakupan_tagihan"] != "asrama" {
		t.Fatalf("aggregate cakupan_tagihan salah: %v", aggregate["cakupan_tagihan"])
	}
	assertNum(aggregate, "pembayaran_pending", 3, "aggregate")
	assertNum(aggregate, "inventaris_rusak", 3, "aggregate")
	assertNum(aggregate, "kegiatan_terdekat", 3, "aggregate")

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/dashboard", nil, map[string]string{"X-Asrama-Id": "bukan-uuid"})
	if status != http.StatusBadRequest {
		t.Fatalf("header asrama invalid status=%d body=%v", status, body)
	}

	as("dash-pengelola-a@test.local", "rahasia12345")
	assertRingkasanA(getDashboard(headerA, http.StatusOK)["ringkasan"].(map[string]any), "pengelola A")
	getDashboard(headerB, http.StatusForbidden)
	getDashboard(nil, http.StatusBadRequest)
	as("dash-pengelola-b@test.local", "rahasia12345")
	assertRingkasanB(getDashboard(headerB, http.StatusOK)["ringkasan"].(map[string]any), "pengelola B")

	as("dash-warga-a1@test.local", "rahasia12345")
	wargaDashA := getDashboard(headerA, http.StatusOK)
	if wargaDashA["mode"] != "asrama" {
		t.Fatalf("mode dashboard warga salah: %v", wargaDashA)
	}
	wargaRingkasanA := wargaDashA["ringkasan"].(map[string]any)
	if len(wargaRingkasanA) != 3 {
		t.Fatalf("ringkasan warga A harus 3 metric: %v", wargaRingkasanA)
	}
	assertNum(wargaRingkasanA, "tagihan_belum_lunas", 1, "warga A")
	if wargaRingkasanA["cakupan_tagihan"] != "pribadi" {
		t.Fatalf("cakupan_tagihan warga A harus pribadi: %v", wargaRingkasanA["cakupan_tagihan"])
	}
	assertNum(wargaRingkasanA, "kegiatan_terdekat", 2, "warga A")
	assertAbsent(wargaRingkasanA, "warga A", "pendaftaran_pending", "penghuni_aktif", "kamar_aktif", "kamar_terpakai", "kapasitas_kamar", "penghuni_berkamar", "pembayaran_pending", "inventaris_rusak")
	getDashboard(headerB, http.StatusForbidden)
	getDashboard(nil, http.StatusBadRequest)
	as("dash-warga-b1@test.local", "rahasia12345")
	wargaRingkasanB := getDashboard(headerB, http.StatusOK)["ringkasan"].(map[string]any)
	if len(wargaRingkasanB) != 3 {
		t.Fatalf("ringkasan warga B harus 3 metric: %v", wargaRingkasanB)
	}
	assertNum(wargaRingkasanB, "tagihan_belum_lunas", 1, "warga B")
	assertNum(wargaRingkasanB, "kegiatan_terdekat", 1, "warga B")
	if wargaRingkasanB["cakupan_tagihan"] != "pribadi" {
		t.Fatalf("cakupan_tagihan warga B harus pribadi: %v", wargaRingkasanB["cakupan_tagihan"])
	}

	as("dash-only@test.local", "rahasia12345")
	dashOnlyData := getDashboard(headerA, http.StatusOK)
	if dashOnlyData["mode"] != "asrama" {
		t.Fatalf("mode dashboard hanya-dashboard salah: %v", dashOnlyData)
	}
	dashOnlyRingkasan := dashOnlyData["ringkasan"].(map[string]any)
	if len(dashOnlyRingkasan) != 0 {
		t.Fatalf("hanya-dashboard tidak boleh menerima angka modul lain: %v", dashOnlyRingkasan)
	}

	savedJar := env.client.Jar
	env.client.Jar = nil
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/dashboard", nil, headerA)
	env.client.Jar = savedJar
	if status != http.StatusUnauthorized {
		t.Fatalf("dashboard tanpa login status=%d body=%v", status, body)
	}
}
