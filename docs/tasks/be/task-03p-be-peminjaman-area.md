# Task 03p-BE — peminjaman area (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend master area & peminjaman area per asrama: pengelola CRUD area & jadwal, validasi jam, deteksi bentrok server-side sebagai peringatan non-blocking, warga read-only jadwal, audit.  
**Audit:** [`audit-03p-be-peminjaman-area.md`](../../audits/be/audit-03p-be-peminjaman-area.md)  
**Prasyarat:** task-03a-be · task-03c-be  
**Path:** `backend/internal/modules/peminjaman/`  
**Acuan:** blueprint §4.2, §5 · data-model `areas`, `peminjaman_areas` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [ ] 🤖 Model GORM + AutoMigrate `areas` (asrama_id, nama, jenis, kapasitas nullable, catatan, is_active) & `peminjaman_areas` (area_id, asrama_id, tanggal, jam_mulai, jam_selesai, peminjam_nama, warga_id nullable, keperluan, status, catatan, created_by)
- [ ] 🤖 CRUD master area per asrama: list filter jenis/status aktif; area dengan riwayat dinonaktifkan (bukan dihapus)
- [ ] 🤖 CRUD peminjaman area oleh pengelola: list filter tanggal/area/status + pencarian; tambah/edit/batal/ubah status (`dijadwalkan`/`selesai`/`dibatalkan`)
- [ ] 🤖 Validasi server: area & warga (jika diisi) satu asrama; `jam_selesai > jam_mulai`; field wajib valid
- [ ] 🤖 Deteksi bentrok: area + tanggal sama, rentang `[jam_mulai, jam_selesai)` overlap dengan peminjaman `dijadwalkan` lain → respons mengembalikan daftar bentrok sebagai peringatan; simpan tetap diizinkan setelah konfirmasi (`confirm=true`); tidak ada unique constraint pemblokir
- [ ] 🤖 Warga: endpoint baca jadwal read-only asrama aktif; tidak bisa membuat/mengubah
- [ ] 🤖 Audit event create/update/cancel area & peminjaman (tanpa PII berlebih)
- [ ] 🤖 Unit/integration test validasi jam, bentrok overlap/tidak, peringatan non-blocking, isolasi asrama, akses warga read-only

## 2. Endpoint & kontrak API

- [ ] 🤖 Endpoint CRUD `/area` (master), CRUD `/peminjaman-area` + filter/pagination; endpoint baca warga untuk jadwal; respons menyertakan `bentrok: []` dan butuh `confirm` untuk simpan saat bentrok

## 3. Peran & izin

- [ ] 🤖 Kelola area & peminjaman butuh `can_view` + `can_manage` menu `peminjaman_area` di asrama aktif
- [ ] 🤖 Warga default hanya `can_view` jadwal read-only; tidak ada alur pengajuan/approval warga; pengelola asrama A tidak bisa melihat/mengubah asrama B

## 4. Larangan

- [ ] 🤖 Jangan memblokir simpan hanya karena bentrok (harus peringatan + konfirmasi)
- [ ] 🤖 Jangan izinkan warga membuat/mengubah peminjaman atau area
- [ ] 🤖 Jangan menghitung bentrok hanya di klien—server tetap menghitung daftar bentrok

---

**Done ketika:** Backend area & peminjaman area berjalan dengan validasi, peringatan bentrok non-blocking, akses warga read-only, isolasi, izin, dan audit.
