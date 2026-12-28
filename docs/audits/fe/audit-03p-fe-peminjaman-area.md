# Audit 03p-FE — peminjaman area (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03p-fe](../../tasks/fe/task-03p-fe-peminjaman-area.md)

## 👤 Anda

- [ ] Alur UI peminjaman area berjalan dengan data nyata dari API (buat area "Lapangan" → catat peminjaman → input jadwal overlap (muncul peringatan, tetap bisa simpan) → warga lihat jadwal)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (bentrok memunculkan dialog konfirmasi; jam tidak valid ditolak; warga tidak melihat aksi mutasi; area nonaktif tidak dapat dipilih)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Dialog peringatan bentrok menampilkan jadwal bertabrakan dan tetap bisa simpan setelah konfirmasi; warga read-only
- [ ] Validasi jam/area tampil; data asrama lain tidak terlihat
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
