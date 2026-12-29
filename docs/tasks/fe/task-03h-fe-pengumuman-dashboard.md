# Task 03h-FE — pengumuman & dashboard (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Pengumuman (draft/terbit) dan Dashboard adaptif sesuai asrama, izin, peran (termasuk calon warga & Super Admin).  
**Audit:** [`audit-03h-fe-pengumuman-dashboard.md`](../../audits/fe/audit-03h-fe-pengumuman-dashboard.md)  
**Prasyarat:** task-03h-be · task-03d-fe · task-03c-fe  
**Path:** `frontend/src/features/pengumuman/`, `frontend/src/features/dashboard/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03h-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [x] 🤖 Semua data diambil/dikirim lewat API resmi backend 03h-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [x] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [x] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [x] 🤖 Halaman Pengumuman: list + form tambah/edit + toggle publish; tampilan warga hanya publikasi terbit
- [x] 🤖 Halaman Dashboard: kartu ringkasan sesuai izin menu & asrama aktif; widget/angka hanya tampil jika berizin
- [x] 🤖 Dashboard calon warga: status pendaftaran (pending/approved/rejected + catatan); dashboard Super Admin dapat memilih asrama atau Semua Asrama

- [ ] 👤 Uji alur utama: pengelola buat pengumuman draft → publish → warga baca; lihat dashboard sesuai asrama
- [x] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [x] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [x] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [x] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [x] 🤖 Jangan render HTML mentah pengumuman tanpa sanitasi; jangan tampilkan angka modul yang tidak diizinkan

---

**Done ketika:** Halaman Pengumuman & Dashboard berjalan sesuai izin/asrama, termasuk calon warga dan mode Super Admin.
