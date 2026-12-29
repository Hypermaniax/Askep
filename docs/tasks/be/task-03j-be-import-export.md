# Task 03j-BE — import/export Excel warga & inventaris (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend import/export Excel warga/penghuni & inventaris: template, validasi per baris all-or-nothing, izin can_import/can_export, batas file/baris, isolasi asrama, audit.  
**Audit:** [`audit-03j-be-import-export.md`](../../audits/be/audit-03j-be-import-export.md)  
**Prasyarat:** task-03c-be · task-03e-be  
**Path:** `backend/internal/modules/impor/`, `backend/internal/export/`  
**Acuan:** blueprint §4.2, §5, §6 · data-model `inventaris`, `users`, `penghuni`, `kamars` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Endpoint unduh template Excel warga/penghuni & inventaris (kolom sesuai data-model; contoh baris)
- [x] 🤖 Import warga/penghuni: parsing `.xlsx`/`.csv` (excelize), validasi per baris (email unik, field wajib, enum, kamar milik asrama, kapasitas kamar), satu transaksi; error → tidak ada data tersimpan + daftar error per baris
- [x] 🤖 Import inventaris: validasi nama, kategori, jumlah > 0, kondisi enum, kamar opsional milik asrama
- [x] 🤖 Export warga/penghuni & inventaris ke `.xlsx` (+ CSV) sesuai filter & asrama aktif
- [x] 🤖 Izin server: import butuh `can_import` menu tujuan (`data_warga`/`inventaris`); export butuh `can_export` menu tujuan; tanpa izin → 403
- [x] 🤖 Batas ukuran file (maks 5 MB) & jumlah baris (maks 2000) ditolak dengan pesan jelas; isolasi asrama: semua baris untuk asrama aktif; kamar/penghuni asrama lain ditolak; Super Admin mengimpor ke asrama yang dipilih
- [x] 🤖 Audit event `*.import` & `*.export` (jumlah baris/sukses/gagal, tanpa PII baris)
- [x] 🤖 Unit/integration test izin, validasi per baris all-or-nothing, isolasi, export hanya data asrama

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint `GET /impor/template?jenis=warga|inventaris`, `POST /impor/warga`, `POST /impor/inventaris`, `GET /export/warga`, `GET /export/inventaris`
- [x] 🤖 Upload multipart dibatasi ukuran; encoding/format file divalidasi; error baris dikembalikan terstruktur

## 3. Peran & izin

- [x] 🤖 Import/export warga mengikuti izin menu `data_warga`; inventaris mengikuti izin menu `inventaris` di asrama aktif
- [x] 🤖 Warga biasa tanpa izin ditolak server (bukan hanya tombol disembunyikan); Super Admin sesuai konteks asrama

## 4. Larangan

- [x] 🤖 Jangan menyerahkan logika izin import/export ke frontend
- [x] 🤖 Jangan menyimpan sebagian data saat ada baris error; jangan proses formula/makro Excel; jangan izinkan import lintas asrama dari nilai kolom file

---

**Done ketika:** Backend import/export Excel warga & inventaris berjalan hanya untuk role berizin, validasi all-or-nothing, isolasi & audit teruji.
