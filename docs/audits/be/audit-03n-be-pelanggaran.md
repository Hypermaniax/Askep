# Audit 03n-BE — pelanggaran & tata tertib (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03n-be](../../tasks/be/task-03n-be-pelanggaran.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend pelanggaran & tata tertib berjalan dengan data contoh (pengelola catat pelanggaran → warga baca miliknya)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (warga lain tidak terlihat, warga mutasi 403, warga asrama lain ditolak)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Warga dipaksa hanya membaca baris miliknya; mutasi warga ditolak
- [ ] Audit event tercatat tanpa PII berlebih; pengelola lintas asrama ditolak
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
