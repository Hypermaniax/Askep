# Audit 03l-BE — manajemen pengguna (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03l-be](../../tasks/be/task-03l-be-manajemen-pengguna.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend manajemen pengguna berjalan dengan data contoh (Super Admin buat akun → reset password → nonaktif → cabut sesi)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (role asrama akses 403, Super Admin terakhir ditolak dinonaktifkan, email duplikat, user nonaktif gagal login)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Hanya Super Admin yang bisa mengakses; menu `pengaturan.pengguna` tidak dapat diberikan ke role asrama
- [ ] Password sementara ditampilkan sekali, tidak di-log; reset/nonaktif revoke semua sesi; audit tanpa password
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
