# Audit 03g-FE — buku tamu (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03g-fe](../../tasks/fe/task-03g-fe-buku-tamu.md)

## 👤 Anda

- [ ] Alur UI buku tamu berjalan dengan data nyata dari API (catat tamu masuk → isi jam keluar → filter tanggal)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (jam keluar lebih awal ditolak, warga dituju opsional, filter kosong)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [x] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [x] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [x] Form tamu masuk/keluar & filter tanggal berfungsi; error validasi waktu tampil
- [x] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [x] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [x] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi fitur: `frontend/src/features/tamu/` (`api.ts`, `query-keys.ts`, `constants.ts`, `schemas.ts`, `utils.ts`; hooks `useTamuList`, `useTamuWargaOptions`, `useTamuForm`, `useTamuActions`; komponen `TamuManagerView`, `TamuTable`, `TamuFormDialog`, `TamuCheckOutDialog`), halaman tipis `frontend/src/pages/tamu/TamuPage.tsx`, route `/guest-book` (`menuKode="buku_tamu"`) di `frontend/src/routes/router.tsx`, penghapusan placeholder `guest-book` dari `routes/placeholder-modules.ts`, dan helper `formatTanggalWaktu` (zona Asia/Jakarta, label WIB) di `frontend/src/lib/format.ts`.
- Integrasi API & state: seluruh data lewat endpoint resmi 03g-BE (`GET /tamu?tanggal_dari&tanggal_sampai&page&per_page`, `GET /tamu/warga`, `POST /tamu`, `PATCH /tamu/{id}`) memakai `apiClient` cookie + `X-Asrama-Id`; query key memuat scope asrama aktif (`all` untuk Super Admin) + filter/pagination dan opsi warga per scope; mutasi create/checkout menginvalidasi `['tamu']` sehingga tabel dan opsi warga segar; 401 ditangani api-client/AuthProvider, 403 menjadi state tanpa izin, error validasi 422 dipetakan per field (`nama`, `no_hp`, `asal`, `tujuan`, `warga_id`, `catatan`, `waktu_keluar`) lewat `applyApiFieldErrors`, error 422 dengan detail menampilkan pesan ringkas di alert + pesan field, error lain memakai `describeApiError`; state loading/kosong/error/sukses/disabled/tanpa izin tersedia.
- Antarmuka & alur: pengelola dengan `can_manage` menu `buku_tamu` pada asrama aktif mendapat tombol **Catat tamu** (dialog: nama, nomor HP, asal, tujuan, warga dituju opsional dari `/tamu/warga` warga aktif asrama aktif, catatan) dan aksi per baris **Isi jam keluar** / **Ubah jam keluar** (dialog `datetime-local` + catatan, pratinjau waktu masuk, tombol simpan dinamis). Tabel menampilkan nama + nomor HP (+ nama asrama di mode Semua Asrama), asal, tujuan, warga dituju (`Tidak ada` bila kosong), jam masuk, jam keluar (`Belum keluar` bila belum diisi), dan aksi; pagination 10 baris. Filter **Dari tanggal**/**Sampai tanggal** tersimpan di URL (`tanggal_dari`, `tanggal_sampai`, `page`), tombol **Reset filter**, rentang terbalik ditolak di klien dengan alert `Filter tanggal tidak valid` tanpa memanggil API, dan state kosong `Belum ada tamu`. Mode Semua Asrama dan mode baca (`!can_manage`) menyembunyikan/disable aksi tulis, menampilkan alert penjelasan serta teks `Hanya lihat` di kolom aksi.
- Validasi & konversi waktu: nomor HP divalidasi pola `+?[0-9][0-9\s-]*` dengan 8–15 digit sesuai backend; field wajib nama/asal/tujuan/no HP dan batas panjang 120/120/2000/30/2000 karakter; form check-out menolak waktu keluar sebelum waktu masuk dengan pesan `Waktu keluar tidak boleh sebelum waktu masuk.`; nilai `datetime-local` dikonversi ke ISO UTC saat PATCH dan waktu dari API dikonversi ke waktu lokal browser untuk prefill; tampilan tabel memakai zona Asia/Jakarta (`30 Des 2026, 09.00 WIB`).
- Aksesibilitas & keamanan: seluruh input memakai `FormField` dengan label eksplisit, `aria-invalid`/`aria-describedby`, error field `role="alert"`; dialog shadcn/Radix berjudul/deskripsi dan tidak bisa ditutup saat pending; tombol disabled saat pending; output React ter-escape (tujuan/catatan `whitespace-pre-line` tanpa HTML mentah); tidak ada token di localStorage/sessionStorage; data difilter server per asrama aktif dan aksi mutasi hanya untuk `can_manage` pada asrama aktif (server tetap penegak utama); Super Admin mode Semua Asrama hanya baca.
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **85 test / 31 file** (baru: `features/tamu/tamu.test.tsx` 5 test untuk schema form & nomor HP, validasi waktu keluar/default dialog, konversi datetime lokal & label opsi warga, parse filter tanggal, tabel + aksi sesuai izin, state kosong); `npm run e2e` Playwright lulus **29 test** (baru: `e2e/tamu.spec.ts` 3 test — pengelola catat tamu dengan warga + assert payload tanpa `waktu_masuk`, isi jam keluar ditolak bila sebelum masuk lalu sukses, ubah jam keluar prefill, filter tanggal + empty state + rentang terbalik + reset; catat tamu tanpa warga, validasi nomor HP klien, error 422 server tampil di field tanpa menutup dialog; mode baca menyembunyikan aksi catat/jam keluar); `npm run build` lulus (peringatan ukuran chunk non-blocking). E2E memakai mock API deterministik; verifikasi manual dengan API nyata tetap item 👤 user. Backend tidak diubah pada task ini.

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
