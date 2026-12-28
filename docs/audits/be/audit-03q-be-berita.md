# Audit 03q-BE — berita publik (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03q-be](../../tasks/be/task-03q-be-berita.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend berita berjalan dengan data contoh (buat draft + cover → publish → tampil di `/public/berita` & `/public/berita/{slug}` → unpublish → hilang dari publik)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (slug bentrok, akses asrama lain, warga tanpa izin, draft/tidak terbit, cover non-terbit)
- [ ] Data tidak bocor ke asrama/pengguna lain atau publik (tanpa PII/created_by/draft)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus; semua akses DB lewat GORM tanpa raw SQL
- [ ] Model/migrasi/constraint (slug unik, index publik) & validasi server-side terbukti (bukti: test/QA)
- [ ] CRUD, publish/unpublish, cover privat, dan audit `berita.*` berjalan; isolasi asrama & izin `berita` ditegakkan
- [ ] Endpoint publik hanya GET + rate limit, hanya berita terbit lintas asrama berlabel asrama, DTO tanpa `created_by`/PII; cover non-terbit 404
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
