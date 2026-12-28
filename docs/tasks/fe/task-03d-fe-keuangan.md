# Task 03d-FE — keuangan (tagihan & pembayaran) (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman Tagihan warga (status + upload bukti + riwayat penolakan) dan halaman Keuangan pengelola (daftar tagihan, antrean pembayaran, verifikasi/tolak).  
**Audit:** [`audit-03d-fe-keuangan.md`](../../audits/fe/audit-03d-fe-keuangan.md)  
**Prasyarat:** task-03d-be · task-03c-fe  
**Path:** `frontend/src/features/keuangan/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03d-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 03d-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [ ] 🤖 Halaman Tagihan warga: list + status + filter periode, form upload bukti, riwayat penolakan & catatan
- [ ] 🤖 Halaman Keuangan pengelola: daftar tagihan (filter status/periode/warga), antrean pembayaran pending, detail bukti, aksi verifikasi/tolak dengan konfirmasi/catatan
- [ ] 🤖 Format nominal `Rp1.250.000`, tanggal locale `id-ID`; tampilkan batas upload & format file

- [ ] 👤 Uji alur utama: warga lihat tagihan → upload bukti → pengelola verifikasi (lunas) / tolak → warga upload ulang
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan tampilkan tagihan warga lain; jangan hitung total uang di klien sebagai pengganti server
- [ ] 🤖 Jangan tampilkan aksi verifikasi/tolak untuk role tanpa izin

---

**Done ketika:** Halaman Tagihan warga & Keuangan pengelola berjalan dengan upload bukti, verifikasi/tolak, status, dan izin yang benar.
