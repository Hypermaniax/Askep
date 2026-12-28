# Task 00 — Setup env & tools

> **Peran dokumen:** Instruksi kerja fase 00 — setup env & tools.  
> **Dikerjakan oleh:** 👤 user + 🤖 agent sesuai checklist.  
> **Kapan dipakai:** fase pertama setelah blueprint terkunci.  
> **Jangan:** dianggap bukti lulus — status lulus ada di [audit-00](../audits/audit-00.md).

**Tujuan:** Mesin lokal siap: runtime, tool, dan env example sesuai blueprint — tanpa coding fitur bisnis.  
**Audit:** [`../audits/audit-00.md`](../audits/audit-00.md)  
**Prasyarat:** blueprint `Status: Final`  
**Path:** root repo, `backend/`, `frontend/`, `docs/`  
**Acuan:** blueprint §6–§7 · [`../env.md`](../env.md)

---

## 00.1 Tools

- [x] 👤 Install runtime & tool sesuai stack blueprint (Go, Node.js + npm, Docker + Docker Compose, golangci-lint; Prettier/ESLint dipasang sebagai devDependency di task-01)
- [x] 👤 Siapkan layanan pendukung yang diwajibkan blueprint (PostgreSQL via Docker Compose, volume upload lokal)
- [x] 🤖 Siapkan `backend/.env.example` dan `frontend/.env.example` dari [`../env.md`](../env.md)

## 00.2 Repo

- [x] 👤 Buat repo / folder path sesuai blueprint §7
- [x] 🤖 README singkat: cara menjalankan semua komponen project
- [x] 🤖 Pastikan `.gitignore` mengabaikan `.env` dan folder build/dependency sesuai stack

## 00.3 Larangan

- [x] 🤖 Jangan implementasi modul bisnis di task ini
- [x] 🤖 Jangan commit `.env` berisi secret

---

**Done ketika:** Developer baru bisa clone → ikuti README → layanan pendukung tersambung (belum harus ada skema/AutoMigrate penuh).
