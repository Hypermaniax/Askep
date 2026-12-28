# Task 03p-FE — peminjaman area (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Peminjaman Area: pengelola mengelola master area + jadwal (dialog peringatan bentrok + konfirmasi), warga melihat jadwal read-only.  
**Audit:** [`audit-03p-fe-peminjaman-area.md`](../../audits/fe/audit-03p-fe-peminjaman-area.md)  
**Prasyarat:** task-03p-be · task-03c-fe  
**Path:** `frontend/src/features/peminjaman/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03p-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 03p-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [ ] 🤖 Halaman Peminjaman Area pengelola: daftar jadwal (filter tanggal/area), form peminjaman, dialog peringatan bentrok berisi jadwal bertabrakan + tombol "Tetap simpan"
- [ ] 🤖 Kelola master area (tambah/edit/nonaktifkan) di tab/halaman bagian
- [ ] 🤖 Tampilan warga read-only: jadwal & ketersediaan area asramanya (filter tanggal/area), tanpa aksi tambah/edit

- [ ] 👤 Uji alur utama: buat area "Lapangan" → catat peminjaman → input jadwal overlap (muncul peringatan, tetap bisa simpan) → warga lihat jadwal
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan memblokir simpan hanya karena bentrok di UI tanpa dialog konfirmasi
- [ ] 🤖 Jangan tampilkan aksi mutasi untuk warga; jangan hitung bentrok hanya di klien

---

**Done ketika:** Halaman Peminjaman Area pengelola (master area, jadwal, peringatan bentrok) dan tampilan warga read-only berjalan sesuai API.
