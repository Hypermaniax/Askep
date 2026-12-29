# Task 03n-BE — pelanggaran & tata tertib (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend pelanggaran: pengelola CRUD per asrama; warga hanya dapat membaca pelanggaran miliknya sendiri (filter paksa user_id); audit; isolasi.  
**Audit:** [`audit-03n-be-pelanggaran.md`](../../audits/be/audit-03n-be-pelanggaran.md)  
**Prasyarat:** task-03a-be · task-03c-be  
**Path:** `backend/internal/modules/pelanggaran/`  
**Acuan:** blueprint §4.2, §5 · data-model `pelanggarans`, `users` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `pelanggarans`: asrama_id, user_id (warga satu asrama), jenis, tanggal, deskripsi, sanksi nullable, dicatat_oleh
- [x] 🤖 CRUD pelanggaran oleh pengelola per asrama: list filter warga/tanggal/jenis + pencarian + pagination; tambah/edit/hapus dengan konfirmasi (bukan dokumen final immune)
- [x] 🤖 Endpoint baca warga: hanya baris `user_id = user login` di asrama aktif (read-only); server menolak/mengabaikan filter warga lain
- [x] 🤖 Validasi server: warga harus anggota/penghuni asrama aktif; field wajib; tanggal valid
- [x] 🤖 Isolasi asrama: pengelola asrama A tidak melihat/mengubah pelanggaran asrama B
- [x] 🤖 Audit event create/update/delete pelanggaran (tanpa data pribadi berlebih di detail)
- [x] 🤖 Unit/integration test isolasi, akses baca warga hanya miliknya, penolakan mutasi warga

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint CRUD `/pelanggaran` (pengelola) + filter/pagination; endpoint baca warga `GET /pelanggaran/saya` atau list dengan scope paksa user login

## 3. Peran & izin

- [x] 🤖 Pengelola: `can_view` + `can_manage` menu `pelanggaran` untuk semua baris asramanya; warga: `can_view` hanya miliknya, tidak pernah `can_manage`
- [x] 🤖 Server memaksa `user_id = dirinya` untuk warga; mutasi warga ditolak 403; Super Admin sesuai konteks

## 4. Larangan

- [x] 🤖 Jangan izinkan warga melihat pelanggaran warga lain atau mengubah/menghapus catatan
- [x] 🤖 Jangan percaya filter `user_id` dari request warga

---

**Done ketika:** Backend pelanggaran per asrama berjalan: pengelola CRUD, warga hanya melihat miliknya, isolasi/izin/audit teruji.
