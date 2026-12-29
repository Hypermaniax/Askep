# Task 03g-FE — buku tamu (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Buku Tamu: tabel tamu, filter tanggal, aksi catat tamu masuk / isi jam keluar.  
**Audit:** [`audit-03g-fe-buku-tamu.md`](../../audits/fe/audit-03g-fe-buku-tamu.md)  
**Prasyarat:** task-03g-be · task-03c-fe  
**Path:** `frontend/src/features/tamu/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03g-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [x] 🤖 Semua data diambil/dikirim lewat API resmi backend 03g-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [x] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [x] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [x] 🤖 Halaman Buku Tamu: tabel (nama, asal, tujuan, warga dituju, jam masuk, jam keluar) + filter tanggal
- [x] 🤖 Aksi catat tamu (nama, no HP, asal, tujuan, warga dituju opsional, catatan) dan isi jam keluar

- [x] 👤 Uji alur utama: catat tamu masuk → isi jam keluar → filter tanggal
- [x] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [x] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [x] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [x] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [x] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [x] 🤖 Jangan tampilkan data tamu asrama lain; jangan izinkan aksi mutasi tanpa izin

---

**Done ketika:** Halaman Buku Tamu berjalan dengan pencatatan masuk/keluar, filter, dan validasi sesuai API.
