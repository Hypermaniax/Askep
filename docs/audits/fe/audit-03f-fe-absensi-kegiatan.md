# Audit 03f-FE — absensi kegiatan (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03f-fe](../../tasks/fe/task-03f-fe-absensi-kegiatan.md)

## 👤 Anda

- [ ] Alur UI absensi kegiatan berjalan dengan data nyata dari API (pengelola buat "Yasinan" dengan lokasi/cover/toggle publik → tandai kehadiran → lihat rekap; warga melihat kehadiran sendiri)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (warga belum ditandai, ganti status, warga tidak melihat aksi tandai)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Tampilan pengelola vs warga sesuai izin; warga hanya melihat miliknya; rekap cocok dengan data API; warga tidak melihat toggle publikasi
- [ ] Form kegiatan memiliki lokasi, cover opsional (upload/hapus), toggle `tampil_di_publik` default nonaktif, dan badge publik/internal
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
