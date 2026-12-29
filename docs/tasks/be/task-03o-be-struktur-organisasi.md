# Task 03o-BE — struktur organisasi (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend struktur organisasi per asrama: CRUD pengurus (jabatan, nama, periode, urutan, kontak opsional), warga read-only asramanya, tidak terhubung RBAC, audit.  
**Audit:** [`audit-03o-be-struktur-organisasi.md`](../../audits/be/audit-03o-be-struktur-organisasi.md)  
**Prasyarat:** task-03a-be  
**Path:** `backend/internal/modules/struktur/`  
**Acuan:** blueprint §4.2, §5 · data-model `struktur_organisasis` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `struktur_organisasis`: asrama_id, jabatan, nama, periode nullable, kontak nullable, urutan
- [x] 🤖 CRUD pengurus per asrama: list terurut (`urutan`, `jabatan`), tambah/edit/hapus dengan konfirmasi; validasi jabatan & nama wajib
- [x] 🤖 Tidak ada relasi ke `users`/`roles`/`role_menus`; data tidak memberi/mengubah izin apa pun
- [x] 🤖 Isolasi asrama: pengelola asrama A tidak bisa melihat/mengubah struktur asrama B; warga hanya melihat struktur asramanya
- [x] 🤖 Audit event create/update/delete struktur organisasi; unit/integration test CRUD, isolasi, akses warga read-only

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint CRUD `/struktur-organisasi` per asrama; list publik internal asrama (warga `can_view`) terurut

## 3. Peran & izin

- [x] 🤖 List/detail butuh `can_view` menu `struktur_organisasi`; tambah/edit/hapus butuh `can_manage` di asrama aktif
- [x] 🤖 Warga default hanya `can_view`; tidak ada endpoint yang mengubah izin/RBAC dari data ini

## 4. Larangan

- [x] 🤖 Jangan menghubungkan jabatan struktur ke role/akses sistem
- [x] 🤖 Jangan menampilkan kontak pengurus ke asrama lain atau publik

---

**Done ketika:** Backend struktur organisasi per asrama berjalan dengan CRUD, isolasi, akses warga read-only, dan audit; tidak memengaruhi RBAC.
