# Task 03g-BE — buku tamu (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend buku tamu: CRUD tamu per asrama, validasi waktu keluar ≥ masuk & warga satu asrama, filter tanggal/pencarian, isolasi, audit.  
**Audit:** [`audit-03g-be-buku-tamu.md`](../../audits/be/audit-03g-be-buku-tamu.md)  
**Prasyarat:** task-03a-be · task-03c-be  
**Path:** `backend/internal/modules/tamu/`  
**Acuan:** blueprint §4.2, §5 · data-model `tamus`, `users` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `tamus`: asrama_id, nama, no_hp, asal, tujuan, warga_id nullable, waktu_masuk, waktu_keluar nullable, catatan, dicatat_oleh
- [x] 🤖 CRUD buku tamu per asrama: tambah (waktu masuk default sekarang), isi waktu keluar, edit catatan; filter tanggal & pencarian; pagination
- [x] 🤖 Validasi server: `waktu_keluar >= waktu_masuk`; warga yang dituju harus satu asrama (jika diisi); no HP format wajar
- [x] 🤖 Audit event create/update buku tamu (tanpa data pribadi berlebih di detail)
- [x] 🤖 Isolasi asrama & unit/integration test validasi waktu, isolasi

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint CRUD `/tamu` dengan filter tanggal/pencarian + pagination; data warga asrama aktif untuk pilihan warga dituju

## 3. Peran & izin

- [x] 🤖 List/detail butuh `can_view` menu `buku_tamu`; catat/edit butuh `can_manage` di asrama aktif
- [x] 🤖 Pengelola asrama A tidak bisa melihat/mengubah tamu asrama B; Super Admin sesuai konteks

## 4. Larangan

- [x] 🤖 Jangan kerjakan export laporan (task-03i-be)
- [x] 🤖 Jangan izinkan waktu keluar lebih awal dari waktu masuk; jangan simpan atribut sensitif di luar kolom kesepakatan

---

**Done ketika:** Backend pencatatan tamu masuk/keluar berjalan, validasi waktu & isolasi/audit teruji.
