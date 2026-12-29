# Audit 03d-FE — keuangan (tagihan & pembayaran) (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03d-fe](../../tasks/fe/task-03d-fe-keuangan.md)

## 👤 Anda

- [x] Alur UI keuangan (tagihan & pembayaran) berjalan dengan data nyata dari API (warga lihat tagihan → upload bukti → pengelola verifikasi (lunas) / tolak → warga upload ulang)
- [x] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (upload ganda, upload pada tagihan tidak unpaid, tolak wajib catatan, bukti milik warga lain tidak bisa diunduh)
- [x] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [x] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [x] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [x] Upload bukti & aksi verifikasi/tolak berfungsi; tombol/opsi sesuai izin; format rupiah & locale benar
- [x] Warga hanya melihat tagihan/bukti miliknya; bukti proof tidak terekspos lewat URL publik
- [x] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [x] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [x] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi fitur: `frontend/src/features/keuangan/` (`api.ts`, `query-keys.ts`, `constants.ts`, `schemas.ts`, `utils.ts`; hooks `useTagihanList`, `usePembayaranList`, `useUploadBuktiForm`, `useKeuanganActions`; komponen `WargaTagihanView`, `TagihanManagerView`, `TagihanTable`, `TagihanDetailDialog`, `TagihanPembayaranList`, `PembayaranManagerView`, `PembayaranTable`, `PembayaranDetailDialog`, `UploadBuktiDialog`, `RejectPembayaranDialog`, `TagihanStatusBadge`, `PembayaranStatusBadge`), halaman tipis `pages/keuangan/TagihanPage.tsx` & `pages/keuangan/PembayaranPage.tsx`, route `/finance/bills` (`keuangan.tagihan`) dan `/finance/payments` (`keuangan.pembayaran`) di `routes/router.tsx`, penghapusan kedua placeholder dari `placeholder-modules.ts`, serta helper bersama `lib/download.ts` dan `formatUkuranBerkas` di `lib/format.ts`.
- Integrasi API & state: seluruh data lewat endpoint 03d-BE (`GET /tagihan?status&periode&warga&page&per_page`, `POST /tagihan/{id}/pembayaran` multipart `file` + `catatan`, `GET /pembayaran?status&periode&warga&page&per_page`, `POST /pembayaran/{id}/verify`, `POST /pembayaran/{id}/reject` body `{catatan}`, `GET /pembayaran/{id}/bukti` blob) memakai `apiClient` cookie + `X-Asrama-Id`; query key memuat scope asrama (`all` untuk Super Admin) + filter; mutasi menginvalidasi `['keuangan']` sehingga daftar tagihan, antrean pembayaran, dan riwayat langsung segar; 401 ditangani api-client/AuthProvider, 403 menjadi state tanpa izin, 422 dipetakan ke field (`file`/`catatan`), 409/422 ditampilkan dengan pesan server/kontekstual (upload ganda, tagihan tidak unpaid, catatan wajib). State loading/kosong/error/sukses/disabled/tanpa izin tersedia; mode Semua Asrama dan role baca menyembunyikan aksi verifikasi/tolak.
- Alur UI: `/finance/bills` memilih tampilan berdasarkan izin: warga melihat tagihan & bukti miliknya saja (server memfilter `user_id`), filter periode, kartu tagihan (nominal `Rp`, jatuh tempo `id-ID`), status, riwayat pembayaran lengkap dengan alasan penolakan & catatan, unduh bukti berizin, serta upload PDF/JPG/PNG maks 5 MB via dialog (validasi tipe/ukuran di klien + batas ditampilkan; tombol upload hanya untuk tagihan `unpaid` tanpa pembayaran pending). Pengelola melihat daftar tagihan semua warga asrama aktif dengan filter status/periode/warga (URL), pagination server, detail tagihan + riwayat pembayaran + unduh bukti + tautan ke antrean pembayaran. `/finance/payments` menampilkan antrean pembayaran (default `pending`, filter status/periode/warga), detail bukti dengan unduh blob privat, aksi Verifikasi dengan konfirmasi dan Tolak dengan catatan wajib (validasi klien + 422 field), pesan sukses, serta daftar ter-update setelah aksi.
- Aksesibilitas & keamanan: label/aria-invalid/aria-describedby pada form, dialog shadcn/Radix dengan judul/deskripsi, fokus terlihat, tombol disabled saat pending, tidak ada token di localStorage/sessionStorage, output React ter-escape, bukti diunduh lewat request berizin (`apiClient.download` → blob), tidak ada URL file publik, tidak ada perhitungan total uang di klien (nominal & status dari server), aksi verifikasi/tolak tersembunyi tanpa `can_manage`/mode Semua Asrama dengan server tetap penegak utama.
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **72 test / 28 file** (baru: `features/keuangan/keuangan.test.tsx` untuk schema upload/tolak, mapping error 409/422/403, badge status, daftar riwayat + unduh bukti); `npm run e2e` Playwright lulus **19 test** (baru: `e2e/keuangan.spec.ts` 3 test — warga melihat tagihan + riwayat penolakan, validasi upload, submit multipart, status berubah menunggu verifikasi, filter periode, route pembayaran ditolak; pengelola filter tagihan, detail + unduh bukti, verifikasi lunas, tolak dengan catatan wajib, filter status ditolak; mode baca menyembunyikan aksi verifikasi/tolak); `npm run build` lulus (peringatan ukuran chunk non-blocking). E2E memakai mock API deterministik; verifikasi manual dengan API nyata tetap item 👤 user. Backend tidak diubah pada task ini.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user ("lanjut") dan dilanjutkan ke Task 03e-FE pada 2026-12-30.
