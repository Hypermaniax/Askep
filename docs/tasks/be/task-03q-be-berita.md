# Task 03q-BE — berita publik (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend Berita publik per asrama: CRUD + cover opsional + publish/unpublish + slug unik; endpoint publik `/public/berita`, `/public/berita/{slug}`, cover; menu internal `berita`; izin; audit; test.  
**Audit:** [`audit-03q-be-berita.md`](../../audits/be/audit-03q-be-berita.md)  
**Prasyarat:** task-03a-be  
**Path:** `backend/internal/modules/berita/`  
**Acuan:** blueprint §4.1, §4.2, §5 · data-model `beritas`, `menus`, `role_menus`, `audit_logs` · architecture §1, §4, §5 · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [ ] 🤖 Model GORM + AutoMigrate `beritas`: `id`, `asrama_id`, `judul`, `slug` (unik global), `ringkasan` nullable, `isi`, `kategori` nullable, `cover_path` nullable, `is_published` default false, `published_at` nullable, `created_by`, timestamps; index unique `slug`, `(asrama_id, is_published, published_at)`, `(is_published, published_at)`
- [ ] 🤖 Slug unik global dibuat dari judul (normalisasi lowercase/trim, suffix bila bentrok); dapat diubah saat edit dengan validasi unik; dipakai di `/berita/{slug}`
- [ ] 🤖 CRUD berita per asrama: create/update/delete (dengan konfirmasi; hapus cover di storage); filter/pencarian/kategori; pagination; Super Admin dapat memilih asrama tujuan untuk aksi tulis
- [ ] 🤖 Publish/unpublish: publish mengisi `is_published=true` + `published_at`; unpublish mengisi `is_published=false` + `published_at=NULL`; hanya konten terbit yang boleh tampil di publik
- [ ] 🤖 Upload/hapus cover (file privat, MIME asli + ukuran maks 5 MB, sanitasi nama); cover tidak dapat diakses sebagai file statis/path langsung
- [ ] 🤖 Endpoint publik (tanpa auth, hanya GET, rate limit): `GET /api/v1/public/berita` (pagination, filter kategori/asrama opsional, hanya terbit), `GET /api/v1/public/berita/{slug}` (hanya terbit), `GET /api/v1/public/berita/{slug}/cover` (404 jika tidak terbit/tidak ada cover)
- [ ] 🤖 DTO publik: `id`, `judul`, `slug`, `ringkasan`, `isi`, `kategori`, label asrama (`asrama.nama`/`asrama.jenis`), `published_at`, `cover_url`; **tanpa** `created_by`, email, atau PII lain
- [ ] 🤖 Audit event `berita.create/update/delete/publish/unpublish` (cover termasuk update) tanpa PII/secret
- [ ] 🤖 Unit/integration test: slug unik, publish/unpublish, isolasi asrama, akses /me/menus, endpoint publik hanya terbit, draft/non-terbit 404, cover non-terbit 404, rate limit, audit

## 2. Endpoint & kontrak API

- [ ] 🤖 Internal: `GET /berita` (list/filter/pagination), `GET /berita/{id}`, `POST /berita`, `PUT/PATCH /berita/{id}`, `DELETE /berita/{id}`, `POST /berita/{id}/cover`, `DELETE /berita/{id}/cover`, `POST /berita/{id}/publish`, `POST /berita/{id}/unpublish`
- [ ] 🤖 Publik: `GET /api/v1/public/berita`, `GET /api/v1/public/berita/{slug}`, `GET /api/v1/public/berita/{slug}/cover`; tidak ada endpoint mutasi publik
- [ ] 🤖 Respons error konsisten (400/401/403/404/409/422/500) dan validasi 422 per field; isi berita dikembalikan sebagai teks aman untuk dirender (bukan HTML mentah)

## 3. Peran & izin

- [ ] 🤖 List/detail internal butuh `can_view` menu `berita`; create/update/delete/publish/unpublish/cover butuh `can_manage` di asrama aktif; pengelola asrama A tidak bisa mengubah berita asrama B
- [ ] 🤖 Super Admin dapat melihat/mengelola semua asrama (mode Semua Asrama hanya baca); `berita` default pengelola `can_view`+`can_manage`; default warga tidak mendapat menu internal (tapi boleh diberi `can_view` lewat RBAC)
- [ ] 🤖 Endpoint publik tidak memakai session/role; hanya konten terbit dari semua asrama berlabel asrama

## 4. Larangan

- [ ] 🤖 Jangan memakai/menggabungkan tabel `pengumumans` untuk berita; jangan ekspos draft/arsip/PII di endpoint publik
- [ ] 🤖 Jangan menyajikan cover sebagai static asset publik atau membocorkan `cover_path`; jangan sediakan mutasi publik
- [ ] 🤖 Jangan render HTML mentah dari `isi` di backend/frontend; jangan hard-delete menu/role/audit

---

**Done ketika:** Backend Berita per asrama (CRUD, cover, publish/unpublish, slug) dan endpoint publik aman berjalan; menu/izin/audit/isolasi/rate limit teruji.
