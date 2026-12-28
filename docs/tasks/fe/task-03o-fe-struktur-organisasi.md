# Task 03o-FE — struktur organisasi (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Struktur Organisasi: daftar pengurus terurut; pengelola dapat tambah/edit/hapus; warga read-only.  
**Audit:** [`audit-03o-fe-struktur-organisasi.md`](../../audits/fe/audit-03o-fe-struktur-organisasi.md)  
**Prasyarat:** task-03o-be · task-03a-fe  
**Path:** `frontend/src/features/struktur/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03o-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 03o-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [ ] 🤖 Halaman Struktur Organisasi: daftar pengurus (jabatan, nama, periode, kontak opsional) terurut
- [ ] 🤖 Pengelola melihat aksi tambah/edit/hapus (dengan konfirmasi); warga hanya tampilan read-only

- [ ] 👤 Uji alur utama: pengelola isi pengurus → tampil di akun warga asrama tsb; tidak tampil di asrama lain
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan menampilkan kontak ke asrama lain/publik; jangan menampilkan aksi mutasi ke warga

---

**Done ketika:** Halaman Struktur Organisasi berjalan untuk pengelola (CRUD) dan warga (read-only) sesuai API.
