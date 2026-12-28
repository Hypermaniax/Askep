# Audit 03j-FE — import/export Excel warga & inventaris (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03j-fe](../../tasks/fe/task-03j-fe-import-export.md)

## 👤 Anda

- [ ] Alur UI import/export Excel warga & inventaris berjalan dengan data nyata dari API (import file valid, import file error (tidak ada data masuk), export, coba role tanpa izin)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (file salah format/ukuran, daftar error per baris panjang, tombol tidak muncul tanpa izin)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Tombol hanya muncul dengan izin can_import/can_export; dialog menampilkan error per baris tanpa data parsial
- [ ] Export memakai endpoint resmi dan mengikuti filter aktif
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
