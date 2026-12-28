# Task 03l-BE — manajemen pengguna (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend Manajemen Pengguna khusus Super Admin: list/filter user, buat akun, reset password sementara (revoke sesi), nonaktif/aktif, cabut sesi, lihat keanggotaan; audit; proteksi Super Admin terakhir.  
**Audit:** [`audit-03l-be-manajemen-pengguna.md`](../../audits/be/audit-03l-be-manajemen-pengguna.md)  
**Prasyarat:** task-02-be · task-03a-be  
**Path:** `backend/internal/modules/pengguna/`  
**Acuan:** blueprint §4.1, §4.2, §5 · data-model `users`, `sessions`, `roles`, `user_roles`, `audit_logs` · architecture §6–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [ ] 🤖 Endpoint daftar pengguna (pagination + filter cari nama/email, status aktif, asrama/role) — hanya Super Admin; keanggotaan read-only
- [ ] 🤖 Buat akun baru: nama, email unik, no HP, profil dasar; password awal dibuat sistem (password sementara ditampilkan sekali, tidak plaintext, tidak di-log)
- [ ] 🤖 Reset password: generate password sementara baru, tampilkan sekali, revoke semua sesi user, catat audit tanpa password
- [ ] 🤖 Nonaktifkan/aktifkan akun (`users.is_active`); tidak hard-delete; tolak menonaktifkan Super Admin aktif terakhir; akun nonaktif tidak bisa login & sesi lama di-revoke
- [ ] 🤖 Cabut semua sesi user (revoke `sessions`); menu `pengaturan.pengguna` hanya Super Admin dan tidak dapat diberikan ke role asrama
- [ ] 🤖 Audit event `pengguna.create`, `pengguna.reset_password`, `pengguna.nonaktif`, `pengguna.aktif`, `pengguna.revoke_sessions`
- [ ] 🤖 Unit/integration test akses non-Super Admin ditolak, email unik, reset password revoke sesi, proteksi Super Admin terakhir, user nonaktif ditolak login

## 2. Endpoint & kontrak API

- [ ] 🤖 Endpoint `GET /pengguna`, `POST /pengguna`, `POST /pengguna/{id}/reset-password`, `POST /pengguna/{id}/nonaktif`, `POST /pengguna/{id}/aktif`, `POST /pengguna/{id}/revoke-sessions`; semuanya khusus Super Admin
- [ ] 🤖 Respons password sementara hanya dikirim sekali saat create/reset; tidak pernah tersimpan plaintext

## 3. Peran & izin

- [ ] 🤖 Hanya role global `super_admin` yang boleh mengakses endpoint/menu `pengaturan.pengguna`
- [ ] 🤖 Pengelola asrama tidak bisa membuat/mengubah akun, reset password, atau mencabut sesi user lain; Super Admin tidak dapat menonaktifkan dirinya sendiri jika Super Admin aktif terakhir

## 4. Larangan

- [ ] 🤖 Jangan hard-delete user; jangan izinkan role asrama mendapat `pengaturan.pengguna`
- [ ] 🤖 Jangan menampilkan/menyimpan password sementara di log atau database (hanya hash); jangan biarkan sesi lama tetap aktif

---

**Done ketika:** Backend Manajemen Pengguna super-admin-only berjalan dengan password sementara aman, revoke sesi, nonaktif/aktif, audit, dan proteksi Super Admin terakhir.
