# Task 03f-FE — absensi kegiatan (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Kegiatan pengelola (CRUD + field publikasi `tampil_di_publik`/lokasi/cover + tandai kehadiran + rekap) dan tampilan warga read-only untuk kegiatan & kehadiran sendiri; agenda publik dibangun di task 03r-FE.  
**Audit:** [`audit-03f-fe-absensi-kegiatan.md`](../../audits/fe/audit-03f-fe-absensi-kegiatan.md)  
**Prasyarat:** task-03f-be · task-03c-fe  
**Path:** `frontend/src/features/kegiatan/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03f-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [x] 🤖 Semua data diambil/dikirim lewat API resmi backend 03f-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [x] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [x] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [x] 🤖 Halaman Kegiatan pengelola: daftar kegiatan + form tambah/edit/hapus dengan konfirmasi; field `lokasi`, cover opsional, toggle **Tampil di publik** (`tampil_di_publik`, default nonaktif)
- [x] 🤖 Halaman detail kegiatan: daftar warga + pilihan status kehadiran + ringkasan rekap; badge status publik/internal yang jelas
- [x] 🤖 Tampilan warga read-only: daftar kegiatan asrama + status kehadiran sendiri (tanpa aksi tandai, tanpa toggle publikasi)
- [x] 🤖 Integrasi upload/hapus cover kegiatan sesuai API (preview, validasi ukuran/format, hapus opsional) tanpa mengekspos path privat

- [x] 👤 Uji alur utama: pengelola buat "Yasinan" (lokasi, cover, toggle publik) → tandai kehadiran → lihat rekap; warga melihat kehadiran sendiri
- [x] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [x] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [x] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [x] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [x] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [x] 🤖 Jangan menampilkan aksi tandai/edit/toggle publik untuk warga; jangan menampilkan kegiatan asrama lain; jangan menampilkan agenda publik di halaman internal (itu task 03r-FE)

---

**Done ketika:** Halaman Kegiatan pengelola (CRUD, field publikasi, absensi, rekap) dan tampilan warga read-only berjalan sesuai API; perubahan `tampil_di_publik` tercermin di data publik pada task 03r-FE.
