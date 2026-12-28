# Environment Variables

> **Peran dokumen:** Daftar variabel lingkungan & aturan secret.  
> **Diisi oleh:** agent dari blueprint §6–§7.  
> **Kapan dipakai:** saat setup env (task-00) dan deploy (task-04).  
> **Sumber kebenaran untuk:** nama variabel, wajib/opsional, aturan rahasia.  
> **Jangan:** diisi nilai secret nyata / dijadikan dokumentasi fitur.

Daftar variabel lingkungan. Sesuaikan dengan stack & arsitektur di blueprint; dokumentasikan hanya yang benar-benar dipakai.

**Acuan:** [blueprint.md](./blueprint.md) §6–§7

---

## Path kode

```
backend/    (API Go — env di backend/.env; contoh backend/.env.example)
frontend/   (React Vite — env di frontend/.env; hanya VITE_* yang terekspos ke klien; contoh frontend/.env.example)
```

---

## Cara load

- **Docker Compose:** service `api` memakai `env_file: ./backend/.env`; nilai `APP_PORT`, `DATABASE_URL`, `UPLOAD_DIR` di-override untuk network/volume Compose.
- **Backend lokal:** Go tidak membaca `.env` otomatis; export dulu: `cd backend && set -a && . ./.env && set +a`.
- **Frontend:** Vite membaca `frontend/.env` (serta `.env.local`/mode Vite) otomatis saat dev/build.

---

## Variabel lingkungan

| Variabel | Proses / layanan | Wajib | Keterangan |
|----------|------------------|-------|------------|
| APP_ENV | backend | Ya | `development` / `production`; matikan detail error di production |
| APP_PORT | backend | Opsional | Port API (default `8080`) |
| DATABASE_URL | backend | Ya | Koneksi PostgreSQL, mis. `postgres://askep:pass@db:5432/askep?sslmode=disable` |
| JWT_SECRET | backend | Ya | Kunci penandatanganan JWT; minimal 32 byte acak; beda per environment |
| JWT_TTL | backend | Opsional | Masa berlaku token/sesi (default `24h`) |
| COOKIE_SECURE | backend | Opsional | `true` di production (HTTPS); `false` untuk lokal |
| CORS_ORIGIN | backend | Ya | Origin frontend yang diizinkan, mis. `https://askep.example.id` |
| UPLOAD_DIR | backend | Ya | Folder volume upload privat (default `/data/uploads`) |
| MAX_UPLOAD_MB | backend | Opsional | Batas ukuran file upload (default `5`) |
| SCHEDULER_ENABLED | backend | Opsional | `true` untuk menjalankan scheduler tagihan (default `true`; `false` saat test) |
| SCHEDULER_TZ | backend | Opsional | Zona waktu jadwal tagihan (default `Asia/Jakarta`) |
| SEED_SUPERADMIN_EMAIL | backend | Opsional | Email Super Admin awal untuk seed; hanya saat setup, ganti di production |
| SEED_SUPERADMIN_PASSWORD | backend | Opsional | Password awal Super Admin; wajib diganti setelah login pertama di production |
| VITE_API_BASE_URL | frontend | Ya | Base URL API, mis. `http://localhost:8080/api/v1` |
| VITE_APP_NAME | frontend | Opsional | Nama tampilan aplikasi (default `Askep`) |

Kategori untuk membantu mengisi (hapus yang tidak ada):

- **Runtime:** APP_ENV, APP_PORT, CORS_ORIGIN, VITE_API_BASE_URL, VITE_APP_NAME
- **Database:** DATABASE_URL
- **Auth / secret:** JWT_SECRET, JWT_TTL, COOKIE_SECURE, SEED_SUPERADMIN_*
- **Storage:** UPLOAD_DIR, MAX_UPLOAD_MB
- **Scheduler:** SCHEDULER_ENABLED, SCHEDULER_TZ
- **Pihak ketiga:** tidak ada di MVP

---

## Aturan

- `backend/.env` dan `frontend/.env` tidak di-commit; sediakan `backend/.env.example` dan `frontend/.env.example` tanpa nilai rahasia.
- Secret hanya boleh ada di proses server/terpercaya (`backend/.env`) — jangan pernah diekspos ke klien, `frontend/.env`, atau bundle publik (hanya `VITE_*` yang masuk bundle).
- `frontend/.env` hanya berisi konfigurasi publik (base URL API, nama aplikasi).
- Setiap variabel yang dibaca kode wajib terdokumentasi di tabel di atas.

---

## Contoh `backend/.env.example`

```env
APP_ENV=development
APP_PORT=8080
DATABASE_URL=postgres://askep:askep@localhost:5432/askep?sslmode=disable
JWT_SECRET=change-me-to-a-long-random-secret
JWT_TTL=24h
COOKIE_SECURE=false
CORS_ORIGIN=http://localhost:5173
UPLOAD_DIR=./data/uploads
MAX_UPLOAD_MB=5
SCHEDULER_ENABLED=true
SCHEDULER_TZ=Asia/Jakarta
SEED_SUPERADMIN_EMAIL=superadmin@example.local
SEED_SUPERADMIN_PASSWORD=change-me
```

## Contoh `frontend/.env.example`

```env
VITE_API_BASE_URL=http://localhost:8080/api/v1
VITE_APP_NAME=Askep
```
