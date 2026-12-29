# Arsitektur — Askep

> **Peran dokumen:** Batas layer, peta modul, alur data, dan pola teknis implementasi.  
> **Diisi oleh:** agent + user (setelah blueprint §6–§7 dikunci).  
> **Kapan dipakai:** sebelum implementasi (mulai task-01) dan saat menambah modul.  
> **Sumber kebenaran untuk:** pembagian tanggung jawab layer & struktur modul.  
> **Jangan:** memuat keputusan produk baru — acuan tetap [blueprint.md](./blueprint.md).

Pengingat struktur dan batas tanggung jawab. Dokumen ini mengikat implementasi.

**Acuan:** [blueprint.md](./blueprint.md) · [engineering-prinsip.md](./engineering-prinsip.md) · [data-model.md](./data-model.md)

> Bagian yang tidak relevan: tulis `[N/A]`, jangan hapus heading.

---

## 1. Prinsip

1. **Satu arah data:** UI/klien → layer logika → layer data → penyimpanan. Komponen tidak memanggil database langsung.
2. **Validasi di batas:** validasi input di layer masuk; output mengikuti tipe/kontrak yang disepakati.
3. **Auth & izin di server**, bukan hanya menyembunyikan UI.
4. **Data & konfigurasi bukan hardcode:** menu, role, izin, dan aturan asrama dibaca dari database.
5. **Mutasi lewat satu jalur resmi** (endpoint REST JSON di API Go); jangan campur banyak cara untuk hal yang sama.
6. **Jangan membuat abstraksi sebelum ada dua pemakai nyata.**
7. **Data per asrama:** semua query domain difilter `asrama_id` dari konteks asrama aktif yang terverifikasi; pengecekan izin RBAC per menu di server. Super Admin global boleh melihat & mengelola semua asrama; mode "Semua Asrama" hanya untuk baca agregat/daftar, aksi tulis memilih asrama.
8. **Audit append-only:** aksi sensitif dicatat lewat satu helper audit; tidak ada endpoint ubah/hapus audit.
9. **Konten publik lewat jalur publik:** landing `/`, `/news`, `/news/:slug`, `/activities` hanya memanggil `GET /api/v1/public/*` (tanpa auth/CSRF, rate limit); hanya konten terbit/`tampil_di_publik`, lintas asrama dengan label asrama, tanpa PII. Endpoint internal tidak boleh dipakai halaman publik.

---

## 2. Tanggung jawab layer

| Layer | Boleh | Tidak boleh |
|-------|-------|-------------|
| UI / presentasi (`frontend/`) | Render, state UI, panggil API resmi, cache server-state via TanStack Query | Akses DB/secret langsung, memegang aturan bisnis inti, mengandalkan hidden menu sebagai keamanan |
| Logika / aplikasi (`backend/internal/modules/*/service`) | Aturan bisnis, validasi, transaksi, otorisasi, audit log | Render UI, query DB/raw SQL langsung (query lewat repository) |
| Akses data (`backend/internal/modules/*/repository`) | Query/CRUD lewat GORM v2 ke PostgreSQL, tanpa raw SQL | Aturan bisnis, otorisasi |
| Handler / middleware (`backend/internal/middleware`, `handler`) | Parsing request, validasi bentuk via `go-playground/validator`, autentikasi, resolusi konteks user/asrama, bentuk respons; handler publik hanya GET konten terbit + rate limit | Aturan bisnis domain; membocorkan draft/PII di endpoint publik |
| Infrastruktur bersama (`backend/internal/config`, `database`, `storage`, `export`, `scheduler`, `logger`) | Config, DB pool, auth, storage file, render Excel/PDF, scheduler, logging | Aturan bisnis domain |

---

## 3. Peta modul / folder

| Modul | Tanggung jawab | Bergantung pada |
|-------|----------------|-----------------|
| auth | Daftar, login, logout, sesi (`sessions`), JWT cookie, profil, akses terbatas calon warga | users, config, audit |
| rbac | Role (independen per asrama), grup & menu, role_menus, user_roles, middleware izin, `/me/menus` | auth, audit |
| asrama | Master asrama & konfigurasi per asrama (termasuk `pendaftaran_dibuka`) | rbac, audit |
| pendaftaran | Formulir + pilih asrama tujuan, validasi syarat, dokumen, approve/reject, status calon warga | users, asrama, storage, rbac, audit |
| warga | Data warga, keanggotaan, status | users, asrama, rbac, audit |
| kamar | Kamar, kapasitas, check-in/out, pindah kamar + riwayat `mutasi_kamars` | asrama, warga, rbac, audit |
| keuangan | Tagihan, scheduler, pembayaran, verifikasi | kamar/penghuni, storage, asrama, rbac, audit |
| inventaris | Inventaris/fasilitas per kamar atau umum | kamar, asrama, rbac, audit |
| kegiatan | Kegiatan, absensi warga (warga lihat miliknya read-only), dan publikasi agenda (`tampil_di_publik`, `lokasi`, cover) + endpoint publik agenda mendatang | asrama, warga, storage, rbac, audit |
| tamu | Buku tamu | asrama, warga, rbac, audit |
| pengumuman | Pengumuman internal asrama (draft/terbit untuk warga) | asrama, rbac, audit |
| berita | Berita publik per asrama: CRUD, publish/unpublish, cover, audit + endpoint publik daftar/detail/cover | asrama, storage, rbac, audit |
| pengaduan | Pengaduan & kerusakan (pengelola saja) | asrama, kamar, storage, rbac, audit |
| pelanggaran | Pelanggaran warga | asrama, warga, rbac, audit |
| struktur | Struktur organisasi per asrama (bukan RBAC) | asrama, rbac, audit |
| peminjaman | Master area & jadwal peminjaman area (peringatan bentrok) | asrama, warga, rbac, audit |
| pengguna | Manajemen pengguna (khusus Super Admin) | auth, rbac, audit |
| audit | Helper pencatatan + endpoint baca audit log read-only | rbac, users |
| laporan | Rekap & ekspor Excel/CSV/PDF (penghuni, keuangan, inventaris, absensi, tamu) | modul domain lain (read), rbac, export, audit |
| impor | Import & export Excel warga & inventaris berbasis izin | warga, inventaris, rbac, export, audit |
| dashboard | Ringkasan angka sesuai asrama & izin; mode semua asrama untuk Super Admin | modul domain lain (read) |
| beranda publik (FE) | Landing `/` + `/news`, `/news/:slug`, `/activities`; hanya memakai endpoint `/public/*` dan komponen publik | berita (public API), kegiatan (public API) |

---

## 4. Dependency graph

```text
frontend (React SPA)
   │
   ├── area terautentikasi: REST JSON /api/v1/* (cookie JWT)
   │      ▼
   │   middleware: auth → session → active-asrama (kecuali calon warga & mode semua-asrama Super Admin) → requirePermission(menu, action)
   │      ▼
   │   handler → service → repository → PostgreSQL
   │                │
   │                ├── storage (volume uploads)
   │                ├── export (excelize / PDF)
   │                ├── scheduler (in-process, tagihan)
   │                └── audit helper → audit_logs
   │
   └── halaman publik `/`, `/news`, `/news/:slug`, `/activities`: GET /api/v1/public/* (tanpa login)
          ▼
       middleware rate-limit publik
          ▼
       public handler (modul berita & kegiatan) → service → repository → PostgreSQL
          (hanya is_published/tampil_di_publik=true; respons tanpa PII/absensi)
```

Aturan dependensi: service boleh memanggil repository modul lain lewat interface service-nya; jangan ada import melingkar antar-modul; handler tidak mengandung aturan bisnis. Handler publik tidak memakai middleware auth/CSRF, hanya rate limit; hanya boleh melayani GET dan membaca konten terbit.

---

## 5. Struktur folder target

```text
backend/
  cmd/api/main.go
  internal/
    config/
    database/            (koneksi, AutoMigrate, seed)
    middleware/          (auth, session, asrama context, permission)
    modules/<domain>/    (model.go, dto.go, repository.go, service.go, handler.go, routes.go + test)
      auth/ rbac/ asrama/ pendaftaran/ warga/ kamar/ keuangan/ inventaris/ kegiatan/
      tamu/ pengumuman/ berita/ pengaduan/ pelanggaran/ struktur/ peminjaman/ pengguna/
      laporan/ impor/ dashboard/
    storage/
    export/              (excelize, pdf)
    scheduler/
    audit/
    testutil/
frontend/
  src/
    pages/<domain>/      (halaman tipis: komposisi + route params; publik di pages/beranda/)
    components/ui/       (shadcn/ui)
    features/<domain>/   (api.ts, query-keys.ts, schemas.ts, hooks/, components/; publik di features/beranda/)
    hooks/               (usePermissions, useActiveAsrama, useDebounce, dll)
    lib/                 (api-client fetch, auth/asrama context, format helper)
    routes/              (React Router: route publik + guard internal)
    assets/              (ilustrasi voxel/isometric statis)
  e2e/                   (Playwright)
docker-compose.yml
backend/.env.example
frontend/.env.example
.github/workflows/ci.yml
```

**Pola wajib:** implementasi BE mengikuti [patterns/be/_contoh-modul-domain.md](./patterns/be/_contoh-modul-domain.md); implementasi FE mengikuti [patterns/fe/_contoh-fitur.md](./patterns/fe/_contoh-fitur.md). Custom hooks FE (`use<Domain>List/Detail/Form/Actions`) wajib ada per fitur; halaman/komponen tidak memanggil `api.ts` langsung. Detail struktur & tanggung jawab file ada di masing-masing pola. Tidak ada folder `migrations/`: skema dibuat GORM AutoMigrate lewat command `migrate`.

**Rute publik & internal:** publik memakai `/`, `/news`, `/news/:slug`, `/activities` di layout publik (`pages/beranda/` + `features/beranda/`), hanya memanggil endpoint `/public/*`. Menu internal Berita memakai `/manage/news` (`pages/berita/` + `features/berita/`) agar tidak bentrok dengan `/news` publik; menu internal kegiatan tetap `/activity-attendance`.

---

## 6. Alur auth

1. **Daftar akun:** email + password (argon2id) + data profil dasar; akun belum punya role asrama sampai pendaftaran disetujui. Selama belum punya role asrama (calon warga), `/me/menus` hanya mengembalikan menu terbatas: Dashboard, Pendaftaran, Profil; endpoint domain asrama menolak.
2. **Masuk:** verifikasi email + password (rate limit); buat baris `sessions` (id, user_id, expires_at); terbitkan JWT berisi `sub` (user_id) dan `sid` (session id) di cookie `HttpOnly`, `Secure` (production), `SameSite=Lax`; TTL default 24 jam (`JWT_TTL`).
3. **Setiap request:** verifikasi JWT → cek session belum kedaluwarsa & belum revoked → muat user aktif. State-changing request dilindungi CSRF (cek `Origin`/`Referer` atau token CSRF).
4. **Context asrama:** frontend mengirim header `X-Asrama-Id` (atau parameter route) untuk asrama aktif; server memvalidasi user punya keanggotaan (`user_roles`) di asrama tersebut. User multi-asrama memilih satu asrama aktif; izin dihitung dari role di asrama itu saja (tidak digabung lintas asrama). Super Admin global tidak butuh role per asrama (penugasan global `super_admin` dengan `user_roles.asrama_id = NULL`); boleh memakai mode "Semua Asrama" khusus tampilan agregat/daftar (tanpa header asrama) dan wajib memilih asrama tujuan untuk aksi tulis.
5. **Cek izin:** middleware `requirePermission(menuKode, aksi)` memuat role user pada asrama aktif → `role_menus`; `aksi` ∈ `view`, `manage`, `import`, `export`; menu `is_active=false` → tolak. Izin hanya pada menu daun; grup (`parent_id`, tanpa `path`) tidak punya izin. `pengaturan.pengguna` khusus Super Admin. Super Admin (role locked) lolos semua menu aktif.
6. **Logout:** revoke baris `sessions` + hapus cookie. Ganti/reset password me-revoke semua sesi user.
7. **Pengelolaan role:** hanya role dengan `can_manage` pada menu `pengaturan.role` di asrama aktif (atau Super Admin). Role antar-asrama independen; perubahan di satu asrama tidak menyebar. Role Super Admin `is_locked` tidak bisa diubah/dihapus; perubahan yang menghilangkan user Super Admin aktif terakhir ditolak server.
8. **Manajemen pengguna:** hanya Super Admin lewat menu `pengaturan.pengguna`: buat akun, reset password ke password sementara yang ditampilkan sekali (revoke semua sesi), nonaktifkan/aktifkan, cabut sesi; tidak menghapus permanen dan tidak menonaktifkan Super Admin aktif terakhir.

---

## 7. Aturan query data

1. Query hanya ditulis di repository; service tidak memanggil GORM langsung.
2. Semua query bisnis domain memfilter `asrama_id` dari konteks asrama aktif yang sudah diverifikasi middleware — bukan dari body/query mentah. Super Admin boleh lintas asrama (termasuk mode "Semua Asrama" untuk baca agregat/daftar; aksi tulis wajib `asrama_id` tujuan yang valid).
3. Respons user tidak pernah memuat `password_hash`. Dokumen (KTP/KK/bukti bayar/foto pengaduan) hanya diunduh lewat endpoint berizin; path file tidak dibuka langsung sebagai file statis publik.
4. List memakai pagination + filter; total/agregat dihitung server-side.
5. Data warga/warga milik asrama lain ditolak (404/403) meskipun ID diketahui. Warga hanya dapat membaca data miliknya untuk Tagihan, Absensi Kegiatan, Pelanggaran, dan jadwal Peminjaman Area.
6. Menu bergrup: `/me/menus` mengembalikan pohon menu aktif sesuai izin asrama aktif; grup tanpa izin, disembunyikan bila tidak ada anak yang boleh diakses.
7. Audit log hanya dapat dibaca (list/filter) tanpa endpoint ubah/hapus; query audit role asrama selalu difilter ke asrama aktif, Super Admin boleh semua asrama.

---

## 8. Mutasi & transaksi

1. Jalur resmi: endpoint REST JSON `/api/v1/...` dengan format respons konsisten.
2. Wajib satu transaksi DB: approve pendaftaran (update pendaftaran + buat penghuni + set role `warga` di asrama tujuan), check-in/out kamar (cek kapasitas + update penghuni), **pindah kamar (lock kamar lama & baru + cek kapasitas + update `penghuni.kamar_id` + insert `mutasi_kamars` + audit)**, verifikasi pembayaran (update pembayaran + tagihan), import Excel all-or-nothing, pembuatan asrama + role default; alasan pindah kamar wajib.
3. Idempotensi: scheduler tagihan memakai unique `(penghuni_id, periode)` + `ON CONFLICT DO NOTHING`; hanya satu pembayaran `pending` per tagihan (unique partial); approve pendaftaran dicek status `pending` (transisi status); maksimal satu pendaftaran `pending` per user (unique partial). Peringatan bentrok peminjaman area bersifat non-blocking (dikembalikan ke klien untuk konfirmasi, bukan transaksi gagal).
4. Uang integer rupiah; waktu disimpan UTC.

---

## 9. Caching & revalidasi (jika ada)

1. Tidak ada cache server (Redis) di MVP — `[N/A]`.
2. Frontend memakai TanStack Query; cache di-invalidate setelah mutasi (approve, verifikasi, CRUD, pindah kamar) dan saat ganti asrama aktif.
3. Data menu/izin diambil dari server (endpoint `/me/menus`, termasuk pohon grup) dan di-refresh setelah perubahan role/akses; state buka/tutup grup boleh lokal di klien.

---

## 10. Kontrak & komunikasi antar-layer

1. Bentuk kontrak: REST JSON, prefix `/api/v1`; request/response `snake_case`; field tanggal ISO-8601 UTC; uang integer rupiah.
2. Detail transport/library ditetapkan di [blueprint.md](./blueprint.md) §6; jangan ditebak.
3. Format error:
   ```json
   { "error": { "code": "FORBIDDEN", "message": "Pesan untuk pengguna", "details": null } }
   ```
   Validasi input mengembalikan `422` dengan `details` daftar field + pesan.
4. Kontrak/skema eksternal: OpenAPI belum dipakai di MVP — `[N/A]`; kontrak didefinisikan di kode handler/DTO dan task terkait.
5. Upload/download file memakai endpoint khusus (`multipart/form-data` untuk upload).

---

## 11. Testing

Lihat [testing.md](./testing.md) (satu-satunya sumber).

---

## 12. Anti-pattern

- Hardcode daftar menu/role di frontend sebagai pengganti data server.
- Memakai `asrama_id` dari body request untuk menentukan scope data.
- Cek izin hanya dengan menyembunyikan menu di UI.
- Endpoint DELETE untuk menu atau role Super Admin.
- Menyimpan bukti bayar/dokumen di folder publik statis.
- Menghitung nominal tagihan di klien atau memakai float untuk uang.
- Menghapus permanen pembayaran terverifikasi / absensi / tamu / pelanggaran / audit.
- Menggabungkan izin lintas asrama atau memakai `asrama_id` dari body tanpa verifikasi keanggotaan.
- Memberi akses menu `pengaturan.pengguna` atau endpoint Manajemen Pengguna ke role asrama.
- Menyediakan endpoint ubah/hapus Audit atau menghapus baris `audit_logs`.
- Menganggap Struktur Organisasi sebagai role akses.
- Memvalidasi peringatan bentrok peminjaman area hanya di klien.
- Log isi token/password/PII.

---

## 13. Checklist per task

Tidak ada checklist terpisah di sini. Kesesuaian layer & pola wajib mengikuti §2, [engineering-prinsip.md](./engineering-prinsip.md), [pola BE](./patterns/be/_contoh-modul-domain.md), dan [pola FE](./patterns/fe/_contoh-fitur.md); verifikasi serta buktinya dicatat lewat [audits/](./audits/README.md) untuk task terkait.

---

## 14. Catatan keputusan teknis

| Tanggal | Keputusan | Alternatif | Alasan | Dampak |
|---------|-----------|------------|--------|--------|
| 2026-12-28 | JWT di cookie HttpOnly + tabel `sessions` | JWT stateless; session cookie klasik | Bisa logout/revoke, tetap aman dari XSS | Semua request cek sesi di DB |
| 2026-12-28 | RBAC per asrama: `roles.asrama_id`, `user_roles(asrama_id)` | RBAC global | User bisa beda role per asrama; aturan tiap asrama berbeda | Semua cek izin butuh konteks asrama aktif |
| 2026-12-28 | `role_menus` punya `can_import`/`can_export` terpisah | Import ikut `can_manage` | Import/export hanya untuk yang diberi akses | UI & endpoint cek izin spesifik |
| 2026-12-28 | Scheduler in-process Go (`robfig.cron`) | Cron host terpisah | Sederhana untuk 1 VPS | Harus idempoten; mati saat API down (dijalankan ulang harian) |
| 2026-12-28 | Upload di volume Docker, akses via API | Object storage / folder statis | Tanpa layanan eksternal, file privat | Perlu endpoint download berizin & backup volume |
| 2026-12-28 | Role per asrama independen; menu ikut asrama aktif | Template role global yang menyebar; gabungan izin lintas asrama | Menghindari ambigu saat user punya peran di beberapa asrama | Perubahan role tidak menyebar; pindah asrama wajib keanggotaan |
| 2026-12-28 | Super Admin global lihat & kelola semua asrama; mode "Semua Asrama" hanya baca agregat | Super Admin hanya lihat | Kebutuhan operasional lintas asrama | Aksi tulis tetap memilih asrama; semua aksi diaudit |
| 2026-12-28 | Calon warga tanpa role asrama; hanya menu Dashboard, Pendaftaran, Profil | Role `calon_warga` per asrama | Lebih sederhana; calon belum anggota asrama | Endpoint domain asrama menolak sebelum approve |
| 2026-12-28 | Audit log append-only, menu Audit read-only | Audit bisa diedit/dihapus | Integritas jejak audit | Tidak ada endpoint update/delete; detail tanpa PII |
| 2026-12-28 | Bentrok jadwal peminjaman area hanya peringatan | Blokir otomatis | Pengelola memegang keputusan akhir | UI menampilkan jadwal bentrok & konfirmasi sebelum simpan |
| 2026-12-28 | Pola wajib: BE module-per-domain (`handler/service/repository`), FE feature-based (`features/<domain>` + `pages/<domain>` + custom hooks) | Layer-based global / folder `modules` di FE | Batas domain jelas, mapping 1:1 domain BE↔FE, hooks terpisah dari render | Semua task BE/FE merujuk pola di `docs/patterns/`; audit memeriksa kepatuhan pola |
| 2026-12-28 | Clean code + format otomatis: gofmt/golangci-lint (BE), Prettier/ESLint (FE) | Format manual | Konsistensi dan review lebih cepat | CI/lint wajib lulus sebelum audit |
| 2026-12-28 | Akses DB hanya lewat GORM v2; migrasi GORM AutoMigrate via command `migrate` | golang-migrate/goose + file SQL; raw SQL | User ingin semua lewat ORM, lebih praktis | Tidak ada folder `migrations/`; dilarang `db.Raw`/`db.Exec`; AutoMigrate tidak rollback/drop kolom, perubahan destruktif butuh persetujuan |
| 2026-12-28 | Validasi request BE memakai `go-playground/validator` v10 (binding Gin) + aturan bisnis di service | ozzo-validation/manual | Standar, terintegrasi binding Gin, error field konsisten | DTO memakai tag `binding`; 422 memuat `details` per field |
| 2026-12-28 | FE: fetch wrapper `lib/api-client.ts`, React Router, TanStack Table | Axios, TanStack Router, tabel manual | Tanpa dependency HTTP tambahan; router & tabel matang | Semua request lewat `apiClient`; guard route di React Router; list/filter memakai DataTable |
| 2026-12-28 | Landing publik `/` + halaman `/news`, `/news/:slug`, `/activities`; endpoint `GET /api/v1/public/*` tanpa auth, rate limit, hanya konten terbit | Memakai endpoint internal / reuse Pengumuman untuk berita | Informasi publik terpusat tanpa membuka data internal; berita publik terpisah dari pengumuman internal | Modul `berita` + `tampil_di_publik` di `kegiatan`; menu internal Berita `/manage/news`; landing lintas asrama berlabel asrama; tanpa PII |
| 2026-12-28 | Halaman publik memakai query key `'public'` (tanpa asramaId) dan `features/beranda/` | Mengimpor fitur internal langsung | Landing agregat lintas asrama hanya dari endpoint publik | Pengecualian aturan query key asramaId khusus endpoint `/public/*`; fitur internal tetap per asrama |
| 2026-12-29 | Rute frontend & path menu memakai bahasa Inggris (`/news`, `/activities`, `/manage/news`, `/registrations`, `/residents`, `/rooms`, `/inventory`, `/guest-book`, `/organization`, `/finance/*`, `/announcements`, `/activity-attendance`, `/complaints`, `/violations`, `/area-bookings`, `/reports`, `/settings/*`, `/profile`); endpoint API publik/internal tetap | Path Indonesia | Konsistensi URL aplikasi dan menu seed backend | Route publik/auth/internal dan seed menu mengikuti path Inggris; API tidak berubah |
