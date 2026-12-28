# Task 01 — Scaffold komponen

> **Peran dokumen:** Instruksi kerja fase 01 — scaffold komponen sesuai blueprint.  
> **Dikerjakan oleh:** 🤖 agent + 👤 user.  
> **Kapan dipakai:** setelah task-00 selesai.  
> **Jangan:** dianggap bukti lulus — status lulus ada di [audit-01](../audits/audit-01.md).

**Tujuan:** Kerangka project jalan sesuai blueprint: tiap komponen bisa dijalankan dan di-smoke-test.  
**Audit:** [`../audits/audit-01.md`](../audits/audit-01.md)  
**Prasyarat:** task-00  
**Path:** `backend/`, `frontend/`, `docker-compose.yml`, `.github/workflows/`  
**Acuan:** blueprint §6–§7 · [`../architecture.md`](../architecture.md) §5 · [`../ui-style.md`](../ui-style.md) · [`../ui-effects.md`](../ui-effects.md)

> Hapus bagian komponen yang tidak ada di blueprint (mis. jika tidak ada UI atau worker).

---

## 01.1 Komponen aplikasi

- [x] 🤖 Init komponen antarmuka pengguna: React + Vite + TypeScript + Tailwind + shadcn/ui + React Router + TanStack Query + TanStack Table (`frontend/`); folder `pages/`, `features/`, `hooks/`, `lib/` (termasuk fetch wrapper `api-client.ts`), `components/ui/`, `routes/` sesuai [pola FE](../patterns/fe/_contoh-fitur.md); setup ESLint + Prettier (`format`/`lint`)
- [x] 🤖 Setup tema frontend sesuai [ui-style.md](../ui-style.md) §1–§2: token CSS variables (krem/biru/kuning/ink, radius `0.25rem`, hard shadow, light-only), font lokal **Silkscreen** + **Plus Jakarta Sans** via `@fontsource` (nama paket/versi diverifikasi), komponen primitif tema (tombol/card/badge/heading pixel) dan layout dasar rute publik/internal; tanpa library animasi tambahan
- [x] 🤖 Init komponen logika / API: Go + Gin + GORM v2 + `go-playground/validator` (`backend/`); folder `internal/modules/<domain>/` sesuai [pola BE](../patterns/be/_contoh-modul-domain.md); setup `gofmt`/`golangci-lint`; tanpa raw SQL
- [x] 🤖 Init komponen pendukung: Docker Compose (API, PostgreSQL, volume uploads), scheduler in-process placeholder
- [x] 🤖 Healthcheck `/healthz` dan smoke minimal tiap komponen
- [x] 🤖 Koneksi database + command `migrate` (GORM AutoMigrate) + seed menu tetap (tanpa role/user bisnis)
- [x] 🤖 CI (GitHub Actions) menjalankan lint/format check, test, build
- [x] 👤 Jalankan tiap komponen lokal

## 01.2 Integrasi dasar

- [x] 🤖 Sambungkan komponen yang memang perlu saling bicara sesuai blueprint
- [x] 🤖 Pastikan check/smoke dasar lulus

## 01.3 Larangan

- [x] 🤖 Jangan auth penuh dulu (itu task-02-be)
- [x] 🤖 Jangan CRUD fitur bisnis atau modul domain (itu task-03x-be / task-03x-fe)
- [x] 🤖 Jangan tambah dependency di luar stack blueprint

---

**Done ketika:** Semua komponen yang ada di blueprint jalan di lokal dan smoke-test dasar lulus.
