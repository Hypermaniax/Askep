# Audit 03j-BE — import/export Excel warga & inventaris (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03j-be](../../tasks/be/task-03j-be-import-export.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend import/export Excel warga & inventaris berjalan dengan data contoh (unduh template → import file valid/error → export data asrama)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (file salah format/terlalu besar, baris invalid → tidak ada data masuk, role tanpa izin 403, kamar asrama lain)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Izin `can_import`/`can_export` dicek server untuk kedua modul; import all-or-nothing + error baris terbukti
- [ ] Validasi file (format, ukuran, jumlah baris) & isolasi asrama terbukti; import/export tercatat di Audit
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
