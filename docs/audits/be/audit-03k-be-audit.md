# Audit 03k-BE — audit (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03k-be](../../tasks/be/task-03k-be-audit.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend audit berjalan dengan data contoh (lakukan aksi sensitif → tampil di `GET /audit-logs` → filter/pagination)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (role tanpa izin 403, pengelola asrama A tidak melihat baris asrama B, detail tidak memuat secret)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Aksi sensitif utama yang sudah ada tercatat (termasuk toggle publik kegiatan); berita publish/unpublish/delete diverifikasi di audit-03q-be; detail tanpa PII/secret; tidak ada endpoint mutasi
- [ ] Scope audit role asrama & Super Admin terbukti; filter/pagination berjalan
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
