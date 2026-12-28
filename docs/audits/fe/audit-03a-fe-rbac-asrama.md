# Audit 03a-FE — asrama, menu, role & akses (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03a-fe](../../tasks/fe/task-03a-fe-rbac-asrama.md)

## 👤 Anda

- [ ] Alur UI asrama, menu, role & akses berjalan dengan data nyata dari API (Super Admin/pengelola membuat asrama → atur role & akses → hide menu → sidebar mengikuti asrama aktif)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (role terkunci tidak bisa edit, menu nonaktif hilang dari sidebar, akses langsung route tanpa izin → state tanpa izin, pindah asrama)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Sidebar pohon grup collapsible & pemilih asrama mengikuti `/me/menus`/keanggotaan; mode Semua Asrama hanya Super Admin; menu Berita mengarah ke `/kelola/berita` dan tidak tampil untuk warga default
- [ ] Halaman role tidak menampilkan `pengaturan.pengguna` sebagai izin role asrama; role terkunci read-only
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
