# Template Dokumentasi Project

> **Peran dokumen:** Peta & panduan alur seluruh dokumen template.  
> **Diisi oleh:** pengelola template.  
> **Kapan dipakai:** sebelum mengisi atau menambah dokumen.  
> **Jangan:** dijadikan spesifikasi produk.

Template ini fokus pada **kontrak, keputusan, dan urutan kerja**, netral terhadap stack. Agent boleh merekomendasikan tools, keputusan tetap milik user.

## Urutan pengisian (satu-satunya acuan)

1. [kickoff.md](./kickoff.md) — wawancara & ringkasan konfirmasi
2. [prd.md](./prd.md)
3. [blueprint.md](./blueprint.md) — stack & lingkup (status mengikuti dokumen)
4. [architecture.md](./architecture.md), [engineering-prinsip.md](./engineering-prinsip.md), [data-model.md](./data-model.md), [env.md](./env.md), [ui-style.md](./ui-style.md) dan [ui-effects.md](./ui-effects.md) (jika ada UI), [operasional.md](./operasional.md)
5. [testing.md](./testing.md)
6. [tasks/](./tasks/README.md) & [audits/](./audits/README.md)
7. User menetapkan blueprint `Final` → mulai `task-00`

Saat coding: task → audit → task berikutnya. Jalankan [keamanan-checklist.md](./keamanan-checklist.md) untuk fitur sensitif dan sebelum deploy; [qa-checklist.md](./qa-checklist.md) sebelum go-live.

## Peta dokumen

| File | Peran | Jangan disalahgunakan |
|------|-------|------------------------|
| [kickoff.md](./kickoff.md) | Skrip wawancara awal | Dianggap spesifikasi final |
| [rekomendasi-tools.md](./rekomendasi-tools.md) | Referensi opsi tools | Dianggap keputusan stack |
| [prd.md](./prd.md) | Kebutuhan produk | Dianggap keputusan final |
| [blueprint.md](./blueprint.md) | Keputusan produk & stack | Diisi asumsi |
| [architecture.md](./architecture.md) | Layer, modul, alur data, kontrak | Memuat keputusan produk baru |
| [engineering-prinsip.md](./engineering-prinsip.md) | Aturan keras implementasi | Dijadikan backlog |
| [data-model.md](./data-model.md) | Entity, relasi, glosarium | Dikarang tanpa blueprint |
| [env.md](./env.md) | Variabel lingkungan | Diisi secret nyata |
| [ui-style.md](./ui-style.md) | Tampilan, state, aksesibilitas, teks | Dikarang tanpa persetujuan |
| [ui-effects.md](./ui-effects.md) | Kamus istilah efek animasi + contoh prompt | Dianggap wajib memakai semua efek |
| [operasional.md](./operasional.md) | Environment, deploy, rollback, backup | Pengganti blueprint |
| [testing.md](./testing.md) | Rencana & standar test | Pengganti audit/QA |
| [keamanan-checklist.md](./keamanan-checklist.md) | Keamanan minimum | Pengganti pentest |
| [qa-checklist.md](./qa-checklist.md) | QA manual | Pengganti test otomatis |
| [patterns/be/_contoh-modul-domain.md](./patterns/be/_contoh-modul-domain.md) | Pola wajib backend per domain (handler/service/repository) | Diabaikan tanpa persetujuan |
| [patterns/fe/_contoh-fitur.md](./patterns/fe/_contoh-fitur.md) | Pola wajib frontend per fitur (custom hooks, query, form) | Diabaikan tanpa persetujuan |
| [tasks/](./tasks/README.md) | Instruksi kerja | Dianggap bukti lulus |
| [audits/](./audits/README.md) | Verifikasi lulus/gagal | Dijadikan instruksi kerja |

## Hirarki jika bentrok

1. Aturan keamanan: [engineering-prinsip.md](./engineering-prinsip.md) §1–§2 dan [keamanan-checklist.md](./keamanan-checklist.md). Pengecualian harus disetujui user secara tertulis di blueprint.
2. [blueprint.md](./blueprint.md)
3. [engineering-prinsip.md](./engineering-prinsip.md) (bagian lainnya)
4. [architecture.md](./architecture.md), [data-model.md](./data-model.md), [env.md](./env.md), [ui-style.md](./ui-style.md), [ui-effects.md](./ui-effects.md), [testing.md](./testing.md), pola wajib [BE](./patterns/be/_contoh-modul-domain.md) & [FE](./patterns/fe/_contoh-fitur.md)
5. [prd.md](./prd.md)
6. [tasks/](./tasks/README.md) & [audits/](./audits/README.md)

Kickoff dan rekomendasi tools bukan keputusan. Pola di `patterns/` wajib diikuti selama tidak bertentangan dengan blueprint/engineering-prinsip. [operasional.md](./operasional.md) hanya berlaku untuk urusan operasional.

Jika **kode** dan **dokumen** bentrok, jangan diam-diam menyesuaikan salah satu. Tanya user mana yang benar; jika aturannya berubah, ubah dokumen dulu baru kode.

## Penanda (hanya tiga)

| Penanda | Arti |
|---------|------|
| `[ISI: ...]` | Belum diisi |
| `[TBD]` | Sudah ditanyakan, belum diputuskan |
| `[N/A]` | Tidak relevan (sertakan alasan) |

Setiap `[ISI]` harus berakhir sebagai isian, `[TBD]`, atau `[N/A]`. Tidak perlu mengarang agar terlihat lengkap.

## Mode ringan (project kecil / solo)

Wajib: `AGENTS.md`, kickoff, PRD (§1, §5, §10), blueprint, tasks, audits, keamanan-checklist. Dokumen lain diisi hanya jika dibutuhkan; yang dilewati cukup ditandai `[N/A]` di bagian atasnya.

## Legenda

| Simbol | Pemilik |
|--------|---------|
| 👤 | Manusia: env, akun, DB, keputusan bisnis, Pass/Fail |
| 🤖 | Agent / programmer: kode, dokumen teknis, bukti |
| 👤🤖 | Manusia menjalankan, agent menyiapkan |
