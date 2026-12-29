# Audit 03g-BE — buku tamu (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03g-be](../../tasks/be/task-03g-be-buku-tamu.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend buku tamu berjalan dengan data contoh (catat tamu masuk → isi jam keluar → filter tanggal)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (waktu keluar lebih awal ditolak, warga asrama lain ditolak)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [x] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [x] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [x] Validasi waktu & warga satu asrama terbukti; pencatatan/perubahan tamu tercatat di Audit
- [x] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi `internal/modules/tamu/` (`model`, `dto`, `repository`, `service`, `handler`, `routes`): tabel `tamus` (asrama_id, nama varchar(120), no_hp varchar(30), asal varchar(120), tujuan text, warga_id FK users nullable, waktu_masuk timestamptz, waktu_keluar timestamptz nullable, catatan text, dicatat_oleh FK users, index waktu_masuk, created_at/updated_at); AutoMigrate di `database.Migrate` dan drop list test helper diperbarui. Relasi `Asrama`, `Warga` (users), `Pencatat` (users) eksplisit dengan FK RESTRICT/CASCADE.
- Endpoint internal `/api/v1/tamu` (Auth + Asrama + izin menu `buku_tamu`): `GET /tamu` (filter `tanggal_dari`/`tanggal_sampai` format YYYY-MM-DD inklusif berdasarkan hari Asia/Jakarta terhadap `waktu_masuk`, rentang terbalik/invalid ditolak 422; pencarian `q` case-insensitive pada nama/no_hp/asal/tujuan/catatan; pagination default 20 maks 100, urut `waktu_masuk DESC, id DESC`), `POST /tamu` (201), `GET /tamu/:id`, `PATCH /tamu/:id`; `GET /tamu/warga` daftar warga aktif untuk pilihan warga dituju (hanya penghuni `active` di asrama aktif yang `asramas.is_active=true` dan `users.is_active=true`; Super Admin tanpa header lintas asrama dengan label). Tidak ada endpoint hapus karena buku tamu termasuk dokumen final yang tidak di-hard-delete (blueprint §5) dan operasi yang diminta hanya tambah/isi waktu keluar/edit.
- Create: `waktu_masuk` opsional default sekarang UTC; `waktu_keluar` opsional; input waktu menerima RFC3339/RFC3339Nano atau `YYYY-MM-DDTHH:MM[:SS]` tanpa zona yang ditafsirkan Asia/Jakarta lalu disimpan UTC; `waktu_keluar` tidak boleh sebelum `waktu_masuk` (422 field `waktu_keluar`), sama dengan waktu masuk diperbolehkan; `catatan` opsional (maks 2000). Update parsial: nama/no_hp/asal/tujuan/warga_id (`null` menghapus warga dituju)/waktu_masuk (`null`/kosong ditolak 422)/waktu_keluar (`null`/kosong menghapus, diisi ulang harus >= waktu masuk efektif)/catatan; validasi silang memakai nilai efektif sehingga mengubah `waktu_masuk` melewati `waktu_keluar` yang tersimpan ditolak 422; request tanpa perubahan tidak menulis audit.
- Validasi server: nama/asal/tujuan wajib non-kosong setelah trim (spasi saja ditolak 422); no_hp wajib format wajar (`^\+?[0-9][0-9\s-]*$`, 8–15 digit, opsional `+`/spasi/strip), maks 30; warga_id jika diisi harus penghuni berstatus `active` di asrama tamu (warga asrama lain/tidak dikenal/nonaktif 422 field `warga_id`); Super Admin tanpa header pemilihan asrama ditolak middleware Asrama (400) dan Create/Update mode Semua Asrama ditolak 403; semua respons internal menyertakan `warga_nama`, `pencatat_nama`, `asrama_nama`, `waktu_masuk`/`waktu_keluar` dan `dicatat_oleh`.
- Isolasi & izin: list/detail hanya asrama aktif (Super Admin mode Semua Asrama lintas asrama read-only); pengelola A dapat list/detail/create/update tamu A dan opsi warga A, ditolak 403 untuk detail/ubah tamu B dan create di asrama B; pengelola B tidak terlibat; warga tidak memiliki menu `buku_tamu` sehingga list/create ditolak 403; tanpa login 401; ID invalid 400; tamu tidak ada 404; filter tanggal/rentang invalid 422.
- Audit: `tamu.create` (detail hanya `waktu_masuk` dan `ada_warga_dituju` boolean) dan `tamu.update` (detail hanya daftar nama field yang berubah, tanpa nilai/no_hp/tujuan/catatan); entitas `tamu`, AsramaID, user pelaku, EntitasID tamu; tidak menyimpan PII berlebih di detail audit.
- Data contoh teruji: tamu masuk default waktu sekarang; tamu dengan `warga_id` aktif; isi waktu keluar, hapus warga dituju, hapus/isi ulang waktu keluar, edit catatan; filter tanggal 15/16 Januari 2025 membuktikan batas hari Asia/Jakarta (tamu 23:30 WIB tanggal 15 masuk filter 15 meski UTC tanggal 15 16:30, tamu 00:30 WIB tanggal 16 masuk filter 16); pencarian asal/no HP/tujuan case-insensitive; pagination.
- Test: `go test ./...` lulus **45 test di 19 package** (package `tamu` ikut terhitung); integration `TEST_DATABASE_URL=... go test -tags=integration ./tests -count=1` lulus **11 test** (10 sebelumnya + `TestTamuIntegration`: default waktu masuk, validasi wajib/no HP/format waktu/waktu keluar lebih awal/warga asrama lain/warga tidak dikenal 422, konversi WIB→UTC, opsi warga aktif per asrama & super semua asrama, update waktu keluar/catatan/warga null/waktu keluar null/isi ulang, tolak ubah waktu masuk melewati waktu keluar, validasi patch, filter tanggal WIB, pencarian case-insensitive, pagination, rentang/tanggal invalid 422, isolasi A/B 403, ID invalid 400/tidak ada 404, tanpa login 401, warga 403, super tanpa header 400, pengelola A izin A/tolak B, audit create=6 update=5 dan detail audit tanpa no_hp/tujuan/catatan).
- Lint/format/build: `gofmt -l .` kosong; `golangci-lint run ./...` dan `golangci-lint run --build-tags=integration ./...` 0 issue; `go vet ./...` dan `go build ./...` lulus; grep raw SQL (`db.Raw`/`db.Exec`/`gorm.Expr`/`sqlx`/`sqlc`) kosong. Smoke Compose tidak diulang khusus 03g; migrasi, CRUD, filter, validasi, isolasi, dan audit diuji lewat integration PostgreSQL lokal.
- Kontrol keamanan relevan: internal hanya untuk user login dengan `can_view`/`can_manage` menu `buku_tamu`; isolasi asrama ditegakkan server pada list/detail/create/update/opsi warga; Super Admin tanpa konteks asrama hanya baca; validasi waktu/warga/no HP server-side; tidak ada endpoint publik/delete; tanpa raw SQL; audit bebas PII berlebih; error tidak membocorkan detail internal.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user ("lanjutkan") dan dilanjutkan ke Task 03h-BE pada 2026-12-29.
