# Audit 03b-FE — pendaftaran warga (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03b-fe](../../tasks/fe/task-03b-fe-pendaftaran.md)

## 👤 Anda

- [x] Alur UI pendaftaran warga berjalan dengan data nyata dari API (daftar akun → isi pendaftaran → ganti asrama saat pending → pengelola approve/reject)
- [x] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (asrama tutup pendaftaran tidak muncul, ganti asrama divalidasi ulang, approve/reject oleh pengelola asrama lain/role salah ditolak)
- [x] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [x] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [x] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [x] Dropdown asrama hanya yang membuka pendaftaran; ganti asrama hanya saat pending dan error validasi tampil benar
- [x] Menu calon warga terbatas; halaman pengelola hanya menampilkan pendaftaran asrama aktif
- [x] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [x] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [x] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi fitur: `frontend/src/features/pendaftaran/` (`api.ts`, `query-keys.ts`, `schemas.ts`, `constants.ts`, `utils.ts`; hooks `usePendaftaranSaya`, `usePendaftaranList`, `usePendaftaranForm`, `useChangeAsramaForm`, `usePendaftaranActions`; komponen `PendaftaranCalonView`, `CalonDashboardView`, `PendaftaranForm`, `ChangeAsramaSection`, `PendaftaranDokumenList`, `PendaftaranStatusBadge`, `PendaftaranManagerView`, `PendaftaranTable`, `PendaftaranDetailDialog`, `RejectPendaftaranDialog`), halaman tipis `pages/pendaftaran/PendaftaranPage.tsx`, route `/registrations` di `routes/router.tsx` (placeholder menu Pendaftaran dihapus), dan Dashboard calon warga di `pages/dashboard/DashboardPage.tsx` yang menampilkan status pendaftaran.
- Integrasi API & state: seluruh data lewat endpoint 03b-BE (`GET /pendaftaran/saya`, `POST /pendaftaran` multipart, `PATCH /pendaftaran/saya/asrama`, `GET /pendaftaran?status&page&per_page`, `POST /pendaftaran/{id}/approve`, `POST /pendaftaran/{id}/reject`, `GET /pendaftaran/dokumen/{id}`) memakai `apiClient` cookie + `X-Asrama-Id`; key TanStack Query memuat scope asrama (`all` untuk Super Admin) + filter; mutasi menginvalidasi `['pendaftaran']`; ganti asrama aktif membersihkan cache lewat mekanisme auth existing. Respons 401 ditangani api-client/AuthProvider, 403 menjadi state tanpa izin, 422 dipetakan ke field form (termasuk `dokumen_*` → `dokumen.<jenis>`, field data diri ditampilkan di bagian data diri, error syarat asrama baru ditampilkan pada ganti asrama), 409/5xx memakai pesan error. State loading/kosong/error/sukses/disabled/tanpa izin tersedia.
- Alur UI: form calon warga menampilkan data diri dari profil (read-only + tautan `/profile`), dropdown asrama yang hanya berasal dari API `pendaftaran_dibuka=true` (filter defensif; asrama tutup tidak dirender), detail syarat/iuran/aturan asrama, upload dokumen wajib sesuai `dokumen_wajib` dengan validasi MIME/ukuran 5 MB di klien dan error per field; status calon menampilkan badge pending/approved/rejected, alasan penolakan, riwayat, daftar dokumen dengan unduh blob privat, serta aksi ganti asrama hanya saat pending. Pengelola melihat daftar dengan filter status di URL, pagination server (meta total/per_page), detail pendaftar + dokumen, setujui dengan konfirmasi, dan tolak wajib alasan; mode Semua Asrama dan role `can_view` saja bersifat baca (aksi tulis disembunyikan) dan backend tetap penegak utama.
- Aksesibilitas & keamanan: label/aria-invalid/aria-describedby pada field, dialog Radix dengan judul/deskripsi, fokus terlihat, tombol disabled saat pending, tidak ada token di localStorage/sessionStorage, output React ter-escape, dokumen privat diunduh lewat fetch berizin (`apiClient.download` → blob/object URL, bukan URL statis), tidak ada daftar asrama hardcode. Hint form asrama diperjelas agar `dokumen_wajib` memakai kode `ktp`/`kk`/`kartu_pelajar` yang didukung validasi server.
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **58 test / 25 file** (baru: `features/pendaftaran/pendaftaran.test.tsx` untuk schema, mapping 422, format ukuran, dan komponen daftar dokumen; `lib/api-client.test.ts` ditambah test unduh blob/error); `npm run e2e` Playwright lulus **13 test** (baru: `e2e/pendaftaran.spec.ts` 2 test — calon warga memilih asrama terbuka, validasi dokumen, submit multipart, ganti asrama saat pending, status di Dashboard, dan route terlarang; pengelola filter status, pagination, detail dokumen, setujui, tolak dengan alasan); `npm run build` lulus (peringatan ukuran chunk non-blocking). E2E memakai mock API deterministik; verifikasi manual dengan API nyata tetap item 👤 user. Backend tidak diubah pada task ini.
- Perbaikan pasca-Pass (2026-12-30): form hanya mengirim dokumen yang masih diwajibkan asrama terpilih sehingga field dokumen lama (mis. `BANYAK`) tidak ikut terkirim; respons 422 tanpa `details` kini menampilkan pesan server (mis. "Ukuran atau format file tidak valid."). Unit test ditambah (`collectDokumenUploads`), total menjadi 66 test; E2E pendaftaran 2 test lulus ulang.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user ("lanjut") dan dilanjutkan ke Task 03c-FE pada 2026-12-30.
