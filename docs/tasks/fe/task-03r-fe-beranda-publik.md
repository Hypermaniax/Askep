# Task 03r-FE — beranda publik (frontend)

> **Peran dokumen:** Instruksi kerja task frontend. Bukan bukti lulus.

**Tujuan:** Halaman publik tanpa login: landing `/` (header, hero voxel, ribbon/marquee kategori, berita terbaru, kegiatan mendatang, CTA), `/berita`, `/berita/:slug`, `/kegiatan`; tema kustom editorial-arcade; hooks publik; aksesibilitas.  
**Audit:** [`audit-03r-fe-beranda-publik.md`](../../audits/fe/audit-03r-fe-beranda-publik.md)  
**Prasyarat:** task-03q-be · task-03f-be · task-02-fe  
**Path:** `frontend/src/features/beranda/`, `frontend/src/pages/beranda/`, `frontend/src/routes/`, `frontend/src/assets/`  
**Acuan:** blueprint §4.1, §4.2, §5 · data-model `beritas`, `kegiatans` · architecture §4, §5, §10 · [ui-style.md](../../ui-style.md) · [ui-effects.md](../../ui-effects.md) · task backend 03q-BE & 03f-BE · pola wajib [FE](../../patterns/fe/_contoh-fitur.md)

---

## 1. Integrasi API & state

- [x] 🤖 Semua data lewat endpoint publik resmi (`GET /api/v1/public/berita`, `/public/berita/{slug}`, `/public/kegiatan`, cover); **tidak** memakai endpoint internal atau data dummy
- [x] 🤖 Custom hooks publik (`useBeritaTerbaru`, `useBeritaPublikList`, `useBeritaPublikDetail`, `useKegiatanMendatang`) di `features/beranda/hooks/`; query key `['public', ...]` (tanpa `asramaId`, pengecualian khusus publik)
- [x] 🤖 Tanpa login/header `X-Asrama-Id`; 404 draft/tidak ada ditampilkan sebagai state tidak ditemukan (bukan redirect login); loading/kosong/error/sukses tersedia
- [x] 🤖 Tidak ada cookie/token yang dibaca untuk konten publik; tombol "Ke Dashboard" hanya berdasarkan status auth yang tersedia di klien

## 2. Antarmuka & alur

- [x] 🤖 Layout publik `pages/beranda/` + komponen `features/beranda/`; rute `/`, `/berita`, `/berita/:slug`, `/kegiatan` terdaftar di React Router tanpa guard auth
- [x] 🤖 Landing `/`: header (logo teks ASKEP font pixel, navigasi Beranda/Berita/Kegiatan, tombol Masuk/Daftar atau "Ke Dashboard"), hero dengan heading pixel + deskripsi + CTA + ilustrasi voxel/isometric statis
- [x] 🤖 Ribbon/marquee kategori statis (`BERITA ✦ KEGIATAN ✦ PENDAFTARAN ✦ ASRAMA PUTRA ✦ ASRAMA PUTRI`) **hanya di landing**, punya tombol pause/stop, menghormati `prefers-reduced-motion`, konten penting tetap tersedia tanpa animasi; tanpa library animasi tambahan
- [x] 🤖 Section berita terbaru (kartu: cover, kategori, judul, ringkasan, tanggal, label asrama) dan kegiatan mendatang (tanggal/waktu, nama, lokasi, label asrama) diambil dari API publik; tautan ke `/berita`, `/berita/:slug`, `/kegiatan`
- [x] 🤖 `/berita`: daftar berita terbit dengan filter kategori/asrama (sesuai API), pagination/load more, state kosong/error; `/berita/:slug`: detail aman (tanpa HTML mentah), meta asrama/tanggal/kategori, cover, tombol kembali; 404 state
- [x] 🤖 `/kegiatan`: daftar agenda publik mendatang; state kosong informatif; tidak menampilkan absensi/data warga
- [x] 🤖 Tema mengikuti `ui-style` (token, font, hard shadow, border ink, radius, light-only); ilustrasi voxel/trek/checkerboard hanya di landing/login/404/empty state, tidak mengganggu CTA di mobile; title/description dasar per halaman di-set tanpa library tambahan

- [ ] 👤 Uji alur utama: buka `/` tanpa login → klik berita → detail → kembali → `/kegiatan`; user login melihat "Ke Dashboard"; matikan animasi (reduced motion) & coba tombol pause marquee
- [x] 🤖 Cek [keamanan-checklist.md](../../keamanan-checklist.md) untuk output escaping, tidak ada PII/data internal di halaman publik

## 3. Akses, state & kualitas

- [x] 🤖 Tidak ada aksi admin/kelola di halaman publik; tanpa data/angka/testimoni karangan; hanya konten terbit
- [x] 🤖 Aksesibilitas: keyboard, focus ring terlihat, heading hierarkis, alt gambar bermakna, kontras AA, marquee dapat dijeda & reduced motion
- [x] 🤖 Unit/component test (Vitest) + E2E Playwright: landing, daftar/detail berita, agenda, draft 404, tombol auth; cek reduced motion/pause marquee
- [ ] 👤 Siapkan data contoh terbit & draft untuk verifikasi publik

## 4. Larangan

- [x] 🤖 Jangan menambah library animasi/3D/SEO baru tanpa persetujuan; jangan menyalin aset/logo dari situs referensi
- [x] 🤖 Jangan memakai marquee di area admin; jangan menampilkan berita draft/kegiatan non-publik/created_by/absensi; jangan menampilkan data privat/PII
- [x] 🤖 Jangan mengarahkan error publik ke halaman login atau memaksa auth untuk `/`, `/berita`, `/kegiatan`

---

**Done ketika:** Landing publik dan halaman `/berita`, `/berita/:slug`, `/kegiatan` berjalan tanpa login dengan tema kustom, hanya konten terbit, marquee dapat dijeda, state lengkap, dan test lulus.
