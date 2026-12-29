# Task 03c-FE — data warga, kamar & pindah kamar (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Kamar, Data Warga, detail penghuni + riwayat mutasi, serta alur penempatan, check-out, dan pindah kamar (alasan wajib).  
**Audit:** [`audit-03c-fe-warga-kamar.md`](../../audits/fe/audit-03c-fe-warga-kamar.md)  
**Prasyarat:** task-03c-be · task-03b-fe  
**Path:** `frontend/src/features/warga/`, `frontend/src/features/kamar/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03c-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [x] 🤖 Semua data diambil/dikirim lewat API resmi backend 03c-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [x] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [x] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [x] 🤖 Halaman Kamar: list, kapasitas terpakai/sisa, form tambah/edit/nonaktifkan; mulai pindah kamar dari daftar penghuni kamar
- [x] 🤖 Halaman Data Warga: list + filter status/kamar + pencarian, detail warga + riwayat mutasi kamar
- [x] 🤖 Aksi tempatkan kamar, check-out, dan pindah kamar (dialog kamar tujuan + alasan wajib) dengan konfirmasi
- [x] 🤖 Tampilkan status kapasitas & error validasi (kamar penuh/alasan kosong) dengan jelas

- [ ] 👤 Uji alur utama: buat kamar → tempatkan warga → pindah kamar dengan alasan → lihat riwayat → check-out
- [x] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [x] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [x] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [x] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [x] 🤖 Jangan menampilkan daftar warga asrama lain; jangan mengizinkan pindah kamar tanpa alasan di UI
- [x] 🤖 Jangan hitung kapasitas di klien sebagai pengganti validasi server

---

**Done ketika:** Halaman Kamar & Data Warga berjalan dengan alur penempatan, pindah kamar beralasan + riwayat, dan check-out sesuai API.
