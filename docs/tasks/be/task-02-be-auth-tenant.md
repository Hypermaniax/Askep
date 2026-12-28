# Task 02-BE — auth, role dasar & isolasi asrama (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend auth & fondasi akses siap: daftar/masuk/keluar, sesi JWT HttpOnly + `sessions`, middleware auth/CSRF/izin/konteks asrama, seed menu bergrup & role Super Admin, helper audit, isolasi asrama, akses terbatas calon warga.  
**Audit:** [`audit-02-be-auth-tenant.md`](../../audits/be/audit-02-be-auth-tenant.md)  
**Prasyarat:** task-01  
**Path:** `backend/internal/modules/auth/`, `backend/internal/middleware/`, `backend/internal/audit/`  
**Acuan:** blueprint §4.1 & §6 · data-model `users`, `sessions`, `menus`, `roles`, `user_roles`, `audit_logs` · architecture §6–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `users`, `sessions`, `audit_logs` + helper `audit.Record` append-only (tanpa PII/secret)
- [x] 🤖 Seed `menus` bergrup final (22 menu daun + 5 grup, termasuk `berita` berpath `/kelola/berita`; tanpa endpoint hapus) dan role global `super_admin` (`is_locked=true`)
- [x] 🤖 Daftar akun: email unik, password argon2id, profil dasar; akun baru tanpa role asrama (calon warga)
- [x] 🤖 Masuk: rate limit + pesan error generik; JWT cookie `HttpOnly`, `SameSite=Lax`, `Secure` di production + baris `sessions`; logout & revoke sesi; ganti password revoke semua sesi
- [x] 🤖 Middleware auth: verifikasi JWT → cek session aktif/expired → muat user; proteksi CSRF untuk request mutasi; seed Super Admin dari env (`SEED_SUPERADMIN_EMAIL`/`PASSWORD`)
- [x] 🤖 Akses calon warga tanpa `user_roles`: hanya endpoint Dashboard (status pendaftaran), Pendaftaran miliknya, Profil; endpoint domain asrama ditolak
- [x] 🤖 Audit event auth (`auth.login` sukses/gagal, `auth.logout`, `auth.password_change`) tanpa password/token
- [x] 🤖 Unit test hashing, sesi, middleware auth & permission, akses terbatas calon warga

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint `POST /auth/register`, `POST /auth/login`, `POST /auth/logout`, `GET /me`, `PATCH /me`, `POST /me/password`, `GET /me/asramas` (keanggotaan + flag Super Admin)
- [x] 🤖 Middleware konteks asrama (`X-Asrama-Id`): validasi keanggotaan; role global `super_admin` memakai `user_roles.asrama_id = NULL`; mode "Semua Asrama" hanya untuk Super Admin (baca agregat/daftar; tulis wajib pilih asrama)
- [x] 🤖 Helper `requirePermission(menuKode, aksi)` membaca `role_menus` asrama aktif; menu `is_active=false` ditolak; grup (`parent_id`, tanpa `path`) tanpa izin

## 3. Peran & izin

- [x] 🤖 Menu & izin mengikuti asrama aktif; user multi-asrama tidak menggabungkan izin lintas asrama
- [x] 🤖 Pengguna asrama A ditolak membaca/mengubah data asrama B; Super Admin global lolos semua menu aktif

## 4. Larangan

- [x] 🤖 Jangan kerjakan CRUD asrama/role (task-03a-be) atau modul lain di task ini
- [x] 🤖 Jangan menyimpan token di localStorage; jangan log password/token/PII
- [x] 🤖 Jangan percaya `asrama_id` atau peran dari body request

---

**Done ketika:** Login/logout/daftar berjalan dengan cookie JWT + sessions; helper izin & konteks asrama bekerja; akses calon warga terbatas; role Super Admin terkunci; audit auth tercatat.
