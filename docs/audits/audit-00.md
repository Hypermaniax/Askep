# Audit 00 — Setup

> **Peran dokumen:** Checklist verifikasi lulus/gagal setelah [task-00](../tasks/task-00-setup-env.md).  
> **Diisi oleh:** 👤 user (cek) + 🤖 agent (bukti).  
> **Kapan dipakai:** setelah task-00 dikerjakan.  
> **Jangan:** dijadikan instruksi kerja — instruksi ada di task-00.

## 👤 Anda

- [x] Runtime + layanan pendukung sesuai blueprint siap
- [x] `.env.example` ada; `.env` tidak di-commit
- [x] Blueprint `Status: Final` (ditetapkan user)

## 🤖 Agent

- [x] README cara jalan ada
- [x] Tidak ada kode fitur bisnis di fase ini

## Bukti

- `.env.example` per komponen (`backend/.env.example`, `frontend/.env.example`) dibuat dari `docs/env.md` (tanpa secret nyata); `.gitignore` mengabaikan `.env`/`.env.*` di semua folder, build/dependency Go/Node, dan `data/`. File lokal `backend/.env` dan `frontend/.env` (mode `600`) terverifikasi diabaikan Git; Compose membaca `backend/.env`, Vite membaca `frontend/.env`.
- `README.md` berisi stack, prasyarat, setup env, status task, dan tautan dokumen; perintah run backend/frontend/Compose ditambahkan setelah scaffold Task 01.
- Belum ada kode fitur bisnis. Repo di-`git init` di branch `main`, belum ada commit.
- Tools lokal (2026-12-29): Go `1.27.4`, Node `v26.13.1`, npm `12.2.3`, PostgreSQL client `18.7`, `golangci-lint` `2.15.0` (di-symlink ke `~/.local/bin` sehingga ada di `PATH`).
- Docker terpasang dalam mode rootless: Docker Engine `29.10.2` (systemd user service `docker.service` aktif + enabled, linger aktif), Docker Compose `v5.8.1`; smoke test `hello-world` dan publish port container lulus.
- Layanan pendukung lokal: PostgreSQL server aktif; role + database `askep` dibuat; koneksi via `127.0.0.1:5432` sebagai `askep` terverifikasi. Folder upload `data/uploads` dibuat. `docker-compose.yml` (API + DB + volume upload) menyusul di Task 01 sesuai urutan task.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user dan dilanjutkan ke Task 01 pada 2026-12-29.
