# Audit 02-FE — auth, role dasar & isolasi asrama (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-02-fe](../../tasks/fe/task-02-fe-auth-tenant.md)

## 👤 Anda

- [ ] Alur UI auth, role dasar & isolasi asrama berjalan dengan data nyata dari API (daftar → masuk → buka profil → ganti password → logout)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (password salah, sesi kedaluwarsa, user multi-asrama memilih asrama)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Form login/daftar/profil & guard route berfungsi; pemilih asrama memanggil endpoint resmi
- [ ] Tidak ada token di localStorage; error 401/403 ditangani dengan benar
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
