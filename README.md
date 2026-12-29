# Askep — Manajemen Asrama Kepulauan Riau

Aplikasi web untuk pendaftaran, data warga, kamar, keuangan, inventaris, absensi kegiatan, buku tamu, pengumuman, berita publik, pengaduan, pelanggaran, struktur organisasi, peminjaman area, laporan, audit, dan manajemen pengguna per asrama.

## Stack

- **Backend:** Go + Gin + GORM v2 + PostgreSQL, validasi `go-playground/validator` v10, migrasi GORM AutoMigrate, scheduler in-process (`robfig/cron`).
- **Frontend:** React + Vite + TypeScript + Tailwind + shadcn/ui + React Router + TanStack Query + TanStack Table; HTTP memakai fetch wrapper `lib/api-client.ts`.
- **Dokumentasi:** mulai dari [`docs/README.md`](./docs/README.md); keputusan produk & stack ada di [`docs/blueprint.md`](./docs/blueprint.md).

## Prasyarat

- Go `1.27+`
- Node.js `26+` + npm
- Docker + Docker Compose
- `golangci-lint` (`2.15+`)

## Setup awal

```bash
mkdir -p data/uploads
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

Environment dipisah per komponen: `backend/.env` untuk API/Compose (server-only; isi `JWT_SECRET` dengan string acak minimal 32 byte) dan `frontend/.env` untuk Vite (hanya variabel `VITE_*` yang diekspos ke browser). Jangan commit file `.env`; daftar variabel ada di [`docs/env.md`](./docs/env.md).

## Menjalankan

### Backend + PostgreSQL via Docker Compose

```bash
docker compose up -d --build
docker compose run --rm api migrate
curl http://localhost:8080/healthz
```

API berjalan di `http://localhost:8080`. Compose membaca `backend/.env` lewat `env_file`; `DATABASE_URL` dan `UPLOAD_DIR` di-override untuk network/volume Compose. Database PostgreSQL berjalan di network internal Compose; akses CLI dengan `docker compose exec db psql -U askep -d askep`. Upload disimpan di volume `uploads` pada `/data/uploads`.

### Backend tanpa Docker

Butuh PostgreSQL lokal dengan role/database `askep` sesuai `DATABASE_URL` di `backend/.env`. Go tidak membaca `.env` otomatis, jadi export dulu:

```bash
cd backend
set -a && . ./.env && set +a
go run ./cmd/api migrate
go run ./cmd/api
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Buka `http://localhost:5173`. Vite membaca `frontend/.env` otomatis; hanya variabel `VITE_*` yang tersedia di browser (default `VITE_API_BASE_URL`: `http://localhost:8080/api/v1`).

## Test & lint

```bash
cd backend
gofmt -l .
golangci-lint run ./...
go test ./...

cd ../frontend
npm run lint
npm test
npm run build
```

## Status

- Blueprint: **Final** (ditetapkan user 2026-12-29)
- Task aktif: **Task 03r-FE — Beranda Publik** (implementasi selesai, menunggu audit)
- Keputusan user (2026-12-29): seluruh task BE diselesaikan lebih dulu sebelum kembali ke FE; **Task 02-FE** ditunda sampai seluruh BE selesai. Setelah BE selesai, user meminta **Task 03r-FE** dikerjakan lebih dulu sebelum task FE lain.
- Task berikutnya: audit-03r-fe lalu Task 02-FE — Auth, Role Dasar & Isolasi Asrama

## Aturan kontribusi

Baca [`AGENTS.md`](./AGENTS.md). Task dan status ada di [`docs/tasks/README.md`](./docs/tasks/README.md); audit ada di [`docs/audits/README.md`](./docs/audits/README.md).
