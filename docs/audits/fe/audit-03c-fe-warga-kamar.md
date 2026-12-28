# Audit 03c-FE — data warga, kamar & pindah kamar (frontend)

> **Peran dokumen:** Verifikasi task frontend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03c-fe](../../tasks/fe/task-03c-fe-warga-kamar.md)

## 👤 Anda

- [ ] Alur UI data warga, kamar & pindah kamar berjalan dengan data nyata dari API (buat kamar → tempatkan warga → pindah kamar dengan alasan → lihat riwayat → check-out)
- [ ] Perilaku UI sesuai aturan (state, izin, error, validasi) pada kasus normal & batas (kamar penuh, pindah kamar tanpa alasan (tombol/validasi), isolasi data asrama lain)
- [ ] Tidak ada data/aksi asrama atau pengguna lain yang tampil di UI

## 🤖 Agent

- [ ] Mengikuti pola wajib [FE](../../patterns/fe/_contoh-fitur.md) & clean code; lint/format lulus
- [ ] Semua panggilan API memakai endpoint resmi; sesi mengandalkan cookie; 401/403 ditangani ke login/state tanpa izin
- [ ] Form pindah kamar mewajibkan alasan & menampilkan riwayat mutasi; error kapasitas dari server tampil benar
- [ ] List/detail warga & kamar hanya asrama aktif; aksi mengikuti izin menu
- [ ] Menu/aksi tersembunyi sesuai izin asrama aktif (bukan pengganti penegakan server)
- [ ] State wajib (loading, kosong, error, sukses, disabled, tanpa izin), aksesibilitas dasar, dan format `id-ID` terpenuhi
- [ ] Test frontend/E2E terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan terkait UI lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
