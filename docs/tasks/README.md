# Task Board — Askep

> **Peran dokumen:** Peta task, status, dan cara menambah task.  
> **Diisi oleh:** agent + user.  
> **Kapan dipakai:** di awal sesi, sebelum dan selama mengerjakan task.  
> **Jangan:** dijadikan spesifikasi produk.

**Path kode:** `backend/` dan `frontend/` (blueprint §7)

Konvensi: task fitur dipecah per lapisan di folder `be/` (backend) dan `fe/` (frontend), masing-masing dengan audit sendiri di `../audits/be/` dan `../audits/fe/`. Urutan per modul: **BE dulu, lalu FE**. Task-00, task-01, dan task-04 tetap shared di root.

**Pola wajib:** semua task BE mengikuti [pola BE](../patterns/be/_contoh-modul-domain.md) (module-per-domain: handler → service → repository); semua task FE mengikuti [pola FE](../patterns/fe/_contoh-fitur.md) (halaman tipis + `features/<domain>` + custom hooks `use<Domain>List/Detail/Form/Actions`). Clean code & format otomatis (`gofmt`/golangci-lint, Prettier/ESLint) wajib lulus.

## Index & status

Status: `Pending` · `Dikerjakan` · `Pass` · `Fail` · `N/A (alasan)`. Status `Pass`/`Fail` mengikuti audit.

| Task | Fase | Audit | Status |
|------|------|-------|--------|
| [task-00](./task-00-setup-env.md) | Env + tools | [audit-00](../audits/audit-00.md) | Pass |
| [task-01](./task-01-scaffold.md) | Scaffold | [audit-01](../audits/audit-01.md) | Pass |
| [task-02-be](./be/task-02-be-auth-tenant.md) | Backend: auth + role dasar + isolasi asrama | [audit-02-be](../audits/be/audit-02-be-auth-tenant.md) | Pass |
| [task-02-fe](./fe/task-02-fe-auth-tenant.md) | Frontend: auth + profil | [audit-02-fe](../audits/fe/audit-02-fe-auth-tenant.md) | Pending |
| [task-03a-be](./be/task-03a-be-rbac-asrama.md) | Backend: asrama, menu, role & akses | [audit-03a-be](../audits/be/audit-03a-be-rbac-asrama.md) | Pass |
| [task-03a-fe](./fe/task-03a-fe-rbac-asrama.md) | Frontend: manajemen asrama/menu/role & sidebar | [audit-03a-fe](../audits/fe/audit-03a-fe-rbac-asrama.md) | Pending |
| [task-03b-be](./be/task-03b-be-pendaftaran.md) | Backend: pendaftaran warga | [audit-03b-be](../audits/be/audit-03b-be-pendaftaran.md) | Pass |
| [task-03b-fe](./fe/task-03b-fe-pendaftaran.md) | Frontend: form & persetujuan pendaftaran | [audit-03b-fe](../audits/fe/audit-03b-fe-pendaftaran.md) | Pending |
| [task-03c-be](./be/task-03c-be-warga-kamar.md) | Backend: data warga, kamar & pindah kamar | [audit-03c-be](../audits/be/audit-03c-be-warga-kamar.md) | Pass |
| [task-03c-fe](./fe/task-03c-fe-warga-kamar.md) | Frontend: data warga & kamar | [audit-03c-fe](../audits/fe/audit-03c-fe-warga-kamar.md) | Pending |
| [task-03d-be](./be/task-03d-be-keuangan.md) | Backend: keuangan | [audit-03d-be](../audits/be/audit-03d-be-keuangan.md) | Pass |
| [task-03d-fe](./fe/task-03d-fe-keuangan.md) | Frontend: tagihan & verifikasi pembayaran | [audit-03d-fe](../audits/fe/audit-03d-fe-keuangan.md) | Pending |
| [task-03e-be](./be/task-03e-be-inventaris.md) | Backend: inventaris & fasilitas | [audit-03e-be](../audits/be/audit-03e-be-inventaris.md) | Dikerjakan |
| [task-03e-fe](./fe/task-03e-fe-inventaris.md) | Frontend: inventaris & fasilitas | [audit-03e-fe](../audits/fe/audit-03e-fe-inventaris.md) | Pending |
| [task-03f-be](./be/task-03f-be-absensi-kegiatan.md) | Backend: absensi kegiatan | [audit-03f-be](../audits/be/audit-03f-be-absensi-kegiatan.md) | Pending |
| [task-03f-fe](./fe/task-03f-fe-absensi-kegiatan.md) | Frontend: kegiatan & absensi | [audit-03f-fe](../audits/fe/audit-03f-fe-absensi-kegiatan.md) | Pending |
| [task-03g-be](./be/task-03g-be-buku-tamu.md) | Backend: buku tamu | [audit-03g-be](../audits/be/audit-03g-be-buku-tamu.md) | Pending |
| [task-03g-fe](./fe/task-03g-fe-buku-tamu.md) | Frontend: buku tamu | [audit-03g-fe](../audits/fe/audit-03g-fe-buku-tamu.md) | Pending |
| [task-03h-be](./be/task-03h-be-pengumuman-dashboard.md) | Backend: pengumuman & dashboard | [audit-03h-be](../audits/be/audit-03h-be-pengumuman-dashboard.md) | Pending |
| [task-03h-fe](./fe/task-03h-fe-pengumuman-dashboard.md) | Frontend: pengumuman & dashboard | [audit-03h-fe](../audits/fe/audit-03h-fe-pengumuman-dashboard.md) | Pending |
| [task-03i-be](./be/task-03i-be-laporan.md) | Backend: laporan & ekspor | [audit-03i-be](../audits/be/audit-03i-be-laporan.md) | Pending |
| [task-03i-fe](./fe/task-03i-fe-laporan.md) | Frontend: laporan & ekspor | [audit-03i-fe](../audits/fe/audit-03i-fe-laporan.md) | Pending |
| [task-03j-be](./be/task-03j-be-import-export.md) | Backend: import/export Excel warga & inventaris | [audit-03j-be](../audits/be/audit-03j-be-import-export.md) | Pending |
| [task-03j-fe](./fe/task-03j-fe-import-export.md) | Frontend: import/export Excel | [audit-03j-fe](../audits/fe/audit-03j-fe-import-export.md) | Pending |
| [task-03k-be](./be/task-03k-be-audit.md) | Backend: audit | [audit-03k-be](../audits/be/audit-03k-be-audit.md) | Pending |
| [task-03k-fe](./fe/task-03k-fe-audit.md) | Frontend: audit | [audit-03k-fe](../audits/fe/audit-03k-fe-audit.md) | Pending |
| [task-03l-be](./be/task-03l-be-manajemen-pengguna.md) | Backend: manajemen pengguna | [audit-03l-be](../audits/be/audit-03l-be-manajemen-pengguna.md) | Pending |
| [task-03l-fe](./fe/task-03l-fe-manajemen-pengguna.md) | Frontend: manajemen pengguna | [audit-03l-fe](../audits/fe/audit-03l-fe-manajemen-pengguna.md) | Pending |
| [task-03m-be](./be/task-03m-be-pengaduan-kerusakan.md) | Backend: pengaduan & kerusakan | [audit-03m-be](../audits/be/audit-03m-be-pengaduan-kerusakan.md) | Pending |
| [task-03m-fe](./fe/task-03m-fe-pengaduan-kerusakan.md) | Frontend: pengaduan & kerusakan | [audit-03m-fe](../audits/fe/audit-03m-fe-pengaduan-kerusakan.md) | Pending |
| [task-03n-be](./be/task-03n-be-pelanggaran.md) | Backend: pelanggaran & tata tertib | [audit-03n-be](../audits/be/audit-03n-be-pelanggaran.md) | Pending |
| [task-03n-fe](./fe/task-03n-fe-pelanggaran.md) | Frontend: pelanggaran & tata tertib | [audit-03n-fe](../audits/fe/audit-03n-fe-pelanggaran.md) | Pending |
| [task-03o-be](./be/task-03o-be-struktur-organisasi.md) | Backend: struktur organisasi | [audit-03o-be](../audits/be/audit-03o-be-struktur-organisasi.md) | Pending |
| [task-03o-fe](./fe/task-03o-fe-struktur-organisasi.md) | Frontend: struktur organisasi | [audit-03o-fe](../audits/fe/audit-03o-fe-struktur-organisasi.md) | Pending |
| [task-03p-be](./be/task-03p-be-peminjaman-area.md) | Backend: peminjaman area | [audit-03p-be](../audits/be/audit-03p-be-peminjaman-area.md) | Pending |
| [task-03p-fe](./fe/task-03p-fe-peminjaman-area.md) | Frontend: peminjaman area | [audit-03p-fe](../audits/fe/audit-03p-fe-peminjaman-area.md) | Pending |
| [task-03q-be](./be/task-03q-be-berita.md) | Backend: berita publik per asrama | [audit-03q-be](../audits/be/audit-03q-be-berita.md) | Pending |
| [task-03q-fe](./fe/task-03q-fe-berita.md) | Frontend: kelola berita (`/kelola/berita`) | [audit-03q-fe](../audits/fe/audit-03q-fe-berita.md) | Pending |
| [task-03r-fe](./fe/task-03r-fe-beranda-publik.md) | Frontend: landing publik, berita & agenda | [audit-03r-fe](../audits/fe/audit-03r-fe-beranda-publik.md) | Pending |
| [task-04](./task-04-deploy.md) | Staging → production | [audit-04](../audits/audit-04.md) | Pending |

Urutan: `00 → 01 → 02-be → 02-fe → 03a-be → 03a-fe → 03b-be → 03b-fe → 03c-be → 03c-fe → 03d-be → 03d-fe → 03e-be → 03e-fe → 03f-be → 03f-fe → 03g-be → 03g-fe → 03h-be → 03h-fe → 03i-be → 03i-fe → 03j-be → 03j-fe → 03k-be → 03k-fe → 03l-be → 03l-fe → 03m-be → 03m-fe → 03n-be → 03n-fe → 03o-be → 03o-fe → 03p-be → 03p-fe → 03q-be → 03q-fe → 03r-fe → 04`

Catatan: task 03r hanya FE karena endpoint publik berita & kegiatan sudah disediakan oleh 03q-BE dan 03f-BE; agenda publik kegiatan memakai modul `kegiatan` existing (bukan modul baru).

## Menambah modul

1. Salin [`_template-task-domain.md`](./_template-task-domain.md) → `be/task-03x-be-<nama>.md` untuk backend dan `fe/task-03x-fe-<nama>.md` untuk frontend; sesuaikan tautan relatif (dari subfolder memakai `../../`).
2. Salin [`_template-audit-domain.md`](../audits/_template-audit-domain.md) → `../audits/be/audit-03x-be-<nama>.md` dan `../audits/fe/audit-03x-fe-<nama>.md`.
3. Isi BE (data, logika, endpoint, izin, test) dan FE (integrasi API, custom hooks, antarmuka, state, aksesibilitas); FE bergantung pada BE modul yang sama; keduanya wajib mengikuti pola BE/FE.
4. Tambahkan baris task & audit baru di index dan perbarui urutan.
5. Tambahkan item QA di [`../qa-checklist.md`](../qa-checklist.md) jika ada UI/route baru.
6. Jika task hanya FE (seperti 03r-FE) karena endpoint sudah disediakan modul BE lain, tetap buat audit FE pasangannya dan catat ketergantungan BE-nya di Prasyarat.

Fase di luar modul domain (setelah go-live, dsb.): salin [`_template-task.md`](./_template-task.md) → `task-05-<nama>.md` dan [`_template-audit.md`](../audits/_template-audit.md).

Jika task terlalu besar (>20 item), pecah: `task-03a1-be-<nama>`, `task-03a1-fe-<nama>`.

## Format task

Tujuan · Audit · Prasyarat (dependensi langsung saja) · Path · Acuan (termasuk pola wajib BE/FE) · Checklist 🤖/👤 (target 8–20 item) · Larangan · Done ketika

## Prompt ke agent

> Ikuti "Mulai sesi" di AGENTS.md, lalu kerjakan task-NN. Jangan tambah pekerjaan di luar task.

## Aturan

1. Jangan lanjut jika task sebelumnya belum `Pass` atau `N/A`.
2. Urutan per modul: BE → FE. FE tidak dikerjakan sebelum audit BE modul yang sama `Pass`.
3. Setiap task BE/FE wajib mengikuti pola wajib masing-masing dan lolos lint/format + test; pelanggaran pola dicatat di audit.
4. Task yang dilewati: tandai `N/A (alasan)` di task dan audit.
5. Aturan lain (test, audit, secret, dependency): lihat [`../../AGENTS.md`](../../AGENTS.md).
