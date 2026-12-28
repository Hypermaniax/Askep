# Audit Board — Askep

> **Peran dokumen:** Aturan audit; satu audit per task.  
> **Diisi oleh:** agent (bagian 🤖 & Bukti) + user (bagian 👤 & Pass/Fail).  
> **Kapan dipakai:** setelah setiap task.  
> **Jangan:** dijadikan instruksi kerja — instruksi ada di [`tasks/`](../tasks/README.md).

Daftar dan status ada di [index task](../tasks/README.md) (satu tempat saja).

Konvensi: setiap task fitur punya pasangan audit di `be/` (backend) dan/atau `fe/` (frontend) sesuai lapisan yang dikerjakan. Task yang hanya FE (mis. `03r-FE` beranda publik, karena endpoint publik sudah ada di modul BE) cukup punya audit FE. Audit task shared (00, 01, 04) berada di root folder ini.

## Format

Lihat [`_template-audit.md`](./_template-audit.md).

## Aturan

1. Isi setelah task selesai, bukan sebelum.
2. Agent hanya mencentang item 🤖 dan mengisi Bukti. Item 👤 dan Pass/Fail milik user.
3. Bukti: perintah + hasil test, log, screenshot, URL, atau ID record. Test yang tidak dijalankan ditulis "tidak dijalankan" + alasan.
4. Jika `Fail`: catat penyebab, perbaiki di task yang sama, lalu audit ulang. Riwayat Fail jangan dihapus.
5. Task dilewati: tulis `N/A (alasan)`, disetujui user.
6. Jangan menaruh secret atau data pribadi di bukti.
7. Untuk list/CRUD, buktikan filter, pagination, empty state, dan akses bila relevan.
8. Audit tidak menyalin ulang daftar checklist lain: rujuk [testing.md](../testing.md), [keamanan-checklist.md](../keamanan-checklist.md), dan [qa-checklist.md](../qa-checklist.md), lalu catat bukti yang relevan untuk task ini.
