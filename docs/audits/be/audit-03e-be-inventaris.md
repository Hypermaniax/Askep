# Audit 03e-BE — inventaris & fasilitas (backend)

> **Peran dokumen:** Verifikasi task backend. Diisi agent (🤖, Bukti) + user (👤, Pass/Fail). Bukan instruksi kerja.

Setelah task: [task-03e-be](../../tasks/be/task-03e-be-inventaris.md)

## 👤 Anda

- [ ] Kontrak/endpoint backend inventaris & fasilitas berjalan dengan data contoh (tambah kasur per kamar, tambah AC fasilitas umum, edit kondisi)
- [ ] Aturan bisnis backend sesuai blueprint terbukti di kasus normal & kasus batas (kamar asrama lain ditolak, jumlah 0 ditolak, filter/pagination)
- [ ] Data tidak bocor ke asrama/pengguna lain (Super Admin sesuai aturan)

## 🤖 Agent

- [x] Mengikuti pola wajib [BE](../../patterns/be/_contoh-modul-domain.md) & clean code; lint/format lulus
- [x] Aturan bisnis, validasi & isolasi ditegakkan server-side (bukti: test/QA)
- [x] Validasi kamar satu asrama, jumlah, kondisi enum terbukti; mutasi inventaris tercatat di Audit
- [x] Test backend + integration terkait lulus; hasil dicatat di Bukti ([testing.md](../../testing.md))
- [x] Kontrol keamanan relevan lulus; tidak ada temuan kritis ([keamanan-checklist.md](../../keamanan-checklist.md))

## Bukti

- Implementasi `internal/modules/inventaris/` (`model`, `dto`, `repository`, `service`, `handler`, `routes`): tabel `inventaris` dengan `asrama_id` (FK asramas), `kamar_id` nullable (FK kamars; NULL = fasilitas umum), `nama` (120), `kategori` (80), `jumlah` int > 0, `kondisi` enum `baik`/`rusak_ringan`/`rusak_berat`, `catatan`, timestamps; `database.Migrate` dan drop list test helper diperbarui.
- CRUD `/api/v1/inventaris` (Auth + Asrama + izin menu `inventaris`): `GET /inventaris` list pagination default 20/maks 100 dengan filter `kamar_id` (UUID), `lokasi=umum|kamar` (NULL/non-NULL), `kategori` (case-insensitive exact), `kondisi` enum, pencarian `q` pada nama/kategori/catatan, serta `sort=nama_asc|nama_desc|terbaru|terlama` (whitelist, default `nama_asc`); `GET /inventaris/:id`; `POST /inventaris` (201); `PATCH /inventaris/:id`; `DELETE /inventaris/:id` (200 `{id, deleted:true}`, tanpa bulk delete); `GET /inventaris/kamars` daftar kamar aktif untuk pilihan lokasi (hanya kamar aktif di asrama aktif; Super Admin mode Semua Asrama mendapat semua kamar aktif dengan label asrama).
- Validasi server: nama/kategori wajib non-kosong (trim), `jumlah > 0`, `kondisi` enum valid (binding validator + pengecekan service); `kamar_id` saat create/update harus kamar yang ada dan `kamar.asrama_id == asrama aktif` (lintas asrama → 422 with field `kamar_id`); update `kamar_id: null` memindahkan item menjadi fasilitas umum; update tanpa field tidak mengubah data; filter invalid → 422.
- Isolasi & izin: semua query list/filter memakai `asrama_id` konteks (Super Admin mode Semua Asrama read-only lintas asrama; aksi tulis tanpa asrama aktif → 400; Super Admin konteks asrama memilih hanya data asrama itu); detail/update/delete item beda asrama → 403; pengelola A tidak bisa list/detail/ubah/hapus inventaris B dan tidak bisa membuat di asrama B; warga tanpa menu `inventaris` ditolak 403 untuk list/opsi kamar/detail/create; mutasi memerlukan `can_manage`.
- Audit: transaksi create/update/delete mencatat `inventaris.create`, `inventaris.update`, `inventaris.delete` (entitas `inventaris`, asrama + user pelaku, detail create nama/kategori/jumlah/kondisi, delete nama; tanpa data sensitif); aksi gagal/validasi/otorisasi tidak mencatat audit.
- Test: `go test ./...` lulus **45 test di 17 package**; integration `TEST_DATABASE_URL=... go test -tags=integration ./tests -count=1` lulus **9 test** (8 sebelumnya + `TestInventarisIntegration`: opsi kamar aktif A tanpa kamar nonaktif/B, super semua asrama dapat 3 kamar aktif; create AC fasilitas umum + kasur per kamar + lemari + kipas + item B; validasi jumlah 0/kondisi invalid/nama kosong/kategori kosong/kamar asrama lain 422; update kondisi/jumlah/catatan, jumlah 0 422, pindah ke kamar B 422, pindah ke kamar A1 lalu `kamar_id:null` jadi fasilitas umum; filter lokasi umum/kamar/kamar_id/kondisi/kategori case-insensitive/q, pagination, sort nama_desc, filter invalid 422; isolasi detail B via A 403; pengelola A list 4 item sendiri, detail/update/delete item B 403, create di B 403, create+delete sendiri 200 dan item terhapus 404, opsi kamar A 2; pengelola B hanya lihat item B dan detail A 403; warga tanpa menu ditolak 403 list/opsi/detail/create; super mode semua asrama lihat 5 item, create tanpa header 400, get lintas asrama 200, konteks B lihat item A 403, hapus item A via header A 200; audit create=6, update=3, delete=2).
- Lint/format/build: `gofmt -l .` kosong; `golangci-lint run ./...` dan `golangci-lint run --build-tags=integration ./...` 0 issue; `go vet ./...` dan `go build ./...` lulus; grep raw SQL (`db.Raw`/`db.Exec`/`gorm.Expr`/`sqlx`/`sqlc`) kosong. Smoke Compose tidak diulang khusus 03e; migrasi, validasi, filter, dan isolasi diuji lewat integration PostgreSQL lokal.
- Kontrol keamanan relevan: seluruh endpoint wajib auth; mutasi wajib CSRF + izin `inventaris` manage + asrama aktif; list/detail dibatasi asrama/izin `inventaris` view; `asrama_id` diambil dari konteks middleware, bukan body; `kamar_id` diverifikasi milik asrama yang sama; tidak ada raw SQL; pencarian memakai parameter binding; error tidak membocorkan detail internal; audit tanpa PII.

## Hasil (diisi user)

- Pass / Fail / N/A: Pass
- Catatan: Diverifikasi user ("lanjutkan") dan dilanjutkan ke Task 03f-BE pada 2026-12-29.
