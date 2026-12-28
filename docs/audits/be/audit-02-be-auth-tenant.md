# Audit 02-BE — auth, role dasar & isolasi asrama (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-02-be](../../tasks/be/task-02-be-auth-tenant.md)

## 👤 Anda

- [x] Kontrak/endpoint backend auth, role dasar & isolasi asrama berjalan dengan data contoh (daftar → login → logout; ganti password)
- [x] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (sesi kedaluwarsa/dicabut, user nonaktif, calon warga mengakses endpoint asrama)
- [x] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [x] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [x] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [x] JWT di cookie HttpOnly + baris `sessions`; logout/revoke & ganti password mencabut sesi
- [x] Helper `requirePermission` & penolakan calon warga terbukti; seed menu bergrup final 22 daun + 5 grup (termasuk `berita`) & role Super Admin terkunci
- [x] CSRF protection aktif untuk request mutasi; audit auth tanpa password/token
- [x] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi: `internal/modules/auth/` (model `users`/`sessions`, argon2id, JWT `golang-jwt/jwt/v5`, cookie `askep_session` HttpOnly/SameSite=Lax/Secure mengikuti `COOKIE_SECURE` yang wajib `true` di production, `sessions` + revoke, rate limit login per IP+email, audit login sukses/gagal, logout, ganti password), `internal/middleware/` (Auth, CSRF Origin/Referer, Asrama `X-Asrama-Id`, `RequirePermission`), `internal/audit/` (`audit.Record` append-only, `JSONMap`, tanpa PII/secret), `internal/modules/rbac/` (model `roles`/`role_menus`/`user_roles`, seed role global `super_admin` terkunci + seed user dari `SEED_SUPERADMIN_*`, AccessService membership/permission, `GET /me/asramas`), `internal/modules/asrama/model.go` (tabel `asramas` minimal untuk FK/keanggotaan; CRUD asrama/role tetap untuk task-03a-be).
- Endpoint: `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `POST /api/v1/auth/logout`, `GET /api/v1/me`, `PATCH /api/v1/me`, `POST /api/v1/me/password`, `GET /api/v1/me/asramas`; respons sukses `{"data": ...}` dan error envelope konsisten (`VALIDATION_ERROR` 422 dengan `details` per field).
- AutoMigrate + seed: tabel `asramas`, `users`, `sessions`, `menus`, `roles`, `role_menus`, `user_roles`, `audit_logs`; partial unique index role/user_role global/asrama terverifikasi di PostgreSQL; seed menu tetap 22 daun + 5 grup (termasuk `berita` `/kelola/berita`), role `super_admin` global `is_locked=true`, user Super Admin dari env (idempoten; tanpa reset password bila user sudah ada); `migrate` dijalankan di lokal dan Compose.
- Aturan & isolasi: calon warga tanpa `user_roles` ditolak konteks asrama dan mendapat daftar asrama kosong; user asrama A ditolak di asrama B; user multi-asrama memakai role per asrama aktif tanpa menggabungkan izin; role `role_menus` hanya menu daun, menu nonaktif ditolak, grup tanpa path ditolak, `pengaturan.pengguna` ditolak untuk non-Super Admin; Super Admin global lolos menu aktif, mode Semua Asrama hanya baca (`view`/`export`), aksi tulis butuh asrama aktif; `RequirePermission` menolak `manage`/`import` pada mode Semua Asrama.
- Unit test: `go test ./...` lulus (11 package, 35 test termasuk hashing argon2id, JWT issue/parse/expired/tamper, login limiter, middleware Auth/CSRF/Asrama/RequirePermission, menu seed); integrasi PostgreSQL: `TEST_DATABASE_URL=... go test -tags=integration ./tests -count=1` lulus 4 test (alur register → login → me → patch → ganti password → login ulang → logout, rate limit 429, sesi kedaluwarsa/user nonaktif, RBAC/isolasi/Super Admin/calon warga).
- Lint/format/vet/build: `gofmt -l .` kosong; `go vet ./...` lulus; `golangci-lint run ./...` dan `golangci-lint run --build-tags=integration ./...` 0 issue; `go build ./...` lulus; grep raw SQL (`db.Raw`/`db.Exec`/`gorm.Expr`/`sqlx`/`sqlc`) kosong. `gosec` tidak tersedia di mesin ini (tidak dijalankan).
- Smoke Docker Compose (`docker compose up -d --build`, `docker compose run --rm api migrate`): api+db healthy; `GET /api/v1/healthz` 200; `register` 201, `login` 200, `GET /me` 200, `GET /me/asramas` 200, `logout` 200; container/volume dibersihkan dengan `docker compose down -v` setelah uji.
- Kontrol keamanan relevan: password argon2id (tanpa plaintext/log), cookie HttpOnly/SameSite=Lax/Secure production, CSRF origin asing 403, rate limit login 429, error login generik, audit auth tanpa password/token, `user_roles` tidak dipercaya dari body, `COOKIE_SECURE=false` ditolak saat `APP_ENV=production`. CI `.github/workflows/ci.yml` ditambah service PostgreSQL test dan langkah integration test (belum dijalankan di GitHub).

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user dan dilanjutkan ke Task 02-FE pada 2026-12-29.
