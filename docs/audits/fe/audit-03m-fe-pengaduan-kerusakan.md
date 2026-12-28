# Audit 03m-FE — pengaduan & kerusakan (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03m-fe](../../tasks/fe/task-03m-fe-pengaduan-kerusakan.md)

## 👤 Anda

- [ ] Alur UI pengaduan & kerusakan berjalan dengan data nyata dari API (catat temuan → proses → selesai dengan tanggapan; coba akses dengan akun warga)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (warga tidak melihat menu/route ini; foto opsional; error upload tampil jelas)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Hanya pengelola berizin melihat menu/halaman; foto diambil lewat endpoint berizin
- [ ] Status/tanggapan berubah sesuai API; state kosong/error/tanpa izin sesuai
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
