# Audit 03a-FE — asrama, menu, role & akses (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03a-fe](../../tasks/fe/task-03a-fe-rbac-asrama.md)

## 👤 Anda

- [x] Alur UI asrama, menu, role & akses berjalan dengan data nyata dari API (Super Admin/pengelola membuat asrama → atur role & akses → hide menu → sidebar mengikuti asrama aktif)
- [x] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (role terkunci tidak bisa edit, menu nonaktif hilang dari sidebar, akses langsung route tanpa izin → state tanpa izin, pindah asrama)
- [x] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [x] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [x] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [x] Sidebar pohon grup collapsible & pemilih asrama mengikuti `/me/menus`/keanggotaan; mode Semua Asrama hanya Super Admin; menu Berita mengarah ke `/manage/news` dan tidak tampil untuk warga default
- [x] Halaman role tidak menampilkan `pengaturan.pengguna` sebagai izin role asrama; role terkunci read-only
- [x] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [x] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [x] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi fitur: `frontend/src/features/asrama/` (`api.ts`, `query-keys.ts`, `schemas.ts`, `constants.ts`, hooks `useAsramaList`, `useAsramaForm`, `useAsramaActions`, komponen `AsramaTable`, `AsramaFormDialog`), `frontend/src/features/rbac/` (`api.ts`, `query-keys.ts`, `schemas.ts`, `utils.ts`, hooks `useRoleList`, `useRoleMenus`, `useRoleMembers`, `useRoleForm`, `useRoleActions`, `useMenuList`, `useMenuActions`, komponen `RoleTable`, `RoleFormDialog`, `RoleAccessDialog`, `RoleMembersDialog`, `MenuTable`), halaman tipis `pages/asrama/AsramaListPage.tsx`, `pages/rbac/RoleListPage.tsx`, `pages/rbac/MenuListPage.tsx`; route `/settings/dormitories`, `/settings/roles`, `/settings/menus` di `routes/router.tsx`; guard `RequirePermission` di `routes/guards.tsx`; hook bersama `hooks/usePermissions.ts`, `hooks/useActiveAsrama.ts`; helper `lib/form-errors.ts`, `lib/api-errors.ts`, `formatRupiah` di `lib/format.ts`, `apiClient.put` di `lib/api-client.ts`; komponen UI `components/ui/data-table.tsx` (TanStack Table legacy adapter v9 + Table shadcn), `confirm-dialog.tsx`, `query-states.tsx`, `form-field.tsx`, serta `table.tsx`/`textarea.tsx`/`checkbox.tsx`/`switch.tsx`/`separator.tsx` yang di-install via `npx shadcn@latest add` dan di-remap ke token Askep. Form asrama mencakup identitas, jenis, alamat, aturan keanggotaan, iuran, periode/tanggal jatuh tempo, syarat asal daerah, dokumen wajib, serta switch `wajib_status_pelajar`, `pendaftaran_dibuka`, `is_active`.
- Integrasi API & state: seluruh panggilan memakai endpoint resmi 03a-BE (`/asramas`, `/asramas/{id}`, `/asramas/{id}/roles`, `/roles/{id}`, `/roles/{id}/menus`, `/roles/{id}/anggota`, `/roles/{id}/anggota/{userId}`, `/menus`, `/menus/{id}`) lewat `apiClient` dengan cookie dan `X-Asrama-Id`; query key memuat scope asrama aktif (`all` untuk mode Semua Asrama); mutasi menginvalidasi key domain terkait dan cache auth/menu/asrama; ganti asrama memakai mekanisme pembersihan cache existing. Respons 401 ditangani api-client/AuthProvider, 403 menjadi state `Tanpa izin`, 422 dipetakan ke field (termasuk `dokumen_wajib` → `dokumen_wajib_text`), 409/404/5xx memakai pesan yang sesuai. State loading, kosong, error, sukses, disabled, dan tanpa izin tersedia di halaman/dialog.
- Sidebar, izin & keamanan: `InternalSidebarNav` merender pohon `/me/menus` dari server; grup memakai `<details>` (default tertutup kecuali route aktif), grup kosong tidak dirender, dan menu tersembunyi tidak tampil; menu Berita memakai path server `/manage/news` dan tidak tampil untuk warga default. `RequirePermission` menjaga route langsung tanpa izin sebagai state tanpa izin tanpa memanggil API modul. Mode Semua Asrama Super Admin bersifat baca: aksi ubah/hapus asrama, role, anggota, dan toggle menu tidak dirender; membuat asrama hanya untuk Super Admin. Role `is_locked` tidak menampilkan aksi apa pun; `pengaturan.pengguna` difilter dari matriks akses dan aksi non-view menu `audit` dinonaktifkan. Tidak ada tombol hapus menu dan tidak ada token di localStorage/sessionStorage; output dirender sebagai teks React ter-escape.
- Aksesibilitas & format: label eksplisit/`aria-label` pada input, switch, checkbox, dan tombol aksi; fokus terlihat; dialog memiliki `DialogTitle`/`DialogDescription`; format tanggal `id-ID` (`formatTanggal`) dan mata uang `Rp1.250.000` (`formatRupiah`); tombol disabled saat pending; tanpa animasi loop di area admin.
- Test & verifikasi: `npm run lint` (ESLint + Prettier check) lulus; `npm run typecheck` lulus; `npm test -- --run` lulus **53 test / 24 file** (termasuk baru: `InternalSidebarNav.test.tsx`, `data-table.test.tsx`, `features/asrama/schemas.test.ts`, `features/rbac/rbac.test.ts`, `RoleAccessDialog.test.tsx` yang menguji filter `pengaturan.pengguna`, batas audit, dan payload matriks; `RoleTable.test.tsx` untuk role terkunci; `format.test.ts` untuk `formatRupiah`); `npm run e2e` Playwright lulus **11 test** (5 beranda publik + 3 auth + 3 RBAC: alur Super Admin membuat asrama dengan toggle pendaftaran, atur role/akses/anggota, toggle menu Berita sampai hilang dari sidebar; akses langsung `/settings/roles` tanpa izin menampilkan state tanpa izin tanpa request API role; serta klik menu Berita `/manage/news` membuka placeholder modul, bukan 404); `npm run build` lulus (Vite, peringatan ukuran chunk non-blocking). Route placeholder sementara untuk menu FE yang belum diimplementasikan (`routes/placeholder-modules.ts` + `pages/ModulePlaceholderPage.tsx`) dipasang dengan `RequirePermission` agar klik sidebar tidak 404. E2E memakai mock API deterministik; verifikasi manual alur dengan API nyata tetap item 👤 user. Backend tidak diubah pada task ini.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Disetujui user 2026-12-29 setelah uji manual alur FE dan perbaikan path menu/dashboard; user meminta lanjut task berikutnya.
