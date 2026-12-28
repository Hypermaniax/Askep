# Task 03k-FE — audit (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Audit read-only: tabel, filter, pagination, detail ringkasan; tanpa tombol tambah/edit/hapus.  
**Audit:** [`audit-03k-fe-audit.md`](../../audits/fe/audit-03k-fe-audit.md)  
**Prasyarat:** task-03k-be · task-03a-fe  
**Path:** `frontend/src/features/audit/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03k-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 03k-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [ ] 🤖 Halaman Audit: tabel waktu, aktor, asrama, aksi, entitas, ringkasan detail; filter tanggal/aktor/aksi/entitas/asrama; pagination
- [ ] 🤖 Tidak ada tombol tambah/edit/hapus; hanya lihat detail

- [ ] 👤 Uji alur utama: lakukan aksi sensitif → buka Audit → filter → lihat detail; coba role tanpa izin
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan membuat tombol mutasi/hapus audit; jangan render detail tanpa sanitasi

---

**Done ketika:** Halaman Audit read-only berjalan dengan filter, detail aman, dan scope asrama/Super Admin sesuai API.
