//go:build integration

package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/config"
	"askep/backend/internal/database"
	"askep/backend/internal/middleware"
	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/berita"
	"askep/backend/internal/modules/inventaris"
	"askep/backend/internal/modules/kamar"
	"askep/backend/internal/modules/kegiatan"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/modules/pelanggaran"
	"askep/backend/internal/modules/peminjaman"
	"askep/backend/internal/modules/pendaftaran"
	"askep/backend/internal/modules/pengaduan"
	"askep/backend/internal/modules/pengumuman"
	"askep/backend/internal/modules/rbac"
	"askep/backend/internal/modules/struktur"
	"askep/backend/internal/modules/tamu"
	"askep/backend/internal/modules/warga"
	"askep/backend/internal/server"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	testJWTSecret          = "test-secret-yang-panjangnya-lebih-dari-32-byte"
	testSuperAdminEmail    = "superadmin@test.local"
	testSuperAdminPassword = "superadmin123"
	testOrigin             = "http://localhost:5173"
)

type testEnvironment struct {
	db     *gorm.DB
	cfg    config.Config
	server *httptest.Server
	client *http.Client
}

func newTestEnvironment(t *testing.T) *testEnvironment {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL belum diset; integration test dilewati")
	}

	cfg := config.Config{
		AppEnv:                 "development",
		AppPort:                "8080",
		DatabaseURL:            dsn,
		JWTSecret:              testJWTSecret,
		JWTTTL:                 time.Hour,
		CookieSecure:           false,
		CORSOrigin:             testOrigin,
		UploadDir:              t.TempDir(),
		MaxUploadMB:            5,
		SchedulerEnabled:       false,
		SchedulerTZ:            "Asia/Jakarta",
		SeedSuperAdminEmail:    testSuperAdminEmail,
		SeedSuperAdminPassword: testSuperAdminPassword,
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("koneksi database test: %v", err)
	}
	resetTestDatabase(t, db, cfg)

	httpServer := httptest.NewServer(server.NewRouter(cfg, db))
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("membuat cookie jar: %v", err)
	}

	t.Cleanup(func() {
		httpServer.Close()
		if err := database.Close(db); err != nil {
			t.Logf("menutup database test: %v", err)
		}
	})

	return &testEnvironment{
		db:     db,
		cfg:    cfg,
		server: httpServer,
		client: &http.Client{Jar: jar, Timeout: 10 * time.Second},
	}
}

func resetTestDatabase(t *testing.T, db *gorm.DB, cfg config.Config) {
	t.Helper()
	models := []any{
		&audit.Log{},
		&tamu.Tamu{},
		&pengaduan.Pengaduan{},
		&pelanggaran.Pelanggaran{},
		&pengumuman.Pengumuman{},
		&berita.Berita{},
		&peminjaman.PeminjamanArea{},
		&peminjaman.Area{},
		&struktur.StrukturOrganisasi{},
		&kegiatan.AbsensiKegiatan{},
		&kegiatan.Kegiatan{},
		&keuangan.Pembayaran{},
		&keuangan.Tagihan{},
		&pendaftaran.DokumenPendaftaran{},
		&pendaftaran.Pendaftaran{},
		&warga.MutasiKamar{},
		&warga.Penghuni{},
		&inventaris.Inventaris{},
		&kamar.Kamar{},
		&rbac.UserRole{},
		&rbac.RoleMenu{},
		&rbac.Role{},
		&rbac.Menu{},
		&auth.Session{},
		&auth.User{},
		&asrama.Asrama{},
	}
	for _, model := range models {
		if err := db.Migrator().DropTable(model); err != nil {
			t.Fatalf("drop tabel test %T: %v", model, err)
		}
	}

	ctx := context.Background()
	if err := database.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate database test: %v", err)
	}
	if err := database.Seed(ctx, db, cfg); err != nil {
		t.Fatalf("seed database test: %v", err)
	}
}

func (e *testEnvironment) doJSON(t *testing.T, method, path string, payload any, headers map[string]string) (int, map[string]any, *http.Response) {
	t.Helper()

	var bodyReader io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		bodyReader = bytes.NewReader(encoded)
	}

	request, err := http.NewRequest(method, e.server.URL+path, bodyReader)
	if err != nil {
		t.Fatalf("membuat request: %v", err)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && headers["Origin"] == "" {
		request.Header.Set("Origin", testOrigin)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	response, err := e.client.Do(request)
	if err != nil {
		t.Fatalf("request %s %s: %v", method, path, err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("membaca respons: %v", err)
	}
	var decoded map[string]any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("respons bukan JSON (%s %s): %s", method, path, string(raw))
		}
	}
	return response.StatusCode, decoded, response
}

func dataMap(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("respons tidak memiliki objek data: %v", body)
	}
	return data
}

func errorCode(body map[string]any) string {
	errorObject, ok := body["error"].(map[string]any)
	if !ok {
		return ""
	}
	code, _ := errorObject["code"].(string)
	return code
}

func TestAuthFlowIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	registerPayload := map[string]any{
		"nama":           "Budi Santoso",
		"email":          "Budi@Test.Local",
		"password":       "rahasia12345",
		"no_hp":          "081234567890",
		"jenis_kelamin":  "L",
		"asal_daerah":    "Batam",
		"status_pelajar": "mahasiswa",
	}

	status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", registerPayload, nil)
	if status != http.StatusCreated {
		t.Fatalf("register status = %d, body = %v", status, body)
	}
	registered := dataMap(t, body)
	if registered["email"] != "budi@test.local" {
		t.Fatalf("email = %v, want budi@test.local", registered["email"])
	}
	if registered["is_super_admin"] != false {
		t.Fatalf("is_super_admin = %v, want false", registered["is_super_admin"])
	}
	if _, exists := registered["password_hash"]; exists {
		t.Fatal("respons register tidak boleh memuat password_hash")
	}

	var user auth.User
	if err := env.db.Where(&auth.User{Email: "budi@test.local"}).First(&user).Error; err != nil {
		t.Fatalf("membaca user hasil register: %v", err)
	}
	if !strings.HasPrefix(user.PasswordHash, "$argon2id$") || strings.Contains(user.PasswordHash, "rahasia12345") {
		t.Fatalf("password_hash tidak aman: %q", user.PasswordHash)
	}
	valid, err := auth.VerifyPassword("rahasia12345", user.PasswordHash)
	if err != nil || !valid {
		t.Fatalf("VerifyPassword() = %v, %v", valid, err)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/register", registerPayload, nil)
	if status != http.StatusConflict || errorCode(body) != "CONFLICT" {
		t.Fatalf("register duplikat status = %d, body = %v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"nama":     "",
		"email":    "bukan-email",
		"password": "123",
	}, nil)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("register invalid status = %d, body = %v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "budi@test.local",
		"password": "password-salah",
	}, nil)
	if status != http.StatusUnauthorized || errorCode(body) != "UNAUTHORIZED" {
		t.Fatalf("login salah status = %d, body = %v", status, body)
	}

	status, body, loginResponse := env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "BUDI@test.local",
		"password": "rahasia12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("login status = %d, body = %v", status, body)
	}
	loginData := dataMap(t, body)
	if loginData["is_super_admin"] != false {
		t.Fatalf("is_super_admin login = %v", loginData["is_super_admin"])
	}
	if _, exists := loginData["password_hash"]; exists {
		t.Fatal("respons login tidak boleh memuat password_hash")
	}

	setCookie := loginResponse.Header.Get("Set-Cookie")
	for _, fragment := range []string{"askep_session=", "HttpOnly", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(setCookie, fragment) {
			t.Fatalf("Set-Cookie tidak memuat %q: %q", fragment, setCookie)
		}
	}
	if strings.Contains(setCookie, "Secure") {
		t.Fatalf("cookie lokal tidak boleh Secure: %q", setCookie)
	}
	cookies := loginResponse.Cookies()
	if len(cookies) == 0 || cookies[0].Name != "askep_session" {
		t.Fatalf("cookie sesi tidak ditemukan: %v", cookies)
	}
	if _, err := auth.NewTokenManager(env.cfg.JWTSecret, env.cfg.JWTTTL).Parse(cookies[0].Value, time.Now().UTC()); err != nil {
		t.Fatalf("cookie bukan JWT yang valid: %v", err)
	}
	var session auth.Session
	if err := env.db.Where(&auth.Session{UserID: user.ID}).First(&session).Error; err != nil {
		t.Fatalf("membaca sesi login: %v", err)
	}
	if session.RevokedAt != nil || !session.ExpiresAt.After(time.Now().UTC()) {
		t.Fatalf("sesi login tidak aktif: %+v", session)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["email"] != "budi@test.local" {
		t.Fatalf("GET /me status = %d, body = %v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/asramas", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("GET /me/asramas status = %d, body = %v", status, body)
	}
	asramaData := dataMap(t, body)
	if asramaData["is_super_admin"] != false {
		t.Fatalf("is_super_admin = %v", asramaData["is_super_admin"])
	}
	if memberships, ok := asramaData["asramas"].([]any); !ok || len(memberships) != 0 {
		t.Fatalf("calon warga harus punya 0 asrama: %v", asramaData)
	}

	status, body, _ = env.doJSON(t, http.MethodPatch, "/api/v1/me", map[string]any{
		"nama":  "Budi Santoso Putra",
		"no_hp": "081299999999",
	}, nil)
	if status != http.StatusOK || dataMap(t, body)["nama"] != "Budi Santoso Putra" {
		t.Fatalf("PATCH /me status = %d, body = %v", status, body)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/me/password", map[string]any{
		"current_password": "password-salah",
		"new_password":     "rahasiaBaru123",
	}, nil)
	if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
		t.Fatalf("password salah status = %d, body = %v", status, body)
	}

	status, body, passwordResponse := env.doJSON(t, http.MethodPost, "/api/v1/me/password", map[string]any{
		"current_password": "rahasia12345",
		"new_password":     "rahasiaBaru123",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("ganti password status = %d, body = %v", status, body)
	}
	clearedCookie := passwordResponse.Header.Get("Set-Cookie")
	if !strings.Contains(clearedCookie, "Max-Age=0") && !strings.Contains(clearedCookie, "Max-Age=-1") {
		t.Fatalf("cookie harus dibersihkan setelah ganti password: %q", clearedCookie)
	}

	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusUnauthorized || errorCode(body) != "UNAUTHORIZED" {
		t.Fatalf("sesi lama harus dicabut status = %d, body = %v", status, body)
	}
	var sessions []auth.Session
	if err := env.db.Where(&auth.Session{UserID: user.ID}).Find(&sessions).Error; err != nil {
		t.Fatalf("membaca semua sesi: %v", err)
	}
	for _, item := range sessions {
		if item.RevokedAt == nil {
			t.Fatalf("semua sesi harus dicabut setelah ganti password: %+v", item)
		}
	}

	status, _, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "budi@test.local",
		"password": "rahasia12345",
	}, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("password lama masih bisa login: status = %d", status)
	}

	status, _, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "budi@test.local",
		"password": "rahasiaBaru123",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("password baru gagal login: status = %d", status)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/logout", nil, map[string]string{"Origin": "http://evil.example"})
	if status != http.StatusForbidden || errorCode(body) != "FORBIDDEN" {
		t.Fatalf("logout origin asing status = %d, body = %v", status, body)
	}
	status, _, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("sesi tidak boleh tercabut oleh request CSRF yang ditolak: %d", status)
	}

	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/logout", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("logout status = %d, body = %v", status, body)
	}
	status, _, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("setelah logout /me harus 401: %d", status)
	}

	status, _, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "superadmin@test.local",
		"password": "superadmin123",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("login super admin status = %d", status)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["is_super_admin"] != true {
		t.Fatalf("me super admin status = %d, body = %v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/asramas", nil, nil)
	if status != http.StatusOK || dataMap(t, body)["is_super_admin"] != true {
		t.Fatalf("me/asramas super admin status = %d, body = %v", status, body)
	}

	var logs []audit.Log
	if err := env.db.Order("created_at ASC").Find(&logs).Error; err != nil {
		t.Fatalf("membaca audit log: %v", err)
	}
	actions := make(map[string]int)
	for _, entry := range logs {
		actions[entry.Aksi]++
		detail, err := json.Marshal(entry.Detail)
		if err != nil {
			t.Fatalf("marshal detail audit: %v", err)
		}
		lowered := strings.ToLower(string(detail))
		for _, forbidden := range []string{"password", "token", "rahasia"} {
			if strings.Contains(lowered, forbidden) {
				t.Fatalf("detail audit memuat data sensitif %q: %s", forbidden, detail)
			}
		}
	}
	for _, action := range []string{audit.ActionLogin, audit.ActionLogout, audit.ActionPasswordChange} {
		if actions[action] == 0 {
			t.Fatalf("audit %s tidak tercatat: %v", action, actions)
		}
	}
	if actions[audit.ActionLogin] < 2 {
		t.Fatalf("audit login sukses/gagal tidak lengkap: %v", actions)
	}
}

func TestLoginRateLimitIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"nama":     "Rate Limit",
		"email":    "ratelimit@test.local",
		"password": "rahasia12345",
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("register status = %d, body = %v", status, body)
	}

	for attempt := 0; attempt < 5; attempt++ {
		status, _, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
			"email":    "ratelimit@test.local",
			"password": "salah-terus",
		}, nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("percobaan %d status = %d, want 401", attempt+1, status)
		}
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "ratelimit@test.local",
		"password": "rahasia12345",
	}, nil)
	if status != http.StatusTooManyRequests || errorCode(body) != "RATE_LIMITED" {
		t.Fatalf("percobaan ke-6 status = %d, body = %v", status, body)
	}
}

func TestSessionExpiryAndInactiveUserIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	payload := map[string]any{
		"nama":     "Sesi Uji",
		"email":    "sesi@test.local",
		"password": "rahasia12345",
	}
	status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", payload, nil)
	if status != http.StatusCreated {
		t.Fatalf("register status = %d, body = %v", status, body)
	}
	status, _, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "sesi@test.local",
		"password": "rahasia12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("login status = %d", status)
	}

	var user auth.User
	if err := env.db.Where(&auth.User{Email: "sesi@test.local"}).First(&user).Error; err != nil {
		t.Fatalf("membaca user: %v", err)
	}
	if err := env.db.Model(&auth.Session{}).Where(&auth.Session{UserID: user.ID}).Update("expires_at", time.Now().UTC().Add(-time.Hour)).Error; err != nil {
		t.Fatalf("mengubah expires_at: %v", err)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusUnauthorized || errorCode(body) != "UNAUTHORIZED" {
		t.Fatalf("sesi kedaluwarsa status = %d, body = %v", status, body)
	}

	status, _, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "sesi@test.local",
		"password": "rahasia12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("login ulang status = %d", status)
	}
	if err := env.db.Model(&auth.User{}).Where(&auth.User{ID: user.ID}).Update("is_active", false).Error; err != nil {
		t.Fatalf("menonaktifkan user: %v", err)
	}
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me", nil, nil)
	if status != http.StatusUnauthorized || errorCode(body) != "UNAUTHORIZED" {
		t.Fatalf("user nonaktif /me status = %d, body = %v", status, body)
	}
	status, body, _ = env.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "sesi@test.local",
		"password": "rahasia12345",
	}, nil)
	if status != http.StatusUnauthorized || errorCode(body) != "UNAUTHORIZED" {
		t.Fatalf("user nonaktif login status = %d, body = %v", status, body)
	}
}

func TestRBACAndIsolationIntegration(t *testing.T) {
	env := newTestEnvironment(t)
	ctx := context.Background()

	asramaA := asrama.Asrama{ID: uuid.New(), Nama: "Asrama A", Jenis: "putra", IsActive: true}
	asramaB := asrama.Asrama{ID: uuid.New(), Nama: "Asrama B", Jenis: "putri", IsActive: true}
	asramaNonaktif := asrama.Asrama{ID: uuid.New(), Nama: "Asrama Lama", Jenis: "putra", IsActive: false}
	for _, item := range []*asrama.Asrama{&asramaA, &asramaB, &asramaNonaktif} {
		if err := env.db.Create(item).Error; err != nil {
			t.Fatalf("membuat asrama: %v", err)
		}
	}
	if err := env.db.Model(&asramaNonaktif).Update("is_active", false).Error; err != nil {
		t.Fatalf("menonaktifkan asrama: %v", err)
	}

	roleA := rbac.Role{ID: uuid.New(), AsramaID: &asramaA.ID, Nama: "Pengelola A", Slug: "pengelola-a"}
	roleB := rbac.Role{ID: uuid.New(), AsramaID: &asramaB.ID, Nama: "Pengelola B", Slug: "pengelola-b"}
	roleLama := rbac.Role{ID: uuid.New(), AsramaID: &asramaNonaktif.ID, Nama: "Pengelola Lama", Slug: "pengelola-lama"}
	for _, item := range []*rbac.Role{&roleA, &roleB, &roleLama} {
		if err := env.db.Create(item).Error; err != nil {
			t.Fatalf("membuat role: %v", err)
		}
	}

	menuIDs := make(map[string]uuid.UUID)
	for _, kode := range []string{"data_warga", "kamar", "audit", "pengaturan.pengguna", "grup.data_asrama"} {
		var menu rbac.Menu
		if err := env.db.Where(&rbac.Menu{Kode: kode}).First(&menu).Error; err != nil {
			t.Fatalf("membaca menu %s: %v", kode, err)
		}
		menuIDs[kode] = menu.ID
	}

	grant := func(roleID uuid.UUID, menuKode string, view, manage bool) {
		t.Helper()
		entry := rbac.RoleMenu{RoleID: roleID, MenuID: menuIDs[menuKode], CanView: view, CanManage: manage}
		if err := env.db.Create(&entry).Error; err != nil {
			t.Fatalf("membuat role_menu %s: %v", menuKode, err)
		}
	}
	grant(roleA.ID, "data_warga", true, true)
	grant(roleA.ID, "audit", true, false)
	grant(roleA.ID, "grup.data_asrama", true, false)
	grant(roleA.ID, "pengaturan.pengguna", true, true)
	grant(roleB.ID, "kamar", true, false)
	grant(roleB.ID, "data_warga", false, false)
	grant(roleLama.ID, "data_warga", true, true)

	hash, err := auth.HashPassword("rahasia12345")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	userA := auth.User{ID: uuid.New(), Nama: "User A", Email: "usera@test.local", PasswordHash: hash, StatusPelajar: "lainnya", IsActive: true}
	userB := auth.User{ID: uuid.New(), Nama: "User B", Email: "userb@test.local", PasswordHash: hash, StatusPelajar: "lainnya", IsActive: true}
	multi := auth.User{ID: uuid.New(), Nama: "User Multi", Email: "multiuser@test.local", PasswordHash: hash, StatusPelajar: "lainnya", IsActive: true}
	calon := auth.User{ID: uuid.New(), Nama: "Calon Warga", Email: "calon@test.local", PasswordHash: hash, StatusPelajar: "lainnya", IsActive: true}
	for _, item := range []*auth.User{&userA, &userB, &multi, &calon} {
		if err := env.db.Create(item).Error; err != nil {
			t.Fatalf("membuat user: %v", err)
		}
	}

	assign := func(userID uuid.UUID, asramaID *uuid.UUID, roleID uuid.UUID) {
		t.Helper()
		entry := rbac.UserRole{ID: uuid.New(), UserID: userID, AsramaID: asramaID, RoleID: roleID}
		if err := env.db.Create(&entry).Error; err != nil {
			t.Fatalf("membuat user_role: %v", err)
		}
	}
	assign(userA.ID, &asramaA.ID, roleA.ID)
	assign(userB.ID, &asramaB.ID, roleB.ID)
	assign(multi.ID, &asramaA.ID, roleA.ID)
	assign(multi.ID, &asramaB.ID, roleB.ID)
	assign(calon.ID, &asramaNonaktif.ID, roleLama.ID)

	var superUser auth.User
	if err := env.db.Where(&auth.User{Email: testSuperAdminEmail}).First(&superUser).Error; err != nil {
		t.Fatalf("membaca super admin hasil seed: %v", err)
	}
	var superRole rbac.Role
	if err := env.db.Where(&rbac.Role{Slug: rbac.SuperAdminRoleSlug}).Where(map[string]any{"asrama_id": nil}).First(&superRole).Error; err != nil {
		t.Fatalf("membaca role super_admin hasil seed: %v", err)
	}
	if !superRole.IsLocked || superRole.AsramaID != nil {
		t.Fatalf("role super_admin harus global dan terkunci: %+v", superRole)
	}

	access := rbac.NewAccessService(env.db)

	superFlag, err := access.IsSuperAdmin(ctx, superUser.ID)
	if err != nil || !superFlag {
		t.Fatalf("IsSuperAdmin(super) = %v, %v", superFlag, err)
	}
	superFlag, err = access.IsSuperAdmin(ctx, userA.ID)
	if err != nil || superFlag {
		t.Fatalf("IsSuperAdmin(userA) = %v, %v", superFlag, err)
	}

	contextA, ok, err := access.ResolveAsrama(ctx, userA.ID, false, asramaA.ID)
	if err != nil || !ok || contextA.RoleID == nil || *contextA.RoleID != roleA.ID {
		t.Fatalf("ResolveAsrama(userA, A) = %+v, %v, %v", contextA, ok, err)
	}
	if _, ok, err := access.ResolveAsrama(ctx, userA.ID, false, asramaB.ID); err != nil || ok {
		t.Fatalf("userA tidak boleh mengakses asrama B: ok=%v err=%v", ok, err)
	}
	if _, ok, err := access.ResolveAsrama(ctx, calon.ID, false, asramaA.ID); err != nil || ok {
		t.Fatalf("calon warga tanpa role tidak boleh mengakses endpoint asrama: ok=%v err=%v", ok, err)
	}
	if _, ok, err := access.ResolveAsrama(ctx, calon.ID, false, asramaNonaktif.ID); err != nil || ok {
		t.Fatalf("asrama nonaktif harus ditolak: ok=%v err=%v", ok, err)
	}

	contextMultiA, ok, err := access.ResolveAsrama(ctx, multi.ID, false, asramaA.ID)
	if err != nil || !ok || contextMultiA.RoleID == nil || *contextMultiA.RoleID != roleA.ID {
		t.Fatalf("ResolveAsrama(multi, A) = %+v, %v, %v", contextMultiA, ok, err)
	}
	contextMultiB, ok, err := access.ResolveAsrama(ctx, multi.ID, false, asramaB.ID)
	if err != nil || !ok || contextMultiB.RoleID == nil || *contextMultiB.RoleID != roleB.ID {
		t.Fatalf("ResolveAsrama(multi, B) = %+v, %v, %v", contextMultiB, ok, err)
	}

	assertPermission := func(ac middleware.AsramaContext, kode, aksi string, want bool) {
		t.Helper()
		allowed, err := access.CheckPermission(ctx, ac, kode, aksi)
		if err != nil {
			t.Fatalf("CheckPermission(%s, %s) error = %v", kode, aksi, err)
		}
		if allowed != want {
			t.Fatalf("CheckPermission(%s, %s) = %v, want %v (ac=%+v)", kode, aksi, allowed, want, ac)
		}
	}

	assertPermission(contextA, "data_warga", middleware.AksiView, true)
	assertPermission(contextA, "data_warga", middleware.AksiManage, true)
	assertPermission(contextA, "kamar", middleware.AksiView, false)
	assertPermission(contextA, "data_warga", middleware.AksiImport, false)
	assertPermission(contextA, "grup.data_asrama", middleware.AksiView, false)
	assertPermission(contextA, "pengaturan.pengguna", middleware.AksiView, false)
	assertPermission(contextMultiA, "data_warga", middleware.AksiView, true)
	assertPermission(contextMultiB, "data_warga", middleware.AksiView, false)
	assertPermission(contextMultiB, "kamar", middleware.AksiView, true)

	if err := env.db.Model(&rbac.Menu{}).Where(&rbac.Menu{ID: menuIDs["data_warga"]}).Update("is_active", false).Error; err != nil {
		t.Fatalf("menonaktifkan menu: %v", err)
	}
	assertPermission(contextA, "data_warga", middleware.AksiView, false)
	if err := env.db.Model(&rbac.Menu{}).Where(&rbac.Menu{ID: menuIDs["data_warga"]}).Update("is_active", true).Error; err != nil {
		t.Fatalf("mengaktifkan menu: %v", err)
	}
	assertPermission(contextA, "data_warga", middleware.AksiView, true)

	superContext, ok, err := access.ResolveAsrama(ctx, superUser.ID, true, asramaA.ID)
	if err != nil || !ok || !superContext.IsSuperAdmin || superContext.AsramaID == nil || *superContext.AsramaID != asramaA.ID {
		t.Fatalf("ResolveAsrama(super, A) = %+v, %v, %v", superContext, ok, err)
	}
	assertPermission(superContext, "kamar", middleware.AksiView, true)
	assertPermission(superContext, "pengaturan.pengguna", middleware.AksiManage, true)
	allAsrama := middleware.AsramaContext{UserID: superUser.ID, IsSuperAdmin: true, AllAsrama: true}
	assertPermission(allAsrama, "data_warga", middleware.AksiView, true)
	assertPermission(allAsrama, "data_warga", middleware.AksiManage, false)
	assertPermission(allAsrama, "pengaturan.pengguna", middleware.AksiView, true)

	meMulti, err := access.ListMeAsramas(ctx, multi.ID, false)
	if err != nil {
		t.Fatalf("ListMeAsramas(multi): %v", err)
	}
	if len(meMulti.Asramas) != 2 {
		t.Fatalf("multi harus punya 2 asrama, dapat %d: %+v", len(meMulti.Asramas), meMulti)
	}
	for _, item := range meMulti.Asramas {
		if item.RoleID == nil || item.RoleSlug == nil {
			t.Fatalf("keanggotaan harus memuat role: %+v", item)
		}
	}

	meCalon, err := access.ListMeAsramas(ctx, calon.ID, false)
	if err != nil {
		t.Fatalf("ListMeAsramas(calon): %v", err)
	}
	if len(meCalon.Asramas) != 0 {
		t.Fatalf("asrama nonaktif tidak boleh muncul untuk calon: %+v", meCalon)
	}

	meSuper, err := access.ListMeAsramas(ctx, superUser.ID, true)
	if err != nil {
		t.Fatalf("ListMeAsramas(super): %v", err)
	}
	if !meSuper.IsSuperAdmin || len(meSuper.Asramas) != 2 {
		t.Fatalf("super admin harus melihat 2 asrama aktif: %+v", meSuper)
	}
	for _, item := range meSuper.Asramas {
		if item.RoleID != nil || item.RoleSlug != nil {
			t.Fatalf("super admin tidak memakai role per asrama: %+v", item)
		}
	}
}
