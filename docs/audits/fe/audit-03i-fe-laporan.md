# Audit 03i-FE — laporan & ekspor (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03i-fe](../../tasks/fe/task-03i-fe-laporan.md)

## 👤 Anda

- [ ] Alur UI laporan & ekspor berjalan dengan data nyata dari API (pilih jenis laporan → filter periode → unduh Excel/CSV/PDF)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (role tanpa can_export tidak melihat tombol; filter kosong menampilkan state kosong; format unduhan sesuai)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Tombol unduh mengikuti izin can_export; unduhan benar-benar memanggil endpoint export
- [ ] Super Admin dapat memilih asrama/Semua Asrama; role asrama hanya asramanya
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
