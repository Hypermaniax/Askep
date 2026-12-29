# Task 03k-BE — audit (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend Audit read-only: endpoint list audit_logs dengan filter tanggal/aktor/aksi/entitas/asrama + pagination; scope asrama/Super Admin; tanpa endpoint mutasi; seluruh aksi sensitif tercatat.  
**Audit:** [`audit-03k-be-audit.md`](../../audits/be/audit-03k-be-audit.md)  
**Prasyarat:** task-03a-be · task-03j-be  
**Path:** `backend/internal/modules/audit/`  
**Acuan:** blueprint §4.1, §4.2, §5 · data-model `audit_logs`, `menus`, `role_menus` · architecture §4, §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Pastikan seluruh modul yang sudah ada (sampai 03j) memanggil `audit.Record` untuk aksi sensitif (auth, RBAC/asrama/menu, pendaftaran, warga/kamar + pindah kamar, keuangan, inventaris, kegiatan/absensi + toggle `tampil_di_publik`, tamu, pengumuman, pengaduan, pelanggaran, struktur, area/peminjaman, pengguna, import/export, unduh laporan) — tanpa PII/secret; modul `berita` (task-03q-be) wajib memanggil audit untuk CRUD/publish/unpublish dan diverifikasi di audit-03q-be
- [x] 🤖 Endpoint `GET /audit-logs`: pagination + filter tanggal (dari–sampai), aktor (`user_id`), aksi, entitas, asrama; urutan terbaru; hanya baca
- [x] 🤖 Scope server: role dengan `can_view` menu `audit` hanya baris `asrama_id` = asrama aktif; Super Admin dapat melihat semua asrama atau filter asrama tertentu; aksi global (`asrama_id` NULL) hanya untuk Super Admin
- [x] 🤖 Tidak ada endpoint POST/PUT/PATCH/DELETE audit log; insert hanya via helper internal; detail disanitasi (tanpa password, token, isi file, PII sensitif)
- [x] 🤖 Unit/integration test isolasi asrama, filter, akses Super Admin, penolakan mutasi, audit read-only

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint `GET /audit-logs` dengan query `from`, `to`, `user_id`, `aksi`, `entitas`, `asrama_id`, `page`, `page_size`
- [x] 🤖 Respons hanya data read-only (tanpa endpoint mutasi); detail JSON aman

## 3. Peran & izin

- [x] 🤖 List/detail butuh `can_view` menu `audit` di asrama aktif; menu `audit` tidak dapat diberi `can_manage`/`can_import`/`can_export`
- [x] 🤖 Super Admin melihat semua asrama; pengelola asrama A tidak melihat baris asrama B; user tanpa izin ditolak

## 4. Larangan

- [x] 🤖 Jangan sediakan endpoint update/delete audit log
- [x] 🤖 Jangan menyimpan/menampilkan PII atau secret di `detail`; jangan percaya filter asrama query untuk role non-Super Admin

---

**Done ketika:** Backend Audit read-only dengan filter, scope asrama/Super Admin, seluruh aksi sensitif tercatat, dan mutasi audit ditolak.
