# Task 03f-BE — absensi kegiatan (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend kegiatan & absensi: CRUD kegiatan per asrama (termasuk `lokasi`, cover opsional, toggle `tampil_di_publik`), upsert status Hadir/Izin/Sakit/Alpa unik per (kegiatan, warga), rekap, akses baca warga miliknya read-only, endpoint publik agenda mendatang, audit.  
**Audit:** [`audit-03f-be-absensi-kegiatan.md`](../../audits/be/audit-03f-be-absensi-kegiatan.md)  
**Prasyarat:** task-03a-be · task-03c-be  
**Path:** `backend/internal/modules/kegiatan/`  
**Acuan:** blueprint §4.2, §5 · data-model `kegiatans`, `absensi_kegiatans` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `kegiatans` (tambah `lokasi` nullable, `cover_path` nullable, `tampil_di_publik` default false; index `(tampil_di_publik, tanggal)`) & `absensi_kegiatans` (unique `(kegiatan_id, user_id)`)
- [x] 🤖 CRUD kegiatan per asrama: nama, deskripsi, tanggal, waktu mulai/selesai, lokasi opsional, cover opsional, toggle `tampil_di_publik` (default false); filter tanggal & pencarian; pagination
- [x] 🤖 Upload/hapus cover kegiatan (file privat, validasi MIME asli + ukuran maks 5 MB, sanitasi nama) hanya dengan `can_manage`; cover tidak diekspos sebagai path statis
- [x] 🤖 Daftar warga yang bisa diabsen: warga/penghuni aktif asrama; upsert status `hadir`/`izin`/`sakit`/`alpa` per warga
- [x] 🤖 Rekap kehadiran per kegiatan (jumlah per status + daftar warga belum ditandai)
- [x] 🤖 Validasi server: kegiatan & user satu asrama; status enum valid; waktu selesai ≥ mulai jika diisi; `tampil_di_publik` hanya boolean
- [x] 🤖 Endpoint baca warga: hanya kegiatan asramanya + status kehadiran miliknya sendiri (read-only)
- [x] 🤖 Endpoint publik `GET /api/v1/public/kegiatan` (tanpa auth, rate limit): hanya `tampil_di_publik=true` dan `tanggal >= hari ini` Asia/Jakarta, urut tanggal/waktu naik, lintas asrama dengan label asrama, DTO publik tanpa absensi/created_by/PII; `GET /api/v1/public/kegiatan/{id}/cover` hanya untuk kegiatan publik (selain itu 404)
- [x] 🤖 Audit event create/update/delete kegiatan (termasuk perubahan `tampil_di_publik`) & perubahan absensi
- [x] 🤖 Isolasi asrama & unit/integration test upsert absensi, validasi, isolasi, akses baca warga, filter publik, cover non-publik ditolak, dan rate limit

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint internal CRUD `/kegiatan` (termasuk field publik), upload/hapus cover, `GET /kegiatan/{id}` (+ daftar warga & rekap), `PUT /kegiatan/{id}/absensi/{userId}` (upsert), endpoint baca warga `GET /kegiatan` & kehadiran sendiri
- [x] 🤖 Endpoint publik `GET /api/v1/public/kegiatan` (query pagination/limit; tanpa data absensi) dan `GET /api/v1/public/kegiatan/{id}/cover`; tidak ada endpoint mutasi publik
- [x] 🤖 Rekap dihitung server-side; list filter tanggal + pagination; endpoint publik hanya GET + rate limit

## 3. Peran & izin

- [x] 🤖 List/detail butuh `can_view` menu `absensi_kegiatan`; buat/edit/tandai kehadiran/toggle `tampil_di_publik`/cover butuh `can_manage` di asrama aktif
- [x] 🤖 Warga dengan `can_view` hanya menerima data kegiatan asrama aktif & baris absensi miliknya; tidak bisa menandai; pengelola asrama A tidak bisa mengubah kegiatan asrama B
- [x] 🤖 Endpoint publik tidak memerlukan login; hanya mengembalikan kegiatan publik mendatang lintas asrama (label asrama, tanpa PII/absensi); tidak membuka kegiatan internal/draft

## 4. Larangan

- [x] 🤖 Jangan kerjakan absensi harian (di luar MVP) atau export laporan (task-03i-be)
- [x] 🤖 Jangan izinkan absen untuk warga asrama lain atau duplikat per kegiatan
- [x] 🤖 Jangan ekspos absensi/created_by/PII di endpoint publik; jangan sediakan mutasi publik; jangan tampilkan kegiatan lampau di publik pada MVP; jangan buat `tampil_di_publik` default true

---

**Done ketika:** Backend kegiatan & absensi (4 status) berjalan, field publikasi + endpoint agenda publik mendatang aman, rekap tersedia, akses baca warga terbatas, aturan unik/isolasi/izin/audit teruji.
