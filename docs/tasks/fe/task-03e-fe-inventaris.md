# Task 03e-FE — inventaris & fasilitas (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Inventaris: tabel/daftar dengan badge kondisi, filter lokasi/kondisi, pencarian, form tambah/edit, hapus terkonfirmasi.  
**Audit:** [`audit-03e-fe-inventaris.md`](../../audits/fe/audit-03e-fe-inventaris.md)  
**Prasyarat:** task-03e-be · task-03c-fe  
**Path:** `frontend/src/features/inventaris/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03e-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [x] 🤖 Semua data diambil/dikirim lewat API resmi backend 03e-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [x] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [x] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [x] 🤖 Halaman Inventaris: tabel/daftar dengan badge kondisi, filter lokasi (kamar/fasilitas umum), kategori, kondisi, pencarian + pagination
- [x] 🤖 Form tambah/edit (kamar/fasilitas umum, kategori, jumlah, kondisi, catatan) + dialog konfirmasi hapus

- [ ] 👤 Uji alur utama: tambah inventaris per kamar, tambah fasilitas umum, edit kondisi, hapus dengan konfirmasi
- [x] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [x] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [x] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [x] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [x] 🤖 Jangan tampilkan aksi tambah/edit/hapus untuk role tanpa `can_manage`
- [x] 🤖 Jangan memilih kamar asrama lain dari UI

---

**Done ketika:** Halaman Inventaris berjalan dengan filter, badge kondisi, form, dan izin sesuai API.
