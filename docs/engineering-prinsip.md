# Engineering Prinsip

> **Peran dokumen:** Aturan keras implementasi (keamanan, data, konsistensi, batas MVP).  
> **Diisi oleh:** agent (disesuaikan dengan produk) + user.  
> **Kapan dipakai:** sebelum & selama implementasi; dicek di audit.  
> **Sumber kebenaran untuk:** batasan non-fungsional & konvensi teknis.  
> **Jangan:** dijadikan daftar backlog fitur.

Aturan keras implementasi. Melanggar = utang teknis / risiko data / kebocoran secret.

**Acuan:** [prd.md](./prd.md) · [blueprint.md](./blueprint.md) · [architecture.md](./architecture.md) · [data-model.md](./data-model.md) · [testing.md](./testing.md) · [keamanan-checklist.md](./keamanan-checklist.md)

Tandai `[N/A]` aturan yang tidak relevan; tambahkan aturan khusus produk di bagian akhir.

---

## 1. Isolasi data & kepemilikan

1. Produk memisahkan data per **asrama** (bukan tenant klasik). Setiap query bisnis filter **asrama_id** yang diambil dari konteks keanggotaan terverifikasi (middleware), bukan dari body/query request mentah. Super Admin global adalah satu-satunya pengecualian, sesuai izin menu.
2. Jangan percaya ID atau klaim kepemilikan dari input klien tanpa validasi (cek keanggotaan & kepemilikan resource).
3. Soft-delete/arsip vs hard-delete: master data memakai `is_active`/status arsip; dokumen final (pembayaran `verified`, absensi, tamu, `mutasi_kamars`, audit) **tidak** di-hard-delete; menu **tidak bisa dihapus**.
4. Perubahan skema DB lewat **GORM AutoMigrate** yang dijalankan lewat command `migrate` (bukan file SQL atau perubahan manual production). AutoMigrate tidak menghapus kolom/tabel; perubahan destruktif wajib persetujuan user + backup.
5. Semua akses database lewat **GORM v2** di repository: dilarang raw SQL (`db.Raw`, `db.Exec`, string SQL, `sqlx`/`sqlc`) di kode aplikasi. Query dinamis memakai query builder GORM; constraint kompleks lewat tag model GORM atau validasi service.

---

## 2. Auth & peran

1. Secret hanya di env / secret manager. Jangan commit `.env`.
2. Enforcement role/izin di **sisi server**, bukan cuma menyembunyikan menu UI.
3. Kredensial disimpan dengan hashing standar (argon2id). Jangan log token penuh / password.
4. Rate limit endpoint sensitif (login, daftar, upload, import/export, tulis).
5. Sesi: JWT ditandatangani di cookie `HttpOnly`, `Secure` (production), `SameSite=Lax`; ada baris `sessions` yang bisa di-revoke; logout & ganti password me-revoke sesi. State-changing request dilindungi CSRF.
6. Role Super Admin `is_locked`; server menolak perubahan yang menghilangkan user Super Admin aktif terakhir.
7. Izin menu: `can_view`, `can_manage`, `can_import`, `can_export`. Menu `is_active=false` tidak tampil dan akses ditolak.

**Peran produk:** Super Admin (global, terkunci), role per asrama yang dapat dibuat (awal: Pengelola, Warga) — lihat blueprint §4.1.  
Mekanisme sesi/token di blueprint §6: JWT HttpOnly cookie + `sessions`.

---

## 3. Konsistensi & transaksi (jika ada operasi multi-langkah)

1. Operasi yang saling bergantung = **satu transaksi DB** (commit/rollback bersama): approve pendaftaran (penghuni + role warga), check-in/out kamar, pindah kamar (update penghuni + `mutasi_kamars` + audit), verifikasi/tolak pembayaran, import Excel, pembuatan asrama + role default.
2. Idempotensi: scheduler tagihan unik per `(penghuni_id, periode)`; hanya satu pembayaran `pending` per tagihan; transisi status divalidasi.
3. Nilai uang: integer rupiah (tanpa desimal); dihitung & divalidasi server-side; format `Rp1.250.000` hanya di UI.
4. Waktu: simpan UTC di DB (`timestamptz`); tampilkan Asia/Jakarta. Tanggal efektif tagihan mengikuti zona Asia/Jakarta.
5. Upload: validasi MIME asli (bukan ekstensi), ukuran maks 5 MB, sanitasi nama file, simpan di volume privat; akses lewat endpoint berizin.
6. Import Excel: validasi seluruh baris dalam satu transaksi; jika ada error, tidak ada data tersimpan dan error dikembalikan per baris.

---

## 4. Stack & batas MVP

| Boleh | Jangan (MVP) |
|-------|----------------|
| Stack sesuai blueprint (Go Gin GORM + AutoMigrate + validator, React Vite + fetch wrapper + React Router + TanStack Query/Table, PostgreSQL) | Tambah dependency/fitur "supaya keren" tanpa keputusan produk; raw SQL; Axios; ORM/query builder lain |
| Test/alur verifikasi di domain kritis | Menunda validasi aturan inti "nanti saja" |
| Log secukupnya (`request_id`, asrama_id, entity id, user id) | Log secret / PII berlebihan |
| Library Excel (excelize) & PDF Go | Menambah layanan/queue/Redis tanpa keputusan blueprint |

---

## 5. Batas antar-layer

1. Path & struktur kode ikut blueprint §7 dan architecture §5.
2. Kontrak data (request/response/event) disepakati dan didokumentasikan; jangan biarkan layer lain menebak field.
3. Transport & library mengikuti keputusan blueprint §6: BE Gin + GORM + `go-playground/validator`; FE fetch wrapper di `lib/api-client.ts`, React Router, TanStack Table. Jangan mengganti library tanpa persetujuan user.
4. Layer klien/UI tidak memegang secret permanen.
5. Wajib mengikuti pola BE ([patterns/be/_contoh-modul-domain.md](./patterns/be/_contoh-modul-domain.md)) dan pola FE ([patterns/fe/_contoh-fitur.md](./patterns/fe/_contoh-fitur.md)): BE module-per-domain (handler → service → repository), FE feature-based dengan custom hooks (`use<Domain>List/Detail/Form/Actions`), halaman tipis di `pages/`.
6. Clean code: fungsi kecil satu tanggung jawab, nama jelas, hindari duplikasi/magic value, error eksplisit, tanpa kode mati; format otomatis dengan `gofmt`/`golangci-lint` (BE) dan Prettier/ESLint (FE).

---

## 6. Cara Agent / Programmer bekerja

1. Ikuti task di `docs/tasks/` — jangan loncat backlog.
2. Hormati legenda 👤 vs 🤖.
3. Setelah fase selesai, kerjakan checklist di `docs/audits/`.
4. Kalau spek bentrok dengan kode: **tanya / update blueprint dulu**, jangan diam-diam ubah aturan bisnis.
5. Jangan menambah fitur, layanan, atau dependency di luar keputusan produk eksplisit di blueprint.

---

## 7. Aturan khusus produk

1. Menu tetap di database; tidak boleh ada endpoint/hak untuk menghapus menu. Hanya `is_active` (hide/show).
2. Menu `is_active=false` → tidak dikirim ke UI dan ditolak middleware.
3. Setiap user maksimal satu role per asrama (unique `(user_id, asrama_id)`); role antar-asrama independen; menu & izin mengikuti asrama aktif (tidak digabung). Super Admin global (`user_roles.asrama_id NULL`) lihat & kelola semua asrama; mode "Semua Asrama" hanya baca agregat/daftar.
4. Semua data domain wajib punya `asrama_id`; query lintas asrama hanya untuk Super Admin lewat izin yang sesuai. Calon warga tanpa role asrama hanya boleh mengakses Dashboard, Pendaftaran, Profil. Menu `pengaturan.pengguna` khusus Super Admin.
5. Validasi syarat pendaftaran otomatis (gender, asal daerah, status pelajar/mahasiswa, dokumen wajib) dilakukan server saat submit; hasil gagal tidak boleh tersimpan sebagai pendaftaran.
6. Nominal tagihan di-snapshot dari `asramas.iuran_nominal` saat tagihan dibuat; perubahan iuran tidak mengubah tagihan lama.
7. Import/export Excel warga & inventaris hanya dengan izin `can_import`/`can_export` pada menu terkait; server menolak jika tidak berizin.
8. File dokumen/bukti bayar tidak pernah disajikan sebagai static asset publik; semua lewat endpoint yang mengecek auth + izin + asrama.
9. Audit log untuk aksi sensitif (auth, role/akses, approve/reject, verifikasi pembayaran, pindah kamar, publikasi berita/kegiatan, import/export, unduh laporan, pengguna) tanpa menyimpan PII/secret; append-only, ditulis dalam transaksi yang sama, tanpa endpoint ubah/hapus.
10. Pindah kamar wajib alasan dan transaksi atomik dengan riwayat `mutasi_kamars`; peminjaman area bentrok memberi peringatan non-blocking (server menghitung bentrok); pengaduan/kerusakan hanya untuk pengelola; warga hanya melihat absensi/pelanggaran miliknya; struktur organisasi bukan RBAC.
11. Konten publik hanya lewat `GET /api/v1/public/*` (tanpa auth/CSRF, rate limit): hanya berita `is_published=true` + `published_at <= now` dan kegiatan `tampil_di_publik=true` + `tanggal >= hari ini` (Asia/Jakarta); respons lintas asrama berlabel asrama, tanpa `created_by`/absensi/PII; cover hanya lewat endpoint publik konten terbit. Draft dan data privat tidak boleh dapat diakses dari jalur publik.
12. Berita adalah modul terpisah dari Pengumuman: per asrama, `slug` unik, dikelola pengelola (`can_manage` menu `berita`) dan Super Admin; menu internal `/kelola/berita` tidak masuk default warga.
13. Kegiatan publik memakai tabel `kegiatans` existing dengan `tampil_di_publik` default false; hanya pengelola berizin yang dapat menyalakan; perubahan visibilitas tercatat di Audit.
