# Blueprint — Askep (Manajemen Asrama Kepulauan Riau)

> **Peran dokumen:** Keputusan produk & stack yang terkunci.  
> **Diisi oleh:** agent + user (wajib dikonfirmasi user).  
> **Kapan dipakai:** setelah PRD; acuan utama implementasi.  
> **Sumber kebenaran untuk:** lingkup MVP, aturan bisnis, stack, struktur repo.  
> **Jangan:** diisi dengan asumsi; jika bentrok dengan PRD, blueprint yang diikuti.

Dokumen keputusan produk. Diturunkan dari [prd.md](./prd.md) dan dipakai sebelum implementasi.

**Status:** Final  <!-- ditetapkan user 2026-12-29 -->  
**Terakhir diperbarui:** 2026-12-29

---

## 1. Ringkasan produk

Askep adalah aplikasi web manajemen Asrama Kepulauan Riau yang menyatukan pendaftaran warga, data warga, kamar (termasuk pindah kamar), inventaris/fasilitas, keuangan (tagihan & verifikasi bukti bayar), absensi kegiatan, buku tamu, pengumuman, berita publik, pengaduan & kerusakan, pelanggaran, struktur organisasi, peminjaman area, laporan, import/export Excel, audit, dan manajemen pengguna. Data dipisah per asrama (awal Asrama Putra dan Asrama Putri, dapat bertambah) dan hak akses diatur fleksibel per asrama. Produk ini dipakai oleh calon warga, warga, pengelola asrama, dan Super Admin; halaman landing publik menampilkan berita dan agenda kegiatan yang telah terbit.

**Positioning:** Satu tempat terpusat untuk data dan informasi asrama dengan aturan per asrama dan hak akses yang bisa diatur tanpa mengubah kode.

---

## 2. Masalah yang diselesaikan

| Pengguna / segmen | Masalah | Solusi | Prioritas |
|-------------------|---------|--------|-----------|
| Masyarakat umum / calon warga | Informasi asrama, berita, dan agenda kegiatan tidak terpusat dan sulit ditemukan | Landing publik `/` (tanpa login) dengan berita terbit, kegiatan mendatang, dan tautan pendaftaran | Wajib |
| Calon warga | Pendaftaran manual, syarat tidak jelas | Pendaftaran online dengan validasi otomatis + persetujuan pengelola | Wajib |
| Warga | Info tagihan, kamar, kegiatan, pengumuman tersebar | Portal warga: tagihan + upload bukti, pengumuman, kegiatan (read-only), pelanggaran miliknya, struktur organisasi, jadwal peminjaman area | Wajib |
| Pengelola asrama | Pencatatan warga, kamar, inventaris, iuran, absensi, tamu manual | Modul terpusat (termasuk pengaduan, pelanggaran, struktur organisasi, peminjaman area) + rekap + laporan Excel/CSV/PDF | Wajib |
| Pengelola / Super Admin | Kebutuhan akses berbeda tiap orang & asrama | RBAC per asrama independen: role, menu, akses bisa diberi/dicabut | Wajib |
| Super Admin | Asrama baru dengan aturan berbeda & kebutuhan memantau semua asrama | Asrama sebagai master data + akses global lihat & kelola semua asrama + audit | Wajib |

---

## 3. Bukan untuk siapa / out of scope MVP

- Pembayaran online via payment gateway (transfer manual + unggah bukti).
- Notifikasi WhatsApp/email otomatis.
- Aplikasi mobile native.
- Absensi harian dan perizinan pulang/keluar.
- Akuntansi penuh, multi-bahasa, dan manajemen properti non-asrama.

---

## 4. Modul terkunci (MVP)

Centang yang masuk wave 1. Sisanya tulis "nanti".

### 4.1 Akses & peran

- Multi-tenant? Tidak secara klasik; data dipisah per **asrama** (master data, jumlah tidak dibatasi; seed 2 asrama: putra & putri).
- Role / peran: **Super Admin** (global, role terkunci) + role per asrama yang dapat dibuat/diubah (default: Pengelola, Warga). Role antar-asrama **independen**: role default disalin saat asrama dibuat; perubahan izin di satu asrama tidak memengaruhi asrama lain. Nama/slug role unik per asrama, bukan global.
- Calon warga: akun tanpa role asrama. Aksesnya dibatasi hanya ke **Dashboard (status pendaftaran), Pendaftaran (form/dokumen/status miliknya), dan Profil**. Setelah pendaftaran disetujui, user mendapat role `warga` di asrama yang dipilih. Calon warga bukan role RBAC.
- Warga: menu default `dashboard`, `keuangan.tagihan` (`can_view`; upload bukti miliknya), `pengumuman`, `absensi_kegiatan` (read-only miliknya), `pelanggaran` (read-only miliknya), `struktur_organisasi` (read-only), `peminjaman_area` (read-only jadwal), `profil`. Pengelola default: menu operasional `can_view` + `can_manage` (termasuk `berita`; kecuali `pengaturan.pengguna`), plus `can_view` pada `audit`; default dapat disesuaikan lewat matriks Role & Akses. Super Admin: semua menu & semua asrama. Menu internal `berita` tidak masuk default warga; warga membaca berita/kegiatan publik lewat landing tanpa login (bisa diberi `can_view` lewat RBAC bila diinginkan).
- Akses publik (tanpa login): landing `/`, daftar & detail berita `/berita`, `/berita/:slug`, dan agenda `/kegiatan`; hanya konten terbit/publik, tanpa data privat/PII. Landing menampilkan konten dari semua asrama dengan label asrama.
- Cara daftar & masuk: daftar akun dengan email + password; masuk dengan email + password; sesi JWT di cookie HttpOnly + tabel `sessions` (untuk logout/revoke).
- Undangan/pengguna: Super Admin dapat membuat/mengatur akun lewat menu **Manajemen Pengguna** (reset password sementara, nonaktifkan/aktifkan, cabut sesi); role dengan izin menu Role & Akses dapat mengelola role dan anggota di asramanya.
- Struktur RBAC: `roles` (milik asrama; global untuk Super Admin), `menus` (tetap di DB, tidak bisa dihapus, bisa di-hide via `is_active`; punya grup `parent_id` tanpa `path`), `role_menus` (`can_view`, `can_manage`, `can_import`, `can_export`; hanya untuk menu daun), `user_roles` (satu user satu role per asrama; Super Admin `asrama_id` NULL).
- Konteks asrama: user multi-asrama memilih **asrama aktif**; menu & izin dihitung hanya dari role di asrama aktif (bukan gabungan). Pindah asrama memerlukan keanggotaan di asrama tujuan. Kelola role/menu selalu dalam konteks satu asrama. Mode **Semua Asrama** hanya untuk Super Admin (tampilan agregat/daftar lintas asrama); aksi tulis tetap memilih asrama tujuan.
- Super Admin: global, role terkunci, akses penuh **lihat & kelola semua data semua asrama**, tanpa perlu `user_roles` per asrama.
- Struktur Organisasi (jabatan seperti Ketua/Bendahara) adalah data tampilan, **bukan** role akses dan tidak memberi izin sistem.
- Proteksi: role Super Admin `is_locked` — tidak bisa dihapus/diubah/dicabut; sistem menolak perubahan yang membuat tidak ada lagi user Super Admin aktif. Menu Manajemen Pengguna hanya dapat diakses Super Admin dan tidak dapat diberikan ke role asrama.
- Grup sidebar (collapsible): **Dashboard**; **Data Asrama** (Pendaftaran, Data Warga, Kamar, Inventaris & Fasilitas, Buku Tamu, Struktur Organisasi); **Keuangan** (Tagihan, Pembayaran); **Layanan & Kegiatan** (Pengumuman, Berita, Absensi Kegiatan, Pengaduan & Kerusakan, Pelanggaran, Peminjaman Area); **Laporan & Audit** (Laporan, Audit); **Pengaturan** (Asrama, Role & Akses, Menu, Manajemen Pengguna); **Profil**. Grup tanpa `path`, izin di item anak, grup tersembunyi jika semua anaknya tidak dapat diakses, dan otomatis terbuka jika route aktif ada di dalamnya. Menu internal `berita` berpath `/kelola/berita` (terpisah dari daftar publik `/berita`).

### 4.2 Modul produk

| Modul | MVP? | Catatan |
|-------|------|---------|
| Auth (daftar, masuk, keluar, sesi) | Ya | JWT HttpOnly cookie + `sessions`; argon2id |
| RBAC per asrama (role, menu, akses) | Ya | Menu hide/show; grant/revoke; cek di server |
| Manajemen asrama | Ya | Jenis, alamat, aturan keanggotaan, iuran, periode tagihan, syarat pendaftaran, `pendaftaran_dibuka` |
| Pendaftaran warga | Ya | Pilih asrama tujuan (hanya yang membuka pendaftaran); validasi otomatis (gender, asal daerah, status pelajar/mahasiswa, dokumen) + approve/reject |
| Data warga & keanggotaan | Ya | Profil, status aktif/nonaktif, per asrama, penempatan kamar |
| Kamar & penempatan | Ya | Kapasitas, check-in/out, **pindah kamar dengan alasan wajib + riwayat mutasi** |
| Inventaris & fasilitas | Ya | Per kamar / fasilitas umum asrama; jumlah, kondisi, catatan |
| Keuangan | Ya | Tagihan otomatis per periode, upload bukti, verifikasi |
| Absensi kegiatan | Ya | Kegiatan seperti yasinan/pengajian; Hadir/Izin/Sakit/Alpa; warga lihat miliknya (read-only); opsi **tampil di publik** (`tampil_di_publik`, `lokasi`, `cover_path`) untuk agenda landing |
| Buku tamu | Ya | Nama, no HP, asal, tujuan, warga yang dituju, jam masuk/keluar |
| Pengumuman | Ya | Per asrama; internal (draft/terbit untuk warga) |
| Berita publik | Ya | Konten berita per asrama (judul, slug, ringkasan, isi, kategori, cover) dengan publish/unpublish; pengelola & Super Admin; publik baca berita terbit di `/berita` dan detail `/berita/:slug` |
| Pengaduan & kerusakan | Ya | Dicatat & dikelola pengelola saja; status, tanggapan, foto opsional |
| Pelanggaran & tata tertib | Ya | Pengelola mencatat (jenis, tanggal, deskripsi, sanksi); warga lihat miliknya |
| Struktur organisasi | Ya | Data pengurus per asrama (jabatan, nama, periode, urutan, kontak opsional); bukan RBAC |
| Peminjaman area | Ya | Master area (lapangan/aula/ruang) + jadwal peminjaman dicatat pengelola; warga lihat jadwal (read-only); peringatan bentrok |
| Laporan & ekspor | Ya | Excel/CSV + PDF; mengikuti asrama & izin; Super Admin dapat memilih asrama atau semua asrama |
| Import/export Excel warga & inventaris | Ya | Hanya dengan `can_import`/`can_export` pada menu terkait |
| Audit | Ya | Menu read-only; Super Admin semua asrama, role ber-`can_view` hanya asramanya; aksi sensitif tercatat |
| Manajemen pengguna | Ya | Khusus Super Admin: akun, reset password sementara, nonaktifkan/aktifkan, cabut sesi |
| Dashboard | Ya | Ringkasan sesuai asrama & izin; Super Admin dapat mode semua asrama |
| Landing publik | Ya | Halaman `/` tanpa login (header, hero ilustrasi voxel, ribbon/marquee kategori, berita terbaru, kegiatan mendatang, CTA daftar/masuk) + daftar `/berita`, detail `/berita/:slug`, agenda `/kegiatan`; hanya konten terbit dan tanpa PII |
| Absensi harian, perizinan pulang/keluar, notifikasi WA/email, payment gateway, mobile app | Nanti | Di luar MVP |

### 4.3 Integrasi eksternal

- Tidak ada layanan eksternal wajib di MVP.
- Batasan integrasi: tanpa payment gateway, email/WA otomatis, atau storage pihak ketiga; file disimpan di volume lokal server dan diakses lewat API berizin.

---

## 5. Aturan bisnis keras (terkunci)

| Aturan | Nilai |
|--------|-------|
| Isolasi asrama | Semua data domain memiliki `asrama_id`; pengguna hanya mengakses data asrama aktif tempat ia punya role; Super Admin global boleh melihat & mengelola semua asrama (mode "Semua Asrama" hanya untuk tampilan agregat/daftar; aksi tulis memilih asrama tujuan) |
| Role per asrama | Role antar-asrama independen; nama/slug unik per asrama. Satu user maksimal satu role per asrama; user boleh beda role di asrama berbeda. Menu & izin mengikuti asrama aktif saja (bukan gabungan); pindah asrama butuh keanggotaan |
| Role Super Admin | Global, terkunci (`is_locked`): tidak bisa diubah/dihapus; minimal 1 user Super Admin aktif harus ada; akses penuh semua menu & semua asrama tanpa role per asrama (`user_roles.asrama_id = NULL`) |
| Calon warga | Tanpa role asrama; hanya menu Dashboard (status), Pendaftaran (miliknya), Profil; setelah approve mendapat role `warga` di asrama tujuan |
| Menu | Tetap di DB, tidak bisa dihapus; bisa di-hide (`is_active=false`); menu nonaktif tidak tampil dan aksesnya ditolak; grup sidebar (`parent_id`) tanpa `path`/izin, tersembunyi jika semua anaknya tidak dapat diakses |
| Izin menu | `can_view`, `can_manage`, `can_import`, `can_export`; dicek di server setiap request; hanya di menu daun; `pengaturan.pengguna` khusus Super Admin (tidak dapat diberikan ke role asrama) |
| Import/Export | Import/export Excel warga & inventaris hanya jika role punya izin terkait; import all-or-nothing dengan daftar error per baris |
| Pendaftaran | Satu pendaftaran = satu asrama; maksimal satu `pending` per user; asrama tujuan harus aktif & `pendaftaran_dibuka=true`; asrama tujuan boleh diubah selama `pending` (validasi ulang); setelah `approved`/`rejected` terkunci; `rejected` boleh daftar ulang; approve menetapkan role `warga` di asrama tujuan |
| Validasi syarat | Jenis kelamin harus cocok dengan jenis asrama; asal daerah, status pelajar/mahasiswa (`pelajar`/`mahasiswa`), dan dokumen wajib sesuai konfigurasi asrama yang dipilih |
| Dokumen | Jenis: KTP, KK, kartu pelajar/mahasiswa; format jpg/png/pdf; maks 5 MB per file; hanya diakses pemilik atau role berizin |
| Kamar | Jumlah penghuni aktif ≤ kapasitas kamar; satu warga satu kamar aktif per asrama; kamar tidak di-hard-delete bila punya riwayat |
| Pindah kamar | Hanya pengelola berizin; kamar tujuan satu asrama & kapasitas cukup; **alasan wajib**; transaksi atomik melepas kamar lama, mengisi kamar baru, mencatat `mutasi_kamars` + audit |
| Tagihan | Dibuat otomatis oleh scheduler per periode asrama; unik per (penghuni, periode); nominal disalin dari iuran asrama saat dibuat |
| Pembayaran | Hanya satu pembayaran `pending` per tagihan; verifikasi oleh role berizin; data terverifikasi tidak di-hard-delete |
| Status tagihan | `unpaid` → `pending_verification` → `paid`; penolakan pembayaran mengembalikan tagihan ke `unpaid` |
| Uang | Integer rupiah (tanpa desimal); format UI `Rp1.250.000` |
| Waktu | Simpan UTC di DB; tampilkan Asia/Jakarta |
| Absensi kegiatan | Unik per (kegiatan, warga); status `hadir`, `izin`, `sakit`, `alpa`; warga hanya melihat kegiatan & kehadiran sendiri (read-only) |
| Tamu | `waktu_keluar` tidak boleh lebih awal dari `waktu_masuk`; warga yang dituju harus satu asrama |
| Pengaduan & kerusakan | Hanya pengelola yang mencatat/mengelola (warga tidak punya akses); status `baru` → `diproses` → `selesai`/`ditolak`; foto opsional privat |
| Pelanggaran | Pengelola mencatat (warga satu asrama, jenis, tanggal, deskripsi, sanksi opsional); warga hanya dapat melihat miliknya; warga tidak bisa mengubah |
| Struktur organisasi | Data pengurus per asrama (jabatan, nama, periode, urutan, kontak opsional); tidak terhubung RBAC; pengelola kelola, warga lihat |
| Peminjaman area | Pengelola mengelola master area & mencatat peminjaman (area, tanggal, jam, peminjam, keperluan, status `dijadwalkan`/`selesai`/`dibatalkan`); warga hanya melihat jadwal; `jam_selesai > jam_mulai`; jadwal bentrok pada area+tanggal yang sama menghasilkan **peringatan** (bukan blokir) dan tetap bisa disimpan setelah konfirmasi |
| Berita | Per asrama; `slug` unik; pengelola dengan `can_manage` menu `berita` (Super Admin semua asrama); publik hanya melihat `is_published=true` dan `published_at <= sekarang`; tanpa PII/created_by di respons publik; cover hanya lewat endpoint publik konten terbit; menu internal `/kelola/berita` |
| Kegiatan publik | Memakai tabel `kegiatans` existing; `tampil_di_publik` default false (diatur pengelola); publik hanya melihat kegiatan `tampil_di_publik=true` dengan `tanggal >= hari ini` (Asia/Jakarta), tanpa data absensi/created_by; default tidak tampil di publik |
| Konten publik | Endpoint `/api/v1/public/*` hanya GET, tanpa login/CSRF, rate limit; landing `/`, `/berita`, `/berita/:slug`, `/kegiatan` menampilkan konten terbit dari semua asrama dengan label asrama; tidak pernah membocorkan draft/data privat |
| Audit | Read-only, append-only, tanpa edit/hapus; Super Admin melihat semua asrama, role ber-`can_view` hanya asramanya; detail tanpa PII/secret; aksi sensitif dicatat (auth, approval, CRUD data, pindah kamar, keuangan, publikasi berita/kegiatan, import/export, unduh laporan, RBAC/asrama/menu/pengguna); aksi baca biasa tidak dicatat; retensi [TBD] |
| Manajemen pengguna | Khusus Super Admin; buat akun, reset password ke password sementara yang ditampilkan sekali (revoke semua sesi), nonaktifkan/aktifkan (tidak hard-delete), cabut sesi; tidak dapat menonaktifkan Super Admin aktif terakhir |
| Hapus data | Master data pakai `is_active`/arsip; dokumen final (pembayaran terverifikasi, absensi, tamu, audit) tidak di-hard-delete |

---

## 6. Stack (terkunci)

| Layer | Teknologi |
|-------|-----------|
| Antarmuka pengguna | React + Vite + TypeScript, Tailwind CSS, shadcn/ui, TanStack Query, React Hook Form + Zod, React Router, TanStack Table, fetch wrapper di `lib/api-client.ts`, Three.js (hero landing 3D, lazy-loaded; disetujui user 2026-12-29) |
| Logika / API | Go + Gin + GORM v2, validasi `go-playground/validator` v10, migrasi GORM AutoMigrate |
| Database | PostgreSQL; semua akses data lewat GORM, tanpa raw SQL |
| Penyimpanan file | Volume lokal Docker (`/data/uploads`), diakses lewat API berizin |
| Infrastruktur pendukung (cache/queue/worker) | Scheduler in-process Go (`robfig/cron`) untuk tagihan; tanpa queue/Redis |
| Auth / sesi | JWT (`golang-jwt/jwt` v5) ditandatangani di cookie HttpOnly + tabel `sessions` untuk logout/revoke; argon2id; CSRF protection |
| Tema & font | Editorial/Swiss + neo-brutalist + retro arcade/pixel; palet krem/biru elektrik/kuning/ink; **Silkscreen** (display) + **Plus Jakarta Sans** (body) dimuat lokal via `@fontsource`; light-only; marquee/ribbon hanya landing publik |
| Hosting / deployment | VPS + Docker Compose + reverse proxy HTTPS (Caddy/Nginx) |
| Testing (unit / integration / E2E) | Go test (unit + integration), Vitest (frontend), Playwright (E2E) |
| Lint / format / CI | golangci-lint, ESLint + Prettier, GitHub Actions |
| Excel / PDF | Go: excelize (xlsx) dan library PDF Go (dipilih & diverifikasi saat task-03i-be) |

**Sengaja tidak dipakai di MVP:** Redis/queue, payment gateway, layanan email/WA, Supabase/Firebase, Next.js/SSR, mobile native, Kubernetes, Axios, raw SQL/query builder di luar GORM (`sqlx`/`sqlc`), ORM selain GORM.

> Isi dari keputusan user saat [kickoff](./kickoff.md) & pembahasan lanjutan — jangan mengasumsikan stack. Agent boleh memberi rekomendasi ([rekomendasi-tools.md](./rekomendasi-tools.md)) tetapi tidak memilih tanpa persetujuan. Versi paket diverifikasi ke dokumentasi resmi saat task terkait.

---

## 7. Repo & path kode

| Repo / path | Isi |
|-------------|-----|
| `backend/` | API Go (Gin + GORM + AutoMigrate), scheduler, test |
| `frontend/` | SPA React (Vite + TypeScript), komponen shadcn/ui, TanStack Query/Table, React Router, test |
| `docs/` | Dokumentasi project |
| `docker-compose.yml`, `backend/.env.example`, `frontend/.env.example` | Orkestrasi lokal & deploy, contoh env per komponen |

---

## 8. Model bisnis (arah)

[N/A] — aplikasi internal/non-komersial untuk Asrama Kepulauan Riau; belum ada model langganan/pembayaran.

---

## 9. Roadmap

### MVP

- Auth: daftar, masuk, keluar, sesi JWT HttpOnly + `sessions`; akses terbatas calon warga.
- RBAC per asrama independen: role, menu bergrup (hide/show), akses grant/revoke, Super Admin global terkunci (lihat & kelola semua asrama).
- Manajemen asrama (seed Asrama Putra & Putri) + konfigurasi per asrama termasuk `pendaftaran_dibuka`.
- Pendaftaran warga dengan pilihan asrama tujuan, validasi otomatis + approve/reject + upload dokumen.
- Manajemen pengguna (khusus Super Admin).
- Data warga, kamar/penempatan, dan pindah kamar dengan alasan + riwayat.
- Inventaris & fasilitas per kamar/fasilitas umum.
- Tagihan otomatis terjadwal + upload bukti + verifikasi pembayaran.
- Absensi kegiatan (Hadir/Izin/Sakit/Alpa) + tampilan read-only warga.
- Buku tamu.
- Pengumuman & dashboard (Super Admin mode semua asrama).
- Berita publik per asrama + landing publik `/` dengan hero, ribbon/marquee kategori, berita terbaru, agenda kegiatan mendatang, daftar berita, detail berita, dan daftar kegiatan.
- Pengaduan & kerusakan (pengelola).
- Pelanggaran & tata tertib (warga lihat miliknya).
- Struktur organisasi per asrama.
- Peminjaman area (master area, jadwal, peringatan bentrok; warga read-only).
- Laporan Excel/CSV + PDF.
- Import/export Excel warga & inventaris berbasis izin.
- Audit read-only untuk aksi sensitif.
- Deploy VPS Docker dengan backup.

### V1

- Notifikasi email/WhatsApp.
- Payment gateway (Midtrans/Xendit).
- Perizinan pulang/keluar, absensi harian.
- Template impor tambahan & riwayat import.

### V2

- Aplikasi mobile.
- Analitik & dashboard lanjutan.
- Multi-bahasa dan akuntansi lanjutan.

---

## 10. Prinsip produk

1. Data per asrama adalah batas keamanan utama; semua query domain difilter `asrama_id`.
2. Satu sumber kebenaran data per asrama.
3. Hak akses seminimal mungkin (least privilege); izin dicek di server.
4. Fleksibel lewat data (role, menu, pengaturan asrama), bukan hardcode.
5. Bangun modul bertahap; jangan gabung semua fitur di hari-1.
6. Setiap aksi penting tercatat (pelaku & waktu) untuk akuntabilitas lewat Audit.
7. Role asrama independen dan selalu dievaluasi dalam konteks asrama aktif; Super Admin global untuk semua asrama.

---

## 11. Dokumentasi kerja terkait

| Dokumen | Isi |
|---------|-----|
| [kickoff.md](./kickoff.md) | Tanya jawab awal produk & tools |
| [prd.md](./prd.md) | Kebutuhan produk |
| [architecture.md](./architecture.md) | Arsitektur & batas layer |
| [engineering-prinsip.md](./engineering-prinsip.md) | Aturan keras implementasi |
| [patterns/be/_contoh-modul-domain.md](./patterns/be/_contoh-modul-domain.md) | Pola wajib backend per domain |
| [patterns/fe/_contoh-fitur.md](./patterns/fe/_contoh-fitur.md) | Pola wajib frontend per fitur |
| [data-model.md](./data-model.md) | Entity DB |
| [env.md](./env.md) | Env vars |
| [operasional.md](./operasional.md) | Deploy, rollback, backup |
| [ui-style.md](./ui-style.md) | Acuan tampilan |
| [ui-effects.md](./ui-effects.md) | Kamus istilah efek animasi & contoh prompt |
| [testing.md](./testing.md) | Strategi testing |
| [keamanan-checklist.md](./keamanan-checklist.md) | Checklist keamanan web |
| [qa-checklist.md](./qa-checklist.md) | QA manual gabungan |
| [tasks/README.md](./tasks/README.md) | Task board |
| [audits/README.md](./audits/README.md) | Audit board |

---

## 12. Langkah berikutnya

Ikuti urutan pengisian di [README.md](./README.md). Coding dimulai setelah Status `Final` (lihat `AGENTS.md` §4).
