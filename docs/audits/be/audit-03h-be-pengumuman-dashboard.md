# Audit 03h-BE — pengumuman & dashboard (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03h-be](../../tasks/be/task-03h-be-pengumuman-dashboard.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend pengumuman & dashboard berjalan dengan data contoh (buat draft pengumuman → publish → warga baca; dashboard per asrama & semua asrama)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (draft tidak terlihat warga, role tanpa izin tidak dapat angka modul lain, mode Semua Asrama tidak bisa menulis)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Angka dashboard dihitung server-side & mengikuti izin; Super Admin dapat mode semua asrama (baca) dan calon warga melihat status pendaftaran
- [ ] Publish/unpublish pengumuman tercatat di Audit
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
