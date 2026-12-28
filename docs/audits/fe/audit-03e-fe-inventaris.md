# Audit 03e-FE — inventaris & fasilitas (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03e-fe](../../tasks/fe/task-03e-fe-inventaris.md)

## 👤 Anda

- [ ] Alur UI inventaris & fasilitas berjalan dengan data nyata dari API (tambah inventaris per kamar, tambah fasilitas umum, edit kondisi, hapus dengan konfirmasi)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (kamar tidak tersedia/fasilitas umum, validasi jumlah, role tanpa izin tidak melihat aksi mutasi)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Filter lokasi/kondisi/search & pagination berjalan; badge kondisi tampil benar
- [ ] Form tambah/edit/hapus sesuai izin; error validasi server tampil
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
