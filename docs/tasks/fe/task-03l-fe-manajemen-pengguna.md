# Task 03l-FE — manajemen pengguna (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Manajemen Pengguna (Super Admin): tabel/filter, buat akun, tampilkan password sementara sekali, reset/revoke/nonaktif dengan konfirmasi.  
**Audit:** [`audit-03l-fe-manajemen-pengguna.md`](../../audits/fe/audit-03l-fe-manajemen-pengguna.md)  
**Prasyarat:** task-03l-be · task-03a-fe  
**Path:** `frontend/src/features/pengguna/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03l-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 03l-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [ ] 🤖 Halaman Manajemen Pengguna (Super Admin): tabel pengguna, filter/pencarian, detail keanggotaan asrama/role (read-only)
- [ ] 🤖 Form buat akun + dialog menampilkan password sementara sekali dengan peringatan ganti password di Profil
- [ ] 🤖 Aksi reset password, nonaktif/aktif, cabut sesi dengan konfirmasi; tidak ada tombol hapus

- [ ] 👤 Uji alur utama: buat akun → tampilkan password sementara sekali → reset password → nonaktifkan/aktifkan → cabut sesi
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan tampilkan menu/halaman Manajemen Pengguna ke role selain Super Admin; jangan simpan password sementara setelah dialog ditutup
- [ ] 🤖 Jangan tampilkan tombol hapus user

---

**Done ketika:** Halaman Manajemen Pengguna berjalan untuk Super Admin dengan aksi akun, password sementara sekali tampil, dan konfirmasi; role lain tidak melihatnya.
