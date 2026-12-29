# Audit 03f-FE — absensi kegiatan (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03f-fe](../../tasks/fe/task-03f-fe-absensi-kegiatan.md)

## 👤 Anda

- [ ] Alur UI absensi kegiatan berjalan dengan data nyata dari API (pengelola buat "Yasinan" dengan lokasi/cover/toggle publik → tandai kehadiran → lihat rekap; warga melihat kehadiran sendiri)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (warga belum ditandai, ganti status, warga tidak melihat aksi tandai)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [x] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [x] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [x] Tampilan pengelola vs warga sesuai izin; warga hanya melihat miliknya; rekap cocok dengan data API; warga tidak melihat toggle publikasi
- [x] Form kegiatan memiliki lokasi, cover opsional (upload/hapus), toggle `tampil_di_publik` default nonaktif, dan badge publik/internal
- [x] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [x] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [x] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi fitur: `frontend/src/features/kegiatan/` (`api.ts`, `query-keys.ts`, `constants.ts`, `schemas.ts`, `utils.ts`; hooks `useKegiatanList`, `useKegiatanDetail`, `useKegiatanCover`, `useKegiatanForm`, `useKegiatanActions`; komponen `KegiatanManagerView`, `KegiatanWargaView`, `KegiatanTable`, `KegiatanFormDialog`, `KegiatanDetailManager`, `KegiatanDetailWarga`, `DaftarHadir`, `AbsensiRekap`, `KegiatanPublikasiBadge`, `KehadiranStatusBadge`, `CoverPreview`), halaman tipis `frontend/src/pages/kegiatan/KegiatanPage.tsx` & `KegiatanDetailPage.tsx`, route `/activity-attendance` dan `/activity-attendance/:id` (`menuKode="absensi_kegiatan"`) di `frontend/src/routes/router.tsx`, serta penghapusan placeholder `activity-attendance` dari `routes/placeholder-modules.ts`.
- Integrasi API & state: seluruh data lewat endpoint resmi 03f-BE (`GET /kegiatan?tanggal_dari&tanggal_sampai&q&tampil_di_publik&page&per_page`, `GET /kegiatan/{id}`, `POST/PATCH/DELETE /kegiatan`, `POST/DELETE /kegiatan/{id}/cover`, `GET /kegiatan/{id}/cover`, `PUT /kegiatan/{id}/absensi/{userId}`) memakai `apiClient` cookie + `X-Asrama-Id`; query key memuat scope asrama aktif (`all` untuk Super Admin) + filter/detail/cover; mutasi menginvalidasi `['kegiatan']` sehingga daftar, detail, rekap, dan cover segar; 401 ditangani api-client/AuthProvider, 403/404 menjadi state tanpa izin/tidak ditemukan, 422 dipetakan per field (`nama`, `tanggal`, `waktu_mulai`, `waktu_selesai`, `lokasi`, `deskripsi`) lewat `applyApiFieldErrors`, error 409 hapus berabsensi dan 422 cover menampilkan pesan server; state loading/kosong/error/sukses/disabled/tanpa izin tersedia.
- Antarmuka & alur: pengelola (`isSuperAdmin || canManage('absensi_kegiatan')`) mendapat `/activity-attendance` dengan tabel kegiatan (tanggal/waktu `id-ID`, badge publikasi `Tampil di publik`/`Internal`, lokasi, nama asrama di mode Semua Asrama), pencarian + filter publikasi + pagination tersimpan di URL, form tambah/edit (nama, tanggal, waktu mulai/selesai opsional dengan validasi selesai ≥ mulai, lokasi, deskripsi, cover opsional, toggle **Tampil di publik** default nonaktif), hapus dengan konfirmasi (409 kegiatan berabsensi tetap membuka dialog + pesan server). Cover memakai input JPG/PNG/PDF maks 5 MB divalidasi di klien, pratinjau lokal untuk file terpilih, pratinjau cover tersimpan diambil sebagai blob berizin (`apiClient.download`, object URL di-revoke), dan tombol Hapus cover; path privat tidak dirender di URL/HTML. Detail pengelola menampilkan info kegiatan, cover, rekap server (total/hadir/izin/sakit/alpa/belum ditandai + daftar belum ditandai), dan daftar warga aktif dengan tombol status Hadir/Izin/Sakit/Alpa (`aria-pressed`, `aria-label` per nama, disabled saat pending, pesan sukses `role="status"` + error), mode Semua Asrama read-only.
- Tampilan warga: daftar kartu kegiatan asrama aktif + badge status kehadiran sendiri (`Hadir`/`Izin`/`Sakit`/`Alpa`/`Belum ditandai`) dan detail read-only berisi status kehadiran sendiri tanpa rekap/daftar warga/aksi tandai/toggle publikasi; langsung membuka detail kegiatan asrama lain ditolak server dan ditampilkan state error/izin.
- Aksesibilitas & keamanan: label eksplisit `FormField` + `aria-invalid`/`aria-describedby`, error field `role="alert"`, dialog shadcn/Radix dengan judul/deskripsi, tombol disabled saat pending, fokus terlihat, output React ter-escape (deskripsi `whitespace-pre-line` tanpa HTML mentah), tidak ada token di localStorage/sessionStorage, cover diakses lewat endpoint berizin/public sesuai backend, aksi kelola/absensi disembunyikan tanpa `can_manage`/mode Semua Asrama dan server tetap penegak utama, tidak ada agenda publik di halaman internal.
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **80 test / 30 file** (baru: `features/kegiatan/kegiatan.test.tsx` untuk schema kegiatan/cover/waktu/urutan, default publikasi nonaktif, mapping form, parse filter publikasi, tabel + badge + aksi sesuai izin, badge kehadiran + rekap server, daftar hadir mode baca); `npm run e2e` Playwright lulus **26 test** (baru: `e2e/kegiatan.spec.ts` 3 test — pengelola membuat Yasinan dengan cover + toggle publik, filter publikasi, detail + rekap, tandai Hadir/Izin/Sakit dan ganti status, hapus cover, tolak hapus 409 berabsensi, hapus kegiatan tanpa absensi; warga melihat daftar + status kehadiran sendiri + detail read-only tanpa aksi kelola; validasi klien waktu selesai < mulai dan error 422 server tampil di field tanpa menutup dialog); `npm run build` lulus (peringatan ukuran chunk non-blocking). E2E memakai mock API deterministik; verifikasi manual dengan API nyata tetap item 👤 user. Backend tidak diubah pada task ini.

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
