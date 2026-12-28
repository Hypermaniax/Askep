# Audit 03m-BE — pengaduan & kerusakan (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03m-be](../../tasks/be/task-03m-be-pengaduan-kerusakan.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend pengaduan & kerusakan berjalan dengan data contoh (catat temuan → ubah status/tanggapan → foto privat)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (warga 403, kamar asrama lain ditolak, upload salah format/ukuran)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Foto tervalidasi (MIME, ukuran, privat) & warga tanpa akses; kamar asrama lain ditolak
- [ ] Audit event tercatat tanpa PII/secret
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
