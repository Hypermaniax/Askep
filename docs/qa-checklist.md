# Panduan QA Manual — CRUD, Route, dan Perilaku

> **Peran dokumen:** Checklist QA manual gabungan untuk mengecek aplikasi dari UI.  
> **Diisi oleh:** 👤 user (utama) + 🤖 agent (bukti/fasilitasi).  
> **Kapan dipakai:** setelah fitur berjalan dan sebelum go-live.  
> **Sumber kebenaran untuk:** status verifikasi manual per fitur/route.  
> **Jangan:** dijadikan pengganti audit per task atau test otomatis.

Dokumen ini untuk mengecek aplikasi dari UI: route, CRUD yang sudah ada, dan perilaku penting (role, audit, cache, validasi, dsb.).

- **Terakhir diperbarui:** 2026-12-28
- **Status implementasi:** Belum diimplementasikan (dokumen disiapkan sebelum coding)
- **Belum termasuk:** modul di luar MVP (payment gateway, notifikasi WA/email, absensi harian, perizinan pulang/keluar, mobile app)

Checklist per task tetap di [`audits/`](./audits/README.md). QA ini hanya memverifikasi perilaku yang terlihat di UI; strategi test otomatis ada di [`testing.md`](./testing.md); kontrol teknis ada di [`keamanan-checklist.md`](./keamanan-checklist.md).

## Cara pakai

1. Jalankan aplikasi sesuai README project.
2. Login dengan akun uji yang sesuai peran (Super Admin, pengelola asrama A/B, pengelola multi-asrama, warga, calon warga).
3. Untuk cek peran, siapkan akun beda peran di browser private/incognito.
4. Tandai setiap item:
   - `[ ]` belum dicek
   - `[x]` lulus
   - `[!]` gagal
   - `[-]` belum tersedia

---

## Matriks CRUD / fitur

| Modul | List | Create | Edit | Arsip/Hapus | Tampil publik | Status |
|-------|------|--------|------|-------------|---------------|--------|
| Asrama | Ya | Ya | Ya | Nonaktifkan | — | Belum |
| Role & Akses | Ya | Ya | Ya | Cabut akses (role terkunci tidak bisa) | — | Belum |
| Menu | Ya | — (seed) | Hide/show (termasuk grup) | Tidak bisa dihapus | — | Belum |
| Manajemen Pengguna | Ya (Super Admin) | Ya | Reset password / aktif-nonaktif / cabut sesi | Nonaktifkan (bukan hapus) | — | Belum |
| Pendaftaran | Ya | Ya (calon warga, pilih asrama) | Ganti asrama saat `pending` | Reject (bukan hapus) | — | Belum |
| Data Warga / Penghuni | Ya | Ya (dari approve / import) | Ya | Nonaktifkan / check-out | — | Belum |
| Kamar | Ya | Ya | Ya | Nonaktifkan | — | Belum |
| Pindah Kamar (di Data Warga/Kamar) | Ya (riwayat) | Ya (kamar tujuan + alasan wajib) | — | — (append-only) | — | Belum |
| Inventaris & Fasilitas | Ya | Ya | Ya | Hapus item (konfirmasi) | — | Belum |
| Tagihan | Ya | Ya (scheduler) | — | Tidak dihapus | — | Belum |
| Pembayaran | Ya | Ya (upload bukti) | Verifikasi/tolak | Tidak dihapus | — | Belum |
| Kegiatan & Absensi | Ya | Ya | Ya | Hapus kegiatan (konfirmasi) | Warga: read-only miliknya; landing publik hanya jika `tampil_di_publik` (mendatang) | Belum |
| Buku Tamu | Ya | Ya | Ya (jam keluar/catatan) | — | — | Belum |
| Pengumuman | Ya | Ya | Ya | Draft/unpublish | Warga di asrama | Belum |
| Berita (kelola) | Ya (pengelola) | Ya | Ya | Hapus dengan konfirmasi / publish-unpublish | Publik: hanya berita terbit di `/news` & detail; pengelola: menu internal `/manage/news` | Belum |
| Landing Publik | — (baca) | — | — | — | `/`, `/news`, `/news/:slug`, `/activities` (tanpa login) | Belum |
| Pengaduan & Kerusakan | Ya (pengelola) | Ya (pengelola) | Ya (status/tanggapan) | — (status `ditolak`) | — | Belum |
| Pelanggaran | Ya (pengelola semua; warga miliknya) | Ya (pengelola) | Ya (pengelola) | Hapus terbatas (konfirmasi) | Warga: miliknya | Belum |
| Struktur Organisasi | Ya | Ya (pengelola) | Ya | Hapus (konfirmasi) | Warga asrama | Belum |
| Peminjaman Area | Ya | Ya (area & peminjaman oleh pengelola) | Ya | Nonaktifkan area / batalkan peminjaman | Warga: jadwal read-only | Belum |
| Laporan & Ekspor | Ya | — | — | — | — | Belum |
| Audit | Ya (read-only) | — (otomatis) | — | Tidak bisa dihapus | — | Belum |
| Import/Export Excel | — | Import (izin) | — | — | — | Belum |

---

## Route / alur

| Route / alur | Peran yang boleh akses | Hasil diharapkan | Status |
|--------------|------------------------|------------------|--------|
| `/` | Publik (tanpa login) | Landing: header, hero ilustrasi voxel, ribbon/marquee kategori (dapat dijeda), berita terbaru, kegiatan mendatang dari semua asrama berlabel asrama, CTA daftar/masuk; jika sudah login tombol "Ke Dashboard" | Belum |
| `/news`, `/news/:slug` | Publik | Daftar berita terbit + detail berita terbit (slug); draft/tidak ada → state tidak ditemukan; tanpa PII | Belum |
| `/activities` | Publik | Agenda kegiatan mendatang (`tampil_di_publik=true`, tanggal >= hari ini) dari semua asrama berlabel asrama; tanpa data absensi | Belum |
| `/register`, `/login` | Publik | Dialog auth (buka dari halaman publik/direct URL), daftar akun & masuk, toggle lihat password, redirect ke dashboard / pilih asrama | Belum |
| `/dashboard` | Calon warga (status); user sesuai izin menu; Super Admin semua asrama | Ringkasan sesuai asrama aktif & izin; mode semua asrama untuk Super Admin | Belum |
| `/registrations` | Calon warga (form & status miliknya); pengelola (daftar & approve/reject) | Pilih asrama yang buka pendaftaran; boleh ganti saat pending; approve/reject | Belum |
| `/residents` | Izin menu `data_warga` | List/filter, detail, penempatan kamar, pindah kamar + alasan, check-out, import/export (izin) | Belum |
| `/rooms` | Izin menu `kamar` | CRUD kamar, kapasitas & penghuni, pindah kamar | Belum |
| `/inventory` | Izin menu `inventaris` | CRUD inventaris per kamar/fasilitas umum, import/export (izin) | Belum |
| `/guest-book` | Izin menu `buku_tamu` | Catat tamu masuk/keluar | Belum |
| `/organization` | Izin menu `struktur_organisasi`; warga read-only | Data pengurus per asrama (bukan RBAC) | Belum |
| `/finance/bills`, `/finance/payments` | Warga (tagihan sendiri); pengelola (izin menu keuangan) | Tagihan, upload bukti, verifikasi/tolak | Belum |
| `/activity-attendance` | Izin menu `absensi_kegiatan`; warga read-only miliknya | Kegiatan + tandai kehadiran + rekap; toggle `tampil_di_publik`, lokasi, cover opsional; warga lihat kehadiran sendiri | Belum |
| `/announcements` | Izin menu `pengumuman` (kelola); warga (baca) | Draft/terbit per asrama | Belum |
| `/manage/news` | Izin menu `berita` (`can_manage` pengelola; Super Admin semua asrama) | CRUD berita per asrama, cover opsional, publish/unpublish, hapus konfirmasi; terpisah dari halaman publik `/news` | Belum |
| `/complaints` | Izin menu `pengaduan` (pengelola saja) | CRUD pengaduan/kerusakan, status, tanggapan, foto | Belum |
| `/violations` | Pengelola (izin menu); warga (read-only miliknya) | Catat pelanggaran; warga lihat miliknya | Belum |
| `/area-bookings` | Pengelola (izin menu); warga (read-only jadwal) | Master area + jadwal peminjaman + peringatan bentrok | Belum |
| `/reports` | Izin menu `laporan` + `can_export`; Super Admin pilih asrama/semua | Unduh Excel/CSV/PDF per asrama | Belum |
| `/audit` | Super Admin; role `can_view` menu `audit` (asramanya) | Daftar audit read-only + filter | Belum |
| `/settings/dormitories` | Izin menu `pengaturan.asrama` / Super Admin | CRUD asrama + konfigurasi (termasuk `pendaftaran_dibuka`) | Belum |
| `/settings/roles` | Izin menu `pengaturan.role` / Super Admin | Role per asrama, matriks akses, anggota | Belum |
| `/settings/menus` | Izin menu `pengaturan.menu` / Super Admin | Hide/show menu & grup | Belum |
| `/settings/users` | Super Admin saja | Manajemen akun, reset password sementara, nonaktif/aktif, cabut sesi | Belum |
| `/profile` | Semua user login | Profil, ganti password | Belum |

---

## Perilaku penting

- [ ] Auth & peran di UI: menu/aksi terlarang tidak tampil untuk peran yang salah (penegakan server: [keamanan-checklist.md](./keamanan-checklist.md) §2).
- [ ] Sidebar bergrup (Data Asrama, Keuangan, Layanan & Kegiatan, Laporan & Audit, Pengaturan) bisa di-collapse; grup kosong tersembunyi; grup route aktif otomatis terbuka; Dashboard & Profil berdiri sendiri; menu **Berita** tampil di grup Layanan & Kegiatan untuk pengelola yang berizin.
- [ ] Tema kustom konsisten: latar krem, primary biru, highlight kuning, border ink, hard shadow, radius `0.25rem`, font Silkscreen hanya untuk display/label HUD/angka stat, body/tabel/form/sidebar memakai Plus Jakarta Sans; tidak ada marquee di area admin/tabel.
- [ ] Landing publik: marquee/ribbon hanya di `/`, punya kontrol pause/stop, menghormati reduced motion, teks penting tetap terbaca tanpa animasi; ilustrasi voxel/trek/checkerboard tidak mengganggu CTA di mobile.
- [ ] Rute publik `/`, `/news`, `/news/:slug`, `/activities` dapat dibuka tanpa login; menu internal `/manage/news` tetap terproteksi dan menolak pengguna tanpa izin.
- [ ] Landing menampilkan berita & kegiatan terbit dari semua asrama dengan label asrama; tidak ada nama/email pembuat, absensi, draft, atau PII lain di respons/tampilan publik.
- [ ] Berita draft/tidak terbit dan kegiatan `tampil_di_publik=false` tidak muncul di landing; akses langsung detail berita draft → tidak ditemukan; publikasi berita/kegiatan memakai toggle yang jelas dan mengikuti izin.
- [ ] Warga default tidak melihat menu internal Berita; warga tetap dapat membaca berita/kegiatan publik lewat landing tanpa login.
- [ ] Cover berita/kegiatan hanya tampil di publik jika berita terbit/kegiatan `tampil_di_publik=true`; menghapus berita ikut membersihkan cover (jika ada).
- [ ] Isolasi data terlihat di UI: akun asrama A tidak menampilkan data asrama B (filter server: [keamanan-checklist.md](./keamanan-checklist.md) §2).
- [ ] Calon warga hanya melihat menu Dashboard, Pendaftaran, Profil; menu/endpoint lain ditolak.
- [ ] Menu warga default: Dashboard, Tagihan, Pengumuman, Absensi Kegiatan (read-only), Pelanggaran (miliknya), Struktur Organisasi, Peminjaman Area (jadwal read-only), Profil.
- [ ] User multi-asrama: pindah asrama aktif mengganti menu & data; izin tidak digabung; pindah ke asrama tanpa keanggotaan ditolak.
- [ ] Super Admin dapat melihat semua data semua asrama (mode "Semua Asrama" untuk tampilan agregat/daftar) dan dapat mengelola data dengan memilih asrama tujuan.
- [ ] Perubahan role/akses di asrama A tidak mengubah role di asrama B; role baru per asrama disalin dari default saat asrama dibuat.
- [ ] Menu yang di-hide tidak muncul di sidebar dan route-nya menampilkan state tanpa izin bila diakses langsung.
- [ ] Menu tidak bisa dihapus dari UI mana pun (tidak ada tombol hapus menu); grup tidak punya matriks izin.
- [ ] Role Super Admin tidak menampilkan aksi ubah/hapus/cabut akses; Super Admin terakhir tidak bisa dinonaktifkan.
- [ ] Menu Manajemen Pengguna hanya terlihat untuk Super Admin dan tidak bisa diberikan ke role asrama.
- [ ] Manajemen Pengguna: password sementara tampil sekali, reset password mencabut sesi user, user nonaktif tidak bisa login.
- [ ] Pendaftaran: dropdown hanya asrama aktif yang membuka pendaftaran; ganti asrama hanya saat `pending` dan validasi diulang; maksimal satu `pending` per user.
- [ ] Pindah kamar: alasan wajib, kamar tujuan satu asrama & kapasitas cukup; riwayat mutasi tampil di detail penghuni.
- [ ] Validasi input & pesan error jelas di UI.
- [ ] Cache/revalidasi berjalan setelah mutasi (jika ada) dan saat ganti asrama.
- [ ] State loading, kosong, error, dan tanpa izin tampil sesuai [ui-style.md](./ui-style.md) §4.
- [ ] Efek animasi tidak menghambat input; final state benar; reduced motion dihormati ([ui-effects.md](./ui-effects.md) §6).
- [ ] Bisa dipakai dengan keyboard, fokus terlihat, input berlabel sesuai [ui-style.md](./ui-style.md) §6.
- [ ] Halaman publik web (`/`, `/news`, `/news/:slug`, `/activities`): title, description, dan pratinjau berbagi sesuai; hanya konten terbit; tanpa login.
- [ ] Kegiatan mendatang di landing diurutkan sesuai tanggal dan mengikuti zona Asia/Jakarta; kegiatan lampau tidak tampil di publik pada MVP.
- [ ] Tombol Import/Export Excel hanya muncul di Data Warga & Inventaris jika izin tersedia; akses langsung tanpa izin menampilkan tanpa izin.
- [ ] Import Excel dengan error menampilkan daftar error per baris dan tidak menambah data.
- [ ] Warga hanya melihat tagihan miliknya; upload bukti hanya untuk tagihan belum lunas.
- [ ] Tagihan muncul otomatis sesuai periode (atau hasil jalankan scheduler di staging), tidak dobel untuk periode yang sama.
- [ ] Pengumuman draft tidak tampil untuk warga; berita draft tidak tampil di publik.
- [ ] Pengaduan & Kerusakan tidak muncul/tertolak untuk akun warga.
- [ ] Warga hanya melihat pelanggaran & absensi miliknya sendiri; tidak ada aksi ubah.
- [ ] Struktur Organisasi hanya menampilkan data pengurus asrama aktif; tidak memengaruhi izin menu.
- [ ] Peminjaman Area: warga hanya melihat jadwal; pengelola input jadwal overlap melihat peringatan jadwal bentrok tetapi tetap bisa menyimpan setelah konfirmasi.
- [ ] Laporan yang diunduh mengikuti asrama aktif (Super Admin dapat memilih asrama/semua asrama).
- [ ] Audit hanya read-only (tanpa tombol tambah/edit/hapus); pengelola ber-`can_view` hanya melihat baris asramanya.
- [ ] Aksi sensitif (approve pendaftaran, verifikasi bayar, pindah kamar, import/export, reset password) muncul di Audit.
