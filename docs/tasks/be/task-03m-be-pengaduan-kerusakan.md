# Task 03m-BE — pengaduan & kerusakan (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend pengaduan & kerusakan khusus pengelola: CRUD per asrama, kamar opsional satu asrama, foto privat opsional, status/tanggapan, warga ditolak, audit.  
**Audit:** [`audit-03m-be-pengaduan-kerusakan.md`](../../audits/be/audit-03m-be-pengaduan-kerusakan.md)  
**Prasyarat:** task-03a-be · task-03c-be  
**Path:** `backend/internal/modules/pengaduan/`  
**Acuan:** blueprint §4.2, §5 · data-model `pengaduans`, `kamars` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `pengaduans`: asrama_id, kamar_id nullable (satu asrama), judul, kategori, deskripsi, `foto_path` nullable, status (`baru`/`diproses`/`selesai`/`ditolak`), tanggapan nullable, dilaporkan_oleh, ditangani_oleh nullable
- [x] 🤖 CRUD pengaduan per asrama (pengelola): list filter status/kategori/kamar/tanggal + pencarian + pagination; tambah, edit, ubah status, tanggapan
- [x] 🤖 Foto opsional: jpg/png, maks 5 MB, MIME asli, nama disanitasi, volume privat; unduh hanya pengelola berizin asrama
- [x] 🤖 Validasi server: kamar satu asrama; status enum valid; kategori/deskripsi wajib
- [x] 🤖 Warga tidak punya akses menu/endpoint pengaduan (ditolak server)
- [x] 🤖 Audit event create/update/delete/ubah status pengaduan (tanpa isi file/PII)
- [x] 🤖 Unit/integration test validasi, isolasi asrama, akses warga ditolak, validasi upload

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint CRUD `/pengaduan` + filter/pagination, upload/unduh foto, ubah status & tanggapan

## 3. Peran & izin

- [x] 🤖 List/detail butuh `can_view` menu `pengaduan`; tambah/edit/ubah status butuh `can_manage` di asrama aktif
- [x] 🤖 Pengelola asrama A tidak bisa melihat/mengubah pengaduan asrama B; warga tidak punya izin menu ini; Super Admin sesuai konteks

## 4. Larangan

- [x] 🤖 Jangan membuka pengaduan ke warga atau file foto statis publik
- [x] 🤖 Jangan menyimpan PII/isi file di detail audit

---

**Done ketika:** Backend pengaduan/kerusakan pengelola-only berjalan dengan status, tanggapan, foto privat, izin, isolasi, dan audit.
