# Audit 03o-FE — struktur organisasi (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03o-fe](../../tasks/fe/task-03o-fe-struktur-organisasi.md)

## 👤 Anda

- [ ] Alur UI struktur organisasi berjalan dengan data nyata dari API (pengelola isi pengurus → tampil di akun warga asrama tsb; tidak tampil di asrama lain)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (warga tidak melihat tombol mutasi; urutan tampil sesuai; state kosong/loading/error)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Pengelola mendapat aksi CRUD, warga read-only; urutan pengurus sesuai data
- [ ] Tidak ada tautan/klaim bahwa jabatan memberi izin sistem
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
