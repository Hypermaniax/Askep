# Task 03b-BE — pendaftaran warga (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend pendaftaran: calon warga memilih asrama tujuan yang membuka pendaftaran, validasi otomatis syarat + dokumen privat, ganti asrama saat pending, approve/reject transaksi + role warga di asrama tujuan, audit.  
**Audit:** [`audit-03b-be-pendaftaran.md`](../../audits/be/audit-03b-be-pendaftaran.md)  
**Prasyarat:** task-03a-be  
**Path:** `backend/internal/modules/pendaftaran/`  
**Acuan:** blueprint §4.2, §5 · data-model `pendaftarans`, `dokumen_pendaftarans`, `asramas`, `penghuni`, `roles`, `user_roles` · architecture §6–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `pendaftarans`, `dokumen_pendaftarans` + unique partial `(asrama_id, user_id)` status `pending`/`approved` dan `(user_id) WHERE status='pending'`
- [x] 🤖 Submit: asrama tujuan harus aktif & `pendaftaran_dibuka=true`; satu pendaftaran = satu asrama; validasi gender vs `asramas.jenis`, `syarat_asal_daerah`, `wajib_status_pelajar`, kelengkapan `dokumen_wajib`; gagal → 422 tanpa record
- [x] 🤖 Ganti asrama tujuan selama `pending` (validasi ulang seluruh syarat, transaksi); tolak setelah `approved`/`rejected`
- [x] 🤖 Dokumen KTP/KK/kartu pelajar-mahasiswa: MIME asli jpg/png/pdf, maks 5 MB, nama disanitasi, simpan volume privat; unduh hanya pemilik atau role berizin asrama
- [x] 🤖 Approve (transaksi): ubah status, `reviewed_by`/`reviewed_at`, buat `penghuni` aktif, assign role `warga` asrama tujuan; tolak jika bukan `pending` atau sudah ada penghuni aktif
- [x] 🤖 Reject wajib alasan; setelah `rejected` boleh daftar ulang; calon warga hanya bisa melihat/mengubah pendaftarannya sendiri
- [x] 🤖 Audit event `pendaftaran.approve` / `pendaftaran.reject` (tanpa PII dokumen)
- [x] 🤖 Unit/integration test validasi, ganti asrama saat pending, unique partial, transaksi approve, dokumen, isolasi

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint `POST /pendaftaran`, `GET /pendaftaran/saya`, `PATCH /pendaftaran/saya/asrama`, `GET /pendaftaran` (pengelola), `POST /pendaftaran/{id}/approve`, `POST /pendaftaran/{id}/reject`, upload/unduh dokumen
- [x] 🤖 Respons form menyertakan daftar asrama aktif yang `pendaftaran_dibuka=true`; list pengelola filter status & pagination pada asrama aktif

## 3. Peran & izin

- [x] 🤖 List/approve/reject dibatasi izin menu `pendaftaran` di asrama aktif; hanya pendaftaran asrama tsb
- [x] 🤖 Calon warga hanya akses pendaftaran miliknya; Super Admin dapat melihat/mengelola semua asrama sesuai konteks

## 4. Larangan

- [x] 🤖 Jangan kerjakan modul lain di task ini
- [x] 🤖 Jangan percaya validasi syarat dari klien; jangan sajikan dokumen sebagai file statis publik

---

**Done ketika:** Alur pilih asrama → validasi → ganti asrama saat pending → approve/reject → penghuni aktif + role warga berjalan dan teruji.
