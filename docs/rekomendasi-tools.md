# Rekomendasi Tools & Stack

> **Peran dokumen:** Referensi opsi tools & stack untuk membantu memberi rekomendasi.  
> **Diisi oleh:** pengelola template / agent (boleh menambah opsi).  
> **Kapan dipakai:** saat user belum tahu tools atau minta rekomendasi.  
> **Jangan:** dianggap keputusan stack — pilihan final dicatat di [blueprint.md](./blueprint.md) §6.

Referensi bantu untuk agent saat user belum tahu mau pakai apa atau minta rekomendasi. **Ini bukan kewajiban** — keputusan tetap milik user dan dicatat di [blueprint.md](./blueprint.md) §6.

**Terakhir diverifikasi:** 2026-12-28, hanya status Auth.js dan MinIO (keduanya dikeluarkan dari opsi). Sebelum merekomendasikan, agent mengecek status terbaru tool tersebut ke sumber resmi.

## Cara memberi rekomendasi

1. Tanya preferensi user dulu.
2. Jika user tidak tahu / minta saran: beri **2–3 opsi + 1 rekomendasi utama**, jelaskan 1 baris kelebihan/kekurangan tiap opsi.
3. Jangan memaksa dan jangan langsung memilih tanpa persetujuan.
4. Pilihan final dicatat di blueprint §6 (dan env.md bila menambah variabel).
5. Hapus tools yang tidak dipakai — jangan tambah dependency di luar kesepakatan.

> Daftar di bawah contoh populer, bukan daftar lengkap. Sesuaikan dengan kebutuhan, pengalaman user, dan ekosistem produk.

---

## Antarmuka pengguna

| Kebutuhan | Opsi | Rekomendasi umum |
|-----------|------|------------------|
| Web app | React + Vite, Next.js, Nuxt, SvelteKit, Astro | Next.js (jika butuh SEO/fullstack) atau React + Vite (SPA) |
| Mobile lintas platform | Flutter, React Native + Expo | Flutter / Expo sesuai keahlian |
| Styling | Tailwind CSS, Bootstrap, MUI, Chakra | Tailwind CSS |
| Komponen siap pakai | shadcn/ui, MUI, Chakra, Ant Design | shadcn/ui (jika React) |
| State management | Zustand, Redux Toolkit, Pinia, Context API | Zustand / Context untuk skala kecil |
| Form & validasi | React Hook Form + Zod, Formik, VeeValidate | React Hook Form + Zod |
| Data fetching klien | axios, fetch native, TanStack Query, SWR | axios/fetch + TanStack Query untuk caching |

## Backend / logika

| Kebutuhan | Opsi | Rekomendasi umum |
|-----------|------|------------------|
| Backend JS/TS | Express, Fastify, NestJS, Hono | Fastify / Express (ringan), NestJS (terstruktur) |
| Backend Python | FastAPI, Django, Flask | FastAPI untuk API, Django untuk fitur lengkap |
| Backend Go | Gin, Fiber, Echo | Gin |
| Backend PHP | Laravel, Symfony | Laravel |
| Backend Java/.NET | Spring Boot, ASP.NET Core | Sesuai ekosistem tim |
| Serverless / BaaS | Supabase, Firebase, Appwrite | Supabase (jika ingin cepat) |

## Database & ORM

| Kebutuhan | Opsi | Rekomendasi umum |
|-----------|------|------------------|
| Database relasional | PostgreSQL, MySQL/MariaDB, SQLite | PostgreSQL |
| Database non-relasional | MongoDB, Redis (cache) | MongoDB jika model dokumen |
| ORM / query builder | Prisma, Drizzle, SQLAlchemy, GORM, Eloquent | Prisma/Drizzle (JS), SQLAlchemy (Python) |
| Migrasi | Prisma Migrate, Drizzle Kit, Alembic, Flyway | Sesuai ORM |
| Cache / queue | Redis, BullMQ, RabbitMQ, Celery, Inngest | Redis + BullMQ (JS), Celery (Python) |

## Auth & keamanan

| Kebutuhan | Opsi | Rekomendasi umum |
|-----------|------|------------------|
| Auth siap pakai | Better Auth, Clerk, Supabase Auth, Keycloak | Better Auth (JS/TS) |
| Hashing password | argon2, bcrypt | argon2 / bcrypt |
| Token | JWT, session cookie | Session cookie (lebih aman) atau JWT sesuai arsitektur |
| Rate limiting | Upstash Ratelimit, express-rate-limit, slowapi | Sesuai stack |

## Layanan pendukung

| Kebutuhan | Opsi | Rekomendasi umum |
|-----------|------|------------------|
| Storage file | AWS S3, Cloudflare R2, Supabase Storage, UploadThing | R2 / S3-compatible |
| Email | Resend, Postmark, SendGrid, Nodemailer | Resend |
| Payment (Indonesia) | Midtrans, Xendit | Midtrans / Xendit |
| Payment (global) | Stripe | Stripe |
| Realtime | WebSocket, Socket.IO, Supabase Realtime, Pusher | Socket.IO / Supabase Realtime |

## Testing & kualitas

| Kebutuhan | Opsi | Rekomendasi umum |
|-----------|------|------------------|
| Unit test | Vitest, Jest, Pytest, Go test | Vitest (JS/TS), Pytest (Python) |
| E2E test | Playwright, Cypress | Playwright |
| Lint & format | ESLint + Prettier, Biome, Ruff, Black | Biome / ESLint + Prettier |
| Kontrak API | OpenAPI/Swagger, tRPC, GraphQL, tipe shared | OpenAPI / tipe shared |

## Deploy & operasional

| Kebutuhan | Opsi | Rekomendasi umum |
|-----------|------|------------------|
| Hosting app | Vercel, Netlify, Railway, Render, Fly.io, VPS | Vercel/Railway untuk cepat, VPS untuk kontrol |
| Container | Docker, Podman | Docker |
| CI/CD | GitHub Actions, GitLab CI | GitHub Actions |
| Monitoring error | Sentry, Better Stack, OpenTelemetry | Sentry |

---

## Contoh kalimat rekomendasi agent

> Untuk HTTP client di frontend, pilihannya: **axios** (interceptor & upload progress mudah), **fetch native** (tanpa dependency), atau **TanStack Query** (caching & sinkronisasi data server). Rekomendasiku: axios untuk request dasar + TanStack Query untuk data server. Mau pakai yang mana?
