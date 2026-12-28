# Audit 03r-FE — beranda publik (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03r-fe](../../tasks/fe/task-03r-fe-beranda-publik.md)

## 👤 Anda

- [ ] Alur publik berjalan dengan data nyata dari API tanpa login (`/` → `/berita` → detail → `/kegiatan`; tombol Masuk/Daftar; user login melihat "Ke Dashboard")
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (berita/kegiatan non-publik tidak tampil, berita draft 404, data kosong, error jaringan)
- [ ] Tampilan sesuai ui-style: tema krem/biru/kuning/ink, font pixel untuk display saja, hard shadow/border, responsif mobile; marquee hanya di landing, dapat dijeda, reduced motion bekerja

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format/typecheck lulus
- [ ] Semua panggilan memakai endpoint `/public/*` lewat `apiClient`; custom hooks publik ada; query key `['public', ...]`; tanpa endpoint internal/PII/draft
- [ ] Rute publik tidak dijaga auth; `/kelola/berita` tetap terproteksi; halaman publik tanpa aksi admin
- [ ] Tema/token, font lokal, ilustrasi statis, dan efek (hover lift, rolling numbers bila ada) sesuai ui-style/ui-effects; tanpa library animasi tambahan
- [ ] Aksesibilitas: keyboard, focus ring, heading hierarkis, alt, kontras, marquee pause/reduced motion, state loading/kosong/error/404
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
