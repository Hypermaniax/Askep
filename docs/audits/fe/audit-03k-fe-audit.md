# Audit 03k-FE — audit (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03k-fe](../../tasks/fe/task-03k-fe-audit.md)

## 👤 Anda

- [ ] Alur UI audit berjalan dengan data nyata dari API (lakukan aksi sensitif → buka Audit → filter → lihat detail; coba role tanpa izin)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (state kosong, filter panjang, akses langsung `/audit` tanpa izin → state tanpa izin)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Tidak ada tombol mutasi; detail tidak menampilkan PII/secret; filter/pagination berfungsi
- [ ] Menu & route hanya dapat diakses sesuai izin/scope
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi fitur: `frontend/src/features/audit/` (`api.ts`, `query-keys.ts`, `constants.ts`, `schemas.ts`, `utils.ts`, hook `hooks/useAuditList.ts`, komponen `components/AuditManagerView.tsx`, `AuditFilterPanel.tsx`, `AuditTable.tsx`, `AuditDetailDialog.tsx`, test `audit.test.tsx`), halaman tipis `frontend/src/pages/audit/AuditPage.tsx`, dan route `/audit` dengan `RequirePermission menuKode="audit"` di `frontend/src/routes/router.tsx`; placeholder `audit` dihapus dari `routes/placeholder-modules.ts`.
- Integrasi API & state: seluruh data diambil lewat `GET /audit-logs` (`apiClient` cookie + `X-Asrama-Id`) dengan query resmi `from`, `to`, `user_id`, `aksi`, `entitas`, `asrama_id`, `page`, `page_size` (default 20); TanStack Query key memuat scope asrama aktif (`activeAsramaId ?? 'all'`) + parameter filter (`auditKeys.list`); tanpa data dummy, tanpa endpoint/hook mutasi (read-only). Tidak ada mutasi sehingga invalidasi setelah mutasi `[N/A]`; ganti asrama aktif menghapus seluruh cache domain lewat `clearProtectedQueries` di AuthProvider dan query key scope berubah. Respons 401 ditangani api-client/AuthProvider; 403 menjadi `NoAccessState` via `QueryErrorState`; 422 detail server dipetakan ke field filter + alert `Filter audit tidak valid`; 404/5xx/jaringan memakai `QueryErrorState` dengan tombol coba lagi; state loading skeleton, empty `Belum ada audit log`, fetching `Memperbarui data…`, sukses, disabled pagination, dan tanpa izin tersedia. Akses langsung `/audit` tanpa menu `audit` dijaga router dan menampilkan `NoAccessState` tanpa memanggil API.
- Filter, URL & scope: filter tersimpan di URL (`from`, `to`, `user_id`, `aksi`, `entitas`, `asrama_id`, `page`) sehingga bisa di-refresh/back; perubahan filter mereset `page`; tombol **Reset filter** menghapus semua parameter filter + page. Validasi klien mencerminkan backend (`auditFilterSchema`): tanggal `YYYY-MM-DD` valid kalender, tanggal akhir ≥ awal, `user_id`/`asrama_id` UUID valid, `aksi` maks. 80, `entitas` maks. 60 karakter; filter invalid menampilkan error per field + alert dan tidak memanggil API; detail 422 server digabung ke error field. Filter **Aktor** memakai UUID pengguna; **Aksi**/**Entitas** cocok persis sesuai API. Filter asrama hanya dirender/dikirim untuk Super Admin; untuk role asrama query `asrama_id` dari URL diabaikan klien dan server tetap membatasi pada asrama aktif. Super Admin mode Semua Asrama melihat seluruh asrama + baris global (`Global`), dapat memfilter asrama tertentu lewat `asrama_id`, atau memilih asrama aktif di header (badge + alert mode menyesuaikan).
- Tabel & detail: `AuditTable` memakai TanStack Table dengan kolom Waktu (`formatTanggalWaktu` Asia/Jakarta `id-ID`), Aktor (nama + UUID atau fallback `Pengguna tidak ditemukan`/`Tanpa akun`), Asrama (nama atau badge `Global`), Aksi (badge), Entitas (+ `entitas_id`), Ringkasan detail (ringkasan aman dari objek `detail`, tanpa HTML mentah, di-truncate), dan Detail; pagination server memakai `meta.page/page_size/total` dengan tombol Sebelumnya/Berikutnya berstatus disabled serta info `Menampilkan x–y dari z data` (`formatAuditCount` locale `id-ID`). Tidak ada tombol tambah/edit/hapus; satu-satunya aksi baris adalah **Lihat detail** yang membuka dialog read-only (`AuditDetailDialog`, Radix Dialog): menampilkan waktu, aksi, aktor + UUID, asrama + UUID/global, entitas + UUID, ID log, dan JSON detail dalam `<pre>` teks ter-escape; tanpa `dangerouslySetInnerHTML`, tag HTML dari nilai detail tidak dieksekusi/dirender sebagai elemen, dan dialog tertutup otomatis bila scope/filter/halaman berubah lewat `contextKey` sehingga detail asrama sebelumnya tidak tertinggal di UI.
- Aksesibilitas & keamanan: semua input filter memakai `FormField` dengan label eksplisit, `aria-invalid`/`aria-describedby`, error `role="alert"`, tombol detail berlabel konteks, status memperbarui `role="status"`, fokus terlihat dari komponen UI, dialog dapat ditutup lewat tombol Tutup/X/Escape/overlay, tanpa animasi tambahan. UI read-only (tidak ada kontrol mutasi), output server di-escape React, detail hanya ditampilkan sebagai teks, tidak ada token/sesi di localStorage/sessionStorage, request memakai cookie + header asrama, filter `asrama_id` non-Super tidak dikirim dan tidak mempercayai klien (server tetap penegak scope), baris global hanya muncul untuk Super Admin mode Semua Asrama tanpa filter asrama, dan tidak menampilkan email/password/token (aktor hanya nama + UUID; detail mengandalkan sanitasi server berlapis).
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **110 test / 36 file** (baru `features/audit/audit.test.tsx` 7 test: validasi schema/URL/UUID/tanggal/panjang, mapping error 422, ringkasan/label/format, panel filter per izin + perubahan, tabel kolom/ringkasan/tanpa tombol mutasi/klik detail, pagination + empty state, dialog detail teks ter-escape); `npm run e2e` Playwright lulus **51 test** (baru `e2e/audit.spec.ts` 5 test: pengelola filter tanggal/aktor/aksi/entitas + reset + pagination + reset page saat filter + detail aman tanpa script/HTML dan tanpa tombol mutasi; validasi klien UUID/rentang tanggal + error 422 server per field tanpa memuat audit; Super Admin mode Semua Asrama + baris Global + filter asrama + pilih asrama aktif header; role tanpa menu `/audit` melihat state tanpa izin tanpa memanggil API; respons 403 API menjadi state tanpa izin); `npm run build` lulus (peringatan ukuran chunk non-blocking). E2E memakai mock API deterministik; verifikasi manual dengan API nyata tetap item 👤 user. Backend 03k-BE tidak diubah pada task ini (sudah `Pass`).

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
