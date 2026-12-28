# Task 03i-BE — laporan & ekspor (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend laporan: rekap penghuni, keuangan, inventaris, absensi kegiatan, tamu per asrama; ekspor Excel/CSV/PDF server-side; izin can_export; Super Admin dapat memilih asrama/semua; audit.  
**Audit:** [`audit-03i-be-laporan.md`](../../audits/be/audit-03i-be-laporan.md)  
**Prasyarat:** task-03c-be · task-03d-be · task-03e-be · task-03f-be · task-03g-be  
**Path:** `backend/internal/modules/laporan/`, `backend/internal/export/`  
**Acuan:** blueprint §4.2, §5, §6 · architecture §3, §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [ ] 🤖 Laporan penghuni: daftar warga/penghuni per asrama + kamar + status (filter periode/status)
- [ ] 🤖 Laporan keuangan: rekap tagihan & pembayaran per periode (total tagihan, terbayar, belum lunas, status verifikasi)
- [ ] 🤖 Laporan inventaris: per kamar/fasilitas umum + kondisi + jumlah
- [ ] 🤖 Laporan absensi kegiatan: rekap per kegiatan (jumlah per status) & daftar hadir
- [ ] 🤖 Laporan tamu: daftar tamu per rentang tanggal
- [ ] 🤖 Ekspor `.xlsx` (excelize), `.csv`, `.pdf` (library PDF Go — verifikasi library resmi saat mulai task); angka & total dihitung server-side
- [ ] 🤖 Semua laporan filter `asrama_id` konteks asrama aktif; Super Admin dapat memilih asrama atau mode "Semua Asrama" (laporan lintas asrama)
- [ ] 🤖 Audit event `laporan.export` per jenis laporan & asrama (tanpa isi data)
- [ ] 🤖 Unit/integration test isi laporan per asrama, mode Super Admin, izin, pembatasan akses

## 2. Endpoint & kontrak API

- [ ] 🤖 Endpoint `GET /laporan/{jenis}` dengan filter periode/tanggal (JSON) dan `GET /laporan/{jenis}/export?format=xlsx|csv|pdf`
- [ ] 🤖 Unduhan on-the-fly; tidak menyimpan file permanen; tidak memuat `password_hash`/path file internal

## 3. Peran & izin

- [ ] 🤖 Butuh `can_view` menu `laporan`; unduhan butuh `can_export` menu `laporan` di asrama aktif
- [ ] 🤖 Role tanpa izin ditolak server; Super Admin dapat memilih asrama/semua asrama

## 4. Larangan

- [ ] 🤖 Jangan kerjakan import/export data warga & inventaris (task-03j-be)
- [ ] 🤖 Jangan menerima `asrama_id` query mentah untuk lintas asrama pada role non-Super Admin

---

**Done ketika:** Lima laporan tersedia di backend dalam Excel/CSV/PDF dengan filter asrama/izin, mode Super Admin, dan audit.
