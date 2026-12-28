# Audit 03p-BE — peminjaman area (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03p-be](../../tasks/be/task-03p-be-peminjaman-area.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend peminjaman area berjalan dengan data contoh (buat area → catat peminjaman → input jadwal overlap → peringatan → simpan tetap; warga baca jadwal)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (jam selesai ≤ mulai ditolak, overlap dengan status dibatalkan tidak memblokir, kamar/area asrama lain ditolak)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Deteksi bentrok dilakukan server; peringatan non-blocking; jam tidak valid ditolak
- [ ] Warga hanya read-only; audit event tercatat tanpa PII berlebih
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
