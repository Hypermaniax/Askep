# UI Style

> **Peran dokumen:** Acuan tampilan, state, aksesibilitas, dan teks antarmuka.  
> **Diisi oleh:** agent + user (user menyetujui).  
> **Kapan dipakai:** sebelum dan selama mengerjakan UI.  
> **Jangan:** dikarang. Jika kosong, tanya user. Tanpa UI: tulis `[N/A]`.

**Acuan:** [blueprint.md](./blueprint.md) §6 · [ui-effects.md](./ui-effects.md)

## 1. Sumber acuan

- Mode: **kustom** — editorial/Swiss clean sebagai basis, aksen neo-brutalist, dan sentuhan retro arcade/pixel.
- Library komponen: shadcn/ui (React + Tailwind CSS) dengan komponen NeoBrutalism.dev (registry shadcn, varian Base UI; token di-remap ke tema Askep), Dialog dari shadcn/ui (radix) untuk modal auth, TanStack Query, TanStack Table, React Router.
- Desain / referensi: gaya campuran halaman publik GDGoC IPB (retro arcade/pixel + neo-brutalism + editorial + ilustrasi voxel/isometric); **tidak menyalin aset, logo, font kustom, atau konten** dari referensi.
- Batas penerapan: nuansa arcade/neo-brutalist kuat di **landing publik, login, 404, dan empty state**; area admin (sidebar, tabel, form) tetap bersih dan mudah dibaca.
- Marquee/ribbon **hanya di landing publik**; tidak dipakai di area admin/tabel. Parameter ada di [ui-effects.md](./ui-effects.md).

## 2. Token (mode kustom)

Warna, radius, dan shadow menjadi token CSS variables di `frontend/src/index.css`; komponen memakai token, bukan nilai acak.

| Peran warna | Terang | Gelap |
|-------------|--------|-------|
| background | `#F4F0E6` (krem) | [N/A] — light-only |
| foreground / ink | `#111111` | [N/A] |
| card / surface | `#FFFDF6` | [N/A] |
| primary | `#1D4ED8` (biru elektrik) | [N/A] |
| primary-foreground | `#FFFFFF` | [N/A] |
| secondary / highlight | `#F5C84C` (kuning) | [N/A] |
| secondary-foreground | `#111111` | [N/A] |
| accent | `#DCEEFF` (biru muda) | [N/A] |
| accent-foreground | `#111111` | [N/A] |
| muted | `#E7E1D2` | [N/A] |
| muted-foreground | `#57534E` | [N/A] |
| success | `#2E8B57` | [N/A] |
| warning | `#F5C84C` (teks `#111111`) | [N/A] |
| danger / destructive | `#D64545` | [N/A] |
| border / input | `#111111` | [N/A] |
| ring / focus | `#1D4ED8` | [N/A] |

- Dark mode: **tidak** (light-only untuk MVP).
- Radius: `0.25rem` (tegas, hampir kotak).
- Hard shadow: `4px 4px 0 #111111` (`--shadow-hard`); varian kecil `2px 2px 0 #111111` untuk badge/elemen kecil.
- Font display: **Silkscreen** — logo/wordmark, heading halaman publik, label HUD pendek, angka statistik dashboard.
- Font body: **Plus Jakarta Sans** — body, tabel, form, sidebar, dan teks panjang. Font dimuat lokal via `@fontsource` (nama paket diverifikasi saat task-01), tanpa CDN.
- Font pixel **tidak boleh** dipakai untuk body, isi tabel, label form, atau navigasi sidebar (keterbacaan).
- Skala teks & spacing: default Tailwind; heading publik boleh besar/tebal dengan huruf kapital.
- Pola grid halus (garis tipis `rgba(17,17,17,0.08)`, 24px) hanya boleh di hero/ilustrasi landing, bukan latar tabel.
- Setelah token ada di kode, sumber nilai: `frontend/src/index.css` (dibuat di task-01); hero landing memakai ilustrasi low-poly 3D gedung asrama (Three.js, lazy-loaded, outline ink + palet Askep, menghormati reduced motion) dengan fallback SVG statis di `frontend/src/assets/hero-asrama.svg`; ilustrasi lain berupa aset statis.

## 3. Komponen

- **Tombol:** latar primary/biru atau secondary/kuning, border ink 2px, radius `0.25rem`, hard shadow; hover terangkat halus, press mengecil; focus ring biru terlihat. Tombol destructive memakai merah dengan teks putih.
- **Card/stat card:** permukaan `#FFFDF6`, border ink 2px, hard shadow; sudut tajam. Stat card dashboard boleh memakai angka font pixel + label sans, dengan rolling numbers (lihat `ui-effects`).
- **Badge/status:** warna solid semantik + border ink; teks sans (bukan pixel) agar terbaca; jangan hanya mengandalkan warna.
- **Header & sidebar admin:** bersih, border bawah/kanan 2px ink; menu sans; item aktif berupa blok biru + border/shadow; logo teks `ASKEP` boleh memakai font pixel. Sidebar tetap mengambil pohon menu dari server: grup collapsible (default tertutup kecuali memuat route aktif), grup kosong disembunyikan, item mengikuti izin asrama aktif.
- **Tabel/list:** TanStack Table + DataTable shadcn/ui; header sans semibold, baris hover biru sangat muda/krem, border tipis; tanpa hard shadow di dalam tabel; pagination/filter di URL.
- **Form:** input latar terang, border ink 2px, radius `0.25rem`, focus ring biru; label sans; error merah + teks; tombol submit disabled saat pending. Khusus form auth: input tinggi 44px berlatar krem, toggle tampil/sembunyi password dengan `aria-label` + `aria-pressed`, alert berikon, dan tombol submit tinggi 48px.
- **Dialog/dropdown/toast:** pakai shadcn/ui; dialog/card boleh border ink + hard shadow; transisi default library.
- **Dashboard:** kartu ringkasan ala HUD (label kecil, angka pixel, ikon); tetap mengikuti izin menu & asrama; tidak memakai dekorasi trek/checkerboard di area data.
- **Landing publik (`/`):** header publik bersih (logo teks pixel + navigasi + tombol Masuk/Daftar), hero dengan heading pixel + ilustrasi low-poly 3D gedung asrama (fallback SVG statis), ribbon/marquee kategori, section Kenapa memilih asrama, Pengurus/visi/misi, Berita terbaru & Kegiatan mendatang, CTA. Hanya konten terbit dari API publik.
- **Login/register (`/login`, `/register`):** tampil sebagai dialog modal di atas halaman publik yang digelapkan (overlay ink, tanpa blur) memakai komponen shadcn/ui `Dialog` (radix) di `components/ui/dialog.tsx`, bukan halaman penuh dan bukan `<dialog>` native buatan sendiri. Isi dialog adalah poster split asimetris: panel kiri biru primer berisi wordmark/heading pixel, headline editorial, ilustrasi voxel/isometrik statis `assets/hero-asrama.svg` (tanpa Three.js di auth), label HUD, strip checkerboard `auth-checker`, dua kartu sticker keamanan/peran, dan tombol kembali; panel kanan kartu form bersih border ink + hard shadow dengan `DialogTitle` pixel, `DialogDescription`, divider, input 44px, toggle password, dan link daftar/masuk. Dialog dapat dibuka dari tombol Masuk/Daftar di halaman publik dengan halaman asal tetap di belakang; URL `/login` dan `/register` tetap dapat diakses langsung, berpindah login ↔ register tidak menumpuk history, dan tombol tutup/X/Escape/klik overlay menutup dialog kembali ke halaman asal. Mobile menampilkan form lebih dulu, lalu poster di bawahnya; konten dialog scroll di dalam panel. Tanpa marquee/loop di halaman auth.
- **404/empty state:** latar krem, heading pixel, ilustrasi voxel/isometric; elemen trek/checkerboard/mobil piksel hanya boleh di halaman ini/landing, bukan di halaman data.
- **Marquee/ribbon:** hanya landing; label statis (mis. `BERITA ✦ KEGIATAN ✦ PENDAFTARAN ✦ ASRAMA PUTRA ✦ ASRAMA PUTRI`), harus punya tombol pause/stop dan menghormati `prefers-reduced-motion`; teks tidak boleh menjadi satu-satunya sumber informasi.

Daftar istilah efek animasi, parameter awal, dan contoh prompt ada di [ui-effects.md](./ui-effects.md). Pilih efek yang dipakai di sini atau di task; jangan pasang semuanya.

## 4. State wajib tiap tampilan data

Loading · kosong · error · sukses · disabled · tanpa izin

## 5. Responsif

Target perangkat & breakpoint: mobile-first; utama HP dan desktop; breakpoint default Tailwind (`sm` 640px, `md` 768px, `lg` 1024px, `xl` 1280px). Sidebar menjadi drawer/sheet di layar kecil; hero landing menumpuk vertikal di mobile dan ilustrasi tidak menutupi CTA.

## 6. Aksesibilitas

Target: WCAG 2.2 AA — kontras teks normal 4.5:1, bisa dipakai dengan keyboard, fokus terlihat, input berlabel, informasi tidak hanya lewat warna. Marquee wajib punya kontrol pause/stop dan versi reduced motion (lihat [ui-effects.md](./ui-effects.md) §6). Jangan memakai teks pixel untuk informasi penting yang panjang.

## 7. Teks & brand

- Bahasa UI & sapaan: Bahasa Indonesia; sapaan netral ("Anda")
- Tone: jelas, singkat, ramah; landing publik boleh lebih antusias namun tetap informatif
- Format tanggal / angka / mata uang: tanggal `28 Des 2026` (locale `id-ID`); angka `1.250`; mata uang `Rp1.250.000`; waktu tampil Asia/Jakarta
- Nama & logo (lokasi file): nama "Askep"; wordmark teks `ASKEP` (boleh font pixel); logo belum ada — tampilkan nama teks `[N/A]`
- Tagline publik: gunakan deskripsi faktual (mis. "Portal informasi & manajemen Asrama Kepulauan Riau"); jangan menambah angka, testimoni, atau klaim karangan

Istilah domain ada di glosarium [data-model.md](./data-model.md).

## 8. Larangan

- Tanpa warna/ukuran di luar token atau default library; tanpa gradient, glassmorphism, atau dark mode tanpa keputusan baru.
- Tanpa data, testimoni, logo, atau angka karangan di UI.
- Tanpa pixel font di body, tabel, form, atau sidebar; tanpa marquee/ribbon di area admin.
- Tanpa efek/animasi yang tidak punya fungsi atau tidak menghormati reduced motion (lihat [ui-effects.md](./ui-effects.md)).
- Tanpa menyalin aset/logo/merek dari situs referensi.
