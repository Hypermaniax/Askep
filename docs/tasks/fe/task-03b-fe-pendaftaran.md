# Task 03b-FE — pendaftaran warga (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Form pendaftaran dengan pilihan asrama tujuan, upload dokumen, status & ganti asrama saat pending; halaman pengelola untuk approve/reject.  
**Audit:** [`audit-03b-fe-pendaftaran.md`](../../audits/fe/audit-03b-fe-pendaftaran.md)  
**Prasyarat:** task-03b-be · task-03a-fe  
**Path:** `frontend/src/features/pendaftaran/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03b-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [x] 🤖 Semua data diambil/dikirim lewat API resmi backend 03b-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [x] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [x] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [x] 🤖 Halaman form pendaftaran: dropdown asrama aktif yang membuka pendaftaran, data diri, upload dokumen; error validasi tampil per field
- [x] 🤖 Halaman status pendaftaran calon warga: status `pending`/`approved`/`rejected` + alasan; aksi ganti asrama saat `pending`
- [x] 🤖 Halaman pengelola: daftar pendaftaran (filter status, pagination), detail + dokumen, aksi setujui/tolak dengan alasan
- [x] 🤖 Menu calon warga hanya Dashboard (status), Pendaftaran, Profil; route lain ditolak/state tanpa izin

- [ ] 👤 Uji alur utama: daftar akun → isi pendaftaran → ganti asrama saat pending → pengelola approve/reject
- [x] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [x] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [x] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [x] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [x] 🤖 Jangan menampilkan asrama yang menutup pendaftaran di dropdown; jangan izinkan ganti asrama setelah diputuskan
- [x] 🤖 Jangan hardcode daftar asrama; ambil dari API

---

**Done ketika:** Form pendaftaran, status calon warga, dan halaman persetujuan pengelola berjalan terintegrasi dengan API serta hak akses yang benar.
