# Audit 03i-BE — laporan & ekspor (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03i-be](../../tasks/be/task-03i-be-laporan.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend laporan & ekspor berjalan dengan data contoh (unduh tiap jenis laporan Excel/CSV/PDF per asrama & semua asrama (Super Admin))
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (role tanpa can_export ditolak, filter periode kosong, data asrama lain tidak ikut)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Izin `can_export` dicek server; data sensitif tidak masuk laporan; Super Admin dapat memilih asrama/semua asrama
- [ ] Unduhan laporan tercatat di Audit (`laporan.export`)
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
