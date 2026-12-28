# Audit 01 — Scaffold

> **Peran dokumen:** Checklist verifikasi lulus/gagal setelah [task-01](../tasks/task-01-scaffold.md).  
> **Diisi oleh:** 👤 user (cek) + 🤖 agent (bukti).  
> **Kapan dipakai:** setelah task-01 dikerjakan.  
> **Jangan:** dijadikan instruksi kerja — instruksi ada di task-01.

## 👤 Anda

- [x] Semua komponen yang ada di blueprint bisa dijalankan lokal
- [x] Healthcheck / smoke dasar lulus
- [x] Path folder sesuai blueprint
- [x] Tema dasar tampil sesuai ui-style (palet, font, radius, hard shadow, light-only)

## 🤖 Agent

- [x] Project terinisialisasi sesuai stack blueprint
- [x] Token tema, font lokal, dan komponen primitif sesuai ui-style; tanpa library animasi tambahan
- [x] Belum ada auth/CRUD bisnis

## Bukti

- Backend (`backend/`): Go `1.27.4`, Gin `v1.13.0`, GORM `v1.31.2` + driver Postgres `v1.6.3`, validator `v10.30.6`, robfig/cron `v3.0.1`; modul domain di `internal/modules/<domain>/`; `go test ./...` lulus, `golangci-lint run ./...` 0 issue, `gofmt -l .` kosong, `go build ./...` lulus; grep raw SQL (`db.Raw`/`db.Exec`/`gorm.Expr`/`sqlx`/`sqlc`) kosong.
- Command `migrate` (`go run ./cmd/api migrate` dan `docker compose run --rm api migrate`) menjalankan AutoMigrate + seed menu: 5 grup + 22 menu daun (27 total), termasuk `berita` → `/kelola/berita`; seed idempoten; belum ada role/user bisnis.
- Frontend (`frontend/`): Vite `8.4.6`, React `19.3.1`, TypeScript `6.0.3`, Tailwind `4.3.5`, shadcn/ui (base radix), React Router `7.18.8`, TanStack Query, TanStack Table, `@fontsource/silkscreen` + `@fontsource/plus-jakarta-sans`; ESLint + Prettier; `npm run lint` lulus, `npm test` 3 file/6 test lulus, `npm run build` lulus, `npm run typecheck` lulus.
- Tema: token CSS di `frontend/src/index.css` (krem/biru/kuning/ink, radius `0.25rem`, hard shadow, light-only), font lokal via `@fontsource`, primitif `Button`/`Card`/`Badge`/`PixelHeading`, layout publik & internal; tanpa library animasi tambahan.
- Integrasi: `frontend` memanggil `GET /api/v1/healthz` lewat `lib/api-client.ts` + feature `health`; CORS preflight `204` untuk origin `http://localhost:5173`; `vite dev` melayani `200`; smoke health backend `{"status":"ok"}`.
- Docker Compose (`docker-compose.yml`): `api` + `db` (`postgres:18-alpine`) + volume `uploads`/`postgres_data`; `docker compose up -d --build` → kedua service `healthy`; volume upload terpasang di `/data/uploads` milik user `app`; `docker compose down -v` setelah uji.
- CI: `.github/workflows/ci.yml` — backend (gofmt check, golangci-lint, test, build) dan frontend (lint+format check, test, build) — belum dijalankan di GitHub (lokal hanya verifikasi perintah yang sama).
- Belum ada auth penuh/CRUD domain; repo belum di-commit.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user dan dilanjutkan ke Task 02-BE pada 2026-12-29.
