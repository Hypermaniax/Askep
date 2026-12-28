# Audit 03o-BE — struktur organisasi (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03o-be](../../tasks/be/task-03o-be-struktur-organisasi.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend struktur organisasi berjalan dengan data contoh (pengelola isi pengurus → warga baca struktur asramanya)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (warga/role tanpa izin mutasi ditolak; asrama lain tidak melihat)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Struktur tidak terhubung ke RBAC/role_menus; warga hanya read-only; audit event tercatat
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
