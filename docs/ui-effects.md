# UI Effects & Motion — Kamus Istilah

> **Peran dokumen:** Kamus istilah efek animasi UI + contoh prompt ke AI.  
> **Diisi oleh:** agent + user (user memilih efek yang dipakai).  
> **Kapan dipakai:** saat memilih efek di kickoff/ui-style, menulis task UI, atau memberi prompt animasi ke AI.  
> **Sumber kebenaran untuk:** nama istilah efek, arti, kapan dipakai, parameter awal, frasa prompt.  
> **Jangan:** dianggap wajib memakai semua efek; jangan tambah library animasi tanpa keputusan di [blueprint.md](./blueprint.md) §6.

Dokumen ini dipakai agar perintah animasi tidak ditulis samar seperti "animate it". Sebut nama efeknya, targetnya, dan parameternya. Semua efek bersifat opsional; tanpa UI, tandai `[N/A]`.

**Acuan:** [ui-style.md](./ui-style.md) · [blueprint.md](./blueprint.md) · [engineering-prinsip.md](./engineering-prinsip.md)

---

## 1. Keputusan efek produk ini

Catat hanya efek yang benar-benar dipakai. Kosongkan dengan `[N/A]` jika tidak perlu.

| Efek / istilah | Komponen / halaman | Parameter | Keputusan |
|----------------|--------------------|-----------|-----------|
| Transisi default shadcn/ui (dialog, dropdown, toast) | Semua komponen shadcn/ui | default library | dipakai |
| Marquee / ribbon | Landing publik `/` saja (label kategori statis) | loop lambat ±30–40 detik; duplikasi konten dekoratif `aria-hidden`; tombol pause/stop terlihat; `prefers-reduced-motion: reduce` → statis; tanpa library tambahan | dipakai (khusus landing) |
| Hover lift | Tombol/card clickable di desktop (`@media (hover: hover)`) | angkat 2px + hard shadow bertambah; 120–160ms ease-out; tanpa gerak di touch/reduced motion | dipakai |
| Sticker tile hover | Tile poster bento landing "Kenapa memilih asrama?" dan kartu sticker halaman login/register | Desktop `hover: hover` + `min-width: 1024px`; tile miring ±0.6deg → lurus, naik 3px, shadow menguat ke `6px 6px 0 #111111`; 150ms ease-out; tanpa gerak di touch/reduced motion | dipakai |
| Scroll reveal | Grid "Kenapa memilih asrama?" di landing | fade + slide 12px; 360ms cubic-bezier(0.16, 1, 0.3, 1); stagger 40ms/tile (maks 4 tile, total ≤480ms); sekali saat masuk viewport via `IntersectionObserver` (threshold 0.15); fallback langsung tampil; reduced motion instan | dipakai |
| Press scale | Tombol/aksi | scale 0.97; 100–150ms; tanpa scale di reduced motion | dipakai |
| Rolling numbers | Stat card dashboard | 600ms ease-out; `tabular-nums`; sekali saat data tampil; reduced motion → angka final langsung | dipakai |
| Efek kustom lain (shared element, parallax, dll) | — | — | [N/A] — selain scroll reveal landing dan sticker tile hover |

Catatan: tidak ada library animasi tambahan (CSS/Tailwind + komponen shadcn/ui); hormati `prefers-reduced-motion` sesuai §6 (komponen shadcn/ui/Radix sudah menangani reduced motion untuk animasi default; verifikasi saat QA). Marquee wajib memiliki kontrol pause/stop (WCAG 2.2.2) dan tidak boleh memuat satu-satunya informasi penting.

Mode: **halus, fungsional, editorial-arcade** — transisi default library di area admin; aksen arcade (marquee, hover lift, rolling numbers) terbatas sesuai tabel di atas. Dialog login/register memakai komponen shadcn/ui `Dialog` (overlay fade + panel zoom/fade default library, reduced motion mengikuti komponen), tanpa loop/marquee; hanya hover lift tombol/link, press scale, dan sticker tile hover; pola checkerboard `auth-checker` statis. Ilustrasi auth memakai SVG statis (tanpa Three.js). Mode kustom: pakai token di [ui-style.md](./ui-style.md) §2 dan parameter di dokumen ini.

---

## 2. Cara pakai

1. Pilih efek yang punya fungsi jelas: feedback, orientasi, kontinuitas, hierarki, atau status.
2. Salin **frasa prompt** dari tabel ke prompt agent/task, lalu lengkapi target dan parameternya.
3. Catat efek yang dipakai di §1 dan di task terkait.
4. Jangan memakai banyak efek sekaligus di satu tampilan. Mulai dari yang paling penting.
5. Selalu sediakan versi **Reduced motion** (lihat §6).

---

## 3. 24 istilah inti

| No | Istilah (alias) | Arti | Kapan dipakai | Parameter awal | Contoh frasa prompt |
|----|-----------------|------|---------------|----------------|---------------------|
| 01 | **Shared element** (shared element transition, container transform) | Elemen yang sama berpindah/berubah dari satu tampilan ke tampilan lain | Card/thumbnail → halaman detail, galeri → hero | 300–500ms, ease-in-out; hanya untuk elemen yang benar-benar sama | "Pakai shared element dari card ke halaman detail." |
| 02 | **Spring** (spring physics) | Gerak berdasarkan fisika pegas (stiffness, damping, mass/bounce); bisa diinterupsi | Press tombol, toggle, drag release, drawer, popover | UI: duration 0.3–0.4s, bounce 0; playful: bounce 0.15–0.25; jangan untuk warna/opacity | "Pakai spring halus (bounce rendah) untuk dialog dan press tombol." |
| 03 | **Morph** | Bentuk/ukuran/ikon berubah kontinu menjadi bentuk lain | Ikon menu → tutup, play → pause, pill → card, FAB → dialog | 200–400ms, ease-in-out; perubahan bentuk kecil dan terkait | "Morph ikon menu menjadi ikon tutup." |
| 04 | **Stagger** | Item dalam grup mulai berurutan, bukan serentak | List/grid/teks muncul pertama kali | 20–50ms per item; maks 6–8 item terlihat; total ≤400ms; jangan replay saat filter/re-render | "List-nya stagger 40ms, total maksimal 400ms." |
| 05 | **Layout animation** (FLIP) | Perubahan posisi/ukuran elemen saat layout berubah dianimasikan | Filter/sort list, expand row, reorder, item masuk/keluar | 150–300ms, ease-in-out/spring; animasikan transform, bukan width/height/top/left | "Pakai layout animation saat filter/sort list berubah." |
| 06 | **Rolling numbers** (count-up, odometer, animated counter) | Angka bergulir dari nilai lama ke nilai baru | Dashboard metric, saldo, harga, total; count-up saat masuk viewport | 400–900ms ease-out; pakai tabular numerals; jangan terlalu sering | "Rolling numbers untuk total dan statistik, pakai tabular-nums." |
| 07 | **Exit animation** (leave, unmount) | Animasi saat elemen hilang/dismiss | Tutup dialog, dismiss toast, hapus item, pindah halaman | 60–80% durasi enter; exit curve ease-in/accelerate; tetap jaga final state | "Pakai exit animation cepat saat toast/dialog ditutup." |
| 08 | **Reduced motion** | Menghormati preferensi sistem untuk mengurangi gerakan | Semua animasi | Hilangkan geser/scale/spring/parallax; sisakan fade singkat/warna atau instan | "Hormati prefers-reduced-motion: ganti slide/scale dengan fade singkat atau instan." |
| 09 | **Fade & slide** | Muncul/hilang sambil bergeser sedikit | Konten, list, atau notifikasi masuk/keluar | 150–250ms; geser 8–24px; ease-out masuk, ease-in keluar | "Fade + slide up 12px, 200ms ease-out." |
| 10 | **Scale in / pop** | Tumbuh dari sedikit lebih kecil ke ukuran penuh; pop melewati target sedikit | Dialog, badge, kartu, ikon | scale 0.95→1; pop hanya untuk momen kecil; 150–300ms | "Dialog scale 0.95→1 + fade, 250ms." |
| 11 | **Slide from edge** | Panel masuk dari tepi asalnya | Drawer, bottom sheet, sidebar mobile | 250–450ms; exit 60–80% enter; ease-out | "Drawer slide dari kanan 300ms ease-out." |
| 12 | **Crossfade / fade through** | Konten lama memudar lalu konten baru muncul di tempat sama | Ganti tab, konten loading, filter | 150–250ms; fade-through: lama keluar dulu, baru masuk | "Crossfade 150ms saat ganti tab." |
| 13 | **Page / view transition** | Transisi antar halaman/route | Navigasi halaman SPA/MPA | 300–500ms; jangan blokir input; sediakan fallback | "Page transition fade 200ms; reduced motion: instan." |
| 14 | **Accordion / collapse-expand** | Panel membuka/menutup tinggi konten | FAQ, filter, disclosure | 200–350ms ease-out | "Accordion expand 200ms ease-out." |
| 15 | **Press scale / state layer** | Feedback saat kontrol ditekan/klik | Tombol, ikon, item klik | scale 0.97 atau state layer 8–12%; 100–150ms; tampil saat pointer down | "Tombol scale 0.97 saat :active, 120ms." |
| 16 | **Hover lift** | Elemen terasa terangkat saat pointer di atasnya | Card/tile yang clickable (desktop) | 2–4px + shadow halus; 120–200ms; hanya `hover: hover` | "Card hover lift 2px + shadow halus; hanya perangkat hover." |
| 17 | **Ripple** | Lingkaran warna menyebar dari titik klik | Tombol/list item (jika library mendukung) | 300–500ms; ikuti origin klik; reduced motion: fade | "Ripple halus saat klik tombol; hormati reduced motion." |
| 18 | **Toggle / checkbox / switch** | Knob/centang berpindah state | Switch, checkbox, radio, segmented control | 150–200ms; spring snappy; jangan ubah lebar layout | "Switch thumb spring snappy; checkbox centang 150ms." |
| 19 | **Success checkmark / icon swap** | Ikon berubah menjadi centang/status sukses | Save, copy, subscribe, konfirmasi | 200–300ms; morph/scale kecil; sediakan teks/ARIA | "Copy icon morph ke check 200ms." |
| 20 | **Dropdown / popover grow from origin** | Menu/popover tumbuh dari sudut pemicu | Menu, select, popover, tooltip | 150–250ms; scale 0.92–0.95→1 + fade; transform-origin di trigger | "Dropdown scale 0.95→1 dari sudut tombol, 200ms." |
| 21 | **Toast / snackbar** | Notifikasi singkat masuk dari tepi lalu hilang | Sukses/gagal non-blocking, undo | 200–350ms; tampil 4–6s; pause saat hover/focus; exit cepat | "Toast slide dari bawah 250ms; pause saat hover; exit 180ms." |
| 22 | **Skeleton shimmer** | Placeholder berkilau saat data dimuat | Loading list/kartu/dashboard | 1.5–3s loop halus; reduced motion: statis | "Skeleton shimmer halus; reduced motion: placeholder statis." |
| 23 | **Skeleton → content** | Placeholder memudar, konten nyata muncul | Setelah loading selesai | crossfade 150–250ms; layout harus sama | "Crossfade skeleton ke konten di layout yang sama." |
| 24 | **Progress draw / spinner** | Bar/ring terisi sesuai progres; spinner berputar | Upload, proses, loading tak tentu | progress 200–400ms; spinner 600–800ms/putaran linear | "Progress bar 300ms; spinner 600–800ms per putaran." |

---

## 4. Efek lanjutan

Efek di luar 24 istilah inti. Pakai hanya jika relevan.

### 4.1 Micro-interaction & feedback lanjutan

| Efek | Fungsi / kapan | Prompt singkat |
|------|----------------|----------------|
| Focus ring | Indikator fokus keyboard; bukan animasi dekoratif | "Focus-visible ring 2px, kontras ≥3:1, muncul instan." |
| Error shake | Isyarat input ditolak | "Hindari shake bila bisa; pakai teks + ikon error." |
| Attention pulse | Menarik perhatian ke badge/tombol | "Pulse maksimal 3 kali; sediakan kontrol pause bila loop >5 detik." |
| Badge bump | Jumlah notifikasi berubah | "Badge bump 150ms saat angka berubah." |
| Copy confirmation | Ikon copy berubah jadi centang | "Copy icon morph ke check 200ms." |
| Drag lift & drop settle | Item diangkat dan mendarat | "Drag lift dengan shadow, drop settle spring halus." |
| Pull to refresh | Tarik list untuk memuat ulang | "Pull-to-refresh dengan indikator progress." |
| Swipe actions | Geser baris untuk aksi | "Swipe row untuk hapus/edit, dengan akses keyboard." |

### 4.2 Konten & bentuk lanjutan

| Efek | Fungsi / kapan | Prompt singkat |
|------|----------------|----------------|
| Clip-path / mask reveal | Konten terbuka lewat mask atau bentuk | "Reveal gambar dengan clip-path dari bawah." |
| Button-to-dialog morph | Tombol membesar menjadi dialog yang dibuka (gabungan morph + shared element) | "Morph tombol jadi dialog dengan shared element." |
| Chart draw-on | Grafik digambar saat pertama tampil | "Chart draw-on 600ms ease-out sekali." |

### 4.3 Scroll & halaman

| Efek | Fungsi / kapan | Prompt singkat |
|------|----------------|----------------|
| Scroll reveal | Konten muncul saat masuk viewport | "Scroll reveal fade + slide 12px, sekali saja." |
| Scroll-linked progress | Progres mengikuti posisi scroll | "Progress bar mengikuti scroll halaman." |
| Parallax | Layer bergerak dengan kecepatan berbeda | "Parallax hanya desktop; off saat reduced motion." |
| Sticky / pinned | Bagian tetap saat halaman di-scroll | "Section sticky selama animasi berjalan." |
| Scrollytelling | Cerita berubah mengikuti scroll | "Scrollytelling dengan teks dan visual tersinkron." |
| Horizontal scroll section | Scroll vertikal menjadi panel horizontal | "Section horizontal scroll setelah pin." |
| Zoom on scroll | Gambar membesar saat di-scroll | "Zoom gambar halus; sediakan versi statis." |
| Hide-on-scroll header | Header bersembunyi saat scroll turun, muncul saat naik | "Header hide on scroll down, show on scroll up." |
| Scroll snap | Scroll berhenti di item terdekat | "Scroll snap per kartu di mobile." |
| Scroll-driven animation | Animasi dikendalikan posisi scroll | "Pakai animation-timeline: view() dengan fallback statis." |

### 4.4 Ekspresif / dekoratif (hanya jika diminta)

| Efek | Catatan |
|------|---------|
| Magnetic button | Tombol mengikuti kursor dalam radius kecil; hanya desktop, off di reduced motion |
| Cursor follow / glow | Kursor kustom atau glow mengikuti pointer; jangan ganggu keterbacaan |
| 3D tilt | Kartu miring mengikuti pointer; batasi sudut kecil |
| Animated gradient | Gradien bergerak lambat; hindari di area teks |
| Marquee | Teks/logo berjalan; wajib punya pause/stop (WCAG 2.2.2) |
| Typewriter / steps() | Teks muncul per karakter; jangan tunda konten penting |
| Preloader / intro | Hanya bila perlu; jangan menahan akses ke konten |
| Like burst / confetti / particles | Untuk momen langka; sediakan reduced motion |

> Batasi efek dekoratif maksimal 1–2 per halaman dan jangan dipakai di alur utama (login, checkout, form, dashboard operasional).

---

## 5. Durasi, easing, dan spring

### 5.1 Durasi awal

| Kebutuhan | Durasi awal | Catatan |
|-----------|-------------|---------|
| Feedback keyboard / highlight | 0–100ms | Aksi yang sangat sering harus instan/cepat |
| Hover, warna, press | 100–150ms | Lebih lambat terasa lag |
| Toggle, checkbox, perubahan state kecil | 150–200ms | |
| Tooltip, dropdown, popover, tab | 150–250ms | Exit ~30% lebih cepat |
| Accordion / expand | 200–350ms | |
| Dialog, toast | 200–350ms | |
| Drawer / sheet | 300–450ms | Berdasarkan jarak tempuh |
| Page / route transition | 300–500ms | Jangan memblokir input |
| Efek besar / ekspresif | 500–900ms | Jarang, bukan di alur utama |
| Stagger | 20–50ms/item | Total ≤400–500ms |
| Spinner | 600–800ms/putaran | Konstan (linear) |
| Loop shimmer/pulse | 1.5–3s | Halus, tidak menyilaukan |
| **Exit** | **60–80% durasi enter** | Elemen pergi lebih cepat daripada datang |

### 5.2 Easing

| Kebutuhan | Easing | Contoh nilai CSS |
|-----------|--------|------------------|
| Masuk / muncul | ease-out | `cubic-bezier(0.16, 1, 0.3, 1)` |
| Keluar / menghilang | ease-in / accelerate | `cubic-bezier(0.4, 0, 1, 1)` |
| Bergerak di layar | ease-in-out | `cubic-bezier(0.4, 0, 0.2, 1)` |
| Loop / progress / spinner | linear | `linear` |
| Warna / opacity sederhana | ease/ease-out | `cubic-bezier(0.2, 0, 0, 1)` |
| Spring | fisika pegas | lihat §5.3 |

### 5.3 Spring (titik awal)

| Rasa | Konfigurasi awal | Kapan |
|------|------------------|-------|
| Snappy UI | stiffness 300–500, damping 30–38, bounce ~0 | Press, toggle, menu, popover |
| Smooth | duration 0.4–0.45s, bounce 0 | Dialog, sheet, layout, toast |
| Gesture release | duration ~0.5s, bounce ~0.1 | Drag/swipe yang dilepas dengan kecepatan |
| Playful | bounce 0.15–0.25 | Perayaan langka; jangan untuk exit |

Jangan memakai spring untuk opacity/warna; gunakan transisi waktu singkat. Spring harus bisa diinterupsi dari posisi/kecepatan saat ini.

### 5.4 Jarak & skala

- Hover lift: 2–4px; shadow halus.
- Reveal: geser 8–24px; jangan lebih dari 40px.
- Press: scale 0.97 (jangan di bawah 0.9).
- Dialog/sheet: scale 0.95–1 atau slide dari tepi.
- Jangan mulai dari `scale(0)` atau bergerak dari luar layar untuk elemen kecil.

### 5.5 Performa

- Animasikan `transform` dan `opacity`; hindari `width`, `height`, `top`, `left`, `margin`.
- Tulis properti transisi secara eksplisit; jangan `transition: all`.
- Jangan memakai `will-change` terus-menerus; hanya saat animasi relevan.
- Efek yang tidak terlihat (di luar viewport) sebaiknya tidak berjalan.

---

## 6. Reduced motion & aksesibilitas

- Hormati `prefers-reduced-motion` untuk **semua** efek.
- Strategi umum: hilangkan perpindahan/scale/spring/parallax; sisakan fade warna/opacity singkat (≈100–150ms) atau instan.
- Jangan mematikan semua transisi secara global tanpa rencana; state dan umpan balik harus tetap terbaca.
- Konten harus berakhir di **final state** yang benar saat animasi off (tidak tertinggal di `opacity: 0`).
- Fokus dialog/sheet harus pindah segera, jangan menunggu animasi selesai; fokus kembali ke pemicu saat tutup.
- Focus ring keyboard tidak boleh dihilangkan atau dibuat samar; kontras minimal 3:1.
- Hover hanya di `@media (hover: hover)`; aksi hover harus punya padanan keyboard.
- Jangan jadikan gerakan satu-satunya pembawa informasi; sertakan teks, ikon, warna, atau ARIA (`role="status"` untuk toast).
- Tanpa kilatan >3 kali/detik (WCAG 2.3.1).
- Animasi loop yang berjalan otomatis >5 detik dan tampil bersama konten wajib punya kontrol pause/stop/hide (WCAG 2.2.2).
- Animasi tidak boleh memblokir input atau menunda aksi berikutnya.

---

## 7. Contoh prompt siap pakai

```text
Pakai shared element + spring, list-nya stagger 40ms.
```

```text
Dialog: backdrop fade 150ms; panel fade + scale 0.95→1 dalam 250ms ease-out;
exit 180ms; fokus pindah ke dialog saat buka dan kembali ke tombol saat tutup;
reduced motion: fade 150ms tanpa scale.
```

```text
Filter list: layout animation 200ms ease-in-out; item baru fade + slide 8px;
stagger item 35ms dengan total maksimal 400ms; jangan animasi ulang saat re-render.
```

```text
Dashboard: rolling numbers 600ms ease-out untuk metrik;
skeleton shimmer saat loading; reduced motion: angka langsung final dan skeleton statis.
```

Template prompt:

```text
Pakai efek: [istilah].
Target: [komponen/halaman].
Parameter: [durasi / easing / spring / stagger].
Jangan: [hal yang dihindari, mis. parallax, bounce, animasi yang memblokir input].
Reduced motion: [fade 100–150ms / instan tanpa gerak].
```

---

## 8. Checklist sebelum menambah efek

- [ ] Efek punya fungsi jelas (feedback/orientasi/kontinuitas/hierarki/status)?
- [ ] Semakin sering dipakai, semakin cepat/instan?
- [ ] Hanya `transform`/`opacity` (dan properti ringan lain) yang dianimasikan?
- [ ] Exit lebih cepat dari enter?
- [ ] Bisa diinterupsi dan tidak memblokir input?
- [ ] State tetap terbaca tanpa animasi (teks/ARIA/ikon)?
- [ ] Versi reduced motion tersedia?
- [ ] Hover punya padanan keyboard; focus ring terlihat?
- [ ] Tidak ada efek dekoratif di alur utama?
- [ ] Tanpa library animasi baru tanpa persetujuan user?

---

## 9. Larangan

- Jangan menulis prompt samar seperti "animate it" atau "buat lebih hidup" tanpa menyebut efek, target, dan parameter.
- Jangan memakai efek yang tidak punya fungsi di produk.
- Jangan memakai `transition: all`, animasi `width`/`height`/`top`/`left` pada elemen besar, atau `scale(0)`.
- Jangan memaksa parallax, autoplay loop, atau gerakan besar pada pengguna dengan reduced motion.
- Jangan menambah dependency/library animasi tanpa keputusan di [blueprint.md](./blueprint.md) §6.
- Jangan menjadikan animasi satu-satunya feedback atau menyembunyikan konten sampai animasi selesai.

---

## Pemetaan ke dokumen lain

| Dokumen | Isi terkait |
|---------|-------------|
| [ui-style.md](./ui-style.md) | Token warna/spacing, state wajib, aksesibilitas, teks |
| [architecture.md](./architecture.md) | Batas layer dan kontrak implementasi |
| [tasks/](./tasks/README.md) | Instruksi task; catat efek yang dikerjakan |
| [qa-checklist.md](./qa-checklist.md) | Verifikasi manual: efek tidak menghambat & reduced motion |
| [testing.md](./testing.md) | Test otomatis untuk state/kondisi penting |
