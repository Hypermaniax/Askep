# Audit 03q-FE — berita publik (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03q-fe](../../tasks/fe/task-03q-fe-berita.md)

## 👤 Anda

- [ ] Alur UI kelola berita berjalan dengan data nyata dari API (pengelola buat berita + cover → publish → edit → unpublish → hapus dengan konfirmasi)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (slug bentrok, warga tanpa izin, error 422, cover terlalu besar/format salah)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI; warga tidak melihat menu/aksi kelola

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint internal resmi (bukan `/public/*`); sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Custom hooks `useBeritaList/Detail/Form/Actions` dipakai; query key memuat `asramaId`; invalidasi setelah mutasi & ganti asrama
- [ ] Form, cover, publish/unpublish, hapus konfirmasi, dan state loading/kosong/error/sukses/disabled/tanpa izin terpenuhi; isi berita dirender aman
- [ ] Route `/kelola/berita` terproteksi; warga default tidak melihat menu; Super Admin memilih asrama untuk aksi tulis
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
