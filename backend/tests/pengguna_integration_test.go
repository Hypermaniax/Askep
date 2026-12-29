//go:build integration

package tests

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/rbac"
	"github.com/google/uuid"
)

func TestPenggunaIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	jars := map[string]http.CookieJar{}
	login := func(email, password string) http.CookieJar {
		t.Helper()
		if jar, ok := jars[email]; ok {
			env.client.Jar = jar
			return jar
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
		return jar
	}
	login(testSuperAdminEmail, testSuperAdminPassword)

	status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/asramas", map[string]any{
		"nama": "Asrama Pengguna A", "jenis": "putra", "alamat": "Batam", "wajib_status_pelajar": false,
		"pendaftaran_dibuka": true, "dokumen_wajib": []string{},
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("buat asrama status=%d body=%v", status, body)
	}
	asramaA := dataMap(t, body)["id"].(string)
	asramaAUUID := uuidMust(t, asramaA)
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	var roleA rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaAUUID, "pengelola").First(&roleA).Error; err != nil {
		t.Fatalf("membaca role pengelola: %v", err)
	}
	var superRole rbac.Role
	if err := env.db.Where("asrama_id IS NULL AND slug = ?", rbac.SuperAdminRoleSlug).First(&superRole).Error; err != nil {
		t.Fatalf("membaca role super admin: %v", err)
	}
	var superUser auth.User
	if err := env.db.Where(&auth.User{Email: testSuperAdminEmail}).First(&superUser).Error; err != nil {
		t.Fatalf("membaca super admin: %v", err)
	}

	createUser := func(payload map[string]any) (string, string) {
		t.Helper()
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/pengguna", payload, nil)
		if status != http.StatusCreated {
			t.Fatalf("buat pengguna status=%d body=%v", status, body)
		}
		data := dataMap(t, body)
		id, _ := data["id"].(string)
		password, _ := data["password_sementara"].(string)
		if id == "" || password == "" {
			t.Fatalf("respons buat pengguna tidak lengkap: %v", data)
		}
		if _, exists := data["password_hash"]; exists {
			t.Fatal("respons buat pengguna tidak boleh memuat password_hash")
		}
		if data["is_active"] != true || data["is_super_admin"] != false {
			t.Fatalf("status awal pengguna salah: %v", data)
		}
		if membership, ok := data["keanggotaan"].([]any); !ok || len(membership) != 0 {
			t.Fatalf("keanggotaan awal harus array kosong: %v", data["keanggotaan"])
		}
		return id, password
	}

	userA, passwordA := createUser(map[string]any{
		"nama": "  Pengguna Alpha  ", "email": "  Pengguna.Alpha@Test.Local ",
		"no_hp": "081234567890", "jenis_kelamin": "l", "asal_daerah": "  Batam ",
		"status_pelajar": "mahasiswa",
	})
	userB, passwordB := createUser(map[string]any{
		"nama": "Pengguna Beta", "email": "pengguna.beta@test.local",
		"no_hp": "081298765432", "jenis_kelamin": "P", "asal_daerah": "Tanjung Pinang",
		"status_pelajar": "pelajar",
	})
	userAUUID := uuidMust(t, userA)
	userBUUID := uuidMust(t, userB)

	// Verifikasi penyimpanan aman & audit create.
	var storedA auth.User
	if err := env.db.Where(&auth.User{ID: userAUUID}).First(&storedA).Error; err != nil {
		t.Fatalf("membaca user A: %v", err)
	}
	if storedA.Nama != "Pengguna Alpha" || storedA.Email != "pengguna.alpha@test.local" || storedA.NoHP != "081234567890" ||
		storedA.JenisKelamin != "L" || storedA.AsalDaerah != "Batam" || storedA.StatusPelajar != "mahasiswa" {
		t.Fatalf("data user A tidak ternormalisasi: %+v", storedA)
	}
	if !strings.HasPrefix(storedA.PasswordHash, "$argon2id$") || strings.Contains(storedA.PasswordHash, passwordA) {
		t.Fatalf("password_hash tidak aman: %q", storedA.PasswordHash)
	}
	valid, err := auth.VerifyPassword(passwordA, storedA.PasswordHash)
	if err != nil || !valid {
		t.Fatalf("password sementara tidak cocok dengan hash: valid=%v err=%v", valid, err)
	}
	var createAudit audit.Log
	if err := env.db.Where("aksi = ? AND entitas_id = ?", "pengguna.create", userAUUID).First(&createAudit).Error; err != nil {
		t.Fatalf("audit pengguna.create tidak ditemukan: %v", err)
	}
	if createAudit.AsramaID != nil || createAudit.UserID == nil || *createAudit.UserID != superUser.ID || createAudit.Entitas != "pengguna" {
		t.Fatalf("audit create salah: %+v", createAudit)
	}
	createRaw, _ := json.Marshal(createAudit.Detail)
	if strings.Contains(string(createRaw), passwordA) || strings.Contains(string(createRaw), "pengguna.alpha@test.local") || strings.Contains(string(createRaw), `"password"`) {
		t.Fatalf("audit create memuat data sensitif: %s", string(createRaw))
	}

	// Email unik case-insensitive & validasi create.
	var userCountBefore int64
	if err := env.db.Model(&auth.User{}).Count(&userCountBefore).Error; err != nil {
		t.Fatalf("hitung user: %v", err)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna", map[string]any{
		"nama": "Duplikat", "email": "PENGGUNA.ALPHA@TEST.LOCAL",
	}, nil)
	if status != http.StatusConflict || errorCode(body) != "CONFLICT" {
		t.Fatalf("email duplikat harus 409: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna", map[string]any{
		"nama": "Duplikat Super", "email": testSuperAdminEmail,
	}, nil)
	if status != http.StatusConflict {
		t.Fatalf("email super duplikat harus 409: status=%d body=%v", status, body)
	}
	for field, payload := range map[string]map[string]any{
		"nama":           {"nama": " ", "email": "valid1@test.local"},
		"email":          {"nama": "Valid", "email": "bukan-email"},
		"jenis_kelamin":  {"nama": "Valid", "email": "valid2@test.local", "jenis_kelamin": "X"},
		"status_pelajar": {"nama": "Valid", "email": "valid3@test.local", "status_pelajar": "dosen"},
	} {
		status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna", payload, nil)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" || !auditHasField(body, field) {
			t.Fatalf("validasi create %s salah: status=%d body=%v", field, status, body)
		}
	}
	var userCountAfter int64
	if err := env.db.Model(&auth.User{}).Count(&userCountAfter).Error; err != nil {
		t.Fatalf("hitung user setelah validasi: %v", err)
	}
	if userCountAfter != userCountBefore {
		t.Fatalf("create invalid mengubah jumlah user: %d -> %d", userCountBefore, userCountAfter)
	}

	// Keanggotaan user A (read-only) untuk filter daftar.
	assignment := rbac.UserRole{ID: uuid.New(), UserID: userAUUID, AsramaID: &asramaAUUID, RoleID: roleA.ID}
	if err := env.db.Create(&assignment).Error; err != nil {
		t.Fatalf("assign keanggotaan A: %v", err)
	}

	listUsers := func(query string) (int, map[string]any) {
		t.Helper()
		path := "/api/v1/pengguna"
		if query != "" {
			path += "?" + query
		}
		status, body, _ := env.doJSON(t, http.MethodGet, path, nil, nil)
		return status, body
	}
	itemsOf := func(t *testing.T, body map[string]any) []map[string]any {
		t.Helper()
		data := dataMap(t, body)
		rawItems, _ := data["items"].([]any)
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
	metaOf := func(t *testing.T, body map[string]any) map[string]any {
		t.Helper()
		meta, ok := dataMap(t, body)["meta"].(map[string]any)
		if !ok {
			t.Fatalf("respons tanpa meta: %v", body)
		}
		return meta
	}
	findItem := func(items []map[string]any, id string) map[string]any {
		for _, item := range items {
			if item["id"] == id {
				return item
			}
		}
		return nil
	}

	status, body = listUsers("q=alpha")
	if status != http.StatusOK {
		t.Fatalf("list q=alpha status=%d body=%v", status, body)
	}
	alphaItems := itemsOf(t, body)
	if len(alphaItems) != 1 || alphaItems[0]["id"] != userA || alphaItems[0]["email"] != "pengguna.alpha@test.local" {
		t.Fatalf("filter q nama salah: %v", alphaItems)
	}
	if raw, _ := json.Marshal(alphaItems[0]); strings.Contains(string(raw), "password_hash") || strings.Contains(string(raw), "password_sementara") {
		t.Fatalf("list memuat data password: %s", string(raw))
	}
	membership, ok := alphaItems[0]["keanggotaan"].([]any)
	if !ok || len(membership) != 1 {
		t.Fatalf("keanggotaan user A salah: %v", alphaItems[0]["keanggotaan"])
	}
	membershipEntry := membership[0].(map[string]any)
	if membershipEntry["asrama_id"] != asramaA || membershipEntry["asrama_nama"] != "Asrama Pengguna A" ||
		membershipEntry["role_nama"] != roleA.Nama || membershipEntry["role_slug"] != "pengelola" {
		t.Fatalf("isi keanggotaan user A salah: %v", membershipEntry)
	}

	status, body = listUsers("q=pengguna.beta@test.local")
	if status != http.StatusOK {
		t.Fatalf("list q email status=%d body=%v", status, body)
	}
	if items := itemsOf(t, body); len(items) != 1 || items[0]["id"] != userB {
		t.Fatalf("filter q email salah: %v", items)
	}
	status, body = listUsers("asrama_id=" + asramaA)
	if status != http.StatusOK {
		t.Fatalf("filter asrama status=%d body=%v", status, body)
	}
	if items := itemsOf(t, body); len(items) != 1 || items[0]["id"] != userA {
		t.Fatalf("filter asrama salah: %v", items)
	}
	status, body = listUsers("role_id=" + roleA.ID.String())
	if status != http.StatusOK {
		t.Fatalf("filter role status=%d body=%v", status, body)
	}
	if items := itemsOf(t, body); len(items) != 1 || items[0]["id"] != userA {
		t.Fatalf("filter role salah: %v", items)
	}
	status, body = listUsers("q=superadmin")
	if status != http.StatusOK {
		t.Fatalf("list superadmin status=%d body=%v", status, body)
	}
	superItems := itemsOf(t, body)
	superItem := findItem(superItems, superUser.ID.String())
	if superItem == nil || superItem["is_super_admin"] != true {
		t.Fatalf("super admin harus ditandai is_super_admin: %v", superItems)
	}
	superMembership := superItem["keanggotaan"].([]any)
	if len(superMembership) != 1 {
		t.Fatalf("keanggotaan super admin salah: %v", superMembership)
	}
	if entry := superMembership[0].(map[string]any); entry["asrama_id"] != nil || entry["role_slug"] != rbac.SuperAdminRoleSlug {
		t.Fatalf("keanggotaan global super admin salah: %v", entry)
	}
	status, body = listUsers("page=1&per_page=2")
	if status != http.StatusOK || len(itemsOf(t, body)) != 2 || metaOf(t, body)["per_page"] != float64(2) || metaOf(t, body)["total"].(float64) < 3 {
		t.Fatalf("pagination per_page salah: status=%d body=%v", status, body)
	}
	status, body = listUsers("page=1&page_size=1")
	if status != http.StatusOK || len(itemsOf(t, body)) != 1 || metaOf(t, body)["per_page"] != float64(1) {
		t.Fatalf("alias page_size salah: status=%d body=%v", status, body)
	}
	status, body = listUsers("page=0&per_page=500")
	if status != http.StatusOK || metaOf(t, body)["page"] != float64(1) || metaOf(t, body)["per_page"] != float64(100) {
		t.Fatalf("normalisasi pagination salah: status=%d body=%v", status, body)
	}
	status, body = listUsers("q=tidak_ada_pengguna_ini")
	if status != http.StatusOK || len(itemsOf(t, body)) != 0 {
		t.Fatalf("filter kosong harus 0 item: status=%d body=%v", status, body)
	}
	for field, query := range map[string]string{
		"status":    "status=unknown",
		"asrama_id": "asrama_id=bukan-uuid",
		"role_id":   "role_id=bukan-uuid",
	} {
		status, body = listUsers(query)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" || !auditHasField(body, field) {
			t.Fatalf("validasi filter %s salah: status=%d body=%v", field, status, body)
		}
	}

	// Non-Super Admin ditolak 403 di seluruh endpoint; tanpa login 401.
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"nama": "Pengelola Biasa", "email": "pengelola-biasa@test.local", "password": "rahasia12345",
		"no_hp": "081211112222", "jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("register pengelola status=%d body=%v", status, body)
	}
	pengelolaID := uuidMust(t, dataMap(t, body)["id"].(string))
	pengelolaAssignment := rbac.UserRole{ID: uuid.New(), UserID: pengelolaID, AsramaID: &asramaAUUID, RoleID: roleA.ID}
	if err := env.db.Create(&pengelolaAssignment).Error; err != nil {
		t.Fatalf("assign pengelola: %v", err)
	}
	login("pengelola-biasa@test.local", "rahasia12345")
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengguna", nil, headerA)
	if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
		t.Fatalf("pengelola list harus 403: status=%d body=%v", status, body)
	}
	for _, endpoint := range []struct {
		method string
		path   string
		body   map[string]any
	}{
		{http.MethodPost, "/api/v1/pengguna", map[string]any{"nama": "Ditolak", "email": "ditolak@test.local"}},
		{http.MethodPost, "/api/v1/pengguna/" + userA + "/reset-password", nil},
		{http.MethodPost, "/api/v1/pengguna/" + userA + "/nonaktif", nil},
		{http.MethodPost, "/api/v1/pengguna/" + userA + "/aktif", nil},
		{http.MethodPost, "/api/v1/pengguna/" + userA + "/revoke-sessions", nil},
	} {
		status, body, _ = env.doJSON(t, endpoint.method, endpoint.path, endpoint.body, headerA)
		if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
			t.Fatalf("endpoint %s %s harus 403 pengelola: status=%d body=%v", endpoint.method, endpoint.path, status, body)
		}
	}
	var rejectedCount int64
	if err := env.db.Model(&auth.User{}).Where("email = ?", "ditolak@test.local").Count(&rejectedCount).Error; err != nil || rejectedCount != 0 {
		t.Fatalf("pengelola tidak boleh membuat user: count=%d err=%v", rejectedCount, err)
	}
	savedJar := env.client.Jar
	env.client.Jar = nil
	status, _, _ = env.doJSON(t, http.MethodGet, "/api/v1/pengguna", nil, nil)
	env.client.Jar = savedJar
	if status != http.StatusUnauthorized {
		t.Fatalf("tanpa login harus 401, dapat %d", status)
	}

	// Menu pengaturan.pengguna tidak dapat diberikan ke role asrama.
	login(testSuperAdminEmail, testSuperAdminPassword)
	var penggunaMenu rbac.Menu
	if err := env.db.Where("kode = ?", "pengaturan.pengguna").First(&penggunaMenu).Error; err != nil {
		t.Fatalf("membaca menu pengaturan.pengguna: %v", err)
	}
	status, body, _ = env.doJSON(t, http.MethodPut, "/api/v1/roles/"+roleA.ID.String()+"/menus", map[string]any{
		"menus": []map[string]any{{"menu_id": penggunaMenu.ID, "can_view": true, "can_manage": true}},
	}, headerA)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("grant pengaturan.pengguna harus ditolak 422: status=%d body=%v", status, body)
	}

	// Reset password: revoke semua sesi, password lama gagal, password baru bekerja.
	jarA := login("pengguna.alpha@test.local", passwordA)
	var activeSessions int64
	if err := env.db.Model(&auth.Session{}).Where("user_id = ? AND revoked_at IS NULL", userAUUID).Count(&activeSessions).Error; err != nil || activeSessions < 1 {
		t.Fatalf("sesi aktif A harus >=1: count=%d err=%v", activeSessions, err)
	}
	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/"+userA+"/reset-password", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("reset password status=%d body=%v", status, body)
	}
	resetData := dataMap(t, body)
	newPasswordA, _ := resetData["password_sementara"].(string)
	if newPasswordA == "" || newPasswordA == passwordA {
		t.Fatalf("password sementara reset tidak valid: %v", resetData)
	}
	if resetData["id"] != userA || resetData["revoked_sessions"].(float64) < 1 {
		t.Fatalf("respons reset tidak lengkap: %v", resetData)
	}
	var remainingSessions int64
	if err := env.db.Model(&auth.Session{}).Where("user_id = ? AND revoked_at IS NULL", userAUUID).Count(&remainingSessions).Error; err != nil || remainingSessions != 0 {
		t.Fatalf("semua sesi A harus dicabut setelah reset: count=%d err=%v", remainingSessions, err)
	}
	if err := env.db.Where(&auth.User{ID: userAUUID}).First(&storedA).Error; err != nil {
		t.Fatalf("membaca A setelah reset: %v", err)
	}
	if valid, _ := auth.VerifyPassword(newPasswordA, storedA.PasswordHash); !valid {
		t.Fatal("password sementara reset tidak cocok dengan hash tersimpan")
	}
	if strings.Contains(storedA.PasswordHash, newPasswordA) {
		t.Fatal("password sementara tersimpan plaintext")
	}
	env.client.Jar = jarA
	status, _, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("sesi lama A harus 401 setelah reset, dapat %d", status)
	}
	status, _, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "pengguna.alpha@test.local", "password": passwordA}, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("password lama A harus gagal login, dapat %d", status)
	}
	delete(jars, "pengguna.alpha@test.local")
	jarAnew := login("pengguna.alpha@test.local", newPasswordA)
	env.client.Jar = jarAnew
	status, _, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("login password baru A harus 200, dapat %d", status)
	}

	// Revoke sesi A tanpa mengubah password.
	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/"+userA+"/revoke-sessions", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["revoked_sessions"].(float64) < 1 || dataMap(t, body)["id"] != userA {
		t.Fatalf("revoke sessions salah: status=%d body=%v", status, body)
	}
	env.client.Jar = jarAnew
	status, _, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("sesi A setelah revoke harus 401, dapat %d", status)
	}
	delete(jars, "pengguna.alpha@test.local")
	login("pengguna.alpha@test.local", newPasswordA)
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("sesi baru setelah revoke harus 200, dapat %d body=%v", status, body)
	}

	// Nonaktif/aktif user B: revoke sesi, tolak login, aktifkan kembali.
	jarB := login("pengguna.beta@test.local", passwordB)
	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/"+userB+"/nonaktif", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("nonaktif B status=%d body=%v", status, body)
	}
	inactiveData := dataMap(t, body)
	if inactiveData["is_active"] != false || len(inactiveData["keanggotaan"].([]any)) != 0 {
		t.Fatalf("respons nonaktif B salah: %v", inactiveData)
	}
	if err := env.db.Model(&auth.Session{}).Where("user_id = ? AND revoked_at IS NULL", userBUUID).Count(&remainingSessions).Error; err != nil || remainingSessions != 0 {
		t.Fatalf("sesi B harus dicabut saat nonaktif: count=%d err=%v", remainingSessions, err)
	}
	env.client.Jar = jarB
	status, _, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("sesi lama B setelah nonaktif harus 401, dapat %d", status)
	}
	delete(jars, "pengguna.beta@test.local")
	status, _, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "pengguna.beta@test.local", "password": passwordB}, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("user nonaktif harus gagal login, dapat %d", status)
	}
	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/"+userB+"/aktif", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["is_active"] != true {
		t.Fatalf("aktif kembali B gagal: status=%d body=%v", status, body)
	}
	login("pengguna.beta@test.local", passwordB)
	status, _, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("login setelah aktif harus 200, dapat %d", status)
	}

	// User tidak ditemukan / ID invalid.
	login(testSuperAdminEmail, testSuperAdminPassword)
	missingID := uuid.New().String()
	for _, suffix := range []string{"/reset-password", "/nonaktif", "/aktif", "/revoke-sessions"} {
		status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/"+missingID+suffix, nil, nil)
		if status != http.StatusNotFound || errorCode(body) != "NOT_FOUND" {
			t.Fatalf("endpoint %s user hilang harus 404: status=%d body=%v", suffix, status, body)
		}
	}
	status, _, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/bukan-uuid/nonaktif", nil, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("ID invalid harus 400, dapat %d", status)
	}

	// Proteksi Super Admin aktif terakhir.
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/"+superUser.ID.String()+"/nonaktif", nil, nil)
	if status != http.StatusConflict || errorCode(body) != "CONFLICT" {
		t.Fatalf("nonaktif super admin terakhir harus 409: status=%d body=%v", status, body)
	}
	var superStored auth.User
	if err := env.db.Where(&auth.User{ID: superUser.ID}).First(&superStored).Error; err != nil || !superStored.IsActive {
		t.Fatalf("super admin terakhir harus tetap aktif: %+v err=%v", superStored, err)
	}
	var blockedAudit int64
	if err := env.db.Model(&audit.Log{}).Where("aksi = ? AND entitas_id = ?", "pengguna.nonaktif", superUser.ID).Count(&blockedAudit).Error; err != nil || blockedAudit != 0 {
		t.Fatalf("nonaktif super admin terakhir tidak boleh menulis audit: count=%d err=%v", blockedAudit, err)
	}
	env.client.Jar = jars[testSuperAdminEmail]
	status, _, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("sesi super admin tidak boleh tercabut saat nonaktif ditolak, dapat %d", status)
	}

	super2, _ := createUser(map[string]any{
		"nama": "Super Admin Kedua", "email": "super-admin-kedua@test.local",
	})
	super2UUID := uuidMust(t, super2)
	globalAssign := rbac.UserRole{ID: uuid.New(), UserID: super2UUID, RoleID: superRole.ID}
	if err := env.db.Create(&globalAssign).Error; err != nil {
		t.Fatalf("assign super admin kedua: %v", err)
	}
	login(testSuperAdminEmail, testSuperAdminPassword)
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/"+super2+"/nonaktif", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["is_active"] != false {
		t.Fatalf("nonaktif super admin kedua harus boleh: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/"+superUser.ID.String()+"/nonaktif", nil, nil)
	if status != http.StatusConflict {
		t.Fatalf("super admin terakhir (setelah yang lain nonaktif) harus 409: status=%d body=%v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/pengguna/"+super2+"/aktif", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["is_active"] != true {
		t.Fatalf("aktif super admin kedua gagal: status=%d body=%v", status, body)
	}

	// Tidak ada hard-delete user.
	deleteHeaders := map[string]string{"Content-Type": "application/json", "Origin": testOrigin}
	status, rawDelete, _ := env.doRaw(t, http.MethodDelete, "/api/v1/pengguna/"+userB, []byte(`{}`), deleteHeaders)
	if status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE pengguna harus ditolak, dapat %d %s", status, string(rawDelete))
	}
	var persistedB int64
	if err := env.db.Model(&auth.User{}).Where("id = ?", userBUUID).Count(&persistedB).Error; err != nil || persistedB != 1 {
		t.Fatalf("user B tidak boleh terhapus: count=%d err=%v", persistedB, err)
	}

	// Audit lengkap tanpa password/PII.
	var logs []audit.Log
	if err := env.db.Where("entitas = ?", "pengguna").Order("created_at ASC").Find(&logs).Error; err != nil {
		t.Fatalf("membaca audit pengguna: %v", err)
	}
	actions := make(map[string]int)
	for _, entry := range logs {
		actions[entry.Aksi]++
		raw, _ := json.Marshal(entry.Detail)
		text := string(raw)
		for _, forbidden := range []string{passwordA, newPasswordA, passwordB, "pengguna.alpha@test.local", "pengguna.beta@test.local", `"password"`, `"email"`, `"no_hp"`} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("audit %s memuat data sensitif %q: %s", entry.Aksi, forbidden, text)
			}
		}
		if entry.AsramaID != nil || entry.UserID == nil || *entry.UserID != superUser.ID {
			t.Fatalf("audit pengguna harus global dengan aktor super admin: %+v", entry)
		}
	}
	for _, action := range []string{"pengguna.create", "pengguna.reset_password", "pengguna.nonaktif", "pengguna.aktif", "pengguna.revoke_sessions"} {
		if actions[action] < 1 {
			t.Fatalf("audit %s tidak tercatat: %v", action, actions)
		}
	}
	// Event tersedia lewat API audit read-only.
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/audit-logs?entitas=pengguna&page_size=100", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("audit-logs pengguna status=%d body=%v", status, body)
	}
	auditItems := itemsOf(t, body)
	seenActions := make(map[string]bool)
	auditRaw, _ := json.Marshal(body)
	for _, item := range auditItems {
		if action, ok := item["aksi"].(string); ok {
			seenActions[action] = true
		}
	}
	for _, action := range []string{"pengguna.create", "pengguna.reset_password", "pengguna.nonaktif", "pengguna.aktif", "pengguna.revoke_sessions"} {
		if !seenActions[action] {
			t.Fatalf("aksi %s tidak muncul di /audit-logs: %v", action, seenActions)
		}
	}
	for _, forbidden := range []string{passwordA, newPasswordA, passwordB, "password_sementara"} {
		if strings.Contains(string(auditRaw), forbidden) {
			t.Fatalf("respons audit-logs memuat %q", forbidden)
		}
	}
}
