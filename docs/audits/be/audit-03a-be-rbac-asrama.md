# Audit 03a-BE — asrama, menu, role & akses (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03a-be](../../tasks/be/task-03a-be-rbac-asrama.md)

## 👤 Anda

- [x] Kontrak/endpoint backend asrama, menu, role & akses berjalan dengan data contoh (buat asrama → atur role/akses → hide menu → `/me/menus`)
- [x] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (role terkunci, Super Admin terakhir, pindah asrama tanpa keanggotaan, aksi tulis di mode Semua Asrama)
- [x] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [x] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [x] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [x] Role antar-asrama independen; menu mengikuti asrama aktif; `/me/menus` tepat untuk calon warga/pengelola/Super Admin
- [x] Menu tidak bisa dihapus; grup tanpa izin; `pendaftaran_dibuka`; `pengaturan.pengguna` tidak dapat diberikan ke role asrama
- [x] Seed menu final 22 daun + 5 grup (termasuk `berita` path `/kelola/berita`); default pengelola punya `berita` view+manage, default warga tidak
- [x] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi: `internal/modules/asrama/` (`model`, `dto`, `repository`, `service`, `handler`, `routes`) untuk CRUD asrama + konfigurasi lengkap (`jenis`, alamat, aturan, iuran, periode, jatuh tempo, syarat asal daerah, wajib status pelajar, `dokumen_wajib` JSONB, `pendaftaran_dibuka`, `is_active`); pembuatan asrama + role default dalam satu transaksi lewat `RoleProvisioner`; update/delete dengan proteksi anggota; audit `asrama.create/update/delete`.
- Implementasi RBAC: `internal/modules/rbac/` (`manage_repository`, `manage_service`, `manage_handler`, `routes`) untuk CRUD role per asrama (nama+slug unik per asrama), matriks `role_menus` hanya menu daun via `PUT /roles/:id/menus`, assign/update/remove anggota via `user_roles` satu role per user per asrama, `GET /menus` + `PATCH /menus/:id` toggle `is_active` tanpa DELETE, `GET /me/menus` pohon menu aktif (grup kosong dipangkas, menu nonaktif hilang, calon warga dibatasi Dashboard/Pendaftaran/Profil, Super Admin semua menu + mode Semua Asrama), seed default `pengelola` (berita view+manage; audit view saja; tanpa `pengaturan.pengguna`) dan `warga` (tanpa berita internal) per asrama baru.
- Endpoint terpasang: `POST /api/v1/asramas` (khusus Super Admin agar asrama pertama bisa dibuat tanpa konteks asrama), `GET /api/v1/asramas`, `GET/PATCH/DELETE /api/v1/asramas/:id`, `GET/POST /api/v1/asramas/:id/roles`, `PATCH/DELETE /api/v1/roles/:id`, `GET/PUT /api/v1/roles/:id/menus`, `GET/POST /api/v1/roles/:id/anggota`, `DELETE /api/v1/roles/:id/anggota/:userId`, `GET /api/v1/menus`, `PATCH /api/v1/menus/:id`, `GET /api/v1/me/menus`; middleware `Auth`, `Asrama` (`X-Asrama-Id`), `RequirePermission` (`pengaturan.asrama`, `pengaturan.role`, `pengaturan.menu`); mode Semua Asrama Super Admin baca saja, aksi tulis tanpa header ditolak 400.
- Proteksi: role `is_locked` (`super_admin`) ditolak ubah/hapus 409; `pengaturan.pengguna` ditolak saat grant role asrama dan tidak muncul di matriks; grup menu ditolak sebagai grant; anggota role A tidak bisa memakai role asrama B; non-Super Admin asrama A ditolak membaca role asrama B dan memilih `X-Asrama-Id` asrama B; tidak ada endpoint DELETE menu; penugasan global Super Admin tidak dapat dicabut lewat endpoint anggota role asrama (hanya role asrama target) sehingga Super Admin aktif terakhir tidak dapat hilang dari 03a; proteksi user Super Admin aktif terakhir di operasi manajemen pengguna tetap untuk 03l.
- Test: `go test ./...` lulus (11 package, 35 test); `TEST_DATABASE_URL=... go test -tags=integration ./tests -count=1` lulus **5 test** (4 auth/RBAC sebelumnya + `TestAsramaRbacIntegration`: create asrama A/B + default role, toggle `pendaftaran_dibuka`, matriks warga/pengelola, default warga tanpa berita & pengelola berita view+manage, grant/update/delete role kustom, assign/list/remove anggota, hide/restore menu `berita`, `/me/menus` pengelola mengikuti asrama aktif, isolasi role A→B, tolak tulis mode Semua Asrama, role super_admin terkunci 409, calon warga hanya Dashboard/Pendaftaran/Profil, calon ditolak pilih asrama, Super Admin semua menu termasuk `pengaturan.pengguna`).
- Lint/format/build: `gofmt -l .` kosong; `golangci-lint run ./...` dan `golangci-lint run --build-tags=integration ./...` 0 issue; `go build ./...` dan `go vet ./...` lulus; grep raw SQL (`db.Raw`/`db.Exec`/`gorm.Expr`/`sqlx`/`sqlc`) kosong. Smoke Compose tidak diulang khusus 03a; migrasi diuji lewat integration PostgreSQL lokal (schema `askep_test`) dan AutoMigrate tabel asrama/role/menu/user_role.
- Kontrol keamanan relevan: semua mutasi butuh auth + CSRF + izin menu; scope target role/asrama dicocokkan dengan `AsramaContext` (bukan body); `asrama_id` role dari server; audit mutasi asrama/role/menu/anggota tanpa PII; tidak ada DELETE menu/audit; error envelope konsisten; `pengaturan.pengguna` khusus Super Admin; password/token tidak disentuh.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user ("lanjut") dan dilanjutkan ke Task 03b-BE pada 2026-12-29.
