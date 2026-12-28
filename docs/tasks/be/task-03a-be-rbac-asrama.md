# Task 03a-BE — asrama, menu, role & akses (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend asrama & RBAC per asrama: CRUD asrama (termasuk `pendaftaran_dibuka`), role independen per asrama, grant/revoke menu, assign anggota, kelola menu/grup, `/me/menus`, konteks asrama aktif & Super Admin global.  
**Audit:** [`audit-03a-be-rbac-asrama.md`](../../audits/be/audit-03a-be-rbac-asrama.md)  
**Prasyarat:** task-02-be  
**Path:** `backend/internal/modules/asrama/`, `backend/internal/modules/rbac/`, `backend/internal/middleware/`  
**Acuan:** blueprint §4.1, §4.3, §5 · data-model `asramas`, `roles`, `role_menus`, `user_roles`, `menus`, `audit_logs` · architecture §6–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `asramas`, `roles`, `role_menus`, `user_roles`; lengkapi seed menu bergrup final (**22 daun + 5 grup**, termasuk `berita` di grup `layanan_kegiatan` berpath `/kelola/berita`, tanpa endpoint hapus) dan role default `pengelola`/`warga` per asrama sesuai blueprint §4.1 (`berita` hanya default pengelola `can_view`+`can_manage`; warga tidak mendapat menu internal `berita`)
- [x] 🤖 CRUD asrama: nama, jenis (`putra`/`putri`), alamat, aturan keanggotaan, iuran nominal, periode tagihan, tanggal jatuh tempo, syarat asal daerah, wajib status pelajar, dokumen wajib, `pendaftaran_dibuka`; buat asrama baru + role default dalam transaksi
- [x] 🤖 CRUD role per asrama (nama & slug unik per asrama) + grant/revoke `role_menus` (`can_view`, `can_manage`, `can_import`, `can_export`) hanya menu daun; perubahan role tidak menyebar lintas asrama
- [x] 🤖 Assign anggota per asrama (unique user+asrama; satu role per user per asrama) + daftar anggota; user multi-asrama boleh beda role per asrama
- [x] 🤖 Proteksi: role `is_locked` tidak bisa diubah/dihapus; tolak perubahan yang menghilangkan Super Admin aktif terakhir; `pengaturan.pengguna` tidak dapat diberikan ke role asrama
- [x] 🤖 Menu: list termasuk grup, toggle `is_active`; tidak ada aksi delete; validasi grup tanpa izin/path
- [x] 🤖 Endpoint `/me/menus` mengembalikan pohon menu asrama aktif (bukan gabungan); calon warga → Dashboard/Pendaftaran/Profil; Super Admin → semua menu aktif
- [x] 🤖 Audit event perubahan asrama, role, role_menus, user_roles, menu
- [x] 🤖 Unit/integration test CRUD, isolasi, independensi role, `/me/menus` per asrama & calon warga, mode Super Admin, seed 22 menu daun + path `berita` `/kelola/berita` + default role pengelola/warga

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint CRUD `/asramas`, `/asramas/{id}/roles`, `/roles/{id}/menus`, `/roles/{id}/anggota`, `GET/PATCH /menus` (list + toggle `is_active`), `GET /me/menus`
- [x] 🤖 Middleware konteks asrama: `X-Asrama-Id` validasi keanggotaan; mode "Semua Asrama" hanya baca agregat/daftar untuk Super Admin; aksi tulis wajib `asrama_id` tujuan yang valid

## 3. Peran & izin

- [x] 🤖 Mutasi asrama/menu/role dibatasi izin menu terkait di asrama aktif; pengelola asrama A tidak bisa mengubah role asrama B
- [x] 🤖 Menu nonaktif ditolak middleware; `pengaturan.pengguna` hanya Super Admin; Super Admin lintas asrama

## 4. Larangan

- [x] 🤖 Jangan buat endpoint/hak hapus menu
- [x] 🤖 Jangan menggabungkan izin lintas asrama atau menyebarkan perubahan role ke asrama lain
- [x] 🤖 Jangan izinkan perubahan/hapus role Super Admin atau hilangnya Super Admin aktif terakhir; jangan percaya `asrama_id` dari body request

---

**Done ketika:** Backend asrama, role independen per asrama, izin menu bergrup, konteks asrama aktif, dan akses global Super Admin berjalan dan teruji.
