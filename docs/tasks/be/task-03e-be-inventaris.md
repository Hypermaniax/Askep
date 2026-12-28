# Task 03e-BE — inventaris & fasilitas (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend inventaris/fasilitas per kamar atau fasilitas umum asrama: CRUD, validasi kamar satu asrama, filter, isolasi, audit.  
**Audit:** [`audit-03e-be-inventaris.md`](../../audits/be/audit-03e-be-inventaris.md)  
**Prasyarat:** task-03a-be · task-03c-be  
**Path:** `backend/internal/modules/inventaris/`  
**Acuan:** blueprint §4.2, §5 · data-model `inventaris`, `kamars` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `inventaris`: asrama_id, kamar_id nullable (NULL = fasilitas umum), nama, kategori, jumlah > 0, kondisi (`baik`/`rusak_ringan`/`rusak_berat`), catatan
- [x] 🤖 CRUD inventaris per asrama: list filter kamar/lokasi, kategori, kondisi, pencarian + pagination + urutan
- [x] 🤖 Validasi server: kamar harus satu asrama; jumlah > 0; kondisi enum valid
- [x] 🤖 Isolasi data: semua query filter `asrama_id`; mutasi butuh izin menu `inventaris`
- [x] 🤖 Audit event create/update/delete inventaris
- [x] 🤖 Unit/integration test validasi, isolasi asrama, filter

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint CRUD `/inventaris` dengan filter & pagination; daftar kamar asrama aktif untuk pilihan lokasi

## 3. Peran & izin

- [x] 🤖 List/detail butuh `can_view` menu `inventaris`; tambah/edit/hapus butuh `can_manage` di asrama aktif
- [x] 🤖 Pengelola asrama A tidak bisa melihat/mengubah inventaris asrama B; Super Admin sesuai konteks

## 4. Larangan

- [x] 🤖 Jangan kerjakan import/export Excel (task-03j-be)
- [x] 🤖 Jangan izinkan kamar asrama lain; jangan tambah endpoint hapus massal di luar kebutuhan

---

**Done ketika:** Backend inventaris per kamar/fasilitas umum berjalan dengan validasi, filter, izin, audit, dan isolasi.
