# Task 03q-FE — berita publik (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman kelola Berita internal (`/kelola/berita`) untuk pengelola/Super Admin: list, filter, form tambah/edit, cover opsional, publish/unpublish, hapus dengan konfirmasi; custom hooks sesuai pola FE.  
**Audit:** [`audit-03q-fe-berita.md`](../../audits/fe/audit-03q-fe-berita.md)  
**Prasyarat:** task-03q-be · task-03a-fe  
**Path:** `frontend/src/features/berita/`, `frontend/src/pages/berita/`  
**Acuan:** blueprint §4.1, §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03q-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 03q-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; query key memuat `asramaId`; state loading/kosong/error/sukses/disabled/tanpa izin tersedia
- [ ] 🤖 Custom hooks `useBeritaList`, `useBeritaDetail`, `useBeritaForm`, `useBeritaActions` tersedia; halaman/komponen tidak memanggil `api.ts` langsung

## 2. Antarmuka & alur

- [ ] 🤖 Halaman `/kelola/berita`: daftar berita (judul, kategori, status draft/terbit, tanggal, asrama), pencarian/filter/pagination; aksi sesuai `can_manage`
- [ ] 🤖 Form tambah/edit: judul, slug (otomatis + validasi unik), ringkasan, isi teks aman, kategori, cover opsional dengan preview/validasi ukuran/format; field wajib & error 422 tampil per field
- [ ] 🤖 Aksi publish/unpublish dengan status jelas; hapus dengan konfirmasi (konfirmasi juga menghapus cover); Super Admin aksi tulis memilih asrama tujuan
- [ ] 🤖 Warga default tidak melihat menu/route `/kelola/berita`; jika diberi `can_view` lewat RBAC hanya bisa membaca daftar/detail internal (tanpa aksi kelola)

- [ ] 👤 Uji alur utama: pengelola buat berita + cover → publish → ubah → unpublish → hapus; warga tanpa izin tidak bisa mengakses `/kelola/berita`
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, akses data UI, dan file privat

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati; isi berita dirender aman (tanpa HTML mentah)
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur kelola berita
- [ ] 👤 Siapkan akun uji pengelola, warga tanpa izin, dan Super Admin untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan membuat halaman publik `/berita` di task ini (halaman publik dikerjakan di task 03r-FE); jangan memakai endpoint publik untuk daftar kelola internal
- [ ] 🤖 Jangan menampilkan aksi kelola untuk warga; jangan render HTML mentah dari API; jangan menyimpan token di localStorage

---

**Done ketika:** Halaman `/kelola/berita` berjalan dengan custom hooks, izin/asrama aktif, CRUD + cover + publish/unpublish + hapus konfirmasi, state lengkap, dan test lulus.
