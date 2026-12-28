//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"testing"

	"askep/backend/internal/modules/rbac"
	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
)

type multipartFile struct {
	filename string
	data     []byte
}

func TestPendaftaranIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	login := func(email, password string) {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": email, "password": password}, nil)
		if status != http.StatusOK {
			t.Fatalf("login %s status=%d body=%v", email, status, body)
		}
	}
	createAsrama := func(nama string, tutup bool, docs []string) string {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas", map[string]any{
			"nama": nama, "jenis": "putra", "alamat": "Batam", "iuran_nominal": 100000,
			"syarat_asal_daerah": "Batam", "wajib_status_pelajar": true,
			"dokumen_wajib": docs, "pendaftaran_dibuka": !tutup,
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("buat asrama %s status=%d body=%v", nama, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	login(testSuperAdminEmail, testSuperAdminPassword)
	asramaA := createAsrama("Asrama Putra A", false, []string{"ktp"})
	asramaB := createAsrama("Asrama Putra B", false, []string{"ktp"})
	asramaClosed := createAsrama("Asrama Tutup", true, nil)
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}

	register := func(email string, payload map[string]any) string {
		t.Helper()
		base := map[string]any{
			"nama": "Budi", "email": email, "password": "rahasia12345",
			"jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}
		for key, value := range payload {
			base[key] = value
		}
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", base, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}

	budiID := register("budi@test.local", nil)
	login("budi@test.local", "rahasia12345")
	status, body, _ := env.doJSON(t, http.MethodGet, "/api/v1/pendaftaran/saya", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["pendaftaran"] != nil {
		t.Fatalf("saya awal status=%d body=%v", status, body)
	}
	openAsramas := dataMap(t, body)["asramas"].([]any)
	if len(openAsramas) != 2 {
		t.Fatalf("asrama tersedia harus 2 terbuka, dapat %v", openAsramas)
	}

	pdf := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n%%EOF\n")
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pendaftaran", map[string]string{
		"asrama_id": asramaA, "alamat": "Batam Centre", "catatan": "Mohon diterima",
	}, map[string]multipartFile{}, nil)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("submit tanpa dokumen status=%d body=%v", status, body)
	}
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pendaftaran", map[string]string{
		"asrama_id": asramaA,
	}, map[string]multipartFile{"ktp": {"ktp.txt", []byte("bukan dokumen gambar")}}, nil)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("submit format salah status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pendaftaran/saya", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["pendaftaran"] != nil {
		t.Fatalf("submit gagal tidak boleh membuat record: %v", body)
	}

	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pendaftaran", map[string]string{
		"asrama_id": asramaA, "alamat": "Batam Centre", "catatan": "Mohon diterima",
	}, map[string]multipartFile{"ktp": {"ktp.pdf", pdf}}, nil)
	if status != http.StatusCreated {
		t.Fatalf("submit valid status=%d body=%v", status, body)
	}
	created := dataMap(t, body)
	pendaftaranID := created["id"].(string)
	if created["status"] != "pending" || created["asrama_id"] != asramaA {
		t.Fatalf("pendaftaran tidak sesuai: %v", created)
	}
	docID := created["dokumen"].([]any)[0].(map[string]any)["id"].(string)

	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pendaftaran", map[string]string{
		"asrama_id": asramaA,
	}, map[string]multipartFile{"ktp": {"ktp.pdf", pdf}}, nil)
	if status != http.StatusConflict {
		t.Fatalf("submit ganda status=%d body=%v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pendaftaran/saya/asrama", map[string]any{"asrama_id": asramaClosed}, nil)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("ganti ke asrama tutup status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pendaftaran/saya/asrama", map[string]any{"asrama_id": asramaB}, nil)
	if status != http.StatusOK || dataMap(t, body)["asrama_id"] != asramaB {
		t.Fatalf("ganti asrama pending status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/pendaftaran/saya/asrama", map[string]any{"asrama_id": asramaA}, nil)
	if status != http.StatusOK || dataMap(t, body)["asrama_id"] != asramaA {
		t.Fatalf("ganti kembali asrama status=%d body=%v", status, body)
	}

	downloadStatus, downloadBody, downloadResp := env.doRaw(t, http.MethodGet, "/api/v1/pendaftaran/dokumen/"+docID, nil, nil)
	if downloadStatus != http.StatusOK || !bytes.Equal(downloadBody, pdf) || downloadResp.Header.Get("Content-Type") != "application/pdf" {
		t.Fatalf("unduh dokumen pemilik status=%d type=%s body=%q", downloadStatus, downloadResp.Header.Get("Content-Type"), downloadBody)
	}

	otherID := register("lain@test.local", nil)
	_ = otherID
	login("lain@test.local", "rahasia12345")
	downloadStatus, _, _ = env.doRaw(t, http.MethodGet, "/api/v1/pendaftaran/dokumen/"+docID, nil, nil)
	if downloadStatus != http.StatusForbidden {
		t.Fatalf("unduh dokumen pengguna lain status=%d", downloadStatus)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pendaftaran/"+pendaftaranID+"/approve", nil, headerA)
	if status != http.StatusForbidden {
		t.Fatalf("calon approve sendiri status=%d body=%v", status, body)
	}

	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pendaftaran?status=pending", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["meta"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("list pendaftaran pengelola status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pendaftaran/"+pendaftaranID+"/approve", nil, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "approved" {
		t.Fatalf("approve status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pendaftaran/"+pendaftaranID+"/approve", nil, headerA)
	if status != http.StatusConflict {
		t.Fatalf("approve ganda status=%d body=%v", status, body)
	}
	var penghuniCount int64
	if err := env.db.Model(&warga.Penghuni{}).Where(&warga.Penghuni{AsramaID: uuidMust(t, asramaA), UserID: uuidMust(t, budiID), Status: warga.StatusPenghuniAktif}).Count(&penghuniCount).Error; err != nil || penghuniCount != 1 {
		t.Fatalf("penghuni aktif=%d err=%v", penghuniCount, err)
	}
	var assignment rbac.UserRole
	if err := env.db.Where(&rbac.UserRole{UserID: uuidMust(t, budiID), AsramaID: ptrUUID(uuidMust(t, asramaA))}).Preload("Role").First(&assignment).Error; err != nil {
		t.Fatalf("membaca role warga: %v", err)
	}
	if assignment.Role == nil || assignment.Role.Slug != "warga" {
		t.Fatalf("role setelah approve bukan warga: %+v", assignment.Role)
	}

	login("budi@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/menus", nil, headerA)
	if status != http.StatusOK || !hasMenuKode(dataMap(t, body)["menus"].([]any), "dashboard") || hasMenuKode(dataMap(t, body)["menus"].([]any), "berita") {
		t.Fatalf("menu warga setelah approve tidak sesuai: %v", body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pendaftaran/saya", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["pendaftaran"].(map[string]any)["status"] != "approved" {
		t.Fatalf("saya setelah approve status=%d body=%v", status, body)
	}

	username := "calon2@test.local"
	register(username, map[string]any{"nama": "Calon Dua"})
	login(username, "rahasia12345")
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pendaftaran", map[string]string{"asrama_id": asramaClosed}, map[string]multipartFile{}, nil)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("submit asrama tutup status=%d body=%v", status, body)
	}
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pendaftaran", map[string]string{"asrama_id": asramaA}, map[string]multipartFile{"ktp": {"ktp.pdf", pdf}}, nil)
	if status != http.StatusCreated {
		t.Fatalf("submit calon2 status=%d body=%v", status, body)
	}
	secondID := dataMap(t, body)["id"].(string)
	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pendaftaran/"+secondID+"/reject", map[string]any{}, headerA)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("reject tanpa alasan status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pendaftaran/"+secondID+"/reject", map[string]any{"alasan_penolakan": "Dokumen belum lengkap"}, headerA)
	if status != http.StatusOK || dataMap(t, body)["status"] != "rejected" {
		t.Fatalf("reject valid status=%d body=%v", status, body)
	}

	login(username, "rahasia12345")
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pendaftaran", map[string]string{"asrama_id": asramaA}, map[string]multipartFile{"ktp": {"ktp.pdf", pdf}}, nil)
	if status != http.StatusCreated {
		t.Fatalf("daftar ulang setelah rejected status=%d body=%v", status, body)
	}
	reapplyID := dataMap(t, body)["id"].(string)
	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pendaftaran/"+reapplyID+"/approve", nil, headerB)
	if status != http.StatusForbidden {
		t.Fatalf("approve lintas asrama status=%d body=%v", status, body)
	}

	register("perempuan@test.local", map[string]any{"jenis_kelamin": "P"})
	login("perempuan@test.local", "rahasia12345")
	status, body = env.doMultipart(t, http.MethodPost, "/api/v1/pendaftaran", map[string]string{"asrama_id": asramaA}, map[string]multipartFile{"ktp": {"ktp.pdf", pdf}}, nil)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("gender tidak cocok status=%d body=%v", status, body)
	}
}

func (e *testEnvironment) doMultipart(t *testing.T, method, path string, fields map[string]string, files map[string]multipartFile, headers map[string]string) (int, map[string]any) {
	t.Helper()
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("tulis field multipart: %v", err)
		}
	}
	for field, file := range files {
		part, err := writer.CreateFormFile(field, file.filename)
		if err != nil {
			t.Fatalf("buat file multipart: %v", err)
		}
		if _, err := part.Write(file.data); err != nil {
			t.Fatalf("tulis file multipart: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("tutup multipart: %v", err)
	}
	request, err := http.NewRequest(method, e.server.URL+path, &buffer)
	if err != nil {
		t.Fatalf("membuat request multipart: %v", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Origin", testOrigin)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := e.client.Do(request)
	if err != nil {
		t.Fatalf("request multipart: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	raw, _ := io.ReadAll(response.Body)
	var decoded map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &decoded)
	}
	return response.StatusCode, decoded
}

func (e *testEnvironment) doRaw(t *testing.T, method, path string, body []byte, headers map[string]string) (int, []byte, *http.Response) {
	t.Helper()
	request, err := http.NewRequest(method, e.server.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("membuat request mentah: %v", err)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := e.client.Do(request)
	if err != nil {
		t.Fatalf("request mentah: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	raw, _ := io.ReadAll(response.Body)
	return response.StatusCode, raw, response
}

func uuidMust(t *testing.T, value string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(value)
	if err != nil {
		t.Fatalf("uuid tidak valid %q: %v", value, err)
	}
	return id
}

func ptrUUID(id uuid.UUID) *uuid.UUID {
	return &id
}
