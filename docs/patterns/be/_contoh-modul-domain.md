# Pola Wajib Backend — Modul Domain

> **Peran dokumen:** Acuan wajib struktur & pola implementasi backend per domain.  
> **Diisi oleh:** agent (disetujui user 2026-12-28).  
> **Kapan dipakai:** sebelum dan selama mengerjakan semua task BE (`tasks/be/`).  
> **Sumber kebenaran untuk:** struktur file modul, tanggung jawab layer, naming, alur request, transaksi, audit, test.  
> **Jangan:** mengubah aturan bisnis produk; acuan tetap [blueprint.md](../../blueprint.md), [data-model.md](../../data-model.md), dan [architecture.md](../../architecture.md).

Stack: Go + Gin + GORM v2 + PostgreSQL; validasi request `go-playground/validator` v10; migrasi GORM AutoMigrate. Semua modul domain ada di `backend/internal/modules/<domain>/`; semua akses database lewat GORM, tanpa query SQL mentah.

---

## 1. Struktur modul

```text
backend/internal/
  modules/<domain>/
    model.go        # model GORM + konstanta enum domain
    dto.go          # request/response DTO + filter/pagination
    repository.go   # akses data GORM saja
    service.go      # use case, aturan bisnis, transaksi, audit, kepemilikan
    handler.go      # HTTP handler: bind, validasi bentuk, panggil service, map respons
    routes.go       # registrasi route + middleware yang dipakai
    <domain>_test.go
  middleware/       # auth, session, konteks asrama, requirePermission, CSRF
  audit/            # helper audit.Record (append-only)
  storage/          # file privat + endpoint unduh berizin
  export/           # excelize / PDF
  scheduler/        # scheduler in-process
  database/         # koneksi, GORM AutoMigrate, seed
```

Aturan:
- Satu domain = satu folder; jangan menyebar file domain ke folder layer global.
- Satu file per peran; modul kecil boleh tanpa `dto.go` terpisah jika DTO sedikit, tapi jangan mencampur handler + repository.
- Test co-located dengan modul; integration test yang butuh DB nyata boleh di `backend/tests/` atau `_integration_test.go` dengan build tag/konvensi tim.
- Jangan membuat abstraksi/interface baru sebelum ada dua pemakai nyata (kecuali interface repository minimal untuk unit test service).
- Skema database bersumber dari model GORM; **AutoMigrate** dijalankan lewat command `migrate` (dev/test/prod), bukan file SQL atau perubahan manual. Constraint/index didefinisikan lewat tag GORM (termasuk partial unique index lewat opsi `where`); aturan yang tidak bisa diekspresikan tag divalidasi di service.
- Dilarang raw SQL (`db.Raw`, `db.Exec`, string SQL, `sqlx`/`sqlc`, `gorm.Expr`) di seluruh kode aplikasi. Semua query, agregasi, dan idempotensi memakai query builder GORM (mis. `clause.OnConflict`).

---

## 2. Tanggung jawab layer

| Layer | Boleh | Tidak boleh |
|-------|-------|-------------|
| Route (`routes.go`) | Daftarkan endpoint, pasang middleware | Aturan bisnis, query DB |
| Middleware | Auth, sesi, resolusi konteks asrama aktif, cek izin menu (`is_active` + `role_menus`), CSRF | Aturan bisnis domain |
| Handler | Bind request, validasi bentuk/format via `go-playground/validator`, panggil service, map error → status HTTP/kontrak respons | Query DB, aturan bisnis, hitung total penting |
| Service | Aturan bisnis, cek kepemilikan, transaksi DB, panggil service modul lain lewat interface, `audit.Record`, bentuk DTO aman | Query DB/raw SQL langsung (query lewat repository) |
| Repository | Query/CRUD GORM v2 (tanpa raw SQL), filter `asrama_id` dari parameter bersih, pagination, lock baris | Auth, validasi aturan bisnis, audit, panggil service |
| Model | Struktur tabel, relasi, enum | Logika HTTP, otorisasi |
| Helper bersama (`audit`, `storage`, `export`, `scheduler`) | Infrastruktur lintas modul | Aturan bisnis domain |

---

## 3. Naming

| Objek | Contoh | Aturan |
|-------|--------|--------|
| Folder | `modules/keuangan/` | lowercase domain, sama dengan nama domain di data-model/task |
| Tipe | `TagihanHandler`, `TagihanService`, `TagihanRepository` | PascalCase, prefix domain |
| Constructor | `NewTagihanHandler`, `NewTagihanService`, `NewTagihanRepository` | dependency eksplisit lewat argumen |
| Method | `List`, `Get`, `Create`, `Update`, `Delete`, `Verify`, `PindahKamar` | kata kerja; satu method = satu use case |
| DTO | `CreateTagihanRequest`, `TagihanResponse`, `ListTagihanFilter` | akhiran `Request`/`Response`/`Filter` |
| Error | `ErrTagihanNotFound`, `ErrKamarPenuh` | sentinel error domain di `model.go`/`service.go` |
| Route | `POST /api/v1/pembayaran/:id/verify` | REST, prefix `/api/v1` |

Kode error API konsisten: `BAD_REQUEST`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `VALIDATION_ERROR`, `INTERNAL_ERROR`.

---

## 4. Arah dependensi & alur request

```text
route → middleware (auth → session → konteks asrama → requirePermission)
      → handler (bind + validasi bentuk)
        → service (aturan bisnis + kepemilikan + transaksi + audit)
          → repository (query GORM scoped asrama_id)
            → PostgreSQL
```

- Handler **tidak** mengimpor repository.
- Endpoint publik (`GET /api/v1/public/*`) berada di modul pemilik data (`berita`, `kegiatan`): tanpa middleware auth/CSRF, hanya GET, rate limit, dan **hanya** membaca konten terbit/`tampil_di_publik`; jangan memakai DTO internal atau mengekspos PII/`created_by`/absensi.
- Service **tidak** menjalankan query GORM langsung; query lewat repository (atau service modul lain lewat interface). Service hanya boleh membuka transaksi dengan `db.Transaction` untuk meneruskan `tx` ke repository.
- Repository **tidak** mengimpor service/handler/middleware.
- Jangan ada import melingkar antar-modul; jika dua modul saling butuh, pindahkan orkestrasi ke service/domain pemilik use case atau helper bersama.

---

## 5. Middleware & konteks asrama

- `X-Asrama-Id` (atau parameter route yang disepakati) → middleware memvalidasi keanggotaan user di asrama tersebut dan mengisi konteks:
  ```go
  type AsramaContext struct {
      UserID      uuid.UUID
      AsramaID    *uuid.UUID // nil hanya untuk mode "Semua Asrama" Super Admin
      IsSuperAdmin bool
      RoleID      uuid.UUID
      AllAsrama   bool       // read-only aggregate/list
  }
  ```
- `requirePermission(kodeMenu, aksi)` membaca `role_menus` untuk role di asrama aktif; `aksi` ∈ `view`, `manage`, `import`, `export`; menu `is_active=false` → 403; grup menu tidak punya izin.
- Menu & izin hanya dari asrama aktif (tidak digabung lintas asrama). Super Admin lolos semua menu aktif; mode "Semua Asrama" hanya untuk operasi baca agregat/daftar.
- Aksi tulis selalu butuh `AsramaID` tujuan yang valid (termasuk untuk Super Admin). Jangan pernah memakai `asrama_id` dari body/query mentah sebagai sumber scope.
- Route publik (`/api/v1/public/berita`, `/api/v1/public/berita/:slug`, cover, `/api/v1/public/kegiatan`, cover) tidak memakai `auth/session/active-asrama`; pasang middleware rate-limit publik dan hanya daftarkan GET. Filter `is_published=true AND published_at <= now` (berita) / `tampil_di_publik=true AND tanggal >= hari ini` Asia/Jakarta (kegiatan) dilakukan di service/repository, bukan diserahkan ke klien.

---

## 6. Handler pattern

```go
func (h *TagihanHandler) Verify(c *gin.Context) {
    ctx := c.Request.Context()
    id := parseUUIDParam(c, "id") // 400 jika invalid
    if err := h.service.Verify(ctx, id, currentAsramaContext(c)); err != nil {
        respondError(c, err) // map sentinel error -> status + envelope
        return
    }
    c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": "verified"}})
}
```

- Bind request ke DTO dengan `ShouldBindJSON`/`ShouldBindQuery` + tag `binding` (`required`, format, enum, ukuran) memakai `go-playground/validator` v10; custom validator didaftarkan saat startup. Error bentuk → `422 VALIDATION_ERROR` dengan `details` per field.
- Panggil **satu** method service per aksi; jangan menaruh aturan bisnis di handler.
- Map error domain ke status HTTP di satu helper; jangan bocorkan detail internal/stack trace.
- Jangan mengembalikan model mentah yang memuat field sensitif; gunakan DTO respons.
- Handler publik hanya GET; gunakan DTO publik terpisah (tanpa `created_by`/email/absensi) dan filter konten terbit di service/repository; jangan mengembalikan draft/non-publik walau diminta parameter tambahan.
- List: selalu pagination + filter; total dihitung server-side.

Kontrak error:

```json
{ "error": { "code": "VALIDATION_ERROR", "message": "Pesan untuk pengguna", "details": [{ "field": "email", "message": "Email wajib diisi" }] } }
```

---

## 7. Service pattern

- Satu method = satu use case; terima `context.Context` + DTO/parameter bersih.
- Validasi aturan bisnis & kepemilikan di sini (mis. warga hanya tagihan miliknya; pengelola hanya asrama aktif; kamar tujuan satu asrama).
- Transaksi multi-langkah dibungkus `db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { ... })`; repository menerima `tx` dari service.
- Tulis audit di transaksi yang sama setelah perubahan berhasil (lihat §9).
- Kembalikan DTO aman; jangan kembalikan model mentah berisi `password_hash`, path file internal, atau field sensitif lain.
- Panggil modul lain lewat interface service yang kecil; jangan panggil repository modul lain.
- Panggil storage/export/scheduler lewat helper, bukan filesystem langsung di service domain (kecuali helper tipis yang memang domain).

Contoh alur transaksi pindah kamar:

```go
func (s *WargaService) PindahKamar(ctx context.Context, in PindahKamarRequest, ac AsramaContext) error {
    return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        // 1) lock kamar asal & tujuan, cek asrama sama, kapasitas, alasan wajib
        // 2) update penghuni.kamar_id
        // 3) insert mutasi_kamars
        // 4) audit.Record(ctx, tx, audit.Event{...}) tanpa PII
        return nil
    })
}
```

---

## 8. Repository pattern

- Hanya query/CRUD GORM v2; terima `ctx` dan `tx` (jika dalam transaksi). Dilarang `db.Raw`, `db.Exec`, `gorm.Expr`, atau string SQL.
- Semua query domain memfilter `asrama_id` dari parameter yang sudah diverifikasi service; tidak ada query tanpa scope asrama kecuali method khusus Super Admin yang eksplisit.
- Gunakan `Select`/DTO scan bila perlu; jangan memilih semua kolom untuk respons API.
- Pagination/filter memiliki `ORDER BY` stabil (mis. `created_at DESC, id DESC`).
- Untuk aturan unik/race: andalkan constraint DB (tag GORM) + lock baris (`clause.Locking{Strength: "UPDATE"}`) di transaksi; map pelanggaran unique ke sentinel error domain.
- Jangan loop query (N+1); gunakan join/preload terkendali.
- Jangan mengembalikan field sensitif ke layer atas.

---

## 9. Transaksi & audit

- Wajib satu transaksi untuk operasi saling bergantung, antara lain: approve pendaftaran (update status + buat penghuni + role warga), check-in/out kamar, pindah kamar (update penghuni + insert `mutasi_kamars`), verifikasi/tolak pembayaran (update pembayaran + tagihan), import Excel all-or-nothing, buat asrama + role default, approve/reject yang mengubah beberapa tabel.
- Idempotensi: scheduler tagihan memakai GORM `clause.OnConflict{DoNothing: true}`; unique partial (via tag GORM) untuk pembayaran pending, pendaftaran pending, absensi per kegiatan+warga.
- `audit.Record(ctx, tx, event)` dipanggil di dalam transaksi untuk aksi sensitif (auth, RBAC/asrama/menu, pendaftaran, warga/kamar + pindah kamar, keuangan, inventaris, kegiatan, tamu, pengumuman, pengaduan, pelanggaran, struktur, area/peminjaman, pengguna, import/export, unduh laporan).
- `detail` audit hanya field ringkas (ID, status, jumlah); tanpa PII, password, token, isi file, atau secret.
- Audit append-only: tidak ada endpoint update/delete.

---

## 10. Upload & file

- Validasi MIME asli (`http.DetectContentType`/parser), ukuran maks 5 MB (kecuali aturan lain di blueprint), ekstensi sesuai allowlist, sanitasi nama file, path acak di volume privat (`/data/uploads` per env).
- Jangan menyajikan file sebagai static asset publik; unduh lewat endpoint yang mengecek auth + izin asrama + kepemilikan (termasuk bukti bayar, dokumen pendaftaran, foto pengaduan).
- Jangan menyimpan path file di respons publik bila tidak perlu.

---

## 11. Test

- Unit test service dengan fake repository/audit untuk aturan bisnis & kepemilikan.
- Integration test repository/handler dengan PostgreSQL nyata (AutoMigrate dijalankan sebelum test) untuk query non-trivial, unique constraint, transaksi, isolasi asrama.
- Test wajib mencakup: happy path, validasi 422, 401/403, 404 lintas asrama, race/kapasitas jika relevan, audit event; endpoint publik diuji untuk konten terbit vs draft/non-publik, tanpa PII, cover non-publik tidak dapat diakses, dan rate limit.
- Jalankan `go test ./...` dan `golangci-lint run`; catat bukti di audit task.

---

## 12. Clean code

- Fungsi kecil, satu tanggung jawab, early return; hindari nested if dalam.
- Nama jelas dan konsisten; hindari singkatan ambigu (`req`, `resp` boleh; `x`, `tmp` tidak informatif).
- Hindari magic number/string: pakai konstanta enum/domain.
- Jangan duplikasi aturan bisnis; ekstrak helper bersama hanya jika dipakai ≥2 tempat nyata.
- Error ditangani eksplisit; jangan `panic` untuk error bisnis; jangan menelan error.
- Komentar menjelaskan **mengapa**, bukan mengulang kode; kode mati dihapus.
- Format otomatis: `gofmt`/`goimports` + `golangci-lint`; jangan debat format manual.
- Jangan meninggalkan log debug, TODO tanpa tiket, atau kode fitur di luar task.

---

## 13. Anti-pattern

- Handler mengimpor repository / query GORM langsung.
- Raw SQL (`db.Raw`, `db.Exec`, `gorm.Expr`, string SQL) di layer mana pun, termasuk laporan/agregasi.
- Service menjalankan query GORM langsung (selain membuka transaksi lalu meneruskan `tx` ke repository).
- Repository berisi aturan bisnis/otorisasi.
- Memakai `asrama_id` dari body/query mentah tanpa verifikasi middleware.
- Endpoint DELETE untuk menu/role Super Admin/audit.
- Mengembalikan `password_hash`, token, path file internal, atau model mentah.
- Menggabungkan izin lintas asrama; calon warga diberi akses domain asrama.
- Hard-delete dokumen final (pembayaran terverifikasi, absensi, tamu, mutasi kamar, audit).
- Mengekspos endpoint internal modul sebagai pengganti `/public/*`, atau mengembalikan draft/non-publik/PII di endpoint publik.
- Menulis audit di luar transaksi padahal perubahan DB dalam transaksi (bisa tidak sinkron).
- Log berisi password/token/PII.

---

## 14. Checklist modul BE

- [ ] `model.go`, `dto.go`, `repository.go`, `service.go`, `handler.go`, `routes.go` ada dan bertanggung jawab sesuai tabel §2
- [ ] Route terpasang middleware auth/session/asrama/permission yang tepat
- [ ] Semua query bisnis scoped `asrama_id` dari konteks terverifikasi; Super Admin sesuai aturan
- [ ] Akses DB 100% GORM tanpa raw SQL; skema & constraint lewat model GORM + AutoMigrate
- [ ] Validasi bentuk DTO via `go-playground/validator`; aturan bisnis + kepemilikan di service; error envelope konsisten
- [ ] Transaksi & idempotensi untuk operasi multi-langkah; audit dalam transaksi
- [ ] Upload/file privat dan lewat endpoint berizin (jika ada)
- [ ] Test service + integration test relevan lulus; lint/format lulus
- [ ] Endpoint publik (jika ada) hanya GET + rate limit, hanya konten terbit, DTO tanpa PII, draft/non-publik ditolak
- [ ] Mengikuti checklist keamanan & QA terkait
