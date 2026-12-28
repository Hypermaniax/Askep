# Task 03c-BE — data warga, kamar & pindah kamar (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend data warga, kamar, penempatan, check-in/out, dan pindah kamar dengan alasan wajib, riwayat `mutasi_kamars`, isolasi asrama, dan audit.  
**Audit:** [`audit-03c-be-warga-kamar.md`](../../audits/be/audit-03c-be-warga-kamar.md)  
**Prasyarat:** task-03a-be · task-03b-be  
**Path:** `backend/internal/modules/warga/`, `backend/internal/modules/kamar/`  
**Acuan:** blueprint §4.2, §5 · data-model `kamars`, `penghuni`, `mutasi_kamars`, `users` · architecture §6–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `kamars` (kode unik per asrama, kapasitas > 0, `is_active`), `penghuni` (`active`/`moved_out`, `check_in_at`, `check_out_at`), `mutasi_kamars` (append-only)
- [x] 🤖 CRUD kamar + filter/pagination; kamar dengan riwayat penghuni tidak di-hard-delete (nonaktifkan)
- [x] 🤖 Daftar warga/penghuni per asrama: filter status, kamar, pencarian; detail warga + riwayat mutasi kamar
- [x] 🤖 Check-in dalam transaksi: lock kamar, cek penghuni aktif ≤ kapasitas, satu warga satu kamar aktif per asrama
- [x] 🤖 Check-out: isi `check_out_at`, status `moved_out`, kamar melepas slot
- [x] 🤖 Pindah kamar (transaksi): lock kamar asal & tujuan, kamar tujuan satu asrama & ≠ kamar asal, kapasitas cukup, alasan wajib, update `penghuni.kamar_id`, insert `mutasi_kamars` (kamar asal/tujuan, alasan, petugas, waktu)
- [x] 🤖 Nonaktifkan/aktifkan akun warga; semua query filter `asrama_id`; warga tidak dapat melihat daftar warga lain
- [x] 🤖 Audit event mutasi warga/kamar, check-in/out, `kamar.pindah`; unit/integration test kapasitas, race check-in, pindah kamar, isolasi

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint CRUD `/kamars`, `GET /warga`, `GET /warga/{id}` (+ riwayat mutasi), `POST /warga/{id}/check-in`, `POST /warga/{id}/check-out`, `POST /warga/{id}/pindah-kamar`, active/nonaktif warga
- [x] 🤖 Validasi kepemilikan asrama untuk kamar & penghuni; kapasitas dicek dalam transaksi

## 3. Peran & izin

- [x] 🤖 Mutasi kamar butuh izin menu `kamar`; mutasi warga/penempatan/pindah kamar butuh izin menu `data_warga` di asrama aktif
- [x] 🤖 Pengelola asrama A tidak bisa melihat/mengubah warga & kamar asrama B; kamar tujuan harus satu asrama

## 4. Larangan

- [x] 🤖 Jangan kerjakan import/export Excel (task-03j-be) atau modul lain di task ini
- [x] 🤖 Jangan hard-delete kamar/warga yang punya riwayat atau `mutasi_kamars`
- [x] 🤖 Jangan percaya kapasitas/kamar dari klien; jangan izinkan pindah kamar tanpa alasan

---

**Done ketika:** Backend kamar & warga berjalan: penempatan menghormati kapasitas, pindah kamar atomik dengan alasan + riwayat, check-out melepas slot, isolasi & audit teruji.
