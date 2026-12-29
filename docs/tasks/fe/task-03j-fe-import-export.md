# Task 03j-FE — import/export Excel warga & inventaris (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Tombol Import/Export di Data Warga & Inventaris sesuai izin, dialog import (template, pilih file, ringkasan/error per baris), unduh export.  
**Audit:** [`audit-03j-fe-import-export.md`](../../audits/fe/audit-03j-fe-import-export.md)  
**Prasyarat:** task-03j-be · task-03c-fe · task-03e-fe  
**Path:** `frontend/src/features/impor/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03j-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [x] 🤖 Semua data diambil/dikirim lewat API resmi backend 03j-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [x] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [x] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [x] 🤖 Tombol Import & Export di Data Warga dan Inventaris hanya tampil jika izin menu tujuan tersedia
- [x] 🤖 Dialog Import: unduh template, pilih file (validasi ekstensi/ukuran di UI), tampilkan ringkasan hasil / daftar error per baris
- [x] 🤖 Tombol Export mengunduh file `.xlsx` sesuai filter aktif; state progress/error

- [ ] 👤 Uji alur utama: import file valid, import file error (tidak ada data masuk), export, coba role tanpa izin
- [x] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [x] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [x] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [x] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [x] 🤖 Jangan menyembunyikan logika izin server di UI; jangan menampilkan data import parsial

---

**Done ketika:** Tombol & dialog Import/Export berjalan di Data Warga & Inventaris, menampilkan error per baris, dan mengikuti izin.
