# Operasional

> **Peran dokumen:** Environment, deploy, rollback, backup, dan keputusan operasional.  
> **Diisi oleh:** agent + user (user wajib mengonfirmasi).  
> **Kapan dipakai:** saat blueprint, deploy (task-04), dan sebelum go-live.  
> **Sumber kebenaran untuk:** cara menjalankan produk di luar mesin lokal.  
> **Jangan:** dijadikan pengganti [blueprint.md](./blueprint.md) atau diisi secret.

**Status:** Draft  
**Acuan:** [blueprint.md](./blueprint.md) §6 · [env.md](./env.md) · [tasks/task-04-deploy.md](./tasks/task-04-deploy.md)

## 1. Environment

| Nama | URL / lokasi | Penanggung jawab |
|------|--------------|------------------|
| staging | [TBD] | [TBD] |
| production | [TBD] | [TBD] |

## 2. Deploy

1. Langkah deploy: di target VPS dengan Docker Compose — build/pull image (tag versi), jalankan migrasi GORM AutoMigrate (`docker compose run --rm api migrate`), `docker compose up -d`, reverse proxy HTTPS (Caddy/Nginx) meneruskan ke API & frontend, volume `uploads` dan `postgres_data` terpasang.
2. Migrasi: skema dikelola model GORM + AutoMigrate di kode (tanpa file SQL); command `migrate` dijalankan sebelum aplikasi baru menerima trafik. AutoMigrate tidak menghapus kolom/tabel; perubahan destruktif butuh persetujuan user + backup dan kompatibel mundur untuk rollback aplikasi.
3. Smoke test setelah deploy: cek `/healthz` API, buka `/` dan `/berita` tanpa login (hanya konten terbit), login, daftar asrama, cek satu alur baca per modul utama (tagihan, warga, inventaris, absensi, tamu) dengan akun uji.

## 3. Rollback

- Pemicu: smoke test gagal, error rate tinggi, atau fitur kritis rusak setelah deploy.
- Langkah (aplikasi & data): jalankan ulang image versi sebelumnya (tag image sebelumnya di compose), tanpa menurunkan skema secara otomatis; jika data rusak, restore backup DB + volume uploads terakhir, lalu verifikasi.

## 4. Backup & pemulihan

- Jadwal, lokasi, retensi: [TBD] — rencana: `pg_dump` harian + salin volume `uploads` ke lokasi backup terpisah; retensi dan enkripsi dikonfirmasi user sebelum go-live.
- Terakhir uji restore: [TBD]

## 5. Keputusan operasional

| Item | Nilai | Status (Terkunci / Sementara / TBD) |
|------|-------|-------------------------------------|
| Domain production & staging | [TBD] | TBD |
| Reverse proxy + HTTPS | Caddy atau Nginx (Let's Encrypt) | Sementara |
| Scheduler tagihan | in-process di API, harian zona Asia/Jakarta | Terkunci (blueprint) |
| Lokasi file upload | volume Docker `uploads` | Terkunci (blueprint) |
| Retensi log aplikasi | [TBD] | TBD |
| Jalur alert/monitoring | log container + cek manual; Sentry bisa ditambah nanti | Sementara |

## 6. Go-live

- [ ] 👤 [qa-checklist.md](./qa-checklist.md) lulus untuk fitur MVP
- [ ] 👤 [keamanan-checklist.md](./keamanan-checklist.md) §7 lulus
- [ ] 👤 Rollback sudah diuji di staging
- [ ] 👤 Monitoring error aktif
