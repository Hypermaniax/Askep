# Pola Wajib Frontend — Fitur

> **Peran dokumen:** Acuan wajib struktur & pola implementasi frontend per fitur.  
> **Diisi oleh:** agent (disetujui user 2026-12-28).  
> **Kapan dipakai:** sebelum dan selama mengerjakan semua task FE (`tasks/fe/`).  
> **Sumber kebenaran untuk:** struktur file fitur, custom hooks, query key, form, izin UI, state, test.  
> **Jangan:** mengubah aturan bisnis produk; acuan tetap [blueprint.md](../../blueprint.md), [architecture.md](../../architecture.md), dan [ui-style.md](../../ui-style.md).

Stack: React + Vite + TypeScript + Tailwind CSS + shadcn/ui + TanStack Query + React Hook Form + Zod + React Router + TanStack Table; HTTP lewat fetch wrapper `lib/api-client.ts` (tanpa Axios).

---

## 1. Struktur fitur & halaman

```text
frontend/src/
  pages/<domain>/
    <Domain>ListPage.tsx        # halaman tipis: route params/filter + komposisi komponen
    <Domain>DetailPage.tsx
  features/<domain>/
    api.ts                      # fungsi HTTP murni (tanpa React)
    query-keys.ts               # definisi query key per asrama + filter
    schemas.ts                  # Zod schema + tipe turunan
    hooks/
      use<Domain>List.ts        # useQuery list + pagination/filter
      use<Domain>Detail.ts      # useQuery detail
      use<Domain>Form.ts        # RHF + Zod + submit + map error 422
      use<Domain>Actions.ts     # useMutation aksi + invalidasi query
    components/                 # komponen UI fitur (presentational/form/table)
  hooks/                        # hook lintas fitur: usePermissions, useActiveAsrama, useDebounce, dll
  lib/                          # api-client (fetch wrapper), auth/asrama context, format helper
  components/ui/                # shadcn/ui
  routes/                       # React Router: definisi route + guard
  e2e/                          # Playwright
```

Aturan:
- Satu domain/fitur = satu folder di `features/<domain>/`; nama domain sama dengan backend (`modules/<domain>`).
- Halaman di `pages/<domain>/` hanya merakit layout + hook/komponen fitur; tidak fetch langsung.
- Fitur tidak mengimpor fitur lain secara langsung; kode bersama hanya di `hooks/`, `lib/`, atau `components/ui/` setelah dipakai ≥2 fitur.
- Komponen fitur tidak memanggil `api.ts` langsung; selalu lewat custom hook.
- Halaman publik (`/`, `/berita`, `/berita/:slug`, `/kegiatan`) berada di `pages/beranda/` + `features/beranda/`; hanya memanggil endpoint `/public/*` lewat `apiClient`, tanpa aksi admin, dan agregat lintas asrama diberi label asrama.

---

## 2. Tanggung jawab file

| File | Boleh | Tidak boleh |
|------|-------|-------------|
| Page | Route params, susun komponen, pilih varian tampilan | Fetch, aturan bisnis, query key |
| `api.ts` | Fungsi request HTTP bertipe, panggil `apiClient` | State React, hook, validasi bisnis |
| `query-keys.ts` | Factory key konsisten (`list`, `detail`, `byAsrama`) | Request HTTP |
| `schemas.ts` | Zod schema + `z.infer` tipe form/filter | Panggil API |
| `hooks/use<Domain>List` | `useQuery`, parameter filter/pagination, return data/loading/error | Render JSX |
| `hooks/use<Domain>Detail` | `useQuery` detail berdasarkan id | Aturan bisnis |
| `hooks/use<Domain>Form` | RHF + `zodResolver`, submit mutation, map 422 ke field, reset | Render form/JSX |
| `hooks/use<Domain>Actions` | Mutation aksi + invalidasi query terkait | Aturan bisnis baru |
| `components/` | Render, event UI, panggil hook | Fetch langsung, hardcode izin |
| `hooks/` global | Hook lintas fitur (permission, asrama aktif, debounce) | Logika domain spesifik |

---

## 3. Naming

| Objek | Contoh |
|-------|--------|
| Folder | `features/keuangan/`, `pages/keuangan/` |
| Hook list/detail | `useTagihanList`, `useTagihanDetail` |
| Hook form | `useTagihanForm` |
| Hook aksi | `useTagihanActions` (atau `useVerifikasiPembayaran` bila satu aksi) |
| API function | `listTagihan`, `getTagihan`, `uploadBuktiPembayaran` |
| Query key | `tagihanKeys.list(asramaId, params)`, `tagihanKeys.detail(asramaId, id)` |
| Komponen | `TagihanTable`, `UploadBuktiDialog`, `PembayaranDetail` |
| Schema | `tagihanFilterSchema`, `uploadBuktiSchema` |

Gunakan PascalCase untuk komponen/tipe; camelCase untuk fungsi/variabel; nama file komponen PascalCase, file hook/API camelCase atau sesuai konvensi yang disepakati dan konsisten.

---

## 4. API client & error handling

- Semua request lewat satu `apiClient` (fetch wrapper) di `lib/api-client.ts`: base URL `/api/v1`, `credentials: 'include'` (cookie HttpOnly), tambahkan header `X-Asrama-Id` dari asrama aktif bila ada, dan header CSRF sesuai kontrak backend.
- Jangan memakai Axios atau `fetch` langsung di fitur/halaman; jangan menyimpan token/sesi di `localStorage`/`sessionStorage`.
- Panggilan publik tidak mengirim `X-Asrama-Id` dan tidak memerlukan login; jangan mengarahkan 401 ke halaman login untuk endpoint publik. Respons 404 (draft/tidak ada) ditampilkan sebagai state tidak ditemukan.
- Normalisasi error menjadi `ApiError { status, code, message, details }`:
  - `401` → bersihkan state auth & arahkan ke halaman masuk
  - `403` → tampilkan state "tanpa izin"
  - `404` → state "tidak ditemukan"
  - `422` → kembalikan `details` ke field form
  - `5xx`/jaringan → state error dengan opsi coba lagi
- Error envelope backend:
  ```json
  { "error": { "code": "VALIDATION_ERROR", "message": "Pesan", "details": [{ "field": "email", "message": "Wajib diisi" }] } }
  ```
- Upload file pakai `FormData` lewat `apiClient`; unduh file privat lewat request berizin (blob/object URL), bukan `<a href>` ke path statis.

---

## 5. Query key & cache (TanStack Query)

- Query key selalu memuat asrama aktif + parameter filter:
  ```ts
  export const tagihanKeys = {
    all: (asramaId: string) => ['tagihan', asramaId] as const,
    list: (asramaId: string, params: ListTagihanParams) => [...tagihanKeys.all(asramaId), 'list', params] as const,
    detail: (asramaId: string, id: string) => [...tagihanKeys.all(asramaId), 'detail', id] as const,
  }
  ```
- Mode "Semua Asrama" (Super Admin, read-only): gunakan key khusus `'all'` dan jangan tampilkan aksi tulis.
- Halaman publik lintas asrama: gunakan key khusus `['public', ...]` (tanpa `asramaId`); ini satu-satunya pengecualian aturan `asramaId`, dan hanya untuk endpoint `/public/*`.
- Setelah mutasi berhasil: `invalidateQueries` pada key domain terkait (atau `setQueryData` jika aman) — jangan lupa list & detail.
- Saat ganti asrama aktif: hapus/invalidate cache query domain asrama sebelumnya agar data asrama lain tidak tampil (mis. `queryClient.removeQueries({ queryKey: ['tagihan'] })`).
- `staleTime` wajar; jangan matikan retry untuk error 401/403/422.
- State UI (dialog terbuka, tab) lokal komponen; server state hanya di TanStack Query.

---

## 6. Custom hooks

- Setiap fitur wajib memiliki custom hooks; halaman/komponen tidak memanggil `api.ts` langsung.
- Hook tidak merender JSX; kembalikan data, status, error, dan aksi yang jelas.
- `use<Domain>List(params)`:
  - membungkus `useQuery` dengan `queryKey` dari `query-keys.ts`
  - mengembalikan `{ data, items, meta, isLoading, isFetching, error, refetch }`
- `use<Domain>Detail(id)`:
  - `enabled: Boolean(id)`; tangani 404 sebagai state not found.
- `use<Domain>Form({ initialData, onSuccess })`:
  ```ts
  const form = useForm<FormValues>({ resolver: zodResolver(schema), defaultValues });
  const mutation = useMutation({ mutationFn: apiFn, onSuccess });
  // submit: mutation.mutateAsync(values) -> jika ApiError 422, map details ke form.setError(field, ...)
  return { form, submit: form.handleSubmit(...), isSubmitting: mutation.isPending, error: mutation.error };
  ```
  - Validasi klien hanya cermin dari aturan bentuk; server tetap penentu.
  - Jangan menambah aturan bisnis baru di schema klien.
- `use<Domain>Actions()`:
  - kumpulan mutation aksi (approve/reject/verify/pindahKamar/import/export dll)
  - tiap mutation: panggil API, invalidasi query key terkait, return `{ mutate, isPending, error }`
  - aksi berisiko memakai konfirmasi di komponen/dialog sebelum memanggil hook.
- Hook bersama di `frontend/src/hooks/`:
  - `usePermissions()` → `can(menuKode, aksi)` berdasarkan menu/izin asrama aktif dari `/me/menus`
  - `useActiveAsrama()` → asrama aktif, daftar asrama, `setActiveAsrama`, status mode Semua Asrama
  - `useDebounce` dan helper UI lain yang dipakai lintas fitur.

---

## 7. Form, list, dan state

- Form: React Hook Form + Zod; label eksplisit, error per field, tombol disabled saat submit, pesan sukses/error jelas.
- List: filter + pagination disimpan di URL query params agar bisa di-refresh/back; tabel/filter memakai TanStack Table + komponen DataTable shadcn/ui; empty state informatif; loading skeleton/spinner; total dari server.
- Format: tanggal locale `id-ID` (mis. `28 Des 2026`), uang `Rp1.250.000`, waktu Asia/Jakarta; helper format di `lib/format.ts`.
- State wajib tiap tampilan data: loading, kosong, error, sukses, disabled, tanpa izin.
- Output pengguna di-escape; jangan render HTML mentah dari API tanpa sanitasi.
- Landing publik: marquee/ribbon hanya di `/` dan wajib punya tombol pause/stop + menghormati reduced motion; teks penting tetap tersedia tanpa animasi. Jangan menampilkan angka/testimoni karangan.

---

## 8. Izin & konteks asrama di UI

- Menu sidebar diambil dari `/me/menus` (pohon bergrup); grup collapsible tanpa izin, prun grup kosong, buka grup yang memuat route aktif.
- Sembunyikan/disable aksi berdasarkan `usePermissions()`; ini hanya UX — server tetap penegak utama. Respons `403` harus ditangani sebagai state tanpa izin.
- Ganti asrama aktif memuat ulang menu + data; route tetap dijaga di level router React Router (layout guard).
- Calon warga hanya melihat Dashboard (status), Pendaftaran, Profil.
- Super Admin: pemilih asrama + mode "Semua Asrama" untuk tampilan agregat/daftar baca; aksi tulis wajib memilih asrama terlebih dahulu.

---

## 9. Clean code

- Komponen kecil, satu tanggung jawab; pisahkan komponen presentational dan hook logika.
- Hindari duplikasi logika fetch/format; ekstrak ke `hooks/`/`lib/` hanya jika dipakai ≥2 tempat.
- Tidak ada magic number/string; konstanta bersama di file domain/konstanta.
- Nama variabel/fungsi jelas; hindari `any`; gunakan tipe dari `schemas.ts`/kontrak API.
- Early return untuk loading/error/empty; jangan useEffect untuk fetch data server (gunakan TanStack Query).
- Jangan meninggalkan console.log, kode mati, atau komponen raksasa.
- Format otomatis: Prettier + ESLint; jangan debat format manual; CI memeriksa lint/format/typecheck.

---

## 10. Test

- Vitest + React Testing Library untuk komponen/hook penting (state, izin, error 422).
- Playwright E2E untuk alur utama tiap modul (happy path + kasus izin/error penting).
- Mock di batas `apiClient`/fetch; jangan menambah library mocking baru tanpa persetujuan.
- Jalankan `npm run lint`, typecheck, unit test, E2E terkait; catat bukti di audit task.

---

## 11. Anti-pattern

- `fetch`/Axios langsung di halaman/komponen/fitur di luar `apiClient`.
- Duplikasi server state di `useState`/Context global.
- Query key tanpa `asramaId` sehingga data asrama lain terbawa.
- Hardcode daftar menu/izin/role di komponen.
- Menyimpan token/sesi di localStorage/sessionStorage.
- Menganggap menu tersembunyi sebagai keamanan.
- `useEffect` berulang untuk fetch data; lupa invalidasi setelah mutasi.
- Form tanpa label/error field; membiarkan submit saat pending.
- Render HTML mentah dari API; membuka file privat lewat URL statis.
- Komponen/halaman raksasa berisi aturan bisnis dan fetch.
- Halaman publik memanggil endpoint internal atau menampilkan draft/data privat; marquee tanpa pause/fallback reduced motion.

---

## 12. Checklist fitur FE

- [ ] Halaman tipis di `pages/<domain>/`, fitur di `features/<domain>/` (api, query-keys, schemas, hooks/, components/)
- [ ] Custom hooks `use<Domain>List/Detail/Form/Actions` tersedia; komponen tidak memanggil `api.ts` langsung
- [ ] Query key memuat asrama aktif; invalidasi setelah mutasi & saat ganti asrama
- [ ] Form RHF + Zod; error 422 dipetakan ke field; 401/403 ditangani
- [ ] Izin UI dari `/me/menus`/`usePermissions`; state tanpa izin tersedia; guard route React Router
- [ ] Request lewat `apiClient` (fetch wrapper), bukan Axios/fetch langsung; list/filter memakai TanStack Table
- [ ] State loading/kosong/error/sukses/disabled lengkap; aksesibilitas & format `id-ID`
- [ ] Halaman publik (jika ada): `features/beranda/` + key `'public'`, hanya `/public/*`, label asrama, tanpa PII/aksi admin, marquee dapat dijeda & reduced motion
- [ ] Test Vitest + E2E untuk alur utama; lint/typecheck lulus
- [ ] Tidak ada token di localStorage, tidak ada data dummy, tidak ada pelanggaran clean code
