//go:build integration

package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/audit"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/rbac"
	"github.com/google/uuid"
)

func auditFindMenu(items []any, kode string) map[string]any {
	for _, raw := range items {
		menu, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if menu["kode"] == kode {
			return menu
		}
		children, _ := menu["children"].([]any)
		if found := auditFindMenu(children, kode); found != nil {
			return found
		}
	}
	return nil
}

func auditHasField(body map[string]any, field string) bool {
	errorObject, ok := body["error"].(map[string]any)
	if !ok {
		return false
	}
	details, _ := errorObject["details"].([]any)
	for _, raw := range details {
		detail, ok := raw.(map[string]any)
		if ok && detail["field"] == field {
			return true
		}
	}
	return false
}

func TestAuditIntegration(t *testing.T) {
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
	asramaA := createAsrama("Asrama Audit A")
	asramaB := createAsrama("Asrama Audit B")
	headerA := map[string]string{"X-Asrama-Id": asramaA}
	headerB := map[string]string{"X-Asrama-Id": asramaB}
	asramaAUUID := uuidMust(t, asramaA)
	asramaBUUID := uuidMust(t, asramaB)

	status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/kamars", map[string]any{"kode": "A1", "kapasitas": 4}, headerA)
	if status != http.StatusCreated {
		t.Fatalf("buat kamar audit status=%d body=%v", status, body)
	}

	register := func(email string) string {
		status, body, _ := env.doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"nama": email, "email": email, "password": "rahasia12345", "no_hp": "081200000000",
			"jenis_kelamin": "L", "asal_daerah": "Batam", "status_pelajar": "mahasiswa",
		}, nil)
		if status != http.StatusCreated {
			t.Fatalf("register %s status=%d body=%v", email, status, body)
		}
		return dataMap(t, body)["id"].(string)
	}
	pengelolaA := register("audit-pengelola-a@test.local")
	pengelolaB := register("audit-pengelola-b@test.local")
	noPerm := register("audit-tanpa-izin@test.local")
	pengelolaAEmail := "audit-pengelola-a@test.local"
	pengelolaBEmail := "audit-pengelola-b@test.local"
	noPermEmail := "audit-tanpa-izin@test.local"

	var roleA rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaAUUID, "pengelola").First(&roleA).Error; err != nil {
		t.Fatalf("membaca role pengelola A: %v", err)
	}
	var roleB rbac.Role
	if err := env.db.Where("asrama_id = ? AND slug = ?", asramaBUUID, "pengelola").First(&roleB).Error; err != nil {
		t.Fatalf("membaca role pengelola B: %v", err)
	}
	assign := func(asramaID, roleID uuid.UUID, userID string) {
		entry := rbac.UserRole{ID: uuid.New(), UserID: uuidMust(t, userID), AsramaID: &asramaID, RoleID: roleID}
		if err := env.db.Create(&entry).Error; err != nil {
			t.Fatalf("assign user role: %v", err)
		}
	}
	assign(asramaAUUID, roleA.ID, pengelolaA)
	assign(asramaBUUID, roleB.ID, pengelolaB)
	roleNoPerm := rbac.Role{ID: uuid.New(), AsramaID: &asramaAUUID, Nama: "Tanpa Audit", Slug: "tanpa-audit"}
	if err := env.db.Create(&roleNoPerm).Error; err != nil {
		t.Fatalf("membuat role tanpa audit: %v", err)
	}
	assign(asramaAUUID, roleNoPerm.ID, noPerm)

	var superUser auth.User
	if err := env.db.Where(&auth.User{Email: testSuperAdminEmail}).First(&superUser).Error; err != nil {
		t.Fatalf("membaca super admin: %v", err)
	}
	pengelolaAUUID := uuidMust(t, pengelolaA)
	pengelolaBUUID := uuidMust(t, pengelolaB)

	// Fixture deterministik: A (28 & 29 WIB), B (29 WIB), global (30 WIB).
	wib := time.FixedZone("WIB", 7*60*60)
	makeLog := func(asramaID *uuid.UUID, userID uuid.UUID, detail audit.JSONMap, createdAt time.Time, entitas string) *audit.Log {
		return &audit.Log{
			ID: uuid.New(), AsramaID: asramaID, UserID: &userID,
			Aksi: "audit.test.event", Entitas: entitas, Detail: detail, CreatedAt: createdAt.UTC(),
		}
	}
	fixtures := []*audit.Log{
		makeLog(&asramaAUUID, superUser.ID, audit.JSONMap{"urutan": "1", "password": "rahasia-fixture", "email": "fixture@test.local"}, time.Date(2026, 12, 28, 23, 59, 0, 0, wib), "audit_test"),
		makeLog(&asramaAUUID, pengelolaAUUID, audit.JSONMap{"urutan": "2"}, time.Date(2026, 12, 29, 10, 0, 0, 0, wib), "audit_test"),
		makeLog(&asramaBUUID, pengelolaBUUID, audit.JSONMap{"urutan": "3"}, time.Date(2026, 12, 29, 23, 59, 0, 0, wib), "audit_test"),
		makeLog(nil, superUser.ID, audit.JSONMap{"urutan": "4"}, time.Date(2026, 12, 30, 0, 0, 0, 0, wib), "audit_test"),
	}
	for _, entry := range fixtures {
		if err := env.db.Create(entry).Error; err != nil {
			t.Fatalf("membuat fixture audit: %v", err)
		}
	}

	ctx := context.Background()
	if err := audit.Record(ctx, env.db, audit.Event{
		AsramaID: &asramaAUUID, UserID: &superUser.ID, Aksi: "audit.test.record", Entitas: "audit_test",
		Detail: map[string]any{"aman": "ya", "password": "rahasia-record", "token": "token-record", "no_hp": "081299999999", "nested": map[string]any{"secret": "s"}},
	}); err != nil {
		t.Fatalf("audit.Record test: %v", err)
	}
	var stored audit.Log
	if err := env.db.Where("aksi = ?", "audit.test.record").First(&stored).Error; err != nil {
		t.Fatalf("membaca audit record: %v", err)
	}
	storedRaw, _ := json.Marshal(stored.Detail)
	for _, forbidden := range []string{"rahasia-record", "token-record", "081299999999", `"password"`, `"token"`, `"no_hp"`, `"secret"`} {
		if strings.Contains(string(storedRaw), forbidden) {
			t.Fatalf("detail tersimpan memuat %q: %s", forbidden, string(storedRaw))
		}
	}
	if stored.Detail["aman"] != "ya" {
		t.Fatalf("detail aman hilang: %v", stored.Detail)
	}

	list := func(header map[string]string, query string) (int, map[string]any) {
		t.Helper()
		path := "/api/v1/audit-logs"
		if query != "" {
			path += "?" + query
		}
		status, body, _ := env.doJSON(t, http.MethodGet, path, nil, header)
		return status, body
	}
	itemsOf := func(t *testing.T, body map[string]any) []map[string]any {
		t.Helper()
		data, ok := body["data"].(map[string]any)
		if !ok {
			t.Fatalf("respons tanpa data: %v", body)
		}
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
		data := body["data"].(map[string]any)
		meta, ok := data["meta"].(map[string]any)
		if !ok {
			t.Fatalf("respons tanpa meta: %v", body)
		}
		return meta
	}
	urutanOf := func(items []map[string]any) []string {
		result := make([]string, 0, len(items))
		for _, item := range items {
			detail, _ := item["detail"].(map[string]any)
			value, _ := detail["urutan"].(string)
			result = append(result, value)
		}
		return result
	}

	// Super Admin tanpa header: semua asrama + aksi global (asrama_id NULL).
	as(testSuperAdminEmail, testSuperAdminPassword)
	status, body = list(nil, "aksi=audit.test.event&page_size=100")
	if status != http.StatusOK {
		t.Fatalf("super list status=%d body=%v", status, body)
	}
	items := itemsOf(t, body)
	if len(items) != 4 {
		t.Fatalf("super list harus 4 baris, dapat %d: %v", len(items), items)
	}
	if got := strings.Join(urutanOf(items), ","); got != "4,3,2,1" {
		t.Fatalf("urutan terbaru salah: %s", got)
	}
	meta := metaOf(t, body)
	if meta["total"] != float64(4) || meta["page"] != float64(1) || meta["page_size"] != float64(100) {
		t.Fatalf("meta super salah: %v", meta)
	}
	if items[3]["asrama_id"] != asramaA || items[3]["asrama_nama"] != "Asrama Audit A" || items[3]["user_nama"] == "" {
		t.Fatalf("baris A tidak lengkap: %v", items[3])
	}
	if items[0]["asrama_id"] != nil || items[0]["asrama_nama"] != "" {
		t.Fatalf("baris global harus asrama_id null: %v", items[0])
	}
	rowRaw, _ := json.Marshal(items[3])
	for _, forbidden := range []string{"rahasia-fixture", "fixture@test.local", `"password"`, `"email"`} {
		if strings.Contains(string(rowRaw), forbidden) {
			t.Fatalf("detail respons memuat %q: %s", forbidden, string(rowRaw))
		}
	}
	if items[0]["aksi"] != "audit.test.event" || items[0]["entitas"] != "audit_test" || items[0]["user_id"] != superUser.ID.String() {
		t.Fatalf("field response tidak sesuai: %v", items[0])
	}

	// Filter aksi sensitif nyata (asrama.create & kamar.create) tampil.
	status, body = list(nil, "aksi=asrama.create&asrama_id="+asramaA+"&page_size=100")
	if status != http.StatusOK {
		t.Fatalf("filter asrama.create status=%d body=%v", status, body)
	}
	createdRows := itemsOf(t, body)
	if len(createdRows) == 0 || createdRows[0]["entitas"] != "asrama" || createdRows[len(createdRows)-1]["asrama_id"] != asramaA {
		t.Fatalf("audit asrama.create tidak tampil benar: %v", createdRows)
	}
	status, body = list(nil, "aksi=kamar.create&asrama_id="+asramaA+"&page_size=100")
	if status != http.StatusOK {
		t.Fatalf("filter kamar.create status=%d body=%v", status, body)
	}
	kamarRows := itemsOf(t, body)
	if len(kamarRows) != 1 || kamarRows[0]["entitas"] != "kamar" {
		t.Fatalf("audit kamar.create tidak tampil benar: %v", kamarRows)
	}

	// Filter user_id + entitas, filter tanggal, pagination.
	status, body = list(nil, "aksi=audit.test.event&user_id="+pengelolaA+"&entitas=audit_test")
	if status != http.StatusOK || len(itemsOf(t, body)) != 1 {
		t.Fatalf("filter user+entitas salah: status=%d body=%v", status, body)
	}
	status, body = list(nil, "aksi=audit.test.event&from=2026-12-29&to=2026-12-29&page_size=100")
	if status != http.StatusOK {
		t.Fatalf("filter tanggal status=%d body=%v", status, body)
	}
	dateItems := itemsOf(t, body)
	if len(dateItems) != 2 || strings.Join(urutanOf(dateItems), ",") != "3,2" {
		t.Fatalf("filter tanggal WIB salah: %v", dateItems)
	}
	status, body = list(nil, "aksi=audit.test.event&page=1&page_size=2")
	if status != http.StatusOK {
		t.Fatalf("page 1 status=%d body=%v", status, body)
	}
	page1 := itemsOf(t, body)
	meta = metaOf(t, body)
	if len(page1) != 2 || strings.Join(urutanOf(page1), ",") != "4,3" || meta["total"] != float64(4) || meta["page_size"] != float64(2) {
		t.Fatalf("page 1 salah: items=%v meta=%v", urutanOf(page1), meta)
	}
	status, body = list(nil, "aksi=audit.test.event&page=2&page_size=2")
	if status != http.StatusOK {
		t.Fatalf("page 2 status=%d body=%v", status, body)
	}
	if page2 := itemsOf(t, body); len(page2) != 2 || strings.Join(urutanOf(page2), ",") != "2,1" {
		t.Fatalf("page 2 salah: %v", urutanOf(page2))
	}
	status, body = list(nil, "aksi=audit.test.event&page=3&page_size=2")
	if status != http.StatusOK || len(itemsOf(t, body)) != 0 {
		t.Fatalf("page 3 harus kosong: status=%d body=%v", status, body)
	}
	status, body = list(nil, "aksi=audit.test.event&page=0&page_size=500")
	if status != http.StatusOK || metaOf(t, body)["page"] != float64(1) || metaOf(t, body)["page_size"] != float64(100) {
		t.Fatalf("normalisasi pagination salah: status=%d body=%v", status, body)
	}
	status, body = list(nil, "entitas=tidak_ada")
	if status != http.StatusOK || len(itemsOf(t, body)) != 0 {
		t.Fatalf("filter entitas kosong harus 0 item: status=%d body=%v", status, body)
	}

	// Filter asrama_id untuk Super Admin (mode semua vs header vs query eksplisit).
	status, body = list(nil, "aksi=audit.test.event&asrama_id="+asramaB)
	if status != http.StatusOK {
		t.Fatalf("super filter B status=%d body=%v", status, body)
	}
	if rows := itemsOf(t, body); len(rows) != 1 || rows[0]["asrama_id"] != asramaB {
		t.Fatalf("super filter B salah: %v", rows)
	}
	status, body = list(headerA, "aksi=audit.test.event")
	if status != http.StatusOK {
		t.Fatalf("super header A status=%d body=%v", status, body)
	}
	if rows := itemsOf(t, body); len(rows) != 2 {
		t.Fatalf("super header A harus 2 baris A: %v", rows)
	}
	status, body = list(headerA, "aksi=audit.test.event&asrama_id="+asramaB)
	if status != http.StatusOK {
		t.Fatalf("super header A query B status=%d body=%v", status, body)
	}
	if rows := itemsOf(t, body); len(rows) != 1 || rows[0]["asrama_id"] != asramaB {
		t.Fatalf("super query asrama eksplisit harus dihormati: %v", rows)
	}

	// Pengelola A hanya melihat asrama A; tidak bisa melihat B/global walau query asrama_id=B.
	as(pengelolaAEmail)
	status, body = list(headerA, "aksi=audit.test.event&page_size=100")
	if status != http.StatusOK {
		t.Fatalf("pengelola A list status=%d body=%v", status, body)
	}
	rowsA := itemsOf(t, body)
	if len(rowsA) != 2 {
		t.Fatalf("pengelola A harus 2 baris, dapat %v", rowsA)
	}
	for _, row := range rowsA {
		if row["asrama_id"] != asramaA {
			t.Fatalf("pengelola A melihat baris lain: %v", row)
		}
	}
	status, body = list(headerA, "aksi=audit.test.event&asrama_id="+asramaB)
	if status != http.StatusOK || len(itemsOf(t, body)) != 2 {
		t.Fatalf("filter asrama_id B harus diabaikan untuk pengelola A: status=%d body=%v", status, body)
	}
	if rows := itemsOf(t, body); rows[0]["asrama_id"] != asramaA {
		t.Fatalf("scope pengelola A bocor: %v", rows)
	}
	status, _ = list(headerB, "aksi=audit.test.event")
	if status != http.StatusForbidden {
		t.Fatalf("pengelola A header B harus 403, dapat %d", status)
	}
	status, _ = list(nil, "aksi=audit.test.event")
	if status != http.StatusBadRequest {
		t.Fatalf("pengelola A tanpa header harus 400, dapat %d", status)
	}

	// Pengelola B hanya melihat B.
	as(pengelolaBEmail)
	status, body = list(headerB, "aksi=audit.test.event&page_size=100")
	if status != http.StatusOK {
		t.Fatalf("pengelola B list status=%d body=%v", status, body)
	}
	rowsB := itemsOf(t, body)
	if len(rowsB) != 1 || rowsB[0]["asrama_id"] != asramaB || rowsB[0]["detail"].(map[string]any)["urutan"] != "3" {
		t.Fatalf("scope pengelola B salah: %v", rowsB)
	}

	// User tanpa izin audit ditolak.
	as(noPermEmail)
	status, _ = list(headerA, "")
	if status != http.StatusForbidden {
		t.Fatalf("user tanpa can_view audit harus 403, dapat %d", status)
	}

	// Tanpa login ditolak 401.
	savedJar := env.client.Jar
	env.client.Jar = nil
	status, _ = list(headerA, "")
	env.client.Jar = savedJar
	if status != http.StatusUnauthorized {
		t.Fatalf("tanpa login harus 401, dapat %d", status)
	}
	as(testSuperAdminEmail, testSuperAdminPassword)

	// Validasi filter.
	for name, query := range map[string]string{
		"from":      "from=2026-12-32",
		"to":        "from=2026-12-29&to=2026-12-28",
		"user_id":   "user_id=bukan-uuid",
		"asrama_id": "asrama_id=bukan-uuid",
	} {
		status, body = list(nil, query)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" || !auditHasField(body, name) {
			t.Fatalf("validasi %s salah: status=%d body=%v", name, status, body)
		}
	}

	// Menu audit read-only: can_manage/import/export ditolak; /me/menus super hanya view.
	status, body, _ = env.doJSON(t, http.MethodGet, "/api/v1/me/menus", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me menus super status=%d body=%v", status, body)
	}
	data := dataMap(t, body)
	menuItems, _ := data["menus"].([]any)
	auditMenu := auditFindMenu(menuItems, "audit")
	if auditMenu == nil {
		t.Fatalf("menu audit tidak ditemukan di /me/menus: %v", data)
	}
	aksi := auditMenu["aksi"].(map[string]any)
	if aksi["can_view"] != true || aksi["can_manage"] != false || aksi["can_import"] != false || aksi["can_export"] != false {
		t.Fatalf("aksi menu audit super harus view saja: %v", aksi)
	}
	var auditMenuModel rbac.Menu
	if err := env.db.Where("kode = ?", "audit").First(&auditMenuModel).Error; err != nil {
		t.Fatalf("membaca menu audit: %v", err)
	}
	for _, field := range []string{"can_manage", "can_import", "can_export"} {
		payload := map[string]any{"menus": []map[string]any{{
			"menu_id": auditMenuModel.ID, "can_view": true, field: true,
		}}}
		status, body, _ = env.doJSON(t, http.MethodPut, "/api/v1/roles/"+roleA.ID.String()+"/menus", payload, headerA)
		if status != http.StatusUnprocessableEntity || errorCode(body) != "VALIDATION_ERROR" {
			t.Fatalf("grant audit %s harus ditolak 422: status=%d body=%v", field, status, body)
		}
	}

	// Tidak ada endpoint mutasi audit.
	var auditCountBefore int64
	if err := env.db.Model(&audit.Log{}).Count(&auditCountBefore).Error; err != nil {
		t.Fatalf("hitung audit sebelum mutasi: %v", err)
	}
	mutateHeaders := map[string]string{"Content-Type": "application/json", "Origin": testOrigin}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		status, rawBody, _ := env.doRaw(t, method, "/api/v1/audit-logs", []byte(`{}`), mutateHeaders)
		if status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
			t.Fatalf("mutasi audit %s harus ditolak, dapat %d %s", method, status, string(rawBody))
		}
		status, rawBody, _ = env.doRaw(t, method, "/api/v1/audit-logs/"+fixtures[0].ID.String(), []byte(`{}`), mutateHeaders)
		if status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
			t.Fatalf("mutasi audit %s/:id harus ditolak, dapat %d %s", method, status, string(rawBody))
		}
	}
	var auditCountAfter int64
	if err := env.db.Model(&audit.Log{}).Count(&auditCountAfter).Error; err != nil {
		t.Fatalf("hitung audit setelah mutasi: %v", err)
	}
	if auditCountAfter != auditCountBefore {
		t.Fatalf("jumlah audit berubah setelah permintaan mutasi: %d -> %d", auditCountBefore, auditCountAfter)
	}
}
