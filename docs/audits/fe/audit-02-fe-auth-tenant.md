# Audit 02-FE — auth, role dasar & isolasi asrama (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-02-fe](../../tasks/fe/task-02-fe-auth-tenant.md)

## 👤 Anda

- [x] Alur UI auth, role dasar & isolasi asrama berjalan dengan data nyata dari API (daftar → masuk → buka profil → ganti password → logout)
- [x] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (password salah, sesi kedaluwarsa, user multi-asrama memilih asrama)
- [x] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [x] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [x] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [x] Form login/daftar/profil & guard route berfungsi; pemilih asrama memanggil endpoint resmi
- [x] Tidak ada token di localStorage; error 401/403 ditangani dengan benar
- [x] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [x] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [x] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi fitur: `frontend/src/features/auth/` (API, schema Zod + react-hook-form, hooks list/detail/form/actions, komponen `FormField`, `AuthPageLayout`, `AuthPoster`, `PasswordInput`, `LoginForm`, `RegisterForm`, `ProfileForm`, `ChangePasswordForm`, `ActiveAsramaPicker`, `LogoutButton`), halaman `/login`, `/register`, `/profile`, `/profile/password`, guard `RequireAuth`/`RequireGuest` di `src/routes/guards.tsx`, dan `AuthProvider` di `src/lib/AuthProvider.tsx`. Redesign halaman login/register (2026-12-29): memakai komponen resmi shadcn/ui `Dialog` (radix) di `components/ui/dialog.tsx` yang di-install lewat `npx shadcn@latest add dialog` (dokumentasi dicek di ui.shadcn.com; button kustom tidak ditimpa). Dialog modal tampil di atas halaman publik yang digelapkan (overlay ink, tanpa blur), mendukung fokus/Escape/klik overlay/scroll lock/restore focus dari komponen; URL `/login`/`/register` tetap bisa direct, tombol Masuk/Daftar membuka dialog dengan halaman asal di belakang, dan switch login ↔ register memakai `replace` agar history tidak menumpuk. Isi dialog: poster split asimetris dengan panel biru primer berisi heading pixel, ilustrasi **SVG statis** `assets/hero-asrama.svg` (tanpa Three.js di auth; sudah diverifikasi tidak ada request three pada halaman auth), strip checkerboard `auth-checker`, label HUD, dua kartu sticker sesi aman/akses peran; panel form bersih dengan heading pixel (`DialogTitle`), `DialogDescription`, input 44px, toggle password (`aria-label`/`aria-pressed`), alert berikon, tombol submit dengan loading spinner, tombol tutup X + tombol kembali, dan link footer editorial. Mobile menampilkan form lebih dulu lalu poster; dicek tanpa horizontal overflow pada 360/390/768/1024/1440px. Referensi visual dicatat di `docs/ui-style.md` dan `docs/ui-effects.md`. `api-client.ts` mengirim `X-Asrama-Id` dari asrama aktif, menangani 401 (kecuali login/register) dengan event global, dan tidak pernah menyimpan token di localStorage/sessionStorage (hanya ID asrama aktif `askep.active-asrama`).
- Integrasi API & state: semua panggilan memakai endpoint 02-BE (`/auth/register`, `/auth/login`, `/auth/logout`, `/me`, `/me/password`, `/me/asramas`, `/me/menus`) lewat `apiClient`; TanStack Query key `['auth', ...]`; cache auth/protected dihapus saat logout, ganti password, 401, dan ganti asrama; menu sidebar dirender dari `/me/menus`; error 401 diarahkan ke login, 422 dipetakan ke field, 409/429/5xx memakai pesan yang sesuai; login memakai pesan generik. Super Admin memakai pemilih **Semua Asrama** (mode tanpa `X-Asrama-Id`) tanpa pemilih role; user multi-asrama memilih satu asrama aktif. Test `AuthProvider.test.tsx` dan `api-client.test.ts` mencakup header aktif, 401, ganti asrama, dan Super Admin.
- UI & keamanan: form daftar/masuk/profil/ganti password memakai label, `aria-invalid`, pesan validasi per field, disabled saat submit, loading/error/sukses, fokus terlihat, dan teks Bahasa Indonesia; password tidak di-log; input dinormalisasi; redirect login memakai `state.from` yang divalidasi agar tidak open redirect. Setelah ganti password, sesi server dicabut dan UI kembali ke `/login` dengan pemberitahuan; setelah logout kembali ke `/login`; header publik menampilkan `Profil` + `Ke Dashboard` saat login.
- Rute & dokumentasi: seluruh path link aplikasi memakai bahasa Inggris (`/news`, `/news/:slug`, `/activities`, `/login`, `/register`, `/profile`, `/profile/password`) dan menu seed backend diperbarui ke path Inggris; endpoint API tidak diubah. Referensi route di `docs/architecture.md`, `docs/blueprint.md`, dan dokumen pendukung diselaraskan.
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **44 test / 18 file**; `npm run e2e` Playwright lulus **8 test** (5 beranda publik + 3 auth: alur daftar → masuk → profil → ganti password → login ulang → logout, sesi kedaluwarsa dan multi-asrama `X-Asrama-Id`, serta dialog auth buka/pindah/tutup dari halaman publik); `npm run build` lulus (Vite, peringatan ukuran chunk non-blocking); backend `go test ./...` lulus **234 test / 31 package**, `golangci-lint run ./...` lulus, `gofmt -l .` kosong setelah migrasi menu seed; E2E memakai mock API deterministik, verifikasi manual dengan API nyata tetap item 👤 user. Verifikasi visual desktop/mobile dilakukan via Playwright screenshot dialog `/login` dan `/register` (overlay landing/publik dan direct URL).

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Disetujui user 2026-12-29: auth selesai, lanjut task berikutnya.