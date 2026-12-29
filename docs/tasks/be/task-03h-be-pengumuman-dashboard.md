# Task 03h-BE — pengumuman & dashboard (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend pengumuman per asrama (draft/publish), endpoint dashboard sesuai asrama & izin, status pendaftaran calon warga, mode Semua Asrama Super Admin, audit.  
**Audit:** [`audit-03h-be-pengumuman-dashboard.md`](../../audits/be/audit-03h-be-pengumuman-dashboard.md)  
**Prasyarat:** task-03a-be · task-03b-be · task-03c-be · task-03d-be  
**Path:** `backend/internal/modules/pengumuman/`, `backend/internal/modules/dashboard/`  
**Acuan:** blueprint §4.2, §5 · data-model `pengumumans` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `pengumumans`: asrama_id, judul, isi, is_published, published_at, created_by
- [x] 🤖 CRUD pengumuman per asrama: buat/edit, publish/unpublish (draft vs terbit), daftar terbit untuk warga
- [x] 🤖 Endpoint dashboard: ringkasan angka sesuai asrama aktif & izin menu (pendaftaran pending, penghuni aktif, kamar terpakai/kapasitas, tagihan belum lunas, pembayaran pending, inventaris rusak, kegiatan terdekat); Super Admin mode "Semua Asrama" (agregat/daftar read-only); calon warga status pendaftaran
- [x] 🤖 Audit event publish/unpublish/hapus pengumuman
- [x] 🤖 Isolasi asrama & unit/integration test akses draft/publish, angka dashboard per asrama & mode Super Admin

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint CRUD `/pengumuman` (+ publish/unpublish), `GET /pengumuman` warga hanya terbit, `GET /dashboard` sesuai konteks & izin
- [x] 🤖 Angka dashboard dihitung server-side; mode Semua Asrama hanya Super Admin

## 3. Peran & izin

- [x] 🤖 Kelola pengumuman butuh `can_manage` menu `pengumuman`; warga butuh `can_view`; angka dashboard mengikuti izin menu per asrama aktif
- [x] 🤖 Pengelola asrama A tidak melihat angka/draft asrama B; Super Admin sesuai mode yang dipilih

## 4. Larangan

- [x] 🤖 Jangan tampilkan draft ke warga; jangan hitung angka penting di klien; jangan render HTML mentah tanpa sanitasi

---

**Done ketika:** Backend pengumuman draft/terbit & dashboard sesuai asrama/izin berjalan; calon warga mendapat status; Super Admin dapat mode semua asrama; audit teruji.
