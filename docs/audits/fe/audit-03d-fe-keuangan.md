# Audit 03d-FE — keuangan (tagihan & pembayaran) (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03d-fe](../../tasks/fe/task-03d-fe-keuangan.md)

## 👤 Anda

- [ ] Alur UI keuangan (tagihan & pembayaran) berjalan dengan data nyata dari API (warga lihat tagihan → upload bukti → pengelola verifikasi (lunas) / tolak → warga upload ulang)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (upload ganda, upload pada tagihan tidak unpaid, tolak wajib catatan, bukti milik warga lain tidak bisa diunduh)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Upload bukti & aksi verifikasi/tolak berfungsi; tombol/opsi sesuai izin; format rupiah & locale benar
- [ ] Warga hanya melihat tagihan/bukti miliknya; bukti proof tidak terekspos lewat URL publik
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
