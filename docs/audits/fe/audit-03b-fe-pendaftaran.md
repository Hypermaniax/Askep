# Audit 03b-FE — pendaftaran warga (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03b-fe](../../tasks/fe/task-03b-fe-pendaftaran.md)

## 👤 Anda

- [ ] Alur UI pendaftaran warga berjalan dengan data nyata dari API (daftar akun → isi pendaftaran → ganti asrama saat pending → pengelola approve/reject)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (asrama tutup pendaftaran tidak muncul, ganti asrama divalidasi ulang, approve/reject oleh pengelola asrama lain/role salah ditolak)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Dropdown asrama hanya yang membuka pendaftaran; ganti asrama hanya saat pending dan error validasi tampil benar
- [ ] Menu calon warga terbatas; halaman pengelola hanya menampilkan pendaftaran asrama aktif
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
