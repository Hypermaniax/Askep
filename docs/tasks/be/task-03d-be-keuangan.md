# Task 03d-BE — keuangan (tagihan & pembayaran) (backend)

> **Peran dokumen:** Instruksi kerja task backend. Bukan bukti lulus.

**Tujuan:** Backend keuangan: scheduler tagihan idempoten, warga melihat tagihan & upload bukti privat, pengelola verifikasi/tolak dalam transaksi, audit.  
**Audit:** [`audit-03d-be-keuangan.md`](../../audits/be/audit-03d-be-keuangan.md)  
**Prasyarat:** task-03a-be · task-03c-be  
**Path:** `backend/internal/modules/keuangan/`, `backend/internal/scheduler/`  
**Acuan:** blueprint §4.2, §5 · data-model `tagihans`, `pembayarans`, `penghuni`, `asramas` · architecture §7–§8 · [ui-style.md](../../ui-style.md) · pola wajib [BE](../../patterns/be/_contoh-modul-domain.md)

---

## 1. Data & logika domain

- [x] 🤖 Model GORM + AutoMigrate `tagihans` (unique `(penghuni_id, periode)`) & `pembayarans` (unique partial pending per tagihan)
- [x] 🤖 Scheduler harian in-process (`SCHEDULER_ENABLED`) membuat tagihan untuk penghuni aktif sesuai `periode_tagihan`, `iuran_nominal` (snapshot), `tanggal_jatuh_tempo`; idempoten `ON CONFLICT DO NOTHING`; zona Asia/Jakarta
- [x] 🤖 Warga: lihat tagihan miliknya; upload bukti (jpg/png/pdf, maks 5 MB, MIME asli, privat) hanya tagihan `unpaid` tanpa pembayaran `pending`; status tagihan → `pending_verification`
- [x] 🤖 Pengelola: antrean pending, verify/reject transaksi; verify → pembayaran `verified` + tagihan `paid`; reject → pembayaran `rejected` + tagihan `unpaid` + catatan
- [x] 🤖 Unduh bukti hanya pemilik tagihan atau role berizin di asrama; pembayaran terverifikasi tidak di-hard-delete
- [x] 🤖 Audit event `pembayaran.upload`, `pembayaran.verify`, `pembayaran.reject` (tanpa isi file/secret)
- [x] 🤖 Unit/integration test scheduler idempoten, transisi status, unique pending, isolasi asrama, validasi upload

## 2. Endpoint & kontrak API

- [x] 🤖 Endpoint `GET /tagihan` (warga: miliknya; pengelola: asrama aktif + filter status/periode/warga), `POST /tagihan/{id}/pembayaran` (upload bukti), `GET /pembayaran` (antrean), `POST /pembayaran/{id}/verify`, `POST /pembayaran/{id}/reject`, unduh bukti
- [x] 🤖 Nominal & agregat dihitung server-side; uang integer rupiah

## 3. Peran & izin

- [x] 🤖 Warga hanya melihat tagihan/pembayaran miliknya (`keuangan.tagihan` `can_view`, upload berdasarkan kepemilikan); verifikasi butuh izin menu `keuangan.pembayaran` (`can_manage`)
- [x] 🤖 Super Admin dapat mengakses data semua asrama sesuai konteks; pengelola terbatas asrama aktif

## 4. Larangan

- [x] 🤖 Jangan kerjakan export laporan (task-03i-be) di task ini
- [x] 🤖 Jangan hard-delete pembayaran terverifikasi/tagihan; jangan pakai float untuk uang; jangan tambah payment gateway

---

**Done ketika:** Backend tagihan otomatis idempoten, upload bukti & verifikasi/penolakan dengan transisi status benar, isolasi & izin teruji.
