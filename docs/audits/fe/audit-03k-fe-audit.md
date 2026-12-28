# Audit 03k-FE — audit (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03k-fe](../../tasks/fe/task-03k-fe-audit.md)

## 👤 Anda

- [ ] Alur UI audit berjalan dengan data nyata dari API (lakukan aksi sensitif → buka Audit → filter → lihat detail; coba role tanpa izin)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (state kosong, filter panjang, akses langsung `/audit` tanpa izin → state tanpa izin)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Tidak ada tombol mutasi; detail tidak menampilkan PII/secret; filter/pagination berfungsi
- [ ] Menu & route hanya dapat diakses sesuai izin/scope
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
