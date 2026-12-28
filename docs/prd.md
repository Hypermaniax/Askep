# PRD — Askep (Manajemen Asrama Kepulauan Riau)

> **Peran dokumen:** Kebutuhan produk dari sudut pandang user.  
> **Diisi oleh:** agent dari jawaban user (boleh juga diisi user langsung).  
> **Kapan dipakai:** setelah [kickoff.md](./kickoff.md), sebelum blueprint.  
> **Sumber kebenaran untuk:** masalah, tujuan, fitur, user flow.  
> **Jangan:** dianggap keputusan final — keputusan terkunci ada di [blueprint.md](./blueprint.md).

Dokumen kebutuhan produk. Boleh ditulis bebas dan belum rapi; nanti dipetakan ke [blueprint.md](./blueprint.md). Hasil wawancara awal ada di [kickoff.md](./kickoff.md).

**Status:** Draft  
**Terakhir diperbarui:** 2026-12-28  
**Pemilik produk:** [TBD]

---

## 1. Ringkasan

Askep adalah aplikasi web untuk mengelola Asrama Kepulauan Riau: pendaftaran calon warga, data warga dan kamar (termasuk pindah kamar), inventaris/fasilitas, keuangan (tagihan dan bukti pembayaran), absensi kegiatan, buku tamu, pengumuman, berita publik, pengaduan & kerusakan, pelanggaran, struktur organisasi, peminjaman area, laporan, import/export Excel, audit, serta manajemen pengguna. Data dipisah per asrama (awal Asrama Putra dan Asrama Putri, dapat bertambah) dengan hak akses fleksibel per asrama; Super Admin dapat melihat & mengelola semua data semua asrama. Halaman landing publik menampilkan berita dan agenda kegiatan yang telah terbit. Saat ini informasi asrama tersebar dan pencatatan dilakukan manual, sehingga pengelola dan warga sulit mendapatkan data yang sama.

**Elevator pitch:** Satu tempat terpusat untuk data dan informasi asrama, dengan akses yang bisa diatur sesuai peran di tiap asrama.

---

## 2. Latar belakang & masalah

Warga asrama membutuhkan informasi keuangan, kamar, kegiatan, dan pengumuman yang jelas. Pengelola membutuhkan pencatatan pendaftaran, penghuni, inventaris, iuran, dan tamu yang rapi. Setiap asrama juga dapat memiliki aturan iuran dan keanggotaan yang berbeda.

| Pengguna / segmen | Masalah utama | Dampak jika tidak selesai |
|-------------------|---------------|---------------------------|
| Masyarakat umum / calon warga | Informasi asrama, berita, dan agenda kegiatan tidak terpusat | Sulit mengenal asrama dan mengetahui kegiatan/berita terbaru |
| Calon warga | Syarat dan alur pendaftaran asrama tidak jelas; harus menghubungi pengurus secara manual | Pendaftaran lambat, data tidak lengkap, syarat terlewat |
| Warga asrama | Informasi tagihan, kamar, jadwal kegiatan, dan pengumuman tersebar | Warga tidak tahu kewajiban dan informasi terbaru |
| Pengelola asrama | Data warga, kamar, inventaris, iuran, tamu, dan absensi dicatat manual/terpisah | Rekap sulit, data ganda, laporan lambat |
| Super Admin | Banyak asrama dengan aturan berbeda dan kebutuhan akses yang fleksibel | Sulit membatasi akses dan menambah asrama baru |

---

## 3. Tujuan & metrik sukses

| Tujuan | Metrik | Target awal |
|--------|--------|-------------|
| Pendaftaran warga tercatat dan tervalidasi di aplikasi | Persentase pendaftaran yang masuk lewat aplikasi | [TBD] |
| Pengelola dapat melihat dan memverifikasi pembayaran | Persentase bukti bayar yang diverifikasi lewat aplikasi | [TBD] |
| Data warga, kamar, inventaris, kegiatan, dan tamu terpusat per asrama | Kelengkapan data per asrama | [TBD] |
| Rekap dapat diunduh | Laporan Excel/CSV/PDF tersedia per modul | [TBD] |
| Hak akses fleksibel | Semua menu dan aksi bisa diatur per role per asrama | 100% mutasi dicek di server |

---

## 4. Target pengguna

| Persona / peran | Kebutuhan utama | Catatan |
|-----------------|-----------------|---------|
| Masyarakat umum / calon warga | Melihat landing publik `/`, berita terbit, agenda kegiatan mendatang, dan tautan pendaftaran tanpa login | Hanya konten publik; tidak ada data privat/PII |
| Calon warga | Daftar akun, memilih asrama tujuan yang membuka pendaftaran, mengisi formulir, unggah dokumen, memantau status | Hanya akses Dashboard, Pendaftaran, Profil; belum punya role asrama |
| Warga | Melihat tagihan, mengunggah bukti pembayaran, melihat pengumuman, kegiatan (read-only), pelanggaran miliknya, struktur organisasi, jadwal peminjaman area, info kamar | Hak akses mengikuti role di asrama aktif |
| Pengelola asrama | Menyetujui pendaftaran, mengelola warga, kamar (termasuk pindah kamar), inventaris, tagihan, verifikasi pembayaran, kegiatan, absensi, tamu, pengumuman, berita publik, pengaduan & kerusakan, pelanggaran, struktur organisasi, peminjaman area, laporan | Role dapat dibuat/diubah sesuai akses RBAC; data hanya asramanya; dapat memublikasikan berita & agenda ke landing |
| Super Admin | Mengelola asrama, role, menu, pengguna, dan seluruh akses; melihat & mengelola semua data semua asrama | Role global terkunci; tidak terikat satu asrama; aksi tercatat di Audit |

---

## 5. Lingkup MVP (fitur wajib)

| # | Fitur / kemampuan | Pengguna | Prioritas | Catatan |
|---|-------------------|----------|-----------|---------|
| 1 | Auth: daftar akun, masuk, keluar, sesi | Semua | Wajib | Email + password, JWT di httpOnly cookie + tabel sesi |
| 2 | RBAC per asrama: role, menu, akses | Super Admin / role berizin | Wajib | Menu tetap di DB, bisa di-hide, tidak bisa dihapus; akses (`can_view`, `can_manage`, `can_import`, `can_export`) bisa diberi/dicabut |
| 3 | Manajemen asrama | Super Admin / role berizin | Wajib | Master data asrama: jenis, iuran, periode tagihan, aturan keanggotaan, syarat pendaftaran, buka/tutup pendaftaran (`pendaftaran_dibuka`) |
| 4 | Pendaftaran warga + validasi otomatis + persetujuan | Calon warga, pengelola | Wajib | Pilih asrama tujuan (satu asrama, aktif & buka pendaftaran); boleh ganti saat `pending`; validasi gender sesuai asrama, asal daerah, status pelajar/mahasiswa, dokumen wajib |
| 5 | Data warga & keanggotaan | Pengelola | Wajib | Profil, status aktif/nonaktif, anggota per asrama |
| 6 | Kamar & penempatan + pindah kamar | Pengelola | Wajib | Kapasitas kamar, check-in/out penghuni, pindah kamar dengan alasan wajib + riwayat mutasi |
| 7 | Inventaris & fasilitas | Pengelola | Wajib | Barang per kamar atau fasilitas umum asrama; jumlah, kondisi, catatan |
| 8 | Keuangan: tagihan & verifikasi pembayaran | Pengelola, warga | Wajib | Tagihan dibuat scheduler sesuai periode asrama; warga unggah bukti; pengelola verifikasi |
| 9 | Absensi kegiatan & agenda publik | Pengelola, warga (read-only), publik | Wajib | Kegiatan seperti yasinan/pengajian; status Hadir/Izin/Sakit/Alpa; rekap; warga lihat kegiatan & kehadiran sendiri; opsi `tampil_di_publik` + lokasi/cover untuk agenda di landing |
| 10 | Buku tamu | Pengelola | Wajib | Nama, no HP, asal, tujuan, warga yang dituju, jam masuk/keluar |
| 11 | Pengumuman | Pengelola, warga | Wajib | Pengumuman per asrama |
| 12 | Laporan & ekspor | Role berizin | Wajib | Rekap penghuni, keuangan, inventaris, absensi kegiatan, tamu; Excel/CSV + PDF; Super Admin dapat memilih asrama/semua asrama |
| 13 | Import & export Excel warga dan inventaris | Role berizin | Wajib | Hanya jika punya `can_import` / `can_export` pada menu terkait; validasi per baris |
| 14 | Dashboard ringkas | Semua role sesuai menu | Wajib | Ringkasan sesuai asrama dan izin; calon warga melihat status pendaftaran |
| 15 | Audit | Super Admin / role berizin | Wajib | Read-only, filter tanggal/aktor/aksi/entitas; Super Admin semua asrama, role ber-`can_view` hanya asramanya |
| 16 | Manajemen pengguna | Super Admin | Wajib | Daftar/buat akun, reset password sementara, nonaktifkan/aktifkan, cabut sesi, lihat keanggotaan |
| 17 | Pengaduan & kerusakan | Pengelola | Wajib | Dicatat & dikelola pengelola saja: kategori, kamar opsional, deskripsi, foto opsional, status, tanggapan |
| 18 | Pelanggaran & tata tertib | Pengelola, warga | Wajib | Pengelola mencatat (jenis, tanggal, deskripsi, sanksi); warga hanya melihat miliknya |
| 19 | Struktur organisasi | Pengelola, warga (read-only) | Wajib | Data pengurus per asrama (jabatan, nama, periode, urutan, kontak opsional); bukan hak akses |
| 20 | Peminjaman area | Pengelola, warga (read-only) | Wajib | Master area + jadwal peminjaman dicatat pengelola; warga lihat jadwal; jadwal bentrok memberi peringatan |
| 21 | Berita publik | Pengelola, Super Admin (kelola); publik (baca) | Wajib | Berita per asrama (judul, slug, ringkasan, isi, kategori, cover, publish/unpublish); publik hanya baca yang terbit |
| 22 | Landing publik & agenda | Publik (tanpa login) | Wajib | `/` dengan hero, ribbon/marquee kategori statis, berita terbaru, kegiatan mendatang; `/berita`, `/berita/:slug`, `/kegiatan`; tanpa data privat/PII |

---

## 6. User flow utama

### Flow 1 — Pendaftaran warga

1. Calon warga membuat akun (nama, email, password) lalu masuk; menu yang tersedia hanya Dashboard (status), Pendaftaran, dan Profil.
2. Calon warga memilih **asrama tujuan** dari daftar asrama aktif yang `pendaftaran_dibuka=true` (satu pendaftaran untuk satu asrama), mengisi data diri (jenis kelamin, asal daerah, status pelajar/mahasiswa, no HP) dan mengunggah dokumen wajib.
3. Sistem memvalidasi otomatis syarat asrama terpilih (gender sesuai jenis asrama, asal daerah, status pelajar/mahasiswa, dokumen lengkap).
4. Jika valid, pendaftaran berstatus `pending` (maksimal satu `pending` per user); jika tidak, tampil error per field dan pendaftaran tidak dibuat.
5. Selama `pending`, calon warga boleh mengubah asrama tujuan; validasi diulang sesuai aturan asrama baru. Setelah diputuskan, asrama tujuan terkunci.
6. Pengelola asrama melihat daftar pendaftaran di asramanya dan memilih setujui atau tolak (dengan alasan).
7. Jika disetujui, sistem menambahkan penghuni aktif dan role default Warga di asrama tujuan dalam satu transaksi; jika ditolak, calon warga dapat memperbaiki dan mengajukan pendaftaran baru.

### Flow 2 — Penempatan kamar & pindah kamar

1. Pengelola membuka data warga yang sudah disetujui.
2. Pengelola memilih kamar dengan sisa kapasitas.
3. Sistem mencatat penghuni aktif (check-in); check-out mengubah status penghuni menjadi nonaktif.
4. **Pindah kamar** (dari Data Warga atau Kamar): pengelola memilih kamar tujuan (satu asrama, kapasitas cukup), mengisi **alasan wajib**, lalu konfirmasi. Sistem dalam satu transaksi melepas kamar lama, mengisi kamar baru, mencatat riwayat mutasi (`mutasi_kamars`), dan menulis Audit; riwayat dapat dilihat di detail penghuni.

### Flow 3 — Tagihan & pembayaran

1. Scheduler harian membuat tagihan untuk penghuni aktif sesuai periode dan nominal iuran asrama (idempoten per penghuni + periode).
2. Warga melihat daftar tagihan dan statusnya.
3. Warga mengunggah bukti pembayaran untuk tagihan berstatus belum lunas.
4. Pengelola memverifikasi (setujui/tolak). Jika disetujui, tagihan menjadi lunas; jika ditolak, warga dapat mengunggah ulang.

### Flow 4 — Absensi kegiatan & publikasi agenda

1. Pengelola membuat kegiatan (nama, deskripsi, tanggal, waktu, lokasi opsional, cover opsional) untuk asrama.
2. Pengelola menandai kehadiran warga dengan status Hadir/Izin/Sakit/Alpa.
3. Rekap kehadiran dapat dilihat dan diekspor.
4. Pengelola dapat menyalakan `tampil_di_publik` (default nonaktif) agar kegiatan mendatang tampil di landing publik `/` dan `/kegiatan`; absensi dan data warga tidak pernah ikut tampil.

### Flow 5 — Pengelolaan akses (RBAC)

1. Role dengan `can_manage` pada menu Role & Akses membuka Manajemen Role untuk asrama aktif.
2. Pengguna membuat role baru untuk asrama tersebut, lalu memberi/mencabut akses menu (`can_view`, `can_manage`, `can_import`, `can_export`).
3. Pengguna mengatur role anggota (satu role per anggota per asrama).
4. Menu yang di-hide (`is_active=false`) tidak tampil dan aksesnya ditolak semua role; menu tidak dapat dihapus.
5. Super Admin dapat mengelola semua asrama dan role global; role Super Admin terkunci dan minimal satu user Super Admin aktif harus ada.

### Flow 6 — Import & export Excel

1. Pengguna membuka menu Data Warga atau Inventaris.
2. Tombol Import/Export hanya tampil jika role punya izinnya; server menolak jika tidak berizin.
3. Import: unduh template, unggah file, sistem memvalidasi seluruh baris; jika ada error, tampilkan daftar error per baris dan tidak ada data yang disimpan.
4. Export: sistem mengunduh `.xlsx` sesuai data asrama yang boleh diakses pengguna.

### Flow 7 — Buku tamu

1. Pengelola mencatat kedatangan tamu: nama, no HP, asal, tujuan, warga yang dituju, waktu masuk.
2. Saat pulang, pengelola mengisi waktu keluar.
3. Daftar tamu dapat difilter dan diekspor.

### Flow 8 — Pengaduan & kerusakan (pengelola)

1. Pengelola membuka menu Pengaduan & Kerusakan lalu mencatat temuan: judul, kategori, kamar opsional, deskripsi, foto opsional.
2. Status awal `baru`; pengelola mengubah ke `diproses` lalu `selesai` atau `ditolak`, dengan tanggapan.
3. Warga tidak memiliki akses ke menu/endpoint ini; semua perubahan tercatat di Audit.

### Flow 9 — Pelanggaran

1. Pengelola mencatat pelanggaran warga di asramanya: warga, jenis, tanggal, deskripsi, sanksi opsional.
2. Warga melihat daftar pelanggaran miliknya sendiri (read-only); warga tidak bisa mengubah.
3. Perubahan data oleh pengelola tercatat di Audit.

### Flow 10 — Struktur organisasi

1. Pengelola mengisi daftar pengurus asrama: jabatan, nama, periode, urutan, kontak opsional.
2. Warga melihat halaman Struktur Organisasi asramanya (read-only).
3. Data ini tampilan saja dan tidak memberi atau mengubah hak akses sistem.

### Flow 11 — Peminjaman area

1. Pengelola mengelola master area (nama, jenis, kapasitas, catatan, aktif) di asramanya.
2. Pengelola mencatat peminjaman: area, tanggal, jam mulai/selesai, nama peminjam, warga terkait (opsional), keperluan, status (`dijadwalkan`/`selesai`/`dibatalkan`).
3. Jika jadwal overlap dengan peminjaman `dijadwalkan` lain pada area+tanggal yang sama, sistem menampilkan **peringatan** berisi jadwal bentrok; pengelola tetap bisa menyimpan setelah konfirmasi.
4. Warga hanya dapat melihat jadwal/ketersediaan area asramanya (read-only).

### Flow 12 — Audit & manajemen pengguna

1. Super Admin membuka menu Audit: melihat daftar aksi sensitif semua asrama dengan filter tanggal, aktor, aksi, entitas, asrama; role asrama ber-`can_view` hanya melihat asramanya. Tidak ada edit/hapus.
2. Super Admin membuka Manajemen Pengguna: cari/filter akun, buat akun, reset password (password sementara ditampilkan sekali), nonaktifkan/aktifkan, cabut sesi, dan melihat keanggotaan asrama/role.
3. Semua aksi tersebut tercatat di Audit; menu Manajemen Pengguna tidak dapat diakses role asrama.

### Flow 13 — Landing publik, berita & agenda

1. Pengunjung tanpa login membuka `/`: melihat hero, ribbon/marquee kategori (dapat dijeda), berita terbit terbaru, dan kegiatan mendatang dari semua asrama dengan label asrama.
2. Pengunjung membuka `/berita` atau `/berita/:slug` untuk membaca berita terbit, dan `/kegiatan` untuk melihat agenda mendatang.
3. Pengelola asrama membuat/mengubah berita di menu internal **Berita** (`/kelola/berita`), memilih cover opsional, lalu publish/unpublish. Super Admin dapat mengelola semua asrama.
4. Pengelola menyalakan `tampil_di_publik` pada kegiatan agar tampil di landing; default nonaktif.
5. Publik hanya dapat membaca konten terbit lewat endpoint `/api/v1/public/*` (GET, tanpa login, rate limit); draft, data warga, absensi, dan PII tidak pernah dikirim.
6. Jika pengunjung sudah login, tombol header berubah menjadi "Ke Dashboard" tanpa mengubah akses publik.

---

## 7. Aturan bisnis & batasan

| Aturan | Nilai / keputusan |
|--------|-------------------|
| Isolasi data | Semua data domain punya `asrama_id`; pengguna hanya mengakses data asrama aktif tempat ia punya role; Super Admin global boleh melihat & mengelola semua asrama (mode "Semua Asrama" hanya untuk tampilan agregat/daftar; aksi tulis memilih asrama tujuan) |
| Role per asrama | Role antar-asrama independen (perubahan di satu asrama tidak menyebar); nama/slug unik per asrama; satu user maksimal satu role per asrama; user boleh punya role berbeda di asrama berbeda; menu & izin mengikuti asrama aktif saja (bukan gabungan); pindah asrama butuh keanggotaan |
| Super Admin | Role global terkunci: tidak bisa diubah/dihapus; minimal 1 user Super Admin aktif; akses penuh semua menu & data semua asrama tanpa `user_roles` |
| Calon warga | Tanpa role asrama; hanya akses Dashboard (status pendaftaran), Pendaftaran (miliknya), Profil; setelah disetujui mendapat role `warga` di asrama tujuan |
| Menu | Tidak bisa dihapus; dapat di-hide via `is_active=false`; menu nonaktif tidak tampil dan aksesnya ditolak; grup sidebar (`parent_id`) tanpa `path`/izin, tersembunyi jika semua anaknya tidak dapat diakses |
| Izin menu | `can_view`, `can_manage`, `can_import`, `can_export`; pengecekan di server untuk setiap endpoint/aksi; `pengaturan.pengguna` khusus Super Admin (tidak dapat diberikan ke role asrama) |
| Pendaftaran | Satu pendaftaran = satu asrama; maksimal satu `pending` per user; asrama tujuan harus aktif dan `pendaftaran_dibuka=true`; asrama tujuan boleh diubah selama `pending` (validasi ulang); setelah `approved`/`rejected` terkunci; setelah ditolak boleh daftar ulang; approve menetapkan role `warga` di asrama tujuan |
| Syarat otomatis | Jenis kelamin harus cocok dengan jenis asrama; asal daerah, status pelajar/mahasiswa, dan dokumen wajib sesuai konfigurasi asrama yang dipilih |
| Dokumen | KTP, KK, kartu pelajar/mahasiswa; jpg/png/pdf; maks 5 MB per file; hanya pemilik atau role berizin |
| Kamar | Jumlah penghuni aktif tidak boleh melebihi kapasitas; satu warga satu kamar aktif per asrama |
| Pindah kamar | Kamar tujuan satu asrama & kapasitas cukup; alasan wajib; transaksi atomik melepas kamar lama, mengisi kamar baru, mencatat riwayat `mutasi_kamars` + Audit |
| Tagihan | Dibuat otomatis per periode; unik per (penghuni, periode); nominal disalin dari iuran asrama saat dibuat |
| Pembayaran | Hanya satu pembayaran `pending` per tagihan; verifikasi hanya oleh role berizin; data terverifikasi tidak di-hard-delete |
| Uang | Disimpan sebagai integer rupiah (tanpa desimal), diformat `Rp1.250.000` di UI |
| Waktu | Disimpan UTC di DB; ditampilkan Asia/Jakarta |
| Absensi | Unik per (kegiatan, warga); status `hadir`, `izin`, `sakit`, `alpa`; warga hanya melihat kegiatan & kehadiran sendiri (read-only) |
| Tamu | Waktu keluar tidak boleh lebih awal dari waktu masuk; warga yang dituju harus satu asrama |
| Pengaduan & kerusakan | Hanya pengelola yang mencatat/mengelola (warga tidak punya akses); status `baru`/`diproses`/`selesai`/`ditolak`; foto opsional privat |
| Pelanggaran | Pengelola mencatat; warga hanya melihat miliknya, tidak bisa mengubah |
| Struktur organisasi | Data pengurus per asrama; tidak memberi hak akses; pengelola kelola, warga lihat |
| Peminjaman area | Pengelola mengelola master area & jadwal peminjaman; warga hanya melihat jadwal; `jam_selesai > jam_mulai`; jadwal overlap memberi peringatan (tidak memblokir) dan tetap dapat disimpan setelah konfirmasi; status `dijadwalkan`/`selesai`/`dibatalkan` |
| Berita | Per asrama; `slug` unik; pengelola dengan `can_manage` menu `berita` (Super Admin semua asrama); publik hanya melihat `is_published=true` dan `published_at <= sekarang`; tanpa PII/created_by di respons publik; cover lewat endpoint publik konten terbit; menu internal `/kelola/berita` |
| Kegiatan publik | Memakai `kegiatans` existing; `tampil_di_publik` default false (diatur pengelola); publik hanya melihat kegiatan `tampil_di_publik=true` dengan `tanggal >= hari ini` (Asia/Jakarta), tanpa data absensi/created_by |
| Konten publik | Endpoint `/api/v1/public/*` hanya GET, tanpa login/CSRF, rate limit; landing `/`, `/berita`, `/berita/:slug`, `/kegiatan` menampilkan konten terbit dari semua asrama berlabel asrama; draft/data privat tidak boleh bocor |
| Audit | Read-only append-only tanpa edit/hapus; Super Admin semua asrama, role ber-`can_view` hanya asramanya; detail tanpa PII/secret; aksi sensitif tercatat (termasuk publikasi berita/kegiatan); retensi [TBD] |
| Manajemen pengguna | Khusus Super Admin; password sementara ditampilkan sekali; reset password mencabut semua sesi user; nonaktifkan/aktifkan (bukan hapus); tidak dapat menonaktifkan Super Admin aktif terakhir |
| Import/Export | Import/export warga & inventaris hanya dengan izin menu terkait; import bersifat all-or-nothing dan melaporkan error per baris; export mengikuti filter asrama pengguna |
| Hapus data | Master data memakai `is_active`/arsip; dokumen final (pembayaran terverifikasi, absensi, tamu, audit) tidak di-hard-delete |

---

## 8. Kebutuhan non-fungsional

| Aspek | Kebutuhan |
|-------|-----------|
| Keamanan & akses | Auth server-side; password argon2id; JWT di cookie HttpOnly + session store; CSRF protection; RBAC dicek server; upload divalidasi; file privat hanya lewat endpoint berizin; endpoint publik GET-only + rate limit + tanpa PII |
| Performa | Halaman utama termuat wajar < 2 detik di koneksi normal; list memakai pagination/filter |
| Ketersediaan | [TBD] (target jam operasional & maintenance belum ditentukan) |
| Privasi data | Data pribadi (NIK/dokumen, no HP) hanya untuk role berizin; tidak masuk detail Audit/log aplikasi; backup terenkripsi |
| Aksesibilitas | WCAG 2.2 AA untuk alur utama; komponen shadcn/ui; keyboard & label form; marquee landing dapat dijeda & menghormati reduced motion |
| Halaman publik | `/`, `/berita`, `/berita/:slug`, `/kegiatan` dapat diakses tanpa login; title/description dasar; hanya konten terbit |
| Skala awal | 2 asrama (putra & putri), dapat bertambah; jumlah warga awal [TBD] |

---

## 9. Integrasi & dependensi eksternal

| Layanan / sistem | Fungsi | Wajib di MVP? | Catatan |
|------------------|--------|---------------|---------|
| Tidak ada | — | Tidak | Tidak ada payment gateway, email/WA otomatis, atau layanan pihak ketiga di MVP |

---

## 10. Di luar lingkup MVP

- Payment gateway online (Midtrans/Xendit) dan rekonsiliasi otomatis.
- Notifikasi WhatsApp/email otomatis.
- Aplikasi mobile native.
- Absensi harian dan perizinan pulang/keluar.
- Akuntansi penuh (buku besar, neraca) dan multi-bahasa.
- Pengelolaan banyak properti selain asrama.

---

## 11. Asumsi & risiko

| Asumsi / risiko | Dampak | Mitigasi |
|-----------------|--------|----------|
| Pembayaran dilakukan transfer manual lalu unggah bukti | Verifikasi bergantung pengelola | Antrean verifikasi yang jelas; status tagihan transparan |
| Akun Super Admin tidak sengaja diubah/dicabut | Tidak ada yang bisa mengelola sistem | Role Super Admin dikunci; minimal 1 user Super Admin aktif dicek server |
| Role diberi akses RBAC terlalu luas | Perubahan akses tidak terkendali | RBAC per asrama independen; role selalu dievaluasi pada asrama aktif; audit aksi sensitif |
| Ambigu role karena banyak asrama | Salah asrama/salah izin | Role unik per asrama, menu ikut asrama aktif, pindah asrama butuh keanggotaan, kelola role dalam konteks satu asrama |
| Super Admin terlalu luas | Penyalahgunaan akses | Role global terkunci; semua aksi tercatat di Audit; sesi dapat dicabut |
| Data KTP/KK termasuk PII | Kebocoran data pribadi | Akses berbasis izin, file privat, tidak masuk detail audit, backup aman |
| Upload file berbahaya | Malware/XSS | Validasi MIME asli, ukuran, nama file; akses file lewat server |
| Asrama baru butuh konfigurasi berbeda | Hardcode tidak fleksibel | Asrama & aturan disimpan di DB; default role dibuat otomatis per asrama |
| Jadwal peminjaman area bentrok | Dua kegiatan memakai area sama | Sistem menampilkan peringatan jadwal bentrok saat input; pengelola memutuskan |
| Berita/kegiatan draft atau internal bocor ke publik | Kebocoran informasi internal/PII | Endpoint publik hanya GET + filter terbit/`tampil_di_publik`; respons tanpa created_by/absensi; rate limit; test khusus konten publik |
| Warga tidak bisa keluar tanpa izin? (perizinan di luar MVP) | Kebutuhan perizinan belum tercakup | Dicatat sebagai kandidat V1 |

---

## 12. Pertanyaan terbuka

- Nama domain & hosting production [TBD].
- Nominal iuran dan periode default tiap asrama [TBD].
- Pemilik produk/penanggung jawab persetujuan [TBD].
- Jadwal & lokasi backup [TBD].

---

## 13. Lampiran

[TBD: tautan referensi/mockup bila ada.]
