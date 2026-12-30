# Task 03n-FE — pelanggaran & tata tertib (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Pelanggaran pengelola (CRUD + filter) dan tampilan warga read-only untuk pelanggaran miliknya sendiri.  
**Audit:** [`audit-03n-fe-pelanggaran.md`](../../audits/fe/audit-03n-fe-pelanggaran.md)  
**Prasyarat:** task-03n-be · task-03c-fe  
**Path:** `frontend/src/features/pelanggaran/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03n-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [x] 🤖 Semua data diambil/dikirim lewat API resmi backend 03n-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [x] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [x] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [x] 🤖 Halaman Pelanggaran pengelola: list + filter warga/tanggal/jenis + form tambah/edit + hapus dengan konfirmasi
- [x] 🤖 Tampilan warga read-only: daftar pelanggaran miliknya (jenis, tanggal, deskripsi, sanksi); tanpa aksi ubah

- [ ] 👤 Uji alur utama: pengelola catat pelanggaran → warga melihat miliknya; warga lain tidak melihat
- [x] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [x] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [x] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [x] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [x] 🤖 Jangan menampilkan data pelanggaran warga lain atau aksi mutasi untuk warga

---

**Done ketika:** Halaman Pelanggaran pengelola & tampilan warga read-only berjalan sesuai API dan izin.
