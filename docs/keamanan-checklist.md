# Checklist Keamanan Web — Askep

> **Peran dokumen:** Checklist verifikasi keamanan minimum sebelum audit & go-live.  
> **Diisi oleh:** agent + user (user wajib verifikasi item kritis).  
> **Kapan dipakai:** saat mengerjakan fitur sensitif, sebelum audit task, dan sebelum deploy.  
> **Sumber kebenaran untuk:** kontrol keamanan minimum produk.  
> **Jangan:** dianggap pengganti pentest/audit keamanan profesional.

**Acuan:** [blueprint.md](./blueprint.md) · [engineering-prinsip.md](./engineering-prinsip.md) · [env.md](./env.md) · [testing.md](./testing.md) · [tasks/task-04-deploy.md](./tasks/task-04-deploy.md)

Tandai: `[ ]` belum, `[x]` lulus, `[!]` gagal, `[-]` N/A (beri alasan). Catat bukti di audit/deploy.

Bagian 3 (XSS/CSRF) dan 5 khusus web; bagian isolasi data hanya jika ada data milik pengguna. Untuk CLI/bot/mobile, tandai yang tidak relevan `[-]` dan tambahkan kontrol platformnya.

Batas dokumen: kontrol keamanan teknis ada di sini; perilaku yang terlihat di UI diverifikasi di [qa-checklist.md](./qa-checklist.md); strategi test di [testing.md](./testing.md); go-live & backup di [operasional.md](./operasional.md).

---

## 1. Auth & sesi

- [ ] Password di-hash standar (argon2/bcrypt); tidak ada password plaintext
- [ ] Mekanisme sesi/token sesuai blueprint (expiry, rotasi, revoke saat password berubah)
- [ ] Logout benar-benar menginvalidasi sesi
- [ ] Rate limit / lockout login & reset password
- [ ] Tidak ada akun/seed default di production
- [ ] Alur reset password aman (token sekali pakai, kedaluwarsa)

---

## 2. Otorisasi & isolasi data

- [ ] Setiap halaman/aksi sensitif cek auth + izin di server
- [ ] Semua query bisnis filter asrama/pemilik (RBAC per asrama)
- [ ] IDOR: akses ID milik pengguna lain ditolak; warga hanya melihat tagihan/absensi/pelanggaran miliknya
- [ ] Fungsi khusus admin/staf benar-benar dibatasi (termasuk Manajemen Pengguna hanya Super Admin)
- [ ] Tidak mengandalkan URL tersembunyi/hidden UI sebagai pengganti auth
- [ ] Akses calon warga tanpa role asrama ditolak di endpoint domain asrama (hanya Dashboard/Pendaftaran/Profil)
- [ ] Konteks asrama aktif diverifikasi keanggotaannya; menu/izin tidak digabung lintas asrama; Super Admin dapat lintas asrama sesuai aturan
- [ ] Role asrama tidak dapat mengakses/mengubah data asrama lain atau memberi dirinya izin `pengaturan.pengguna`
- [ ] Endpoint publik hanya `GET /api/v1/public/*` tanpa auth/CSRF, rate limit; hanya berita `is_published=true` + `published_at <= now` dan kegiatan `tampil_di_publik=true` + tanggal mendatang; draft/arsip/non-publik tidak dapat diakses lewat ID/slug/endpoint publik
- [ ] Respons publik tidak memuat `created_by`, email, absensi, data warga, atau PII lain; cover publik hanya untuk konten terbit (`GET /public/.../cover`), path file internal tidak diekspos

---

## 3. Input & output

- [ ] Validasi & allowlist input di server
- [ ] XSS: output di-escape; rich text disanitasi
- [ ] Injection (SQL/NoSQL/command): query berparameter/ORM
- [ ] CSRF dilindungi (jika memakai cookie sesi)
- [ ] Upload aman: validasi MIME asli, ukuran, nama file, path traversal, sanitasi SVG, akses privat
- [ ] Batas ukuran payload & rate limit endpoint tulis sensitif; rate limit endpoint publik (`/public/*`) untuk mencegah scraping/abuse
- [ ] Konten berita/kegiatan dirender aman (escape teks; tanpa HTML mentah); upload cover divalidasi seperti file privat lainnya

---

## 4. Secret & konfigurasi

- [ ] Secret hanya di env/secret manager; tidak di repo
- [ ] `.env` tidak di-commit; `.env.example` tanpa nilai rahasia
- [ ] Secret tidak masuk bundle/artefak klien
- [ ] Tidak log token, password, atau PII
- [ ] Mode debug/error detail mati di production
- [ ] Dependency dicek/update untuk celah keamanan yang diketahui (jika tool tersedia)

---

## 5. Transport & header (web)

- [ ] HTTPS wajib; HTTP diarahkan ke HTTPS
- [ ] Security headers: HSTS, CSP, `X-Content-Type-Options`, `Referrer-Policy`, frame options
- [ ] CORS dibatasi origin yang diizinkan (jika ada)
- [ ] Cookie: `HttpOnly`, `Secure`, `SameSite` sesuai kebutuhan
- [ ] Cache tidak menyimpan data privat/terautentikasi

---

## 6. Data & privasi

- [ ] PII hanya bisa diakses staf berwenang; tidak tampil di publik/log
- [ ] Backup terenkripsi; jadwal & uji restore mengikuti [operasional.md](./operasional.md) §4
- [ ] Kebijakan retensi/hapus data terdokumentasi
- [ ] Audit log aksi sensitif tanpa menyimpan data sensitif
- [ ] Audit log append-only; tidak ada endpoint ubah/hapus; role asrama hanya membaca audit asramanya
- [ ] Password sementara hasil reset Super Admin ditampilkan sekali, tidak tersimpan plaintext/di-log, dan sesi user di-revoke
- [ ] Foto pengaduan & dokumen/bukti bayar disimpan privat dan hanya diakses lewat endpoint berizin
- [ ] Data publik (berita/kegiatan) tidak memuat PII; statistik/angka publik harus berasal dari data nyata atau tidak ditampilkan

---

## 7. Sebelum go-live

- [ ] Semua item keamanan relevan di atas lulus dan buktinya tercatat
- [ ] Secret production berbeda dari development
- [ ] Akun/seed default dihapus/diganti
- [ ] Menu tidak dapat dihapus; menu nonaktif ditolak server; role Super Admin terkunci & minimal 1 Super Admin aktif
- [ ] Izin import/export Excel dicek di server (can_import/can_export)
- [ ] File dokumen/bukti bayar tidak dapat diakses tanpa izin asrama yang sesuai
- [ ] Tagihan & pembayaran tidak dapat diubah lintas asrama lewat IDOR
- [ ] Menu Manajemen Pengguna hanya Super Admin; role asrama tidak dapat diberi akses tersebut
- [ ] Calon warga tidak dapat membaca/mengubah data asrama atau pendaftaran milik user lain
- [ ] Pindah kamar memvalidasi kamar satu asrama, kapasitas, dan alasan wajib; riwayat mutasi tidak dapat dihapus
- [ ] Pengaduan & kerusakan ditolak untuk warga; foto hanya diakses pengelola berizin asrama
- [ ] Pelanggaran: warga dipaksa hanya membaca baris miliknya; mutasi warga ditolak
- [ ] Struktur organisasi tidak memberi izin RBAC; warga hanya read-only
- [ ] Peminjaman area: warga hanya read-only; deteksi bentrok dilakukan server (peringatan) bukan pengganti otorisasi
- [ ] Endpoint publik hanya GET, rate limit, dan teruji tidak membocorkan berita draft/kegiatan non-publik/cover privat; halaman publik tidak memuat token atau data internal
- [ ] Menu internal Berita (`/kelola/berita`) terlindungi auth + izin `berita`; rute publik `/berita` tidak membuka aksi kelola

---

## Catatan hasil

- Terakhir dicek: [TBD]
- Bukti / tautan: [TBD]
- Item gagal & tindak lanjut: [TBD]
