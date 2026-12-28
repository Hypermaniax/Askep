# Task 03a-FE — asrama, menu, role & akses (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman manajemen asrama, role & akses, menu; sidebar pohon grup collapsible dari `/me/menus`; pemilih asrama aktif dan mode Semua Asrama untuk Super Admin.  
**Audit:** [`audit-03a-fe-rbac-asrama.md`](../../audits/fe/audit-03a-fe-rbac-asrama.md)  
**Prasyarat:** task-03a-be · task-02-fe  
**Path:** `frontend/src/features/asrama/`, `frontend/src/features/rbac/`, `frontend/src/components/layout/`  
**Acuan:** blueprint §4.2, §5 · architecture §10 · [ui-style.md](../../ui-style.md) · task backend 03a-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [ ] 🤖 Semua data diambil/dikirim lewat API resmi backend 03a-BE (TanStack Query); tanpa data dummy atau aturan bisnis penting di klien
- [ ] 🤖 Guard route/menu sesuai izin dari `/me/menus`; respons 401 → login, 403 → state tanpa izin, error validasi 422 → pesan per field
- [ ] 🤖 Cache di-invalidate setelah mutasi & saat ganti asrama aktif; state loading/kosong/error/sukses/disabled/tanpa izin tersedia

## 2. Antarmuka & alur

- [ ] 🤖 Halaman Manajemen Asrama: list + form konfigurasi lengkap termasuk toggle `pendaftaran_dibuka`
- [ ] 🤖 Halaman Manajemen Role & Akses: buat/edit role per asrama, matriks menu daun × aksi (view/manage/import/export), kelola anggota
- [ ] 🤖 Halaman Manajemen Menu: tampilkan grup + menu daun, toggle tampil/sembunyi (tanpa tombol hapus)
- [ ] 🤖 Sidebar dari `/me/menus`: grup collapsible (default tertutup kecuali route aktif), grup kosong tersembunyi, menu tersembunyi tidak tampil; menu **Berita** tampil di grup Layanan & Kegiatan untuk pengelola berizin (path `/kelola/berita`, bukan `/berita` publik), tidak tampil untuk warga default
- [ ] 🤖 Pemilih asrama aktif; user multi-asrama pindah asrama (menu & data ikut); Super Admin dapat memilih "Semua Asrama" untuk tampilan agregat/daftar

- [ ] 👤 Uji alur utama: Super Admin/pengelola membuat asrama → atur role & akses → hide menu → sidebar mengikuti asrama aktif
- [ ] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, penyimpanan sesi, dan akses data UI

## 3. Akses, state & kualitas

- [ ] 🤖 Menu/aksi terlarang tidak dirender untuk izin yang kurang; bukan satu-satunya penegakan (server tetap sumber kebenaran)
- [ ] 🤖 Format tanggal/angka/mata uang locale `id-ID`; keyboard, label input, fokus terlihat, reduced motion dihormati
- [ ] 🤖 Unit/component test (Vitest) + E2E Playwright untuk alur utama modul
- [ ] 👤 Siapkan akun uji sesuai peran untuk verifikasi UI

## 4. Larangan

- [ ] 🤖 Jangan hardcode daftar menu/izin di frontend; jangan buat tombol hapus menu
- [ ] 🤖 Jangan tampilkan aksi ubah/hapus pada role Super Admin; jangan tampilkan `pengaturan.pengguna` di matriks role asrama

---

**Done ketika:** Halaman asrama/role/menu, sidebar bergrup, dan pemilih asrama berjalan dengan `/me/menus`; izin UI konsisten dengan server.
