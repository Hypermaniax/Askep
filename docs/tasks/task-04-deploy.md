# Task 04 — Deploy (staging → production)

> **Peran dokumen:** Instruksi kerja fase 04 — deploy staging → production.  
> **Dikerjakan oleh:** 👤 user + 🤖 agent.  
> **Kapan dipakai:** setelah audit modul MVP lulus.  
> **Jangan:** dianggap bukti lulus — status lulus ada di [audit-04](../audits/audit-04.md).

**Tujuan:** Environment non-lokal siap dan aman.  
**Audit:** [`../audits/audit-04.md`](../audits/audit-04.md)  
**Prasyarat:** audit fase modul MVP lulus  
**Path:** konfigurasi deploy, `docs/`  
**Acuan:** [`../env.md`](../env.md) · [`../operasional.md`](../operasional.md) · [`../testing.md`](../testing.md) · [`../keamanan-checklist.md`](../keamanan-checklist.md) · blueprint §6 (VPS + Docker Compose + reverse proxy HTTPS)

---

## 04.1 Staging

- [ ] 👤 Provision resource sesuai blueprint (database, storage, dsb)
- [ ] 👤 Set variabel/secret environment (bukan di git)
- [ ] 🤖 Config deploy untuk semua komponen
- [ ] 🤖 Semua test & build lulus
- [ ] 👤 Jalankan command `migrate` (GORM AutoMigrate) + smoke alur kritis (termasuk `/`, `/news`, `/activities` publik tanpa login)

## 04.2 Hardening

- [ ] 🤖 Jalankan [keamanan-checklist.md](../keamanan-checklist.md) & perbaiki temuan
- [ ] 🤖 Transport aman (HTTPS / setara)
- [ ] 🤖 Akses & izin resource dibatasi
- [ ] 🤖 Backup / restore plan (👤 konfirmasi)
- [ ] 👤 Pastikan secret tidak ada di bundle/artefak klien

## 04.3 Production

- [ ] 👤 [qa-checklist.md](../qa-checklist.md) lulus untuk fitur MVP
- [ ] 🤖 Rencana rollback ditulis di [operasional.md](../operasional.md) §3
- [ ] 👤 Rollback diuji di staging
- [ ] 👤 Selesaikan [operasional.md](../operasional.md) §6 (go-live)
- [ ] 👤 Monitor error 24 jam pertama

---

**Done ketika:** Staging dipakai internal dan smoke lulus; production hanya setelah itu.
