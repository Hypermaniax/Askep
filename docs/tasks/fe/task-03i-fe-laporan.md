# Task 03i-FE — laporan & ekspor (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Laporan: pilih jenis laporan + filter periode/tanggal + tombol unduh format; tombol mengikuti izin can_export.  
**Audit:** [`audit-03i-fe-laporan.md`](../../audits/fe/audit-03i-fe-laporan.md)  
**Prasyarat:** task-03i-be · task-03h-fe · task-03d-fe  
**Path:** `frontend/src/features/laporan/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03i-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 03i-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [ ] 🤖 Halaman Laporan: pilih jenis laporan + filter periode/tanggal + tombol unduh Excel/CSV/PDF
- [ ] 🤖 Tombol ekspor hanya tampil jika `can_export` menu `laporan`; state tanpa izin untuk role tanpa akses
- [ ] 🤖 Super Admin dapat memilih asrama atau Semua Asrama sebelum mengunduh

- [ ] 👤 Uji alur utama: pilih jenis laporan → filter periode → unduh Excel/CSV/PDF
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan menampilkan tombol unduh tanpa izin; jangan membuat ekspor di klien

---

**Done ketika:** Halaman Laporan berjalan dengan pemilihan jenis/filter/format dan izin unduh sesuai API.
