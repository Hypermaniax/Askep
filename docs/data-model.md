# Data Model (MVP)

> **Peran dokumen:** Skema entity & relasi data MVP.  
> **Diisi oleh:** agent dari blueprint & PRD.  
> **Kapan dipakai:** setelah blueprint §4–§5 dikunci, sebelum task modul.  
> **Sumber kebenaran untuk:** nama entity, kolom, relasi, aturan data.  
> **Jangan:** dikarang tanpa acuan blueprint; tipe kolom ikut database di blueprint.

Entity inti MVP Askep. Database: PostgreSQL. Semua ID `uuid`, semua waktu `timestamptz` (UTC), uang integer rupiah (`bigint`). Skema & akses data memakai model GORM v2 dan AutoMigrate (tanpa raw SQL); tag model GORM mengikuti kolom/relasi/constraint di dokumen ini.

**Acuan:** [blueprint.md](./blueprint.md) · [prd.md](./prd.md)

---

## Glosarium

| Istilah | Arti | Nama di kode |
|---------|------|--------------|
| Asrama | Unit pengelolaan data; bisa bertambah | `asrama` / `asramas` |
| Pengguna | Akun login (semua peran) | `user` / `users` |
| Peran | Kumpulan izin menu; milik satu asrama, atau global untuk Super Admin | `role` / `roles` |
| Menu | Item navigasi/aksi di aplikasi; tetap, tidak bisa dihapus | `menu` / `menus` |
| Izin menu | `can_view`, `can_manage`, `can_import`, `can_export` | `role_menu` / `role_menus` |
| Keanggotaan | Relasi user–role–asrama | `user_role` / `user_roles` |
| Pendaftaran | Formulir calon warga ke satu asrama | `pendaftaran` / `pendaftarans` |
| Penghuni | Warga aktif yang terdaftar di asrama (dengan/tanpa kamar) | `penghuni` / `penghuni` |
| Kamar | Kamar pada asrama dengan kapasitas | `kamar` / `kamars` |
| Tagihan | Kewajiban iuran per periode | `tagihan` / `tagihans` |
| Pembayaran | Bukti bayar yang diverifikasi | `pembayaran` / `pembayarans` |
| Inventaris | Barang/fasilitas milik kamar atau asrama | `inventaris` / `inventaris` |
| Kegiatan | Acara asrama (mis. yasinan); dapat ditampilkan ke publik | `kegiatan` / `kegiatans` |
| Berita | Konten berita publik per asrama (slug, ringkasan, isi, cover) untuk landing | `berita` / `beritas` |
| Tamu | Pengunjung asrama | `tamu` / `tamus` |
| Audit log | Jejak aksi sensitif (menu Audit) | `audit_log` / `audit_logs` |
| Mutasi kamar | Riwayat pindah kamar penghuni + alasan | `mutasi_kamar` / `mutasi_kamars` |
| Pengaduan | Catatan pengaduan/kerusakan (dikelola pengelola) | `pengaduan` / `pengaduans` |
| Pelanggaran | Catatan pelanggaran warga | `pelanggaran` / `pelanggarans` |
| Struktur organisasi | Data pengurus/jabatan per asrama (bukan RBAC) | `struktur_organisasi` / `struktur_organisasis` |
| Area | Area/fasilitas yang dapat dipinjam (lapangan, aula, ruang) | `area` / `areas` |
| Peminjaman area | Jadwal pemakaian area | `peminjaman_area` / `peminjaman_areas` |

Nilai enum yang dikunci:
- `asramas.jenis`: `putra`, `putri`
- `users.jenis_kelamin`: `L`, `P`; `users.status_pelajar`: `pelajar`, `mahasiswa`, `lainnya`
- `pendaftarans.status`: `pending`, `approved`, `rejected`
- `penghuni.status`: `active`, `moved_out`
- `tagihans.status`: `unpaid`, `pending_verification`, `paid`
- `pembayarans.status`: `pending`, `verified`, `rejected`
- `inventaris.kondisi`: `baik`, `rusak_ringan`, `rusak_berat`
- `absensi_kegiatans.status`: `hadir`, `izin`, `sakit`, `alpa`
- `pengaduans.status`: `baru`, `diproses`, `selesai`, `ditolak`
- `peminjaman_areas.status`: `dijadwalkan`, `selesai`, `dibatalkan`

---

## ER ringkas

```
asramas 1──* kamars
asramas 1──* roles (asrama_id NULL = role global Super Admin)
asramas 1──* pendaftarans
asramas 1──* penghuni
asramas 1──* tagihans
asramas 1──* inventaris
asramas 1──* kegiatans
asramas 1──* tamus
asramas 1──* pengumumans
asramas 1──* beritas
asramas 1──* pengaduans
asramas 1──* pelanggarans
asramas 1──* struktur_organisasis
asramas 1──* areas
asramas 1──* peminjaman_areas
asramas 1──* mutasi_kamars

users 1──* sessions
users 1──* user_roles *──1 roles
users 1──* pendaftarans
users 1──* penghuni
users 1──* pembayarans (verified_by)
users 1──* absensi_kegiatans
users 1──* beritas (created_by)
users 1──* pelanggarans
users 1──* peminjaman_areas (warga_id)
users 1──* audit_logs

roles 1──* role_menus *──1 menus
menus 1──* menus (parent_id)

pendaftarans 1──* dokumen_pendaftarans
kamars 1──* penghuni
kamars 1──* mutasi_kamars (kamar_asal_id / kamar_tujuan_id)
penghuni 1──* mutasi_kamars
penghuni 1──* tagihans
tagihans 1──* pembayarans
kegiatans 1──* absensi_kegiatans
areas 1──* peminjaman_areas
```

---

## Tabel

### `asramas`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| nama | varchar(120) | |
| jenis | varchar(10) | `putra` / `putri` |
| alamat | text | |
| aturan_keanggotaan | text | teks aturan/ketentuan asrama |
| iuran_nominal | bigint | rupiah, nominal tagihan per periode |
| periode_tagihan | varchar(20) | `bulanan`, `triwulanan`, `semesteran`, `tahunan` |
| tanggal_jatuh_tempo | smallint | hari ke- (1–28) per bulan |
| syarat_asal_daerah | varchar(100) nullable | nilai yang wajib cocok dengan `users.asal_daerah`; NULL = tidak dicek |
| wajib_status_pelajar | bool | default true; wajib `pelajar`/`mahasiswa` |
| dokumen_wajib | jsonb | daftar jenis dokumen wajib, mis. `["ktp","kk","kartu_pelajar"]` |
| pendaftaran_dibuka | bool | default true; false = asrama tidak muncul di pilihan pendaftaran |
| is_active | bool | default true |
| created_at, updated_at | timestamptz | |

### `users`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| nama | varchar(120) | |
| email | varchar(160) | unique |
| password_hash | varchar | argon2id |
| no_hp | varchar(30) | |
| jenis_kelamin | varchar(1) | `L` / `P` |
| asal_daerah | varchar(100) | dicek terhadap syarat asrama |
| status_pelajar | varchar(20) | `pelajar` / `mahasiswa` / `lainnya` |
| is_active | bool | default true |
| created_at, updated_at | timestamptz | |

### `sessions`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | menjadi `sid` di klaim JWT |
| user_id | FK users | |
| expires_at | timestamptz | |
| revoked_at | timestamptz nullable | diisi saat logout / revoke |
| created_at | timestamptz | |

### `roles`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas nullable | NULL = role global (hanya Super Admin) |
| nama | varchar(80) | unik per asrama |
| slug | varchar(80) | unik per asrama |
| deskripsi | text | |
| is_locked | bool | true untuk Super Admin; tidak bisa diubah/dihapus |
| created_at, updated_at | timestamptz | |

Catatan: role antar-asrama independen (tidak ada template/pewarisan); perubahan `role_menus` di satu asrama tidak memengaruhi asrama lain. Role global hanya `super_admin` (`asrama_id` NULL). Constraint: unique `(asrama_id, nama)` dan `(asrama_id, slug)` untuk role asrama; unique partial `(nama)`/`(slug)` `WHERE asrama_id IS NULL` untuk role global.

### `menus`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| parent_id | FK menus nullable | untuk submenu/grup |
| kode | varchar(80) | unique; dipakai di kode untuk cek izin |
| label | varchar(120) | teks UI |
| path | varchar(200) nullable | route frontend; NULL untuk grup |
| ikon | varchar(60) nullable | nama ikon UI |
| urutan | int | urutan tampil |
| is_active | bool | default true; false = disembunyikan & akses ditolak |
| created_at, updated_at | timestamptz | |

Menu tidak bisa dihapus (tidak ada endpoint DELETE; seed fixed). Seed awal berisi **grup** (tanpa `path`, tanpa izin) dan **menu daun**:

- `dashboard` (root)
- `grup.data_asrama` → `pendaftaran`, `data_warga`, `kamar`, `inventaris`, `buku_tamu`, `struktur_organisasi`
- `grup.keuangan` → `keuangan.tagihan`, `keuangan.pembayaran`
- `grup.layanan_kegiatan` → `pengumuman`, `berita`, `absensi_kegiatan`, `pengaduan`, `pelanggaran`, `peminjaman_area`
- `grup.laporan_audit` → `laporan`, `audit`
- `grup.pengaturan` → `pengaturan.asrama`, `pengaturan.role`, `pengaturan.menu`, `pengaturan.pengguna`
- `profil` (root)

Aturan grup: izin hanya disimpan di menu daun; grup tersembunyi jika semua anaknya tidak dapat diakses; grup otomatis terbuka jika route aktif ada di dalamnya; `pengaturan.pengguna` khusus Super Admin dan tidak dapat diberikan ke role asrama. Total **22 menu daun + 5 grup**. Menu `berita` berlabel "Berita" berpath `/kelola/berita` (terpisah dari halaman publik `/berita`); default pengelola `can_view` + `can_manage`, default warga tidak diberi menu internal ini (publik membaca lewat landing).

### `role_menus`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| role_id | FK roles | PK bersama menu_id |
| menu_id | FK menus | PK bersama role_id |
| can_view | bool | default false |
| can_manage | bool | default false; create/update/delete/aksi kelola |
| can_import | bool | default false; import Excel |
| can_export | bool | default false; export Excel/CSV/PDF |

Catatan: baris hanya dibuat untuk menu daun (bukan grup). `pengaturan.pengguna` tidak dapat diberikan lewat matriks role asrama (hanya Super Admin).

### `user_roles`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| user_id | FK users | |
| asrama_id | FK asramas nullable | NULL hanya untuk role global Super Admin |
| role_id | FK roles | asrama role harus cocok dengan `asrama_id` (atau NULL untuk global) |
| created_at | timestamptz | |

Catatan: unique partial `(user_id, asrama_id) WHERE asrama_id IS NOT NULL`; unique partial `(user_id) WHERE asrama_id IS NULL` (penugasan global `super_admin`). Super Admin tidak memiliki role per asrama; akses global berlaku lintas asrama.

### `pendaftarans`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| user_id | FK users | |
| alamat | text | |
| catatan | text | |
| status | varchar(20) | `pending` / `approved` / `rejected` |
| alasan_penolakan | text nullable | |
| reviewed_by | FK users nullable | |
| reviewed_at | timestamptz nullable | |
| created_at, updated_at | timestamptz | |

Catatan: unique partial `(user_id) WHERE status = 'pending'` (maksimal satu pendaftaran menunggu per user); unique partial `(asrama_id, user_id) WHERE status IN ('pending','approved')`. Satu pendaftaran = satu asrama. Asrama tujuan hanya boleh diubah saat status `pending` (validasi ulang); setelah `approved`/`rejected` terkunci. Saat approve: set `status`, `reviewed_by`, `reviewed_at`, buat `penghuni` aktif, dan tetapkan role `warga` di asrama tujuan dalam satu transaksi. Reject wajib `alasan_penolakan`; setelah `rejected` user boleh membuat pendaftaran baru. Validasi syarat dilakukan saat submit; jika gagal, tidak ada record dibuat.

### `dokumen_pendaftarans`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| pendaftaran_id | FK pendaftarans | |
| jenis | varchar(30) | `ktp` / `kk` / `kartu_pelajar` |
| file_path | varchar(300) | path di volume upload (privat) |
| nama_asli | varchar(200) | |
| mime | varchar(100) | hasil validasi MIME asli |
| ukuran_bytes | bigint | maks 5 MB |
| uploaded_at | timestamptz | |

Unique `(pendaftaran_id, jenis)`.

### `kamars`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| kode | varchar(40) | unik per asrama |
| kapasitas | int | > 0 |
| keterangan | text | |
| is_active | bool | default true |
| created_at, updated_at | timestamptz | |

### `penghuni`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| user_id | FK users | |
| kamar_id | FK kamars nullable | |
| status | varchar(20) | `active` / `moved_out` |
| check_in_at | timestamptz | |
| check_out_at | timestamptz nullable | |
| created_by | FK users | |
| created_at, updated_at | timestamptz | |

Catatan: unique partial `(asrama_id, user_id) WHERE status = 'active'`; kapasitas kamar dicek dalam transaksi (lock baris kamar).

### `mutasi_kamars`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| penghuni_id | FK penghuni | penghuni yang dipindahkan |
| kamar_asal_id | FK kamars | harus satu asrama |
| kamar_tujuan_id | FK kamars | harus satu asrama; ≠ kamar_asal |
| alasan | text | wajib diisi |
| dipindahkan_oleh | FK users | pengelola yang memproses |
| created_at | timestamptz | waktu pindah |

Catatan: dibuat dalam transaksi yang sama dengan update `penghuni.kamar_id`; kapasitas kamar tujuan dicek dengan lock baris kamar. Riwayat tidak diubah/dihapus (append-only).

### `tagihans`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| penghuni_id | FK penghuni | |
| periode | varchar(20) | mis. `2026-12` (bulanan) / `2026-S1` |
| nominal | bigint | snapshot dari `asramas.iuran_nominal` |
| jatuh_tempo | date | |
| status | varchar(30) | `unpaid` / `pending_verification` / `paid` |
| created_at, updated_at | timestamptz | |

Unique `(penghuni_id, periode)` untuk idempotensi scheduler.

### `pembayarans`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| tagihan_id | FK tagihans | |
| nominal | bigint | |
| file_path | varchar(300) | bukti bayar (privat) |
| nama_asli | varchar(200) | |
| mime | varchar(100) | jpg/png/pdf |
| ukuran_bytes | bigint | maks 5 MB |
| catatan | text | |
| status | varchar(20) | `pending` / `verified` / `rejected` |
| catatan_verifikasi | text nullable | |
| verified_by | FK users nullable | |
| verified_at | timestamptz nullable | |
| created_at, updated_at | timestamptz | |

Catatan: unique partial `(tagihan_id) WHERE status = 'pending'`.

### `inventaris`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| kamar_id | FK kamars nullable | NULL = fasilitas umum asrama |
| nama | varchar(120) | mis. kasur, lemari, AC |
| kategori | varchar(80) | |
| jumlah | int | > 0 |
| kondisi | varchar(20) | `baik` / `rusak_ringan` / `rusak_berat` |
| catatan | text | |
| created_at, updated_at | timestamptz | |

### `kegiatans`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| nama | varchar(120) | mis. Yasinan |
| deskripsi | text | |
| tanggal | date | |
| waktu_mulai | time | |
| waktu_selesai | time nullable | |
| lokasi | varchar(160) nullable | lokasi kegiatan; boleh tampil publik |
| cover_path | varchar(300) nullable | cover opsional; file privat, disajikan lewat endpoint publik hanya jika `tampil_di_publik=true` |
| tampil_di_publik | bool | default false; true = kegiatan tampil di landing publik & `/kegiatan` |
| created_by | FK users | |
| created_at, updated_at | timestamptz | |

Catatan: publik hanya melihat kegiatan `tampil_di_publik=true` dengan `tanggal >= hari ini` (Asia/Jakarta); respons publik tidak memuat data absensi maupun `created_by`.

### `absensi_kegiatans`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| kegiatan_id | FK kegiatans | |
| user_id | FK users | warga yang tercatat |
| status | varchar(10) | `hadir` / `izin` / `sakit` / `alpa` |
| dicatat_oleh | FK users | |
| dicatat_at | timestamptz | |
| updated_at | timestamptz | |

Unique `(kegiatan_id, user_id)`.

### `tamus`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| nama | varchar(120) | |
| no_hp | varchar(30) | |
| asal | varchar(120) | |
| tujuan | text | |
| warga_id | FK users nullable | warga yang dituju |
| waktu_masuk | timestamptz | |
| waktu_keluar | timestamptz nullable | >= waktu_masuk |
| catatan | text | |
| dicatat_oleh | FK users | |
| created_at, updated_at | timestamptz | |

### `pengumumans`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| judul | varchar(160) | |
| isi | text | |
| is_published | bool | default false |
| published_at | timestamptz nullable | |
| created_by | FK users | |
| created_at, updated_at | timestamptz | |

### `beritas`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | label asrama ditampilkan di publik |
| judul | varchar(180) | |
| slug | varchar(200) | unik global; dipakai di `/berita/{slug}` |
| ringkasan | varchar(300) nullable | ringkasan kartu berita |
| isi | text | teks berita; dirender aman (tanpa HTML mentah) |
| kategori | varchar(60) nullable | mis. kegiatan, pengumuman, prestasi |
| cover_path | varchar(300) nullable | file privat; disajikan lewat endpoint publik hanya jika berita terbit |
| is_published | bool | default false |
| published_at | timestamptz nullable | wajib diisi saat publish; publik hanya `is_published=true` dan `published_at <= now` |
| created_by | FK users | tidak diekspos di publik |
| created_at, updated_at | timestamptz | |

Catatan: berita dikelola pengelola asrama (menu `berita`, `can_manage`) dan Super Admin; publik hanya membaca yang terbit. Index: unique `slug`; `(asrama_id, is_published, published_at)`; `(is_published, published_at)`. Hapus berita dengan konfirmasi + audit; cover ikut dibersihkan dari storage.

### `pengaduans`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| kamar_id | FK kamars nullable | kamar terkait (opsional, satu asrama) |
| judul | varchar(160) | |
| kategori | varchar(60) | mis. kebersihan, listrik, air, fasilitas, lainnya |
| deskripsi | text | |
| foto_path | varchar(300) nullable | foto privat opsional |
| status | varchar(20) | `baru` / `diproses` / `selesai` / `ditolak` |
| tanggapan | text nullable | |
| dilaporkan_oleh | FK users | pengelola (bukan warga) |
| ditangani_oleh | FK users nullable | |
| created_at, updated_at | timestamptz | |

Catatan: hanya pengelola berizin yang dapat mengakses menu/endpoint ini; warga tidak punya akses.

### `pelanggarans`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| user_id | FK users | warga yang tercatat (harus anggota/penghuni asrama) |
| jenis | varchar(120) | jenis pelanggaran |
| tanggal | date | |
| deskripsi | text | |
| sanksi | text nullable | |
| dicatat_oleh | FK users | pengelola |
| created_at, updated_at | timestamptz | |

Catatan: warga hanya dapat membaca baris dengan `user_id = dirinya` di asrama aktif; warga tidak dapat create/update/delete.

### `struktur_organisasis`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| jabatan | varchar(100) | mis. Ketua, Sekretaris, Bendahara |
| nama | varchar(120) | nama pengurus |
| periode | varchar(100) nullable | mis. `2026/2027` |
| kontak | varchar(100) nullable | opsional |
| urutan | int | urutan tampil |
| created_at, updated_at | timestamptz | |

Catatan: data tampilan; tidak terhubung ke `users`/`roles`/`role_menus` dan tidak memberi hak akses.

### `areas`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| nama | varchar(120) | mis. Lapangan, Aula |
| jenis | varchar(40) | mis. lapangan / aula / ruang / lainnya |
| kapasitas | int nullable | |
| catatan | text | |
| is_active | bool | default true |
| created_at, updated_at | timestamptz | |

### `peminjaman_areas`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas | |
| area_id | FK areas | harus satu asrama |
| tanggal | date | |
| jam_mulai | time | |
| jam_selesai | time | harus > `jam_mulai` |
| peminjam_nama | varchar(120) | nama peminjam/pihak yang memakai |
| warga_id | FK users nullable | warga terkait (opsional) |
| keperluan | text | |
| status | varchar(20) | `dijadwalkan` / `selesai` / `dibatalkan` |
| catatan | text | |
| created_by | FK users | pengelola yang mencatat |
| created_at, updated_at | timestamptz | |

Catatan: peminjaman dicatat & dikelola pengelola (tanpa alur approval warga). Warga hanya dapat membaca jadwal (`can_view`) di asramanya. Bentrok = area sama, tanggal sama, rentang `[jam_mulai, jam_selesai)` overlap dengan peminjaman berstatus `dijadwalkan`; sistem mengembalikan **peringatan** berisi daftar bentrok tetapi tetap mengizinkan simpan setelah konfirmasi (tidak ada unique constraint pemblokir).

### `audit_logs`

| Kolom | Tipe | Catatan |
|-------|------|---------|
| id | uuid PK | |
| asrama_id | FK asramas nullable | asrama terpengaruh; NULL untuk aksi global |
| user_id | FK users | pelaku |
| aksi | varchar(80) | mis. `role.update`, `pembayaran.verify` |
| entitas | varchar(60) | |
| entitas_id | uuid nullable | |
| detail | jsonb | tanpa secret/PII sensitif |
| created_at | timestamptz | |

Catatan: append-only; tidak ada endpoint update/delete. Contoh aksi tercatat: auth (`auth.login`, `auth.logout`, `auth.password_change`), RBAC/asrama/menu (`role.*`, `menu.toggle`, `asrama.*`), pendaftaran (`pendaftaran.approve`, `pendaftaran.reject`), warga/kamar/inventaris (`*.create/update/delete`, `kamar.pindah`), keuangan (`pembayaran.upload/verify/reject`), kegiatan/tamu/pengumuman (`*.create/update/delete`, `pengumuman.publish/unpublish`, `kegiatan.update` termasuk perubahan `tampil_di_publik`), berita (`berita.create/update/delete/publish/unpublish`), pengaduan/pelanggaran/struktur/area/peminjaman area CRUD, import/export (`*.import`, `*.export`, `laporan.export`), pengguna (`pengguna.create/reset_password/nonaktif/aktif/revoke_sessions`). Aksi baca biasa tidak dicatat.

---

## Catatan

- Semua query bisnis filter `asrama_id` dari konteks asrama aktif yang terverifikasi (bukan dari body request mentah). Super Admin global boleh melihat & mengelola semua asrama; mode "Semua Asrama" hanya untuk tampilan agregat/daftar, aksi tulis memilih asrama tujuan.
- User multi-asrama: menu & izin dihitung hanya dari role pada asrama aktif (bukan gabungan); pindah asrama wajib punya keanggotaan di asrama tujuan.
- Total/agregat dihitung server-side; jangan percaya angka dari klien.
- Index untuk kolom yang sering difilter/diurutkan: `(asrama_id, created_at)`, `(asrama_id, status)`, `(user_id, created_at)` pada `audit_logs`, `email`, `(kamar_id)`, `(penghuni_id, periode)`, `(kegiatan_id, user_id)`, `(area_id, tanggal)`, unique `beritas.slug`, `(asrama_id, is_published, published_at)`, `(is_published, published_at)` pada `beritas`, `(tampil_di_publik, tanggal)` pada `kegiatans`.
- Upload bukti/dokumen/foto pengaduan disimpan di volume privat; akses hanya lewat endpoint yang mengecek izin asrama & kepemilikan. Cover berita/kegiatan juga privat; hanya dapat diakses lewat endpoint publik jika berita terbit/kegiatan `tampil_di_publik=true`.
- File export/import tidak disimpan permanen; dibuat on-the-fly. Log error import cukup dikembalikan di respons.
- Jangan simpan secret pihak ketiga di DB plain text.
