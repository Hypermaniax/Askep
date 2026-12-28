# Audit 03c-BE — data warga, kamar & pindah kamar (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03c-be](../../tasks/be/task-03c-be-warga-kamar.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend data warga, kamar & pindah kamar berjalan dengan data contoh (buat kamar → check-in → pindah kamar beralasan → check-out)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (kamar penuh, pindah tanpa alasan, kamar asrama lain, pindah ke kamar yang sama)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [x] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [x] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [x] Kapasitas kamar dicek dalam transaksi; satu kamar aktif per warga per asrama; pindah kamar atomik + alasan wajib
- [x] `mutasi_kamars` append-only; audit event tercatat; kamar tak dihapus jika ada riwayat
- [x] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi `internal/modules/kamar/` (`model`, `dto`, `repository`, `service`, `handler`, `routes`): tabel `kamars` unik `(asrama_id,kode)`, kapasitas > 0, `is_active`; CRUD + filter (`is_active`, `q`), pagination, jumlah penghuni aktif per kamar dihitung batch; `DELETE` menolak bila ada penghuni aktif, menonaktifkan (`is_active=false`) bila ada riwayat penghuni/mutasi, hard-delete hanya kamar tanpa riwayat; audit `kamar.create/update/delete/deactivate`; izin menu `kamar` (view/manage) + konteks asrama aktif (Super Admin mode Semua Asrama hanya baca; target tulis wajib asrama aktif).
- Implementasi `internal/modules/warga/` (`model`, `dto`, `repository`, `service`, `handler`, `routes`): `penghuni` (`active`/`moved_out`, `check_in_at`, `check_out_at`, FK kamar, unique partial satu penghuni aktif per user+asrama), `mutasi_kamars` append-only (kamar asal/tujuan, alasan, pelaku, waktu; tanpa endpoint ubah/hapus), riwayat mutasi di detail warga; `GET /warga` filter status/kamar/pencarian + pagination, `GET /warga/:id` + riwayat, `POST /warga/:id/check-in`, `POST /warga/:id/check-out`, `POST /warga/:id/pindah-kamar`, `PATCH /warga/:id/status` (`is_active` akun); izin menu `data_warga` (view/manage) + `Asrama`; `{id}` menerima ID penghuni atau user ID (fallback lookup aktif di asrama aktif); check-in langsung user tanpa penghuni membuat penghuni aktif + assign role `warga`; audit `warga.check_in`, `warga.check_out`, `kamar.pindah`, `warga.set_active`.
- Aturan transaksi: check-in mengunci baris kamar (`FOR UPDATE`), cek kamar aktif + satu asrama, hitung penghuni aktif < kapasitas, tolak check-in ganda; check-out mengisi `check_out_at` + status `moved_out` sehingga slot kapasitas lepas; pindah kamar mengunci penghuni + kedua kamar (urut ID), menolak tanpa alasan, kamar sama, kamar penuh, kamar lintas asrama/nonaktif, belum check-in, lalu update `penghuni.kamar_id` + insert `mutasi_kamars` + audit dalam satu transaksi; menonaktifkan akun warga membuat login/sesi lama gagal karena `users.is_active=false`; semua daftar/detail dibatasi `asrama_id` konteks (pengelola A ditolak akses kamar B; Super Admin lintas asrama sesuai aturan).
- Test: `go test ./...` lulus (15 package, 35 test); integration `TEST_DATABASE_URL=... go test -tags=integration ./tests -count=1` lulus **7 test** (6 sebelumnya + `TestWargaKamarIntegration`: buat kamar A1/A2/A3/B1 + kode duplikat 409, check-in kapasitas 2 lalu kamar penuh 409, check-in ganda 409, filter/pagination warga, pindah tanpa alasan/sama/penuh/lintas asrama ditolak 422/409, pindah valid + riwayat mutasi + nama pelaku, check-out + check-in memakai slot yang dilepas, nonaktif/aktif warga + login ditolak saat nonaktif, hapus kamar berpenghuni 409 lalu nonaktifkan kamar berriwayat, pengelola A ditolak kamar B, role warga hasil check-in langsung).
- Lint/format/build: `gofmt -l .` kosong; `golangci-lint run ./...` dan `golangci-lint run --build-tags=integration ./...` 0 issue; `go build ./...` dan `go vet ./...` lulus (diverifikasi saat check terakhir); grep raw SQL (`db.Raw`/`db.Exec`/`gorm.Expr`/`sqlx`/`sqlc`) kosong. Smoke Compose tidak diulang khusus 03c; migrasi/transaksi diuji lewat integration PostgreSQL lokal.
- Kontrol keamanan relevan: semua mutasi wajib auth + CSRF + izin menu + konteks asrama; `asrama_id`/kapasitas diambil dari data server, bukan body; lock baris kamar/penghuni untuk mencegah race kapasitas; query scope asrama; error tidak membocorkan detail internal; audit tanpa PII; tidak ada endpoint hapus mutasi; kamar berriwayat dinonaktifkan bukan dihapus.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user ("lanjutkan") dan dilanjutkan ke Task 03d-BE pada 2026-12-29.
