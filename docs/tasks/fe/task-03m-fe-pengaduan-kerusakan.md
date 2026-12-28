# Task 03m-FE — pengaduan & kerusakan (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Pengaduan & Kerusakan untuk pengelola: list/filter, form tambah/edit, detail foto, ubah status & tanggapan.  
**Audit:** [`audit-03m-fe-pengaduan-kerusakan.md`](../../audits/fe/audit-03m-fe-pengaduan-kerusakan.md)  
**Prasyarat:** task-03m-be · task-03c-fe  
**Path:** `frontend/src/features/pengaduan/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03m-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 03m-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [ ] 🤖 Halaman Pengaduan & Kerusakan (pengelola): list + filter status/kategori/kamar + badge status; form tambah/edit; detail foto, status, tanggapan
- [ ] 🤖 Aksi ubah status (`baru`→`diproses`→`selesai`/`ditolak`) + tanggapan dengan konfirmasi

- [ ] 👤 Uji alur utama: catat temuan → proses → selesai dengan tanggapan; coba akses dengan akun warga
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan menampilkan menu/route ini untuk warga; jangan tampilkan URL file statis publik

---

**Done ketika:** Halaman Pengaduan & Kerusakan pengelola berjalan dengan status, tanggapan, foto, dan izin; warga tertolak.
