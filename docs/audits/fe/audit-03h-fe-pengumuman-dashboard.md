# Audit 03h-FE — pengumuman & dashboard (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03h-fe](../../tasks/fe/task-03h-fe-pengumuman-dashboard.md)

## 👤 Anda

- [ ] Alur UI pengumuman & dashboard berjalan dengan data nyata dari API (pengelola buat pengumuman draft → publish → warga baca; lihat dashboard sesuai asrama)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (draft tidak tampil ke warga, widget tanpa izin tidak tampil, mode Semua Asrama hanya untuk Super Admin)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Pengumuman draft tidak tampil ke warga; toggle publish sesuai izin
- [ ] Dashboard menyesuaikan asrama/izin; mode Semua Asrama hanya Super Admin; calon warga melihat status pendaftaran
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
