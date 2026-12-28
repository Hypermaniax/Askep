# Audit 03l-FE — manajemen pengguna (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03l-fe](../../tasks/fe/task-03l-fe-manajemen-pengguna.md)

## 👤 Anda

- [ ] Alur UI manajemen pengguna berjalan dengan data nyata dari API (buat akun → tampilkan password sementara sekali → reset password → nonaktifkan/aktifkan → cabut sesi)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (menu tidak tampil untuk selain Super Admin; user nonaktif gagal login; Super Admin terakhir tidak bisa dinonaktifkan)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Hanya Super Admin melihat menu/halaman; dialog password sementara tampil sekali dan ditangani aman
- [ ] Aksi reset/nonaktif/revoke berfungsi & meminta konfirmasi; tombol hapus tidak ada
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
