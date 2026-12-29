# Audit 03e-FE — inventaris & fasilitas (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03e-fe](../../tasks/fe/task-03e-fe-inventaris.md)

## 👤 Anda

- [x] Alur UI inventaris & fasilitas berjalan dengan data nyata dari API (tambah inventaris per kamar, tambah fasilitas umum, edit kondisi, hapus dengan konfirmasi)
- [x] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (kamar tidak tersedia/fasilitas umum, validasi jumlah, role tanpa izin tidak melihat aksi mutasi)
- [x] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [x] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [x] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [x] Filter lokasi/kondisi/search & pagination berjalan; badge kondisi tampil benar
- [x] Form tambah/edit/hapus sesuai izin; error validasi server tampil
- [x] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [x] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [x] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi fitur: `frontend/src/features/inventaris/` (`api.ts`, `query-keys.ts`, `constants.ts`, `schemas.ts`; hooks `useInventarisList`, `useKamarOptions`, `useInventarisForm`, `useInventarisActions`; komponen `InventarisManagerView`, `InventarisTable`, `InventarisFormDialog`, `InventarisKondisiBadge`), halaman tipis `frontend/src/pages/inventaris/InventarisPage.tsx`, route `/inventory` (`menuKode="inventaris"`) di `frontend/src/routes/router.tsx`, serta penghapusan placeholder `inventory` dari `routes/placeholder-modules.ts`.
- Integrasi API & state: seluruh data lewat endpoint resmi 03e-BE (`GET /inventaris?kamar_id&lokasi&kategori&kondisi&q&sort&page&per_page`, `GET /inventaris/kamars`, `POST /inventaris`, `PATCH /inventaris/{id}`, `DELETE /inventaris/{id}`) memakai `apiClient` cookie + `X-Asrama-Id`; query key memuat scope asrama aktif (`all` untuk Super Admin) dan seluruh filter; mutasi menginvalidasi `['inventaris']` (list ikut segar); 401 ditangani api-client/AuthProvider, 403 menjadi `QueryErrorState` tanpa izin, 422 dipetakan per field (`kamar_id`, `nama`, `kategori`, `jumlah`, `kondisi`, `catatan`) lewat `applyApiFieldErrors` dan dialog tetap terbuka; error hapus/409/5xx menampilkan pesan kontekstual; state loading/kosong/error/sukses/disabled/tanpa izin tersedia.
- Antarmuka & alur: tabel TanStack Table dengan badge kondisi (Baik hijau, Rusak ringan kuning, Rusak berat merah), kolom barang/kategori/catatan, lokasi (`Kamar {kode}` / `Fasilitas umum`), jumlah terformat `id-ID` (`unit`), aksi Ubah/Hapus dengan konfirmasi; filter lokasi, kategori, kondisi, pencarian (debounce 300 ms) dan pagination server tersimpan di URL; mode Semua Asrama menampilkan nama asrama pada kolom lokasi dan menyembunyikan aksi tulis; mode baca menampilkan alert dan menyembunyikan Tambah/Ubah/Hapus. Form tambah/edit memilih lokasi `Fasilitas umum`/`Kamar`, memuat opsi kamar aktif hanya untuk asrama aktif (loading/error/empty state), field nama, kategori (datalist), jumlah ≥1, kondisi, catatan; payload mengirim `kamar_id: null` untuk fasilitas umum sehingga inventaris kamar dapat dipindahkan ke fasilitas umum.
- Aksesibilitas & keamanan: label eksplisit `FormField` + `aria-invalid`/`aria-describedby`, error field `role="alert"`, dialog shadcn/Radix dengan judul/deskripsi, tombol disabled saat pending, fokus terlihat, output React ter-escape, tidak ada token di localStorage/sessionStorage, opsi kamar berasal dari endpoint server yang dibatasi asrama aktif (UI tidak bisa memilih kamar asrama lain), aksi mutasi disembunyikan tanpa `can_manage`/mode Semua Asrama dan server tetap penegak utama.
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **75 test / 29 file** (baru: `features/inventaris/inventaris.test.tsx` untuk schema lokasi kamar/umum, jumlah minimal, mapping form, parse filter, tabel + badge + aksi sesuai izin); `npm run e2e` Playwright lulus **23 test** (baru: `e2e/inventaris.spec.ts` 4 test — CRUD inventaris kamar & fasilitas umum + filter lokasi/kondisi/kategori/pencarian + edit kondisi + hapus dengan konfirmasi; filter kategori + pagination; error validasi 422 tampil di field tanpa menutup dialog; mode baca menyembunyikan aksi tulis); `npm run build` lulus (peringatan ukuran chunk non-blocking). E2E memakai mock API deterministik; verifikasi manual dengan API nyata tetap item 👤 user. Backend tidak diubah pada task ini.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user ("lanjut") dan dilanjutkan ke Task 03f-FE pada 2026-12-30.
