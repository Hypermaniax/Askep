# Audit 03g-BE — buku tamu (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03g-be](../../tasks/be/task-03g-be-buku-tamu.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend buku tamu berjalan dengan data contoh (catat tamu masuk → isi jam keluar → filter tanggal)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (waktu keluar lebih awal ditolak, warga asrama lain ditolak)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [ ] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [ ] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [ ] Validasi waktu & warga satu asrama terbukti; pencatatan/perubahan tamu tercatat di Audit
- [ ] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [ ] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- ______

## Hasil (diisi user)

- Pass / Fail / N/A: ______
- Catatan: ______
