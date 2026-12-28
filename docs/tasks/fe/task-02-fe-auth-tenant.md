# Task 02-FE — auth, role dasar & isolasi asrama (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman daftar, masuk, profil, ganti password, guard autentikasi, dan pemilih asrama aktif di frontend terhubung API auth.  
**Audit:** [`audit-02-fe-auth-tenant.md`](../../audits/fe/audit-02-fe-auth-tenant.md)  
**Prasyarat:** task-01 · task-02-be  
**Path:** `frontend/src/features/auth/`, `frontend/src/routes/`, `frontend/src/lib/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 02-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 02-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [ ] 🤖 Halaman daftar, masuk, profil dasar, ganti password dengan validasi dan pesan error yang jelas (login memakai pesan generik)
- [ ] 🤖 Guard route: belum login → halaman masuk; sesi habis/401 → login; tidak menyimpan token di localStorage
- [ ] 🤖 Pemilih asrama aktif dari `GET /me/asramas` untuk user multi-asrama; tampilkan identitas Super Admin tanpa pilihan role per asrama

- [ ] 👤 Uji alur utama: daftar → masuk → buka profil → ganti password → logout
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan menyimpan token di localStorage/sessionStorage; andalkan cookie
- [ ] 🤖 Jangan hardcode aturan izin/peran di UI sebagai pengganti server

---

**Done ketika:** Alur daftar/masuk/profil/ganti password/guard berjalan dengan API nyata; sesi aman memakai cookie; pemilih asrama aktif tersedia.
