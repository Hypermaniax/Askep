# Audit 03b-BE — pendaftaran warga (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03b-be](../../tasks/be/task-03b-be-pendaftaran.md)

## 👤 Anda

- [x] Kontrak/endpoint backend pendaftaran warga berjalan dengan data contoh (pilih asrama → submit → ganti asrama saat pending → approve/reject)
- [x] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (asrama tutup pendaftaran, satu pending per user, approve ganda, dokumen salah format/ukuran)
- [x] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [x] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [x] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [x] Approve dalam satu transaksi (penghuni + role warga di asrama tujuan); dokumen final tidak di-hard-delete; audit approve/reject tercatat
- [x] Asrama tutup pendaftaran ditolak, ganti asrama saat pending memvalidasi ulang, dokumen privat tervalidasi
- [x] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi modul `internal/modules/pendaftaran/` (`model`, `dto`, `repository`, `service`, `handler`, `routes`): tabel `pendaftarans` + `dokumen_pendaftarans` (unique partial `(user_id) WHERE status='pending'` dan `(asrama_id,user_id) WHERE status<>'rejected'` = setara `pending`/`approved`; unique `(pendaftaran_id,jenis)`), status `pending`/`approved`/`rejected`, alasan penolakan, `reviewed_by`/`reviewed_at`; model minimal `warga.Penghuni` (tabel `penghuni`, unique partial penghuni aktif) untuk transaksi approve; `database.Migrate` ditambah model tersebut.
- Alur calon warga: `POST /api/v1/pendaftaran` (JSON atau multipart) memvalidasi asrama aktif + `pendaftaran_dibuka`, jenis kelamin vs `asramas.jenis`, `syarat_asal_daerah`, `wajib_status_pelajar`, kelengkapan `dokumen_wajib`; gagal → 422 tanpa record/file tersimpan; `GET /pendaftaran/saya` mengembalikan pendaftaran terbaru + riwayat + daftar asrama aktif yang membuka pendaftaran; `GET /pendaftaran/form` daftar asrama tersedia; `PATCH /pendaftaran/saya/asrama` hanya saat pending + validasi ulang seluruh syarat/dokumen; `POST /pendaftaran/saya/dokumen` unggah/ganti dokumen pending; `POST /pendaftaran` kedua/duplikat ditolak 409.
- Dokumen: `internal/storage/storage.go` menyimpan file privat di volume `UPLOAD_DIR/pendaftaran/<user_id>/` dengan nama acak 0600, MIME asli via `http.DetectContentType` hanya JPG/PNG/PDF, ukuran maks `MAX_UPLOAD_MB`, nama asli disanitasi; `GET /api/v1/pendaftaran/dokumen/:id` hanya pemilik atau pengguna dengan izin `pendaftaran` view di asrama terkait/Super Admin, dikirim attachment dengan `nosniff`, bukan file statis publik; file dokumen tidak dihapus untuk pendaftaran final (cleanup hanya file yang gagal dibuat saat submit gagal).
- Pengelola: `GET /api/v1/pendaftaran?status=&page=&per_page=` dengan middleware Auth + `Asrama` + izin `pendaftaran` view, filter asrama aktif + status + pagination, Super Admin mode Semua Asrama dapat melihat lintas asrama; `POST /pendaftaran/:id/approve` dan `POST /pendaftaran/:id/reject` dengan izin `pendaftaran` manage; approve transaksi mengunci baris, cek status pending + belum ada penghuni aktif, ubah status/reviewer, buat `penghuni` aktif, assign role `warga` asrama tujuan lewat `AccessService.AssignWargaRole`, audit `pendaftaran.approve`; reject wajib alasan, audit `pendaftaran.reject` tanpa PII; approve ganda → 409; approve lintas asrama → 403; setelah rejected boleh daftar ulang.
- Audit event tambahan: `pendaftaran.submit`, `pendaftaran.upload_dokumen`, `pendaftaran.change_asrama`, `pendaftaran.approve`, `pendaftaran.reject`; detail tanpa PII/isi dokumen.
- Test: `go test ./...` lulus (14 package, 35 test); integration `TEST_DATABASE_URL=... go test -tags=integration ./tests -count=1` lulus **6 test** (5 sebelumnya + `TestPendaftaranIntegration`: asrama buka/tutup, list asrama tersedia, submit tanpa dokumen/format salah ditolak tanpa record, submit multipart PDF valid, submit ganda 409, ganti asrama pending validasi ulang + asrama tutup ditolak, unduh dokumen pemilik 200 vs pengguna lain 403, calon tidak bisa approve, list pengelola filter pending, approve → penghuni aktif + role warga + `/me/menus` warga, approve ganda 409, reject tanpa alasan 422 + reject valid, daftar ulang setelah rejected, approve lintas asrama 403, gender tidak cocok 422); perbaikan bug 03a: flag false `pendaftaran_dibuka`/`is_active`/`wajib_status_pelajar` saat create asrama kini tersimpan benar.
- Lint/format/build: `gofmt -l .` kosong; `golangci-lint run ./...` dan `golangci-lint run --build-tags=integration ./...` 0 issue; `go vet ./...` dan `go build ./...` lulus; grep raw SQL (`db.Raw`/`db.Exec`/`gorm.Expr`/`sqlx`/`sqlc`) kosong. Smoke Compose tidak diulang khusus 03b; migrasi dan transaksi diuji lewat integration PostgreSQL lokal.
- Kontrol keamanan relevan: submit/upload/unduh wajib login + CSRF; calon hanya melihat/mengubah miliknya; dokumen tidak disajikan statis, hanya lewat endpoint berizin; validasi MIME asli + batas ukuran + sanitasi nama; approve/reject dibatasi izin menu & asrama aktif; `asrama_id` untuk scope dari middleware; role warga dicari server-side; audit tanpa PII; tidak ada raw SQL.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user ("lanjut") dan dilanjutkan ke Task 03c-BE pada 2026-12-29.
