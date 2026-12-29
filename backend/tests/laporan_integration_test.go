//go:build integration

package tests

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kegiatan"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/modules/tamu"
	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

func TestLaporanIntegration(t *testing.T) {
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
			"pendaftaran_dibuka": true, "dokumen_wajib": []string{},
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("buat asrama %s status=%d body=%v", nama, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	asramaA := createAsrama("Asrama Laporan A")
	asramaB := createAsrama("Asrama Laporan B")
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}
	createKamar := func(header map[string]string, kode string, kapasitas int) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": kode, "kapasitas": kapasitas, "is_active": true}, header)
		if status != http.StatusCreated {
			t.Fatalf("buat kamar %s status=%d body=%v", kode, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	kamarA1 := createKamar(headerA, "LA1", 2)
	kamarB1 := createKamar(headerB, "LB1", 4)
	registerUser := func(name, email string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": name, "email": email, "password": "rahasia12345", "no_hp": "081234567890",
			"jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	wargaA1 := registerUser("Laporan Warga A1", "lap-warga-a1@test.local")
	wargaA2 := registerUser("Laporan Warga A2", "lap-warga-a2@test.local")
	wargaA3 := registerUser("Laporan Warga A3", "lap-warga-a3@test.local")
	wargaB1 := registerUser("Laporan Warga B1", "lap-warga-b1@test.local")
	checkIn := func(userID, kamarID string, header map[string]string) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+userID+"/check-in", map[string]any{"kamar_id": kamarID}, header)
		if status != http.StatusOK {
			t.Fatalf("check-in %s status=%d body=%v", userID, status, body)
		}
	}
	checkIn(wargaA1, kamarA1, headerA)
	checkIn(wargaA2, kamarA1, headerA)
	checkIn(wargaB1, kamarB1, headerB)

	var superUser auth.User
	if err := env.db.Where("email = ?", testSuperAdminEmail).First(&superUser).Error; err != nil {
		t.Fatalf("membaca super admin: %v", err)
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
	pB1 := findPenghuni(asramaB, wargaB1)
	checkInOld := time.Date(2020, 1, 15, 3, 0, 0, 0, time.UTC)
	checkOutOld := time.Date(2020, 2, 1, 3, 0, 0, 0, time.UTC)
	movedOut := warga.Penghuni{
		ID: uuid.New(), AsramaID: uuidMust(t, asramaA), UserID: uuidMust(t, wargaA3),
		Status: warga.StatusPenghuniMovedOut, CheckInAt: checkInOld, CheckOutAt: &checkOutOld,
		CreatedBy: superUser.ID,
	}
	if err := env.db.Create(&movedOut).Error; err != nil {
		t.Fatalf("membuat penghuni moved_out: %v", err)
	}

	dueDate := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	tA1Paid := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), PenghuniID: pA1.ID, Periode: "2026-12", Nominal: 150000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanPaid}
	tA1Old := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), PenghuniID: pA1.ID, Periode: "2026-11", Nominal: 50000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanUnpaid}
	tA2Unpaid := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), PenghuniID: pA2.ID, Periode: "2026-12", Nominal: 100000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanUnpaid}
	tA2Pending := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), PenghuniID: pA2.ID, Periode: "2026-11", Nominal: 125000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanPendingVerification}
	tB1Unpaid := keuangan.Tagihan{ID: uuid.New(), AsramaID: uuidMust(t, asramaB), PenghuniID: pB1.ID, Periode: "2026-12", Nominal: 200000, JatuhTempo: dueDate, Status: keuangan.StatusTagihanUnpaid}
	if err := env.db.Create(&[]keuangan.Tagihan{tA1Paid, tA1Old, tA2Unpaid, tA2Pending, tB1Unpaid}).Error; err != nil {
		t.Fatalf("membuat tagihan laporan: %v", err)
	}
	catatanVerifikasi := "Bukti sesuai"
	pembayarans := []keuangan.Pembayaran{
		{ID: uuid.New(), TagihanID: tA2Unpaid.ID, Nominal: 100000, FilePath: "rahasia/path/bukti-a1.png", NamaAsli: "bukti-a1.png", Mime: "image/png", UkuranBytes: 10, Status: keuangan.StatusPembayaranPending},
		{ID: uuid.New(), TagihanID: tA2Pending.ID, Nominal: 125000, FilePath: "rahasia/path/bukti-a2.png", NamaAsli: "bukti-a2.png", Mime: "image/png", UkuranBytes: 10, Status: keuangan.StatusPembayaranPending},
		{ID: uuid.New(), TagihanID: tA1Paid.ID, Nominal: 150000, FilePath: "rahasia/path/bukti-a3.png", NamaAsli: "bukti-a3.png", Mime: "image/png", UkuranBytes: 10, Status: keuangan.StatusPembayaranVerified, CatatanVerifikasi: &catatanVerifikasi, VerifiedBy: &superUser.ID},
		{ID: uuid.New(), TagihanID: tA1Old.ID, Nominal: 50000, FilePath: "rahasia/path/bukti-a4.png", NamaAsli: "bukti-a4.png", Mime: "image/png", UkuranBytes: 10, Status: keuangan.StatusPembayaranRejected, CatatanVerifikasi: &catatanVerifikasi},
		{ID: uuid.New(), TagihanID: tB1Unpaid.ID, Nominal: 200000, FilePath: "rahasia/path/bukti-b1.png", NamaAsli: "bukti-b1.png", Mime: "image/png", UkuranBytes: 10, Status: keuangan.StatusPembayaranPending},
		{ID: uuid.New(), TagihanID: tB1Unpaid.ID, Nominal: 200000, FilePath: "rahasia/path/bukti-b2.png", NamaAsli: "bukti-b2.png", Mime: "image/png", UkuranBytes: 10, Status: keuangan.StatusPembayaranRejected},
	}
	if err := env.db.Create(&pembayarans).Error; err != nil {
		t.Fatalf("membuat pembayaran laporan: %v", err)
	}
	inventarisItems := []inventaris.Inventaris{
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), KamarID: ptrUUID(uuidMust(t, kamarA1)), Nama: "Kasur", Kategori: "Furniture", Jumlah: 2, Kondisi: inventaris.KondisiBaik},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), KamarID: ptrUUID(uuidMust(t, kamarA1)), Nama: "Lemari", Kategori: "Furniture", Jumlah: 1, Kondisi: inventaris.KondisiRusakRingan},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Kipas", Kategori: "Elektronik", Jumlah: 3, Kondisi: inventaris.KondisiRusakBerat},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaB), KamarID: ptrUUID(uuidMust(t, kamarB1)), Nama: "Kasur B", Kategori: "Furniture", Jumlah: 4, Kondisi: inventaris.KondisiBaik},
	}
	if err := env.db.Create(&inventarisItems).Error; err != nil {
		t.Fatalf("membuat inventaris laporan: %v", err)
	}
	kOld := kegiatan.Kegiatan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Kegiatan Lama", Tanggal: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), WaktuMulai: "09:00", CreatedBy: superUser.ID}
	kA1 := kegiatan.Kegiatan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Gotong Royong", Tanggal: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), WaktuMulai: "09:00", CreatedBy: superUser.ID}
	kA2 := kegiatan.Kegiatan{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Pengajian", Tanggal: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), WaktuMulai: "19:00", CreatedBy: superUser.ID}
	kB1 := kegiatan.Kegiatan{ID: uuid.New(), AsramaID: uuidMust(t, asramaB), Nama: "Bakti Sosial", Tanggal: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC), WaktuMulai: "08:00", CreatedBy: superUser.ID}
	if err := env.db.Create(&[]kegiatan.Kegiatan{kOld, kA1, kA2, kB1}).Error; err != nil {
		t.Fatalf("membuat kegiatan laporan: %v", err)
	}
	recordedAt := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	absensis := []kegiatan.AbsensiKegiatan{
		{ID: uuid.New(), KegiatanID: kOld.ID, UserID: uuidMust(t, wargaA1), Status: kegiatan.StatusHadir, DicatatOleh: superUser.ID, DicatatAt: recordedAt},
		{ID: uuid.New(), KegiatanID: kA1.ID, UserID: uuidMust(t, wargaA1), Status: kegiatan.StatusHadir, DicatatOleh: superUser.ID, DicatatAt: recordedAt},
		{ID: uuid.New(), KegiatanID: kA1.ID, UserID: uuidMust(t, wargaA2), Status: kegiatan.StatusIzin, DicatatOleh: superUser.ID, DicatatAt: recordedAt},
		{ID: uuid.New(), KegiatanID: kA1.ID, UserID: uuidMust(t, wargaA3), Status: kegiatan.StatusSakit, DicatatOleh: superUser.ID, DicatatAt: recordedAt},
		{ID: uuid.New(), KegiatanID: kA2.ID, UserID: uuidMust(t, wargaA1), Status: kegiatan.StatusAlpa, DicatatOleh: superUser.ID, DicatatAt: recordedAt},
		{ID: uuid.New(), KegiatanID: kA2.ID, UserID: uuidMust(t, wargaA2), Status: kegiatan.StatusHadir, DicatatOleh: superUser.ID, DicatatAt: recordedAt},
		{ID: uuid.New(), KegiatanID: kB1.ID, UserID: uuidMust(t, wargaB1), Status: kegiatan.StatusHadir, DicatatOleh: superUser.ID, DicatatAt: recordedAt},
	}
	if err := env.db.Create(&absensis).Error; err != nil {
		t.Fatalf("membuat absensi laporan: %v", err)
	}
	checkOutTamu := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	tamus := []tamu.Tamu{
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Tamu A Satu", NoHP: "08123456789", Asal: "Batam", Tujuan: "Berkunjung", WargaID: ptrUUID(uuidMust(t, wargaA1)), WaktuMasuk: time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC), Catatan: "Bawa makanan", DicatatOleh: superUser.ID},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Tamu A Dua", NoHP: "08123456780", Asal: "Tanjungpinang", Tujuan: "Rapat", WaktuMasuk: time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC), WaktuKeluar: &checkOutTamu, DicatatOleh: superUser.ID},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaB), Nama: "Tamu B Satu", NoHP: "08123456781", Asal: "Batam", Tujuan: "Kunjungan", WaktuMasuk: time.Date(2026, 12, 10, 4, 0, 0, 0, time.UTC), DicatatOleh: superUser.ID},
		{ID: uuid.New(), AsramaID: uuidMust(t, asramaA), Nama: "Tamu A Luar", NoHP: "08123456782", Asal: "Batam", Tujuan: "Kunjungan", WaktuMasuk: time.Date(2026, 11, 30, 5, 0, 0, 0, time.UTC), DicatatOleh: superUser.ID},
	}
	if err := env.db.Create(&tamus).Error; err != nil {
		t.Fatalf("membuat tamu laporan: %v", err)
	}

	status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/menus", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("list menu status=%d body=%v", status, body)
	}
	var laporanMenuID string
	for _, raw := range body["data"].([]any) {
		item := raw.(map[string]any)
		if item["kode"] == "laporan" {
			laporanMenuID = item["id"].(string)
		}
	}
	if laporanMenuID == "" {
		t.Fatal("menu laporan tidak ditemukan")
	}
	createRole := func(nama, slug string, menus []map[string]any) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas/"+asramaA+"/roles", map[string]any{"nama": nama, "slug": slug}, headerA)
		if status != http.StatusCreated {
			t.Fatalf("buat role %s status=%d body=%v", slug, status, body)
		}
		roleID := dataMap(t, body)["id"].(string)
		status, body, _ = env.doJSON(t, http.MethodPut, "/api/v1/roles/"+roleID+"/menus", map[string]any{"menus": menus}, headerA)
		if status != http.StatusOK {
			t.Fatalf("set menu role %s status=%d body=%v", slug, status, body)
		}
		return roleID
	}
	assignRole := func(roleID, userID string) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/roles/"+roleID+"/anggota", map[string]any{"user_id": userID}, headerA)
		if status != http.StatusOK {
			t.Fatalf("assign role status=%d body=%v", status, body)
		}
	}
	viewerID := registerUser("Laporan Viewer", "lap-viewer@test.local")
	viewerRole := createRole("Viewer Laporan", "viewer_laporan", []map[string]any{{"menu_id": laporanMenuID, "can_view": true}})
	assignRole(viewerRole, viewerID)
	exporterID := registerUser("Laporan Exporter", "lap-exporter@test.local")
	exporterRole := createRole("Exporter Laporan", "export_laporan", []map[string]any{{"menu_id": laporanMenuID, "can_view": true, "can_export": true}})
	assignRole(exporterRole, exporterID)

	number := func(value any) float64 {
		t.Helper()
		converted, ok := value.(float64)
		if !ok {
			t.Fatalf("nilai bukan angka: %v", value)
		}
		return converted
	}
	assertNumber := func(m map[string]any, key string, expected float64, label string) {
		t.Helper()
		value, exists := m[key]
		if !exists {
			t.Fatalf("%s: %s tidak ada: %v", label, key, m)
		}
		if number(value) != expected {
			t.Fatalf("%s: %s=%v, harus %v", label, key, value, expected)
		}
	}
	getRaw := func(path string, header map[string]string, expectedStatus int) (map[string]any, []byte) {
		t.Helper()
		status, raw, _ := env.doRaw(t, http.MethodGet, path, nil, header)
		if status != expectedStatus {
			t.Fatalf("GET %s %v status=%d body=%s", path, header, status, string(raw))
		}
		if expectedStatus != http.StatusOK {
			return nil, raw
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("decode respon %s: %v", path, err)
		}
		return dataMap(t, body), raw
	}
	getReport := func(path string, header map[string]string, expectedStatus int) map[string]any {
		report, _ := getRaw(path, header, expectedStatus)
		return report
	}
	assertNoSensitive := func(raw []byte, label string) {
		t.Helper()
		text := string(raw)
		for _, forbidden := range []string{"password_hash", "$argon2id", "rahasia/path", "bukti-a1.png", "File_Path", "file_path"} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("%s memuat data terlarang %q", label, forbidden)
			}
		}
	}

	as("lap-viewer@test.local", "rahasia12345")
	viewerReport, viewerRaw := getRaw("/api/v1/laporan/penghuni", headerA, http.StatusOK)
	if viewerReport["lingkup"] != "asrama" {
		t.Fatalf("lingkup viewer salah: %v", viewerReport)
	}
	viewerRows := viewerReport["daftar"].([]any)
	if len(viewerRows) != 3 {
		t.Fatalf("penghuni asrama A harus 3 baris, dapat %d", len(viewerRows))
	}
	for _, rawRow := range viewerRows {
		row := rawRow.(map[string]any)
		if row["asrama_id"] != asramaA || row["asrama_nama"] != "Asrama Laporan A" {
			t.Fatalf("baris asrama A bocor: %v", row)
		}
	}
	assertNoSensitive(viewerRaw, "laporan penghuni JSON")
	getReport("/api/v1/laporan/penghuni?asrama_id="+asramaB, headerA, http.StatusBadRequest)
	getReport("/api/v1/laporan/penghuni", headerB, http.StatusForbidden)
	getReport("/api/v1/laporan/penghuni", nil, http.StatusBadRequest)
	getReport("/api/v1/laporan/penghuni/export?format=csv", headerA, http.StatusForbidden)

	as("lap-warga-a1@test.local", "rahasia12345")
	getReport("/api/v1/laporan/penghuni", headerA, http.StatusForbidden)
	getReport("/api/v1/laporan/penghuni/export?format=csv", headerA, http.StatusForbidden)

	as("lap-exporter@test.local", "rahasia12345")
	getReport("/api/v1/laporan/penghuni", headerB, http.StatusForbidden)
	getReport("/api/v1/laporan/penghuni", nil, http.StatusBadRequest)
	exporterReport := getReport("/api/v1/laporan/keuangan", headerA, http.StatusOK)
	if exporterReport["lingkup"] != "asrama" {
		t.Fatalf("lingkup exporter salah: %v", exporterReport)
	}

	var auditCount int64
	if err := env.db.Model(&audit.Log{}).Where("aksi = ?", "laporan.export").Count(&auditCount).Error; err != nil || auditCount != 0 {
		t.Fatalf("audit export sebelum ekspor harus 0: count=%d err=%v", auditCount, err)
	}

	penghuniA := getReport("/api/v1/laporan/penghuni", headerA, http.StatusOK)
	penghuniARingkasan := map[string]any(penghuniA["ringkasan"].(map[string]any))
	assertNumber(penghuniARingkasan, "total", 3, "penghuni A")
	assertNumber(penghuniARingkasan, "aktif", 2, "penghuni A")
	assertNumber(penghuniARingkasan, "moved_out", 1, "penghuni A")
	penghuniActive := getReport("/api/v1/laporan/penghuni?status=active", headerA, http.StatusOK)
	if len(penghuniActive["daftar"].([]any)) != 2 {
		t.Fatalf("penghuni aktif A harus 2: %v", penghuniActive)
	}
	penghuniMoved := getReport("/api/v1/laporan/penghuni?status=moved_out", headerA, http.StatusOK)
	if len(penghuniMoved["daftar"].([]any)) != 1 {
		t.Fatalf("penghuni moved_out A harus 1: %v", penghuniMoved)
	}
	penghuniPeriode := getReport("/api/v1/laporan/penghuni?periode=2020-01", headerA, http.StatusOK)
	if len(penghuniPeriode["daftar"].([]any)) != 1 {
		t.Fatalf("penghuni periode 2020-01 A harus 1: %v", penghuniPeriode)
	}
	penghuniEmptyPeriode := getReport("/api/v1/laporan/penghuni?periode=", headerA, http.StatusOK)
	if len(penghuniEmptyPeriode["daftar"].([]any)) != 3 {
		t.Fatalf("periode kosong harus mengembalikan semua penghuni: %v", penghuniEmptyPeriode)
	}
	keuanganA := getReport("/api/v1/laporan/keuangan", headerA, http.StatusOK)
	keuanganARingkasan := keuanganA["ringkasan"].(map[string]any)
	assertNumber(keuanganARingkasan, "total_tagihan", 425000, "keuangan A")
	assertNumber(keuanganARingkasan, "total_terbayar", 150000, "keuangan A")
	assertNumber(keuanganARingkasan, "total_belum_lunas", 275000, "keuangan A")
	assertNumber(keuanganARingkasan, "jumlah_tagihan", 4, "keuangan A")
	assertNumber(keuanganARingkasan, "jumlah_tagihan_lunas", 1, "keuangan A")
	assertNumber(keuanganARingkasan, "jumlah_tagihan_belum_lunas", 3, "keuangan A")
	statusVerifikasi := keuanganARingkasan["status_verifikasi"].([]any)
	if len(statusVerifikasi) != 3 {
		t.Fatalf("status verifikasi harus 3: %v", statusVerifikasi)
	}
	verification := map[string]map[string]any{}
	for _, raw := range statusVerifikasi {
		item := raw.(map[string]any)
		verification[item["status"].(string)] = item
	}
	assertNumber(verification["pending"], "jumlah", 2, "keuangan A pending")
	assertNumber(verification["pending"], "nominal", 225000, "keuangan A pending")
	assertNumber(verification["verified"], "jumlah", 1, "keuangan A verified")
	assertNumber(verification["verified"], "nominal", 150000, "keuangan A verified")
	assertNumber(verification["rejected"], "jumlah", 1, "keuangan A rejected")
	assertNumber(verification["rejected"], "nominal", 50000, "keuangan A rejected")
	if len(keuanganA["daftar_tagihan"].([]any)) != 4 || len(keuanganA["daftar_pembayaran"].([]any)) != 4 {
		t.Fatalf("daftar keuangan A salah: %v", keuanganA)
	}
	keuanganDes := getReport("/api/v1/laporan/keuangan?periode=2026-12", headerA, http.StatusOK)
	keuanganDesRingkasan := keuanganDes["ringkasan"].(map[string]any)
	assertNumber(keuanganDesRingkasan, "total_tagihan", 250000, "keuangan A Des")
	assertNumber(keuanganDesRingkasan, "total_terbayar", 150000, "keuangan A Des")
	assertNumber(keuanganDesRingkasan, "total_belum_lunas", 100000, "keuangan A Des")
	if len(keuanganDes["daftar_pembayaran"].([]any)) != 2 {
		t.Fatalf("pembayaran periode Des A harus 2: %v", keuanganDes)
	}
	keuanganEmpty := getReport("/api/v1/laporan/keuangan?periode=", headerA, http.StatusOK)
	assertNumber(keuanganEmpty["ringkasan"].(map[string]any), "total_tagihan", 425000, "keuangan A periode kosong")

	inventarisA := getReport("/api/v1/laporan/inventaris", headerA, http.StatusOK)
	inventarisR := inventarisA["ringkasan"].(map[string]any)
	assertNumber(inventarisR, "total_item", 6, "inventaris A")
	assertNumber(inventarisR, "jumlah_baris", 3, "inventaris A")
	assertNumber(inventarisR, "baik", 2, "inventaris A")
	assertNumber(inventarisR, "rusak_ringan", 1, "inventaris A")
	assertNumber(inventarisR, "rusak_berat", 3, "inventaris A")
	lokasi := map[string]string{}
	for _, raw := range inventarisA["daftar"].([]any) {
		row := raw.(map[string]any)
		lokasi[row["nama"].(string)] = row["lokasi"].(string)
	}
	if lokasi["Kasur"] != "Kamar LA1" || lokasi["Kipas"] != "Fasilitas Umum" {
		t.Fatalf("lokasi inventaris salah: %v", lokasi)
	}
	inventarisFilter := getReport("/api/v1/laporan/inventaris?kondisi=rusak_ringan", headerA, http.StatusOK)
	if len(inventarisFilter["daftar"].([]any)) != 1 || number(inventarisFilter["ringkasan"].(map[string]any)["total_item"]) != 1 {
		t.Fatalf("filter kondisi inventaris salah: %v", inventarisFilter)
	}

	absensiA := getReport("/api/v1/laporan/absensi", headerA, http.StatusOK)
	absensiR := absensiA["ringkasan"].(map[string]any)
	assertNumber(absensiR, "jumlah_kegiatan", 3, "absensi A")
	assertNumber(absensiR, "total_hadir", 3, "absensi A")
	assertNumber(absensiR, "total_izin", 1, "absensi A")
	assertNumber(absensiR, "total_sakit", 1, "absensi A")
	assertNumber(absensiR, "total_alpa", 1, "absensi A")
	assertNumber(absensiR, "total_absensi", 6, "absensi A")
	if len(absensiA["rekap"].([]any)) != 3 || len(absensiA["daftar_hadir"].([]any)) != 6 {
		t.Fatalf("rekap/daftar hadir A salah: %v", absensiA)
	}
	absensiDes := getReport("/api/v1/laporan/absensi?tanggal_dari=2026-12-01&tanggal_sampai=2026-12-31", headerA, http.StatusOK)
	if len(absensiDes["rekap"].([]any)) != 2 || len(absensiDes["daftar_hadir"].([]any)) != 5 || number(absensiDes["ringkasan"].(map[string]any)["total_hadir"]) != 2 {
		t.Fatalf("absensi Desember A salah: %v", absensiDes)
	}
	absensiKegiatan := getReport("/api/v1/laporan/absensi?kegiatan_id="+kA2.ID.String(), headerA, http.StatusOK)
	if len(absensiKegiatan["rekap"].([]any)) != 1 || len(absensiKegiatan["daftar_hadir"].([]any)) != 2 {
		t.Fatalf("absensi kegiatan A2 salah: %v", absensiKegiatan)
	}
	firstHadir := absensiKegiatan["daftar_hadir"].([]any)[0].(map[string]any)
	if firstHadir["nama"] != "Laporan Warga A1" || firstHadir["status"] != "alpa" {
		t.Fatalf("urutan/nama daftar hadir salah: %v", firstHadir)
	}

	tamuA := getReport("/api/v1/laporan/tamu", headerA, http.StatusOK)
	tamuR := tamuA["ringkasan"].(map[string]any)
	assertNumber(tamuR, "total_tamu", 3, "tamu A")
	assertNumber(tamuR, "masih_di_dalam", 2, "tamu A")
	assertNumber(tamuR, "sudah_keluar", 1, "tamu A")
	if tamuA["daftar"].([]any)[0].(map[string]any)["nama"] != "Tamu A Dua" || tamuA["daftar"].([]any)[1].(map[string]any)["warga_dituju"] != "Laporan Warga A1" {
		t.Fatalf("urutan data tamu A salah: %v", tamuA)
	}
	tamuRange := getReport("/api/v1/laporan/tamu?tanggal_dari=2026-12-10&tanggal_sampai=2026-12-11", headerA, http.StatusOK)
	if len(tamuRange["daftar"].([]any)) != 2 || number(tamuRange["ringkasan"].(map[string]any)["masih_di_dalam"]) != 1 {
		t.Fatalf("filter tanggal tamu salah: %v", tamuRange)
	}
	tamuDay := getReport("/api/v1/laporan/tamu?tanggal_dari=2026-12-10&tanggal_sampai=2026-12-10", headerA, http.StatusOK)
	if len(tamuDay["daftar"].([]any)) != 1 {
		t.Fatalf("filter satu hari tamu salah: %v", tamuDay)
	}

	// Isolasi asrama B dengan role export A harus ditolak; gunakan Super Admin untuk data B.
	as("lap-exporter@test.local", "rahasia12345")
	getReport("/api/v1/laporan/keuangan", headerB, http.StatusForbidden)
	getReport("/api/v1/laporan/keuangan/export?format=csv", headerB, http.StatusForbidden)
	as(testSuperAdminEmail, testSuperAdminPassword)
	keuanganB := getReport("/api/v1/laporan/keuangan", headerB, http.StatusOK)
	keuanganBR := keuanganB["ringkasan"].(map[string]any)
	assertNumber(keuanganBR, "total_tagihan", 200000, "keuangan B")
	assertNumber(keuanganBR, "total_terbayar", 0, "keuangan B")
	assertNumber(keuanganBR, "total_belum_lunas", 200000, "keuangan B")
	assertNumber(keuanganBR, "jumlah_tagihan", 1, "keuangan B")
	tamuSuperB := getReport("/api/v1/laporan/tamu", headerB, http.StatusOK)
	if len(tamuSuperB["daftar"].([]any)) != 1 || tamuSuperB["daftar"].([]any)[0].(map[string]any)["nama"] != "Tamu B Satu" {
		t.Fatalf("tamu B salah: %v", tamuSuperB)
	}
	absensiB := getReport("/api/v1/laporan/absensi", headerB, http.StatusOK)
	if len(absensiB["rekap"].([]any)) != 1 || number(absensiB["ringkasan"].(map[string]any)["total_hadir"]) != 1 {
		t.Fatalf("absensi B salah: %v", absensiB)
	}

	allPenghuni := getReport("/api/v1/laporan/penghuni", nil, http.StatusOK)
	if allPenghuni["lingkup"] != "semua_asrama" {
		t.Fatalf("lingkup semua asrama salah: %v", allPenghuni)
	}
	if _, exists := allPenghuni["asrama"]; exists {
		t.Fatalf("mode semua asrama tidak boleh memuat asrama tunggal: %v", allPenghuni)
	}
	allPenghuniRows := allPenghuni["daftar"].([]any)
	if len(allPenghuniRows) != 4 {
		t.Fatalf("penghuni semua asrama harus 4: %d", len(allPenghuniRows))
	}
	seenAsrama := map[string]bool{}
	for _, raw := range allPenghuniRows {
		seenAsrama[raw.(map[string]any)["asrama_nama"].(string)] = true
	}
	if !seenAsrama["Asrama Laporan A"] || !seenAsrama["Asrama Laporan B"] {
		t.Fatalf("mode semua asrama tidak memuat kedua asrama: %v", seenAsrama)
	}
	allKeuangan := getReport("/api/v1/laporan/keuangan", nil, http.StatusOK)
	allKeuanganR := allKeuangan["ringkasan"].(map[string]any)
	assertNumber(allKeuanganR, "total_tagihan", 625000, "keuangan semua")
	assertNumber(allKeuanganR, "total_terbayar", 150000, "keuangan semua")
	assertNumber(allKeuanganR, "total_belum_lunas", 475000, "keuangan semua")
	assertNumber(allKeuanganR, "jumlah_tagihan", 5, "keuangan semua")
	allAbsensi := getReport("/api/v1/laporan/absensi", nil, http.StatusOK)
	assertNumber(allAbsensi["ringkasan"].(map[string]any), "jumlah_kegiatan", 4, "absensi semua")
	assertNumber(allAbsensi["ringkasan"].(map[string]any), "total_hadir", 4, "absensi semua")
	allTamu := getReport("/api/v1/laporan/tamu", nil, http.StatusOK)
	assertNumber(allTamu["ringkasan"].(map[string]any), "total_tamu", 4, "tamu semua")
	allInventaris := getReport("/api/v1/laporan/inventaris", nil, http.StatusOK)
	if len(allInventaris["daftar"].([]any)) != 4 {
		t.Fatalf("inventaris semua asrama harus 4: %v", allInventaris)
	}

	// Validasi filter dan format.
	for _, tc := range []struct {
		path  string
		field string
	}{
		{"/api/v1/laporan/penghuni?periode=2026-13", "periode"},
		{"/api/v1/laporan/penghuni?status=deleted", "status"},
		{"/api/v1/laporan/penghuni?kondisi=baik", "kondisi"},
		{"/api/v1/laporan/keuangan?status=paid", "status"},
		{"/api/v1/laporan/inventaris?kondisi=rusak", "kondisi"},
		{"/api/v1/laporan/tamu?tanggal_dari=2026-12-11&tanggal_sampai=2026-12-10", "tanggal_sampai"},
		{"/api/v1/laporan/tamu?periode=2026-12", "periode"},
		{"/api/v1/laporan/absensi?kegiatan_id=bukan-uuid", "kegiatan_id"},
		{"/api/v1/laporan/absensi?tanggal_dari=2026-12-32", "tanggal_dari"},
		{"/api/v1/laporan/penghuni/export", "format"},
		{"/api/v1/laporan/penghuni/export?format=docx", "format"},
	} {
		_, raw := getRaw(tc.path, headerA, http.StatusUnprocessableEntity)
		var errBody map[string]any
		if err := json.Unmarshal(raw, &errBody); err != nil {
			t.Fatalf("decode error %s: %v", tc.path, err)
		}
		if errorCode(errBody) != "VALIDATION_ERROR" {
			t.Fatalf("%s harus VALIDATION_ERROR: %s", tc.path, string(raw))
		}
		details := errBody["error"].(map[string]any)["details"].([]any)
		if len(details) != 1 || details[0].(map[string]any)["field"] != tc.field {
			t.Fatalf("%s detail field salah: %v", tc.path, details)
		}
	}
	getReport("/api/v1/laporan/tidak-ada", headerA, http.StatusNotFound)
	getReport("/api/v1/laporan/tidak-ada/export?format=csv", headerA, http.StatusNotFound)
	getReport("/api/v1/laporan/penghuni/export?format=csv&asrama_id="+asramaB, headerA, http.StatusBadRequest)
	getReport("/api/v1/laporan/absensi?tanggal_dari=2026-12-10&tanggal_sampai=2026-12-10", headerA, http.StatusOK)

	savedJar := env.client.Jar
	env.client.Jar = nil
	getReport("/api/v1/laporan/penghuni", headerA, http.StatusUnauthorized)
	env.client.Jar = savedJar

	// Ekspor per asrama oleh role dengan can_export.
	as("lap-exporter@test.local", "rahasia12345")
	expectedCSV := map[string]string{
		"penghuni":   "Laporan Warga A1",
		"keuangan":   "150000",
		"inventaris": "Kasur",
		"absensi":    "Gotong Royong",
		"tamu":       "Tamu A Satu",
	}
	expectedTypes := map[string]string{
		"xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"csv":  "text/csv; charset=utf-8",
		"pdf":  "application/pdf",
	}
	jenisList := []string{"penghuni", "keuangan", "inventaris", "absensi", "tamu"}
	for _, jenis := range jenisList {
		for _, format := range []string{"xlsx", "csv", "pdf"} {
			status, data, response := env.doRaw(t, http.MethodGet, "/api/v1/laporan/"+jenis+"/export?format="+format, nil, headerA)
			if status != http.StatusOK {
				t.Fatalf("ekspor %s %s status=%d body=%s", jenis, format, status, string(data))
			}
			if got := response.Header.Get("Content-Type"); got != expectedTypes[format] {
				t.Fatalf("content-type %s %s = %q, want %q", jenis, format, got, expectedTypes[format])
			}
			disposition := response.Header.Get("Content-Disposition")
			expectedFilename := "laporan-" + jenis + "-asrama." + format
			if !strings.Contains(disposition, "attachment") || !strings.Contains(disposition, expectedFilename) {
				t.Fatalf("content-disposition %s %s = %q", jenis, format, disposition)
			}
			if response.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("cache-control %s %s = %q", jenis, format, response.Header.Get("Cache-Control"))
			}
			switch format {
			case "pdf":
				if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("%%EOF")) {
					t.Fatalf("pdf %s tidak valid", jenis)
				}
			case "csv":
				assertNoSensitive(data, "csv "+jenis)
				reader := csv.NewReader(bytes.NewReader(data))
				reader.FieldsPerRecord = -1
				rows, err := reader.ReadAll()
				if err != nil {
					t.Fatalf("csv %s tidak valid: %v", jenis, err)
				}
				joined := ""
				for _, row := range rows {
					joined += strings.Join(row, "|") + "\n"
				}
				if !strings.Contains(joined, "Laporan") || !strings.Contains(joined, "Asrama Laporan A") || !strings.Contains(joined, expectedCSV[jenis]) {
					t.Fatalf("csv %s tidak memuat data diharapkan:\n%s", jenis, joined)
				}
			case "xlsx":
				assertNoSensitive(data, "xlsx "+jenis)
				file, err := excelize.OpenReader(bytes.NewReader(data))
				if err != nil {
					t.Fatalf("xlsx %s tidak valid: %v", jenis, err)
				}
				sheets := file.GetSheetList()
				if len(sheets) < 2 || sheets[0] != "Ringkasan" {
					t.Fatalf("sheet xlsx %s salah: %v", jenis, sheets)
				}
				found := false
				for _, sheet := range sheets[1:] {
					rows, err := file.GetRows(sheet)
					if err != nil {
						t.Fatalf("membaca sheet %s: %v", sheet, err)
					}
					for _, row := range rows {
						if strings.Contains(strings.Join(row, "|"), expectedCSV[jenis]) {
							found = true
						}
					}
				}
				_ = file.Close()
				if !found {
					t.Fatalf("xlsx %s tidak memuat %q", jenis, expectedCSV[jenis])
				}
			}
		}
	}

	// Super Admin ekspor semua asrama untuk semua jenis laporan (CSV) dan satu ekspor per asrama.
	as(testSuperAdminEmail, testSuperAdminPassword)
	for _, jenis := range jenisList {
		status, data, response := env.doRaw(t, http.MethodGet, "/api/v1/laporan/"+jenis+"/export?format=csv", nil, nil)
		if status != http.StatusOK {
			t.Fatalf("ekspor semua asrama %s status=%d body=%s", jenis, status, string(data))
		}
		if !strings.Contains(response.Header.Get("Content-Disposition"), "laporan-"+jenis+"-semua-asrama.csv") {
			t.Fatalf("nama ekspor semua asrama %s salah: %q", jenis, response.Header.Get("Content-Disposition"))
		}
		text := string(data)
		if !strings.Contains(text, "Asrama Laporan A") || !strings.Contains(text, "Asrama Laporan B") {
			t.Fatalf("ekspor semua asrama %s tidak memuat kedua asrama", jenis)
		}
		assertNoSensitive(data, "csv semua "+jenis)
	}
	status, data, response := env.doRaw(t, http.MethodGet, "/api/v1/laporan/penghuni/export?format=pdf", nil, headerA)
	if status != http.StatusOK || !bytes.HasPrefix(data, []byte("%PDF-")) || !strings.Contains(response.Header.Get("Content-Disposition"), "laporan-penghuni-asrama.pdf") {
		t.Fatalf("ekspor super dengan asrama status=%d", status)
	}

	var logs []audit.Log
	if err := env.db.Where("aksi = ?", "laporan.export").Order("created_at ASC, id ASC").Find(&logs).Error; err != nil {
		t.Fatalf("membaca audit export: %v", err)
	}
	if len(logs) != 21 {
		t.Fatalf("jumlah audit export harus 21, dapat %d", len(logs))
	}
	expectedJenisOrder := make([]string, 0, 15)
	for _, jenis := range jenisList {
		for range []string{"xlsx", "csv", "pdf"} {
			expectedJenisOrder = append(expectedJenisOrder, jenis)
		}
	}
	for i := 0; i < 15; i++ {
		entry := logs[i]
		if entry.AsramaID == nil || *entry.AsramaID != uuidMust(t, asramaA) || entry.UserID == nil || *entry.UserID != uuidMust(t, exporterID) {
			t.Fatalf("audit exporter ke-%d salah: %+v", i, entry)
		}
		if entry.Entitas != "laporan" || entry.Detail["jenis"] != expectedJenisOrder[i] || entry.Detail["lingkup"] != "asrama" || entry.Detail["asrama_id"] != asramaA {
			t.Fatalf("detail audit exporter ke-%d salah: %+v", i, entry.Detail)
		}
		if len(entry.Detail) != 4 {
			t.Fatalf("detail audit exporter tidak boleh memuat data: %v", entry.Detail)
		}
	}
	detailBytes, err := json.Marshal(logs)
	if err != nil {
		t.Fatalf("marshal audit: %v", err)
	}
	detailText := string(detailBytes)
	for _, forbidden := range []string{"Laporan Warga", "Tamu A", "rahasia/path", "password_hash"} {
		if strings.Contains(detailText, forbidden) {
			t.Fatalf("detail audit memuat data terlarang %q", forbidden)
		}
	}
	for i := 15; i < 20; i++ {
		entry := logs[i]
		if entry.AsramaID != nil || entry.UserID == nil || *entry.UserID != superUser.ID || entry.Detail["lingkup"] != "semua_asrama" {
			t.Fatalf("audit semua asrama ke-%d salah: %+v", i, entry)
		}
		if _, exists := entry.Detail["asrama_id"]; exists {
			t.Fatalf("audit semua asrama tidak boleh memuat asrama_id: %v", entry.Detail)
		}
		if entry.Detail["jenis"] != jenisList[i-15] {
			t.Fatalf("jenis audit semua asrama ke-%d salah: %v", i, entry.Detail)
		}
	}
	last := logs[20]
	if last.AsramaID == nil || *last.AsramaID != uuidMust(t, asramaA) || last.Detail["jenis"] != "penghuni" || last.Detail["format"] != "pdf" || last.Detail["lingkup"] != "asrama" {
		t.Fatalf("audit super per asrama salah: %+v", last)
	}
}
