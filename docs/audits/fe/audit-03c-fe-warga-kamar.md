# Audit 03c-FE — data warga, kamar & pindah kamar (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03c-fe](../../tasks/fe/task-03c-fe-warga-kamar.md)

## 👤 Anda

- [x] Alur UI data warga, kamar & pindah kamar berjalan dengan data nyata dari API (buat kamar → tempatkan warga → pindah kamar dengan alasan → lihat riwayat → check-out)
- [x] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (kamar penuh, pindah kamar tanpa alasan (tombol/validasi), isolasi data asrama lain)
- [x] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [x] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [x] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [x] Form pindah kamar mewajibkan alasan & menampilkan riwayat mutasi; error kapasitas dari server tampil benar
- [x] List/detail warga & kamar hanya asrama aktif; aksi mengikuti izin menu
- [x] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [x] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [x] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi fitur: `frontend/src/features/kamar/` (`api.ts`, `query-keys.ts`, `constants.ts`, `schemas.ts`; hooks `useKamarList`, `useKamarDetail`, `useKamarForm`, `useKamarActions`; komponen `KamarManagerView`, `KamarTable`, `KamarFormDialog`, `KamarDetailDialog`) dan `frontend/src/features/warga/` (`api.ts`, `query-keys.ts`, `constants.ts`, `schemas.ts`, `utils.ts`, `types.ts`; hooks `useWargaList`, `useWargaDetail`, `useWargaActions`, `useTempatKamarForm`, `usePindahKamarForm`; komponen `WargaManagerView`, `WargaTable`, `WargaDetailDialog`, `TempatKamarDialog`, `PindahKamarDialog`, `WargaStatusBadge`), halaman tipis `pages/kamar/KamarPage.tsx` & `pages/warga/DataWargaPage.tsx`, route `/rooms` (`kamar`) dan `/residents` (`data_warga`) di `routes/router.tsx`, penghapusan kedua placeholder dari `placeholder-modules.ts`, serta hook/helper bersama `hooks/useDebounce.ts` dan `lib/kamar.ts`.
- Integrasi API & state: seluruh data lewat endpoint 03c-BE (`GET/POST /kamars`, `GET/PATCH /kamars/{id}`, `GET /warga?status&kamar_id&q&page&per_page`, `GET /warga/{id}` + `riwayat_mutasi`, `POST /warga/{id}/check-in`, `POST /warga/{id}/check-out`, `POST /warga/{id}/pindah-kamar`) memakai `apiClient` cookie + `X-Asrama-Id`; query key kamar/warga memuat scope asrama (`all` untuk Super Admin) + filter; mutasi kamar/warga menginvalidasi `['kamar']` dan `['warga']` agar kapasitas, daftar penghuni, dan riwayat segar; 401 ditangani api-client/AuthProvider, 403 menjadi state tanpa izin (termasuk seksi penghuni kamar bila tidak punya izin `data_warga`), 422 dipetakan ke field form, 409/422 error server ditampilkan di dialog dengan pesan kontekstual (kamar penuh/tidak aktif/sama). State loading/kosong/error/sukses/disabled/tanpa izin tersedia; mode Semua Asrama dan role baca menyembunyikan aksi tulis.
- Alur UI: halaman Kamar menampilkan kode/keterangan, kapasitas terpakai/sisa (`x / y terisi`, badge sisa/penuh), status aktif, pencarian + filter status + pagination server, form tambah/ubah (RHF+Zod), nonaktifkan/aktifkan dengan konfirmasi, detail kamar dengan penghuni aktif, dan tombol pindah kamar dari daftar penghuni kamar. Halaman Data Warga menampilkan nama/email/akun nonaktif, kamar/belum ditempatkan, status penghuni, tanggal masuk, pencarian + filter status/kamar + pagination server; detail memuat data diri, kamar aktif, tanggal masuk/keluar, riwayat mutasi (asal → tujuan, alasan, pelaku, waktu); aksi Tempatkan kamar (pilih kamar aktif dengan info kapasitas), Pindah kamar (kamar tujuan ≠ kamar asal, alasan wajib 1–1000 karakter, validasi klien + mapping 422 server), Check-out dengan konfirmasi. Kapasitas tidak dihitung klien sebagai penegakan; server tetap memvalidasi.
- Aksesibilitas & keamanan: label/aria-invalid/aria-describedby pada form, dialog shadcn/Radix dengan judul & deskripsi, fokus terlihat, tombol disabled saat pending, tidak ada token di localStorage/sessionStorage, output React ter-escape, daftar kamar/warga hanya scope asrama aktif dari server, aksi tulis disembunyikan tanpa izin manage/ketika mode Semua Asrama, tidak ada hardcode data kamar/warga.
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **65 test / 27 file** (baru: `features/kamar/kamar.test.tsx` untuk schema, utilitas kapasitas, `KamarTable`; `features/warga/warga.test.tsx` untuk schema tempat/pindah, mapping error 409/422/403, `WargaStatusBadge`, `WargaTable`); `npm run e2e` Playwright lulus **16 test** (baru: `e2e/warga-kamar.spec.ts` 3 test — buat 2 kamar, tempatkan warga, pindah kamar dengan alasan wajib, lihat riwayat, mulai pindah dari penghuni kamar, check-out & kapasitas kamar berubah; error "Kamar tujuan sudah penuh." dari server tetap di dialog; mode baca menyembunyikan aksi tulis); `npm run build` lulus (peringatan ukuran chunk non-blocking). E2E memakai mock API deterministik; verifikasi manual dengan API nyata tetap item 👤 user. Backend tidak diubah pada task ini.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user ("lanjut") dan dilanjutkan ke Task 03d-FE pada 2026-12-30.
