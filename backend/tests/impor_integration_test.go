//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/rbac"
	"askep/backend/internal/modules/warga"
	"github.com/xuri/excelize/v2"
)

func imporTemplateBytes(t *testing.T, env *testEnvironment, header map[string]string, jenis string) []byte {
	t.Helper()
	status, raw, response := env.doRaw(t, http.MethodGet, "/api/v1/impor/template?jenis="+jenis, nil, header)
	if status != http.StatusOK {
		t.Fatalf("template %s status=%d body=%s", jenis, status, string(raw))
	}
	if !strings.Contains(response.Header.Get("Content-Type"), "spreadsheetml") {
		t.Fatalf("content-type template %s salah: %s", jenis, response.Header.Get("Content-Type"))
	}
	if !strings.Contains(response.Header.Get("Content-Disposition"), "template-impor-"+jenis+".xlsx") {
		t.Fatalf("content-disposition template %s salah: %s", jenis, response.Header.Get("Content-Disposition"))
	}
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("cache-control template %s salah: %s", jenis, response.Header.Get("Cache-Control"))
	}
	return raw
}

func imporOpenXLSX(t *testing.T, data []byte) (*excelize.File, string) {
	t.Helper()
	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("membuka xlsx: %v", err)
	}
	t.Cleanup(func() { _ = file.Close() })
	joined := strings.Builder{}
	for _, sheet := range file.GetSheetList() {
		rows, readErr := file.GetRows(sheet)
		if readErr != nil {
			t.Fatalf("membaca sheet %s: %v", sheet, readErr)
		}
		for _, row := range rows {
			joined.WriteString(strings.Join(row, "|"))
			joined.WriteByte('\n')
		}
	}
	return file, joined.String()
}

func imporFillTemplate(t *testing.T, template []byte, rows ...[]any) []byte {
	t.Helper()
	file, err := excelize.OpenReader(bytes.NewReader(template))
	if err != nil {
		t.Fatalf("membuka template: %v", err)
	}
	defer func() { _ = file.Close() }()
	for rowIndex, row := range rows {
		for colIndex, value := range row {
			cell, coordErr := excelize.CoordinatesToCellName(colIndex+1, rowIndex+2)
			if coordErr != nil {
				t.Fatalf("koordinat: %v", coordErr)
			}
			if err := file.SetCellValue("Data", cell, value); err != nil {
				t.Fatalf("isi template: %v", err)
			}
		}
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		t.Fatalf("menyimpan template terisi: %v", err)
	}
	return buffer.Bytes()
}

func imporFormulaXLSX(t *testing.T, headers []string, row []string) []byte {
	t.Helper()
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()
	if err := file.SetSheetName("Sheet1", "Data"); err != nil {
		t.Fatalf("rename sheet: %v", err)
	}
	for col, value := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		if err := file.SetCellValue("Data", cell, value); err != nil {
			t.Fatalf("set header: %v", err)
		}
	}
	for col, value := range row {
		cell, _ := excelize.CoordinatesToCellName(col+1, 2)
		if err := file.SetCellValue("Data", cell, value); err != nil {
			t.Fatalf("set row: %v", err)
		}
	}
	if err := file.SetCellFormula("Data", "B2", "1+1"); err != nil {
		t.Fatalf("set formula: %v", err)
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		t.Fatalf("write xlsx: %v", err)
	}
	return buffer.Bytes()
}

func imporErrorFields(t *testing.T, body map[string]any) []string {
	t.Helper()
	errorObject, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("respons bukan error envelope: %v", body)
	}
	rawDetails, _ := errorObject["details"].([]any)
	fields := make([]string, 0, len(rawDetails))
	for _, raw := range rawDetails {
		detail, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		field, _ := detail["field"].(string)
		message, _ := detail["message"].(string)
		fields = append(fields, field+"|"+message)
	}
	return fields
}

func imporHasField(fields []string, prefix, messagePart string) bool {
	for _, item := range fields {
		if strings.HasPrefix(item, prefix+"|") && (messagePart == "" || strings.Contains(item, messagePart)) {
			return true
		}
	}
	return false
}

func imporInt(value any) int {
	switch typed := value.(type) {
	case float64:
		return int(typed)
	case int:
		return typed
	case int64:
		return int(typed)
	default:
		return 0
	}
}

func TestImporIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	jars := map[string]http.CookieJar{}
	as := func(email string, passwords ...string) {
		t.Helper()
		password := "rahasia12345"
		if len(passwords) > 0 {
			password = passwords[0]
		}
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

	createAsrama := func(nama, jenis string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas", map[string]any{
			"nama": nama, "jenis": jenis, "alamat": "Batam", "wajib_status_pelajar": false,
			"pendaftaran_dibuka": true, "dokumen_wajib": []string{},
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("buat asrama %s status=%d body=%v", nama, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	asramaA := createAsrama("Asrama Impor A", "putra")
	asramaB := createAsrama("Asrama Impor B", "putri")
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
	_ = createKamar(headerA, "A3", 3, false)
	kamarB1 := createKamar(headerB, "B1", 2, true)

	register := func(nama, email, jk string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": nama, "email": email, "password": "rahasia12345", "no_hp": "081200000000",
			"jenis_kelamin": jk, "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	checkIn := func(userID, kamarID string, header map[string]string) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+userID+"/check-in", map[string]any{"kamar_id": kamarID}, header)
		if status != http.StatusOK {
			t.Fatalf("check-in %s status=%d body=%v", userID, status, body)
		}
	}
	checkOut := func(userID string, header map[string]string) {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/warga/"+userID+"/check-out", nil, header)
		if status != http.StatusOK {
			t.Fatalf("check-out %s status=%d body=%v", userID, status, body)
		}
	}

	emailExistingA := "impor-existing-a@test.local"
	emailExistingB := "impor-existing-b@test.local"
	emailPengelolaA := "impor-pengelola-a@test.local"
	emailImporter := "impor-importer-a@test.local"
	emailWargaOnly := "impor-warga-only@test.local"
	existingA := register("Existing Warga A", emailExistingA, "L")
	checkIn(existingA, kamarA1, headerA)
	existingB := register("Existing Warga B", emailExistingB, "P")
	checkIn(existingB, kamarB1, headerB)
	movedOutA := register("Sudah Pindah A", "impor-moved-a@test.local", "L")
	checkIn(movedOutA, kamarA2, headerA)
	checkOut(movedOutA, headerA)

	pengelolaA := register("Pengelola Impor A", emailPengelolaA, "L")
	importer := register("Importer A", emailImporter, "L")
	wargaOnly := register("Impor Warga Saja", emailWargaOnly, "L")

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
	assignPengelola(asramaA, pengelolaA, headerA)

	as(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/menus", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("list menu status=%d body=%v", status, body)
	}
	menuIDs := map[string]string{}
	for _, raw := range body["data"].([]any) {
		item := raw.(map[string]any)
		kode, _ := item["kode"].(string)
		if kode == "data_warga" || kode == "inventaris" {
			menuIDs[kode] = item["id"].(string)
		}
	}
	if menuIDs["data_warga"] == "" || menuIDs["inventaris"] == "" {
		t.Fatalf("menu data_warga/inventaris tidak ditemukan: %v", menuIDs)
	}
	createRole := func(nama, slug string, menus []map[string]any, userID string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas/"+asramaA+"/roles", map[string]any{"nama": nama, "slug": slug}, headerA)
		if status != http.StatusCreated {
			t.Fatalf("buat role %s status=%d body=%v", slug, status, body)
		}
		roleID := dataMap(t, body)["id"].(string)
		status, body, _ = env.doJSON(t, http.MethodPut, "/api/v1/roles/"+roleID+"/menus", map[string]any{"menus": menus}, headerA)
		if status != http.StatusOK {
			t.Fatalf("set menu role %s status=%d body=%v", slug, status, body)
		}
		status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/roles/"+roleID+"/anggota", map[string]any{"user_id": userID}, headerA)
		if status != http.StatusOK {
			t.Fatalf("assign role %s status=%d body=%v", slug, status, body)
		}
		return roleID
	}
	createRole("Impor Gabungan", "impor_gabungan", []map[string]any{
		{"menu_id": menuIDs["data_warga"], "can_view": true, "can_import": true, "can_export": true},
		{"menu_id": menuIDs["inventaris"], "can_view": true, "can_import": true, "can_export": true},
	}, importer)
	createRole("Impor Warga Saja", "impor_warga", []map[string]any{
		{"menu_id": menuIDs["data_warga"], "can_view": true, "can_import": true, "can_export": true},
	}, wargaOnly)

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/inventaris", map[string]any{
		"nama": "Kasur Lama", "kategori": "Furniture", "jumlah": 3, "kondisi": "baik", "kamar_id": kamarA1,
	}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat inventaris A status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/inventaris", map[string]any{
		"nama": "Lemari B", "kategori": "Furniture", "jumlah": 2, "kondisi": "baik", "kamar_id": kamarB1,
	}, headerB)
	if status != http.StatusCreated {
		t.Fatalf("buat inventaris B status=%d body=%v", status, body)
	}

	// Template
	templateWarga := imporTemplateBytes(t, env, headerA, "warga")
	_, templateText := imporOpenXLSX(t, templateWarga)
	for _, header := range []string{"nama", "email", "no_hp", "jenis_kelamin", "asal_daerah", "status_pelajar", "kamar_kode"} {
		if !strings.Contains(templateText, header) {
			t.Fatalf("template warga tidak memuat kolom %s", header)
		}
	}
	if strings.Contains(strings.ToLower(templateText), "password") {
		t.Fatal("template warga tidak boleh memuat kolom password")
	}
	templateInv := imporTemplateBytes(t, env, headerA, "inventaris")
	_, templateInvText := imporOpenXLSX(t, templateInv)
	if !strings.Contains(templateInvText, "jumlah") || !strings.Contains(templateInvText, "kondisi") {
		t.Fatalf("template inventaris tidak sesuai: %s", templateInvText)
	}

	// Izin dan konteks asrama
	as(emailPengelolaA)
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/warga", nil, map[string]multipartFile{"file": {filename: "warga.csv", data: []byte("x")}}, headerA)
	if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
		t.Fatalf("pengelola tanpa can_import harus 403, dapat %d %v", status, body)
	}
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/inventaris", nil, map[string]multipartFile{"file": {filename: "inv.csv", data: []byte("x")}}, headerA)
	if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
		t.Fatalf("pengelola tanpa can_import inventaris harus 403, dapat %d %v", status, body)
	}
	for _, path := range []string{"/api/v1/impor/template?jenis=warga", "/api/v1/impor/template?jenis=inventaris", "/api/v1/export/warga", "/api/v1/export/inventaris"} {
		status, raw, _ := env.doRaw(t, http.MethodGet, path, nil, headerA)
		if status != http.StatusForbidden {
			t.Fatalf("pengelola GET %s harus 403, dapat %d %s", path, status, string(raw))
		}
	}
	as(emailImporter)
	status, raw, _ := env.doRaw(t, http.MethodGet, "/api/v1/impor/template?jenis=warga", nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("importer asrama A ke header B harus 403, dapat %d %s", status, string(raw))
	}
	as(emailWargaOnly)
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/impor/template?jenis=warga", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("warga-only template warga harus 200, dapat %d %s", status, string(raw))
	}
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/impor/template?jenis=inventaris", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga-only template inventaris harus 403, dapat %d %s", status, string(raw))
	}
	as(emailExistingA)
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/impor/template?jenis=warga", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga biasa template harus 403, dapat %d %s", status, string(raw))
	}
	as(testSuperAdminEmail, testSuperAdminPassword)
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/impor/template?jenis=warga", nil, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("super tanpa header template harus 400, dapat %d %s", status, string(raw))
	}
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/warga", nil, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("super tanpa header export harus 400, dapat %d %s", status, string(raw))
	}
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/inventaris", nil, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("super tanpa header export inventaris harus 400, dapat %d %s", status, string(raw))
	}

	// Import warga valid via CSV
	as(emailImporter)
	wargaCSV := "\ufeffnama,email,no_hp,jenis_kelamin,asal_daerah,status_pelajar,kamar_kode\n" +
		"Impor Warga A1,IMPOR-WARGA-A1@TEST.LOCAL,081211110001,L,Batam,mahasiswa,A1\n" +
		"Impor Warga A2,impor-warga-a2@test.local,081211110002,L,Tanjungpinang,pelajar,\n"
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/warga", nil, map[string]multipartFile{"file": {filename: "warga.csv", data: []byte(wargaCSV)}}, headerA)
	if status != http.StatusOK {
		t.Fatalf("import warga valid status=%d body=%v", status, body)
	}
	result := dataMap(t, body)
	if result["jenis"] != "warga" || imporInt(result["jumlah_baris"]) != 2 || imporInt(result["sukses"]) != 2 || imporInt(result["gagal"]) != 0 {
		t.Fatalf("hasil import warga tidak sesuai: %v", result)
	}
	var importedA1 auth.User
	if err := env.db.Where("email = ?", "impor-warga-a1@test.local").First(&importedA1).Error; err != nil {
		t.Fatalf("user hasil import tidak ditemukan: %v", err)
	}
	if importedA1.Nama != "Impor Warga A1" || importedA1.PasswordHash == "" || strings.HasPrefix(importedA1.PasswordHash, "impor-warga-a1") {
		t.Fatalf("data user hasil import tidak sesuai: %+v", importedA1)
	}
	if ok, err := auth.VerifyPassword("rahasia12345", importedA1.PasswordHash); err != nil || ok {
		t.Fatalf("password hasil import tidak boleh diketahui: ok=%v err=%v", ok, err)
	}
	var importedA2 auth.User
	if err := env.db.Where("email = ?", "impor-warga-a2@test.local").First(&importedA2).Error; err != nil {
		t.Fatalf("user hasil import A2 tidak ditemukan: %v", err)
	}
	var penA1, penA2 warga.Penghuni
	if err := env.db.Where("asrama_id = ? AND user_id = ? AND status = ?", uuidMust(t, asramaA), importedA1.ID, warga.StatusPenghuniAktif).First(&penA1).Error; err != nil {
		t.Fatalf("penghuni A1 tidak ditemukan: %v", err)
	}
	if err := env.db.Where("asrama_id = ? AND user_id = ? AND status = ?", uuidMust(t, asramaA), importedA2.ID, warga.StatusPenghuniAktif).First(&penA2).Error; err != nil {
		t.Fatalf("penghuni A2 tidak ditemukan: %v", err)
	}
	if penA1.KamarID == nil || *penA1.KamarID != uuidMust(t, kamarA1) || penA2.KamarID != nil {
		t.Fatalf("penempatan kamar hasil import salah: A1=%v A2=%v", penA1.KamarID, penA2.KamarID)
	}
	if penA1.CreatedBy != uuidMust(t, importer) || penA1.CheckInAt.IsZero() {
		t.Fatalf("metadata penghuni hasil import salah: %+v", penA1)
	}
	var assignments []rbac.UserRole
	if err := env.db.Preload("Role").Where("user_id = ? AND asrama_id = ?", importedA1.ID, uuidMust(t, asramaA)).Find(&assignments).Error; err != nil {
		t.Fatalf("membaca role hasil import: %v", err)
	}
	if len(assignments) != 1 || assignments[0].Role == nil || assignments[0].Role.Slug != "warga" {
		t.Fatalf("role warga hasil import tidak sesuai: %+v", assignments)
	}
	var occupants int64
	env.db.Model(&warga.Penghuni{}).Where("kamar_id = ? AND status = ?", uuidMust(t, kamarA1), warga.StatusPenghuniAktif).Count(&occupants)
	if occupants != 2 {
		t.Fatalf("kamar A1 harus terisi 2, dapat %d", occupants)
	}

	// Import warga valid via XLSX hasil isi template
	xlsxWarga := imporFillTemplate(t, templateWarga, []any{"Impor Warga A3", "impor-warga-a3@test.local", "081211110003", "L", "Batam", "mahasiswa", ""})
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/warga", nil, map[string]multipartFile{"file": {filename: "warga.xlsx", data: xlsxWarga}}, headerA)
	if status != http.StatusOK || imporInt(dataMap(t, body)["sukses"]) != 1 {
		t.Fatalf("import warga via xlsx status=%d body=%v", status, body)
	}

	var usersBeforeFailed, penghuniBeforeFailed int64
	env.db.Model(&auth.User{}).Count(&usersBeforeFailed)
	env.db.Model(&warga.Penghuni{}).Count(&penghuniBeforeFailed)
	failedWargaCSV := "nama,email,no_hp,jenis_kelamin,asal_daerah,status_pelajar,kamar_kode\n" +
		"Impor Gagal Valid,impor-gagal-valid@test.local,0812,L,Batam,mahasiswa,A2\n" +
		",impor-gagal-nama@test.local,0812,L,Batam,mahasiswa,\n" +
		"Impor Gagal JK,impor-gagal-jk@test.local,0812,Z,Batam,mahasiswa,\n" +
		"Impor Gagal Duplikat,impor-existing-a@test.local,0812,L,Batam,mahasiswa,\n" +
		"Impor Gagal Kamar,impor-gagal-kamar@test.local,0812,L,Batam,mahasiswa,ZZ\n" +
		"Impor Gagal KamarB,impor-gagal-kamarb@test.local,0812,L,Batam,mahasiswa,B1\n" +
		"Impor Gagal Nonaktif,impor-gagal-nonaktif@test.local,0812,L,Batam,mahasiswa,A3\n" +
		"Impor Gagal Penuh1,impor-gagal-penuh1@test.local,0812,L,Batam,mahasiswa,A2\n" +
		"Impor Gagal Penuh2,impor-gagal-penuh2@test.local,0812,L,Batam,mahasiswa,A2\n" +
		"Impor Gagal Dup1,impor-gagal-dup@test.local,0812,L,Batam,mahasiswa,\n" +
		"Impor Gagal Dup2,impor-gagal-dup@test.local,0812,L,Batam,mahasiswa,\n" +
		"Impor Gagal Gender,impor-gagal-gender@test.local,0812,P,Batam,mahasiswa,\n"
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/warga", nil, map[string]multipartFile{"file": {filename: "gagal.csv", data: []byte(failedWargaCSV)}}, headerA)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("import warga invalid harus 422, dapat %d %v", status, body)
	}
	if !strings.Contains(body["error"].(map[string]any)["message"].(string), "Tidak ada data yang disimpan") {
		t.Fatalf("pesan import gagal harus menjelaskan all-or-nothing: %v", body)
	}
	fields := imporErrorFields(t, body)
	for _, expected := range []struct {
		field   string
		message string
	}{
		{"baris_3.nama", "wajib"},
		{"baris_4.jenis_kelamin", "L atau P"},
		{"baris_5.email", "sudah terdaftar"},
		{"baris_6.kamar_kode", "tidak ditemukan"},
		{"baris_7.kamar_kode", "tidak ditemukan"},
		{"baris_8.kamar_kode", "tidak aktif"},
		{"baris_9.kamar_kode", "penuh"},
		{"baris_10.kamar_kode", "penuh"},
		{"baris_12.email", "duplikat"},
		{"baris_13.jenis_kelamin", "harus L"},
	} {
		if !imporHasField(fields, expected.field, expected.message) {
			t.Fatalf("detail error tidak memuat %s (%s): %v", expected.field, expected.message, fields)
		}
	}
	var usersAfterFailed, penghuniAfterFailed int64
	env.db.Model(&auth.User{}).Count(&usersAfterFailed)
	env.db.Model(&warga.Penghuni{}).Count(&penghuniAfterFailed)
	if usersBeforeFailed != usersAfterFailed || penghuniBeforeFailed != penghuniAfterFailed {
		t.Fatalf("import gagal tidak boleh menyimpan data: user %d->%d penghuni %d->%d", usersBeforeFailed, usersAfterFailed, penghuniBeforeFailed, penghuniAfterFailed)
	}
	var validFailed int64
	env.db.Model(&auth.User{}).Where("email LIKE ?", "impor-gagal-%").Count(&validFailed)
	if validFailed != 0 {
		t.Fatalf("tidak boleh ada user dari import gagal, dapat %d", validFailed)
	}

	// Validasi file
	fileCases := []struct {
		name     string
		filename string
		data     []byte
		part     string
	}{
		{name: "ekstensi salah", filename: "warga.txt", data: []byte(wargaCSV), part: "Format file"},
		{name: "xlsx rusak", filename: "warga.xlsx", data: []byte("bukan zip"), part: "bukan XLSX"},
		{name: "xlsx formula", filename: "warga.xlsx", data: imporFormulaXLSX(t, []string{"nama", "email", "no_hp", "jenis_kelamin", "asal_daerah", "status_pelajar", "kamar_kode"}, []string{"Formula", "formula@test.local", "0812", "L", "Batam", "mahasiswa", ""}), part: "formula"},
		{name: "template kosong", filename: "template.xlsx", data: templateWarga, part: "tidak memiliki baris data"},
		{name: "csv bukan utf8", filename: "warga.csv", data: []byte{0xff, 0xfe, 0x00}, part: "UTF-8"},
		{name: "header kurang", filename: "warga.csv", data: []byte("nama,email\nBudi,budi@example.com\n"), part: "Kolom wajib"},
	}
	for _, tc := range fileCases {
		status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/warga", nil, map[string]multipartFile{"file": {filename: tc.filename, data: tc.data}}, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("kasus %s harus 422, dapat %d %v", tc.name, status, body)
		}
		if !imporHasField(imporErrorFields(t, body), "file", tc.part) {
			t.Fatalf("kasus %s harus menyebut %q: %v", tc.name, tc.part, body)
		}
	}
	tooMany := strings.Builder{}
	tooMany.WriteString("nama,email,no_hp,jenis_kelamin,asal_daerah,status_pelajar,kamar_kode\n")
	for i := 0; i <= 2000; i++ {
		fmt.Fprintf(&tooMany, "W%d,w%d@test.local,0812,L,Batam,mahasiswa,\n", i, i)
	}
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/warga", nil, map[string]multipartFile{"file": {filename: "banyak.csv", data: []byte(tooMany.String())}}, headerA)
	if status != http.StatusUnprocessableEntity || !imporHasField(imporErrorFields(t, body), "file", "2000") {
		t.Fatalf("batas 2000 baris harus ditolak: %d %v", status, body)
	}
	oversize := map[string]multipartFile{"file": {filename: "besar.csv", data: bytes.Repeat([]byte("a"), (5<<20)+1)}}
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/warga", nil, oversize, headerA)
	if status != http.StatusUnprocessableEntity || !imporHasField(imporErrorFields(t, body), "file", "5 MB") {
		t.Fatalf("batas 5 MB harus ditolak: %d %v", status, body)
	}

	// Import inventaris valid
	invCSV := "nama,kategori,jumlah,kondisi,kamar_kode,catatan\n" +
		"Kasur Baru,Furniture,2,baik,A1,Dua unit\n" +
		"Kipas Angin,Elektronik,1,rusak_ringan,,Tanpa kamar\n" +
		"Meja,Furniture,3,rusak_berat,A2,\n"
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/inventaris", nil, map[string]multipartFile{"file": {filename: "inventaris.csv", data: []byte(invCSV)}}, headerA)
	if status != http.StatusOK {
		t.Fatalf("import inventaris valid status=%d body=%v", status, body)
	}
	result = dataMap(t, body)
	if result["jenis"] != "inventaris" || imporInt(result["sukses"]) != 3 || imporInt(result["gagal"]) != 0 {
		t.Fatalf("hasil import inventaris salah: %v", result)
	}
	var invKasur, invKipas inventaris.Inventaris
	if err := env.db.Where("asrama_id = ? AND nama = ?", uuidMust(t, asramaA), "Kasur Baru").First(&invKasur).Error; err != nil {
		t.Fatalf("inventaris Kasur Baru tidak ditemukan: %v", err)
	}
	if invKasur.KamarID == nil || *invKasur.KamarID != uuidMust(t, kamarA1) || invKasur.Jumlah != 2 || invKasur.Catatan != "Dua unit" {
		t.Fatalf("inventaris Kasur Baru tidak sesuai: %+v", invKasur)
	}
	if err := env.db.Where("asrama_id = ? AND nama = ?", uuidMust(t, asramaA), "Kipas Angin").First(&invKipas).Error; err != nil {
		t.Fatalf("inventaris Kipas Angin tidak ditemukan: %v", err)
	}
	if invKipas.KamarID != nil || invKipas.Kondisi != inventaris.KondisiRusakRingan {
		t.Fatalf("inventaris Kipas Angin tidak sesuai: %+v", invKipas)
	}

	var invBeforeFailed int64
	env.db.Model(&inventaris.Inventaris{}).Count(&invBeforeFailed)
	failedInvCSV := "nama,kategori,jumlah,kondisi,kamar_kode,catatan\n" +
		"Valid Item,Furniture,1,baik,A1,\n" +
		",Furniture,1,baik,,\n" +
		"Jumlah Nol,Furniture,0,baik,,\n" +
		"Jumlah Huruf,Furniture,abc,baik,,\n" +
		"Kondisi Salah,Furniture,1,hilang,,\n" +
		"Kamar B,Furniture,1,baik,B1,\n" +
		"Tanpa Kategori,,1,baik,,\n"
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/inventaris", nil, map[string]multipartFile{"file": {filename: "inventaris-gagal.csv", data: []byte(failedInvCSV)}}, headerA)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("import inventaris invalid harus 422: %d %v", status, body)
	}
	fields = imporErrorFields(t, body)
	for _, expected := range []struct {
		field   string
		message string
	}{
		{"baris_3.nama", "wajib"},
		{"baris_4.jumlah", "lebih dari 0"},
		{"baris_5.jumlah", "lebih dari 0"},
		{"baris_6.kondisi", "Kondisi harus"},
		{"baris_7.kamar_kode", "tidak ditemukan"},
		{"baris_8.kategori", "wajib"},
	} {
		if !imporHasField(fields, expected.field, expected.message) {
			t.Fatalf("detail error inventaris tidak memuat %s (%s): %v", expected.field, expected.message, fields)
		}
	}
	var invAfterFailed int64
	env.db.Model(&inventaris.Inventaris{}).Count(&invAfterFailed)
	if invBeforeFailed != invAfterFailed {
		t.Fatalf("import inventaris gagal tidak boleh menyimpan data: %d->%d", invBeforeFailed, invAfterFailed)
	}
	var invalidItems int64
	env.db.Model(&inventaris.Inventaris{}).Where("nama IN ?", []string{"Valid Item", "Jumlah Nol", "Tanpa Kategori"}).Count(&invalidItems)
	if invalidItems != 0 {
		t.Fatalf("tidak boleh ada inventaris dari file gagal, dapat %d", invalidItems)
	}
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/impor/inventaris", nil, map[string]multipartFile{"file": {filename: "inventaris.csv", data: []byte(invCSV)}}, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("importer A ke asrama B harus 403, dapat %d %v", status, body)
	}

	// Export warga
	status, raw, response := env.doRaw(t, http.MethodGet, "/api/v1/export/warga", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("export warga xlsx status=%d body=%s", status, string(raw))
	}
	if !strings.Contains(response.Header.Get("Content-Type"), "spreadsheetml") || !strings.Contains(response.Header.Get("Content-Disposition"), "data-warga-") || !strings.HasSuffix(response.Header.Get("Content-Disposition"), ".xlsx\"") {
		t.Fatalf("header export warga xlsx salah: %v", response.Header)
	}
	_, wargaXLSXText := imporOpenXLSX(t, raw)
	for _, want := range []string{"Existing Warga A", "Sudah Pindah A", "Impor Warga A1", "Impor Warga A2", "Impor Warga A3"} {
		if !strings.Contains(wargaXLSXText, want) {
			t.Fatalf("export warga xlsx harus memuat %s", want)
		}
	}
	if strings.Contains(wargaXLSXText, "Existing Warga B") || strings.Contains(wargaXLSXText, "impor-existing-b@test.local") {
		t.Fatal("export warga asrama A tidak boleh memuat data asrama B")
	}
	if strings.Contains(wargaXLSXText, "password") {
		t.Fatal("export warga tidak boleh memuat password")
	}

	status, raw, response = env.doRaw(t, http.MethodGet, "/api/v1/export/warga?status=moved_out&format=csv", nil, headerA)
	if status != http.StatusOK || !strings.Contains(response.Header.Get("Content-Type"), "text/csv") {
		t.Fatalf("export warga moved_out gagal: %d %s", status, string(raw))
	}
	if !strings.Contains(string(raw), "Sudah Pindah A") || strings.Contains(string(raw), "Existing Warga A") {
		t.Fatalf("filter status moved_out salah: %s", string(raw))
	}
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/warga?status=active&q=Impor+Warga+A1&format=csv", nil, headerA)
	if status != http.StatusOK || !strings.Contains(string(raw), "Impor Warga A1") || strings.Contains(string(raw), "Impor Warga A2") {
		t.Fatalf("filter q export warga salah: %d %s", status, string(raw))
	}
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/warga?kamar_id="+kamarA1+"&format=csv", nil, headerA)
	if status != http.StatusOK || !strings.Contains(string(raw), "Existing Warga A") || !strings.Contains(string(raw), "Impor Warga A1") || strings.Contains(string(raw), "Impor Warga A2") {
		t.Fatalf("filter kamar export warga salah: %d %s", status, string(raw))
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/export/warga?format=pdf", nil, headerA)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("format export tidak valid harus 422: %d %v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/export/warga?status=invalid", nil, headerA)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("filter export tidak valid harus 422: %d %v", status, body)
	}
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/warga?asrama_id="+asramaB, nil, headerA)
	if status != http.StatusBadRequest {
		t.Fatalf("asrama_id query mentah harus 400, dapat %d %s", status, string(raw))
	}
	as(emailWargaOnly)
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/warga?format=csv", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("warga-only export warga harus 200, dapat %d %s", status, string(raw))
	}
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/inventaris?format=csv", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("warga-only export inventaris harus 403, dapat %d %s", status, string(raw))
	}
	as(testSuperAdminEmail, testSuperAdminPassword)
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/warga?format=csv", nil, headerB)
	if status != http.StatusOK || !strings.Contains(string(raw), "Existing Warga B") || strings.Contains(string(raw), "Existing Warga A") {
		t.Fatalf("super export warga asrama B salah: %d %s", status, string(raw))
	}

	// Export inventaris
	as(emailImporter)
	status, raw, response = env.doRaw(t, http.MethodGet, "/api/v1/export/inventaris", nil, headerA)
	if status != http.StatusOK {
		t.Fatalf("export inventaris xlsx status=%d body=%s", status, string(raw))
	}
	if !strings.Contains(response.Header.Get("Content-Type"), "spreadsheetml") || !strings.Contains(response.Header.Get("Content-Disposition"), "data-inventaris-") {
		t.Fatalf("header export inventaris salah: %v", response.Header)
	}
	_, invXLSXText := imporOpenXLSX(t, raw)
	for _, want := range []string{"Kasur Lama", "Kasur Baru", "Kipas Angin", "Meja"} {
		if !strings.Contains(invXLSXText, want) {
			t.Fatalf("export inventaris harus memuat %s", want)
		}
	}
	if strings.Contains(invXLSXText, "Lemari B") {
		t.Fatal("export inventaris asrama A tidak boleh memuat data asrama B")
	}
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/inventaris?kondisi=rusak_ringan&format=csv", nil, headerA)
	if status != http.StatusOK || !strings.Contains(string(raw), "Kipas Angin") || strings.Contains(string(raw), "Kasur Baru") {
		t.Fatalf("filter kondisi export inventaris salah: %d %s", status, string(raw))
	}
	status, raw, _ = env.doRaw(t, http.MethodGet, "/api/v1/export/inventaris?lokasi=umum&format=csv", nil, headerA)
	if status != http.StatusOK || !strings.Contains(string(raw), "Kipas Angin") || strings.Contains(string(raw), "Kasur Lama") {
		t.Fatalf("filter lokasi export inventaris salah: %d %s", status, string(raw))
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/export/inventaris?kondisi=hilang", nil, headerA)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("filter kondisi invalid harus 422: %d %v", status, body)
	}

	// Audit: sukses, gagal, export, tanpa PII
	var wargaImports []audit.Log
	if err := env.db.Where("aksi = ? AND asrama_id = ?", "warga.import", uuidMust(t, asramaA)).Order("created_at ASC, id ASC").Find(&wargaImports).Error; err != nil {
		t.Fatalf("membaca audit warga.import: %v", err)
	}
	if len(wargaImports) != 3 {
		t.Fatalf("harus ada 3 audit warga.import (2 sukses 1 gagal), dapat %d", len(wargaImports))
	}
	if imporInt(wargaImports[0].Detail["sukses"]) != 2 || imporInt(wargaImports[0].Detail["gagal"]) != 0 || imporInt(wargaImports[0].Detail["jumlah_baris"]) != 2 {
		t.Fatalf("detail audit warga.import sukses salah: %v", wargaImports[0].Detail)
	}
	if imporInt(wargaImports[2].Detail["sukses"]) != 0 || imporInt(wargaImports[2].Detail["gagal"]) != 10 {
		t.Fatalf("detail audit warga.import gagal salah: %v", wargaImports[2].Detail)
	}
	var invImports []audit.Log
	if err := env.db.Where("aksi = ? AND asrama_id = ?", "inventaris.import", uuidMust(t, asramaA)).Order("created_at ASC, id ASC").Find(&invImports).Error; err != nil {
		t.Fatalf("membaca audit inventaris.import: %v", err)
	}
	if len(invImports) != 2 || imporInt(invImports[0].Detail["sukses"]) != 3 || imporInt(invImports[1].Detail["gagal"]) != 6 {
		t.Fatalf("audit inventaris.import tidak sesuai: %+v", invImports)
	}
	var wargaExports []audit.Log
	if err := env.db.Where("aksi = ? AND asrama_id = ?", "warga.export", uuidMust(t, asramaA)).Find(&wargaExports).Error; err != nil {
		t.Fatalf("membaca audit warga.export: %v", err)
	}
	if len(wargaExports) < 3 {
		t.Fatalf("audit warga.export kurang: %d", len(wargaExports))
	}
	for _, entry := range wargaExports {
		if entry.Detail["format"] == nil || imporInt(entry.Detail["sukses"]) <= 0 || imporInt(entry.Detail["gagal"]) != 0 {
			t.Fatalf("detail audit warga.export tidak lengkap: %v", entry.Detail)
		}
	}
	var invExports []audit.Log
	if err := env.db.Where("aksi = ? AND asrama_id = ?", "inventaris.export", uuidMust(t, asramaA)).Find(&invExports).Error; err != nil {
		t.Fatalf("membaca audit inventaris.export: %v", err)
	}
	if len(invExports) < 1 {
		t.Fatal("audit inventaris.export tidak ditemukan")
	}
	allAudits := append(append(append([]audit.Log{}, wargaImports...), invImports...), append(wargaExports, invExports...)...)
	for _, entry := range allAudits {
		encoded, err := json.Marshal(entry.Detail)
		if err != nil {
			t.Fatalf("marshal detail audit: %v", err)
		}
		text := strings.ToLower(string(encoded))
		for _, forbidden := range []string{"impor-warga", "impor-existing", "impor-gagal", "existing warga", "kasur", "0812", "@test.local"} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("audit %s detail memuat PII/data baris %q: %s", entry.Aksi, forbidden, text)
			}
		}
	}
	var lastImport audit.Log
	if err := env.db.Where("aksi = ? AND asrama_id = ?", "warga.import", uuidMust(t, asramaA)).Order("created_at DESC, id DESC").First(&lastImport).Error; err != nil {
		t.Fatalf("membaca audit terakhir: %v", err)
	}
	if !lastImport.CreatedAt.Before(time.Now().Add(time.Minute)) || lastImport.UserID == nil || *lastImport.UserID != uuidMust(t, importer) {
		t.Fatalf("metadata audit import tidak sesuai: %+v", lastImport)
	}
	_ = existingB
	_ = pengelolaA
	_ = wargaOnly
}
