# Strategi Testing — Askep

> **Peran dokumen:** Rencana & standar pengujian (otomatis dan manual).  
> **Diisi oleh:** agent + user (sesuaikan stack di blueprint).  
> **Kapan dipakai:** saat menulis task, sebelum audit task, dan sebelum deploy.  
> **Sumber kebenaran untuk:** jenis test, cakupan wajib, cara menjalankan.  
> **Jangan:** dijadikan pengganti audit per task atau QA manual.

**Acuan:** [blueprint.md](./blueprint.md) · [architecture.md](./architecture.md) · [engineering-prinsip.md](./engineering-prinsip.md) · [qa-checklist.md](./qa-checklist.md) · [keamanan-checklist.md](./keamanan-checklist.md)

---

## 1. Prinsip

1. Test perilaku & aturan bisnis, bukan detail implementasi.
2. Setiap perbaikan bug menambah test regresi bila memungkinkan.
3. Test alur kritis wajib jalan otomatis di CI.
4. Jangan menandai task lulus tanpa bukti test.
5. Jangan memakai data produksi/PII nyata di test.

---

## 2. Jenis test & tanggung jawab

| Jenis | Cakupan | Tools | Lokasi | Kapan |
|-------|---------|-------|--------|-------|
| Unit test | Logika bisnis, validasi, komponen UI, custom hooks | Go test; Vitest (React) | `backend/internal/modules/**/*_test.go`; `frontend/src/**/*.test.ts(x)` (termasuk `features/<domain>/hooks` dan `components`) | Setiap task yang menambah logika |
| Integration test | Query/transaksi dengan PostgreSQL nyata, middleware RBAC, scheduler | Go test + database test | `backend/internal/**/*_integration_test.go` | Task data/transaksi/RBAC |
| E2E / smoke | Alur kritis dari sisi pengguna | Playwright | `frontend/e2e/` | Sebelum audit/deploy |
| Manual QA | Verifikasi UI & perilaku | Manusia | [qa-checklist.md](./qa-checklist.md) | Setelah fitur jalan |

---

## 3. Area wajib diuji

- [ ] Auth & sesi (daftar, masuk, keluar, sesi kedaluwarsa, revoke sesi); calon warga hanya Dashboard/Pendaftaran/Profil
- [ ] Peran/izin: akses terlarang ditolak di server (`can_view`, `can_manage`, `can_import`, `can_export`); menu mengikuti asrama aktif; Super Admin lintas asrama; Manajemen Pengguna hanya Super Admin
- [ ] Isolasi data antar-asrama (user asrama A tidak bisa membaca/mengubah data asrama B; Super Admin sesuai izin)
- [ ] RBAC per asrama: satu role per user per asrama, menu nonaktif ditolak, menu tidak bisa dihapus, seed final 22 menu daun + 5 grup (termasuk `berita` path `/kelola/berita`), role Super Admin terkunci & minimal 1 Super Admin aktif
- [ ] Aturan bisnis inti dari blueprint §5 (validasi pendaftaran + pilih asrama + `pendaftaran_dibuka`, kapasitas kamar, pindah kamar alasan wajib, tagihan unik per periode, satu pembayaran pending, transisi status, absensi unik, pelanggaran milik warga, peringatan bentrok peminjaman area)
- [ ] Operasi multi-langkah/transaksi & idempotensi (approve pendaftaran + role warga, check-in/out, pindah kamar + `mutasi_kamars`, verifikasi pembayaran, import Excel all-or-nothing, scheduler tagihan)
- [ ] Audit read-only: aksi sensitif tercatat tanpa PII/secret; tidak ada endpoint mutasi audit
- [ ] Konten publik: `/public/berita`, `/public/berita/{slug}`, `/public/kegiatan`, cover — hanya konten terbit/`tampil_di_publik` mendatang, lintas asrama berlabel asrama, tanpa PII/created_by/absensi, rate limit; draft/non-publik 404; menu internal `berita` (`/kelola/berita`) tetap terproteksi
- [ ] Custom hooks FE (`use<Domain>List/Detail/Form/Actions`) & pola BE/FE wajib ([pola BE](./patterns/be/_contoh-modul-domain.md), [pola FE](./patterns/fe/_contoh-fitur.md)); halaman publik memakai `features/beranda/` + query key `'public'`
- [ ] Validasi input (`go-playground/validator`) & pesan error 422 per field; semua akses DB lewat GORM tanpa raw SQL
- [ ] Upload/file: MIME asli, ukuran maks 5 MB, akses privat, dokumen/bukti hanya via endpoint berizin
- [ ] Import/export Excel: validasi per baris, izin `can_import`/`can_export`, error per baris tanpa data tersimpan
- [ ] Laporan Excel/CSV + PDF: filter asrama & izin
- [ ] Alur kritis end-to-end (login → daftar → approve → kamar → tagihan → upload bukti → verifikasi → laporan)
- [ ] E2E publik: `/` → `/berita` → detail berita terbit → `/kegiatan`; draft/non-publik tidak tampil; tombol Masuk/Daftar dan "Ke Dashboard" untuk user login; marquee dapat dijeda & reduced motion

---

## 4. Tools & perintah

| Perintah | Fungsi |
|----------|--------|
| `cd backend && go test ./...` | Unit test backend |
| `cd backend && go test -tags=integration ./...` | Integration test backend (butuh DB test) |
| `cd frontend && npm test` (atau `npm run test`) | Unit test frontend (Vitest) |
| `cd frontend && npm run e2e` | E2E Playwright |
| `cd backend && gofmt -l . && golangci-lint run ./...` | Format check + lint backend |
| `cd frontend && npm run lint` | Lint + format check frontend (ESLint + Prettier) |
| `cd frontend && npm run build` | Typecheck + build frontend |

Perintah final mengikuti `package.json`/Makefile yang dibuat di task-01.

Target coverage: logika bisnis inti (service), validasi, dan middleware RBAC wajib punya test; tidak mengejar angka coverage global (angka spesifik [TBD]).

---

## 5. Data & environment test

- Integration test memakai PostgreSQL test (service `db` / database terpisah di Docker Compose); GORM AutoMigrate dijalankan sebelum test (tanpa file SQL migrasi).
- Isolasi antar-test: buat data unik per test atau reset tabel; test tidak bergantung urutan.
- Scheduler dinonaktifkan/fungsi dieksekusi manual di test (`SCHEDULER_ENABLED=false`).
- File upload di test memakai folder sementara; bersihkan setelah test.
- Jangan pakai secret/PII asli; pakai data dummy.

---

## 6. Kriteria lulus test

Sebelum audit task:

1. Ada test baru/regresi untuk logika yang berubah; semua test terkait lulus.
2. Hasil test (perintah + output) dicatat di bagian `Bukti` audit pasangan — jangan disalin ke dokumen ini.
3. Kontrol keamanan tidak diduplikasi di sini; jalankan [keamanan-checklist.md](./keamanan-checklist.md) untuk perubahan sensitif.
4. Verifikasi manual UI dicatat di [qa-checklist.md](./qa-checklist.md).
