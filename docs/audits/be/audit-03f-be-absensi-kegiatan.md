# Audit 03f-BE — absensi kegiatan (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03f-be](../../tasks/be/task-03f-be-absensi-kegiatan.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend absensi kegiatan berjalan dengan data contoh (buat kegiatan dengan lokasi/cover/toggle publik → tandai kehadiran beberapa warga → rekap → warga baca miliknya → agenda publik `/public/kegiatan`)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (warga belum ditandai, ubah status, warga asrama lain ditolak, warga mencoba menandai)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Unik per (kegiatan, warga) & validasi status terbukti; warga hanya menerima kegiatan asramanya & absensi miliknya (read-only)
- [ ] `tampil_di_publik` default false; endpoint publik hanya kegiatan publik mendatang lintas asrama berlabel asrama, tanpa PII/absensi/created_by; cover non-publik 404; rate limit
- [ ] Perubahan kegiatan/absensi (termasuk toggle publik) tercatat di Audit
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
