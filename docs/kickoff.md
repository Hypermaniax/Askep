# Kickoff — Tanya Jawab Awal

> **Peran dokumen:** Skrip tanya jawab awal (produk, fitur, tools & stack).  
> **Diisi oleh:** agent (bertanya) + user (menjawab).  
> **Kapan dipakai:** sebelum mengisi PRD/blueprint.  
> **Sumber kebenaran untuk:** bahan mentah PRD & blueprint.  
> **Jangan:** dianggap spesifikasi final — keputusan terkunci ada di [blueprint.md](./blueprint.md).

Dokumen ini dipakai agent **sebelum** mengisi PRD/blueprint. Tujuan: kumpulkan keputusan dari user — **jangan menebak**.

## Aturan agent saat bertanya

1. Tanyakan dalam kelompok kecil (3–5 pertanyaan per pesan), pakai bahasa user.
2. Mulai dari **Bagian A (Produk)**, lalu **Bagian B (Tools & stack)**, lalu **Bagian C (Aturan & batasan)**.
3. Lewati pertanyaan yang sudah jelas dijelaskan user.
4. Jangan mengisi `[ISI]` berdasarkan asumsi. Jika user tidak tahu, beri 2–3 opsi + rekomendasi (lihat [rekomendasi-tools.md](./rekomendasi-tools.md)); jika tetap belum diputuskan, tulis `[TBD]`.
5. Kamu **boleh merekomendasikan tools** (mis. axios, framework, ORM, database) beserta alasan singkat — tetapi user yang memutuskan.
6. Sebelum mengisi dokumen, ringkas jawaban user dan minta konfirmasi.
7. Setelah dikonfirmasi, ikuti urutan pengisian di [README.md](./README.md).

---

## A. Produk

1. **Apa yang mau dibuat?** Nama produk + 1 kalimat penjelasan.
2. **Masalah apa yang diselesaikan, untuk siapa?**
3. **Fitur wajib MVP** (3–5 fitur utama)? Fitur apa yang ditunda?
4. **Ada login?** Perlu multi-tenant / multi-pengguna? Peran apa saja?
5. **Alur utama pengguna** dari awal sampai tujuan?
6. **Di luar lingkup MVP** apa saja?
7. **Ukuran sukses** yang ingin dicapai? (opsional)
8. **Risiko atau hal yang belum pasti?** (opsional)

---

## B. Tools & stack

> Tanyakan pilihan user. Jangan memilihkan stack tanpa persetujuan.  
> Jika user belum tahu atau minta rekomendasi: pakai [rekomendasi-tools.md](./rekomendasi-tools.md) — beri 2–3 opsi + 1 rekomendasi utama dengan alasan singkat.

1. **Antarmuka pengguna:** web / mobile / desktop / CLI / bot / tanpa UI?
2. **Framework / teknologi UI** yang mau dipakai?
3. **Backend / logika:** bahasa & framework? Atau serverless / tanpa backend?
4. **Database:** mau pakai apa? Atau belum butuh database?
5. **Auth / sesi:** ada preferensi mekanisme atau library? (jika ada login)
6. **Penyimpanan file:** perlu? pakai apa?
7. **Integrasi eksternal:** layanan pihak ketiga yang harus dihubungkan?
8. **Hosting / deployment:** target deploy ke mana?
9. **Tool pendukung lain:** queue / cache / worker / CI-CD / testing / linter?
10. **Struktur repo:** satu repo (monorepo) atau beberapa repo?
11. **Tampilan** (jika ada UI): pakai default library atau kustom? Ada referensi, warna, bahasa UI, dark mode? Efek animasi apa yang diinginkan? (istilah ada di [ui-effects.md](./ui-effects.md); default: halus/fungsional)

---

## C. Aturan & batasan

1. **Aturan bisnis keras** yang tidak boleh dilanggar?
2. **Batasan** jumlah pengguna/data, keamanan, privasi, atau performa?
3. **Target waktu / prioritas** jika ada?
4. **Model bisnis** (jika komersial): harga, paket, batas?

---

## D. Ringkasan konfirmasi (sebelum mengisi dokumen)

Agent merangkum ke user dalam format singkat:

```md
Produk: ...
Untuk: ...
Fitur MVP: ...
Login/multi-tenant: ...
Tools & stack: UI=... · Backend=... · DB=... · Deploy=...
Aturan penting: ...
[TBD]: ...
```

Minta user mengonfirmasi atau mengoreksi sebelum lanjut.

---

## Pemetaan jawaban → dokumen

| Jawaban | Masuk ke |
|---------|----------|
| A1–A2 | `prd.md` §1, §2, §4 · `blueprint.md` §1, §2 |
| A3, A6 | `prd.md` §5, §10 · `blueprint.md` §3, §4.2, §9 |
| A4 | `blueprint.md` §4.1 · `data-model.md` |
| A5 | `prd.md` §6 · `architecture.md` §6, §8 |
| A7 | `prd.md` §3 |
| A8 | `prd.md` §11, §12 |
| B1–B6, B8–B9 | `blueprint.md` §6 · `env.md` · `architecture.md` |
| B7 | `prd.md` §9 · `blueprint.md` §4.3 · `env.md` |
| B8 | `operasional.md` |
| B10 | `blueprint.md` §7 |
| B11 | `ui-style.md` · `ui-effects.md` |
| C1 | `prd.md` §7 · `blueprint.md` §5 |
| C2 | `prd.md` §8 · `engineering-prinsip.md` |
| C3 | `blueprint.md` §9 · `tasks/README.md` |
| C4 | `blueprint.md` §8 |

---

## E. Ringkasan jawaban wawancara (2026-12-28)

```md
Produk: Askep — aplikasi web manajemen Asrama Kepulauan Riau (awal: Asrama Putra & Asrama Putri, dapat bertambah)
Untuk: calon warga, warga, pengelola asrama, Super Admin
Fitur MVP: pendaftaran + validasi otomatis + persetujuan, data warga, kamar & penempatan,
  inventaris & fasilitas, keuangan (tagihan terjadwal, upload bukti, verifikasi),
  absensi kegiatan (mis. yasinan), buku tamu, pengumuman, laporan (Excel/CSV + PDF),
  import/export Excel data warga & inventaris (wajib izin), RBAC per asrama
Login/multi-tenant: login email + password (JWT di httpOnly cookie + tabel sesi);
  data dipisah per asrama; RBAC per asrama (user bisa beda role per asrama);
  Super Admin global & role terkunci; menu tetap di DB (bisa di-hide, tidak bisa dihapus)
Tools & stack: UI=React + Vite + TypeScript + Tailwind + shadcn/ui · Backend=Go (Gin + GORM)
  · DB=PostgreSQL · Auth=JWT httpOnly cookie · Storage=volume Docker · Deploy=VPS + Docker Compose
  · Test=Go test + Vitest + Playwright · Lint=golangci-lint + ESLint · CI=GitHub Actions
Aturan penting: menu tidak bisa dihapus; akses menu bisa diberi/dicabut per role per asrama;
  semua query data difilter asrama_id; import/export hanya jika punya izin;
  aturan asrama (iuran, periode, aturan keanggotaan, syarat, kamar) diatur per asrama
[TBD]: nama domain, pemilik produk, nominal & periode iuran awal, jadwal backup
```
