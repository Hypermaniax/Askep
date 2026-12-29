# Audit 03h-FE — pengumuman & dashboard (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03h-fe](../../tasks/fe/task-03h-fe-pengumuman-dashboard.md)

## 👤 Anda

- [ ] Alur UI pengumuman & dashboard berjalan dengan data nyata dari API (pengelola buat pengumuman draft → publish → warga baca; lihat dashboard sesuai asrama)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (draft tidak tampil ke warga, widget tanpa izin tidak tampil, mode Semua Asrama hanya untuk Super Admin)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [x] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [x] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [x] Pengumuman draft tidak tampil ke warga; toggle publish sesuai izin
- [x] Dashboard menyesuaikan asrama/izin; mode Semua Asrama hanya Super Admin; calon warga melihat status pendaftaran
- [x] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [x] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [x] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi pengumuman: `frontend/src/features/pengumuman/` (`api.ts`, `query-keys.ts`, `constants.ts`, `schemas.ts`, `utils.ts`; hooks `usePengumumanList`, `usePengumumanForm`, `usePengumumanActions`; komponen `PengumumanManagerView`, `PengumumanCard`, `PengumumanFormDialog`, `PengumumanStatusBadge`, `PengumumanActionError`), halaman tipis `frontend/src/pages/pengumuman/PengumumanPage.tsx`, route `/announcements` (`menuKode="pengumuman"`) di `frontend/src/routes/router.tsx`, serta penghapusan placeholder `announcements` dari `routes/placeholder-modules.ts`.
- Implementasi dashboard: `frontend/src/features/dashboard/` (`api.ts`, `query-keys.ts`, `utils.ts`; hooks `useDashboard`; komponen `DashboardView`, `DashboardCalonView`, `DashboardMetricGrid`), `frontend/src/pages/dashboard/DashboardPage.tsx` diganti dari placeholder menjadi pemilih view berdasarkan status keanggotaan asrama (calon warga vs anggota), memakai `GET /dashboard` resmi.
- Integrasi API & state pengumuman: seluruh data lewat endpoint resmi 03h-BE (`GET /pengumuman?page&per_page`, `POST /pengumuman`, `PATCH /pengumuman/{id}`, `DELETE /pengumuman/{id}`, `POST /pengumuman/{id}/publish`, `POST /pengumuman/{id}/unpublish`) memakai `apiClient` cookie + `X-Asrama-Id`; query key memuat scope asrama aktif (`all` untuk Semua Asrama) + pagination; mutasi create/edit/publish/unpublish/delete menginvalidasi `['pengumuman']`; 401 ditangani api-client/AuthProvider, 403 menjadi state tanpa izin, 422 dipetakan per field (`judul`, `isi`) lewat `applyApiFieldErrors` + alert ringkas, 409 publish/unpublish menampilkan pesan server (`Pengumuman sudah terbit.`/`Pengumuman belum terbit.`) di alert aksi; state loading/kosong/error/sukses/disabled/tanpa izin tersedia.
- Antarmuka pengumuman: pengelola (`can_manage` menu `pengumuman` pada asrama aktif) mendapat tombol **Buat pengumuman**, form tambah/edit (judul maks 160, isi maks 10000; pengumuman baru otomatis draf), tombol **Terbitkan**/**Jadikan draf** per kartu (aria-label per judul, disabled saat pending), **Ubah**, dan **Hapus** dengan `ConfirmDialog`; badge `Terbit`/`Draf`, metadata pembuat + tanggal `id-ID` + `published_at`, nama asrama di mode Semua Asrama, konten ditampilkan sebagai teks `whitespace-pre-line` tanpa HTML mentah, pagination 10 kartu. Warga/view-only dan mode Semua Asrama hanya melihat daftar tanpa aksi tulis; backend memfilter draf untuk non-manager sehingga draf tidak pernah tampil ke warga. Mode baca/Semua Asrama menampilkan alert penjelasan.
- Integrasi & antarmuka dashboard: `GET /dashboard` tanpa data dummy; mode `asrama` menampilkan badge asrama aktif + kartu ringkasan dari field yang dikirim server; mode `semua_asrama` (hanya dikembalikan backend untuk Super Admin) menampilkan total agregat + kartu per asrama; kartu hanya dirender untuk field yang ada (`pendaftaran_pending`, `penghuni_aktif`, kamar terpakai/kapasitas + kamar aktif/penghuni berkamar, `tagihan_belum_lunas` dengan keterangan cakupan `pribadi`/`asrama`, `pembayaran_pending`, `inventaris_rusak`, `kegiatan_terdekat`), sehingga widget tanpa izin menu tidak tampil; jika tidak ada field, tampil state kosong `Belum ada ringkasan`. Super Admin memilih asrama/Semua Asrama lewat `ActiveAsramaPicker` header; scope query key berubah + cache dibersihkan AuthProvider saat ganti asrama; header `X-Asrama-Id` dikirim otomatis oleh `apiClient`.
- Dashboard calon warga: memakai `GET /dashboard` mode `calon_warga`; menampilkan status `pending` (`Menunggu`/alert Menunggu persetujuan), `approved` (`Disetujui`/Pendaftaran disetujui), `rejected` (`Ditolak`/alert alasan penolakan), `catatan` pendaftaran, `reviewed_at`, atau state `Belum ada pendaftaran` + tautan `/registrations`; tautan `/profile` tersedia. `DashboardPage` menunggu `asramasLoading`, menangani `asramasError` via `QueryErrorState`, dan menampilkan `NoAccessState` bila `/dashboard` 403.
- Aksesibilitas & keamanan: form pengumuman memakai `FormField` (label eksplisit, `aria-invalid`/`aria-describedby`, error `role="alert"`), dialog shadcn/Radix berjudul/deskripsi dan terkunci saat pending, tombol aksi berlabel per item, kartu `<article aria-label>` + heading; output React ter-escape (isi pengumuman berupa teks, bukan `dangerouslySetInnerHTML`) dan diuji dengan payload `<b>`/`<script>`; token tidak disimpan di localStorage/sessionStorage; aksi tulis hanya dirender untuk `can_manage` pada asrama aktif, mode Semua Asrama read-only, dan server tetap penegak utama; angka dashboard berasal dari server (bukan hitungan klien).
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **90 test / 33 file** (baru: `features/pengumuman/pengumuman.test.tsx` 2 test schema + kartu/aksi/escaping; `features/dashboard/dashboard.test.tsx` 3 test builder metrik hanya field tersedia, format kamar/tagihan, grid menyembunyikan widget & state kosong); `npm run e2e` Playwright lulus **38 test** (baru: `e2e/pengumuman.spec.ts` 3 test — pengelola buat draf → ubah → terbitkan → jadikan draf → hapus, warga hanya melihat terbit tanpa aksi, validasi klien + 422 field; `e2e/dashboard.spec.ts` 6 test — pengelola kartu sesuai izin server, Super Admin agregat semua asrama lalu memilih asrama, calon warga pending/approved/rejected/belum mendaftar; `e2e/pendaftaran.spec.ts` mock `/dashboard` disesuaikan agar alur calon memakai endpoint baru); `npm run build` lulus (peringatan ukuran chunk non-blocking). E2E memakai mock API deterministik; verifikasi manual dengan API nyata tetap item 👤 user. Backend tidak diubah pada task ini.

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
