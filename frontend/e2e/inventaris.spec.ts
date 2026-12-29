import { expect, test, type Page, type Route } from '@playwright/test'

const pengelolaUser = {
  id: 'u-pengelola',
  nama: 'Pengelola Asrama',
  email: 'pengelola@contoh.com',
  no_hp: '0812',
  jenis_kelamin: 'L',
  asal_daerah: 'Tanjungpinang',
  status_pelajar: 'mahasiswa',
  is_active: true,
  is_super_admin: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
}

const asramaPutra = {
  id: 'a1',
  nama: 'Asrama Putra',
  jenis: 'putra',
  alamat: 'Jl. Merdeka',
  aturan_keanggotaan: 'Patuh aturan asrama.',
  iuran_nominal: 250000,
  periode_tagihan: 'bulanan',
  tanggal_jatuh_tempo: 10,
  syarat_asal_daerah: null,
  wajib_status_pelajar: true,
  dokumen_wajib: ['ktp'],
  pendaftaran_dibuka: true,
  is_active: true,
}

const allActions = { can_view: true, can_manage: true, can_import: false, can_export: false }

type InventarisMock = {
  id: string
  asrama_id: string
  asrama_nama: string
  kamar_id: string | null
  kamar_kode: string
  nama: string
  kategori: string
  jumlah: number
  kondisi: 'baik' | 'rusak_ringan' | 'rusak_berat'
  catatan: string
  created_at: string
  updated_at: string
}

const kamarOptions = [
  {
    id: 'k1',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    kode: 'A1',
    kapasitas: 2,
  },
]

function ok(route: Route, data: unknown, status = 200) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ data }),
  })
}

function makeInventaris(overrides: Partial<InventarisMock> = {}): InventarisMock {
  return {
    id: 'i1',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    kamar_id: null,
    kamar_kode: '',
    nama: 'Kursi plastik',
    kategori: 'Perabot',
    jumlah: 4,
    kondisi: 'baik',
    catatan: '',
    created_at: '2026-12-29T10:00:00Z',
    updated_at: '2026-12-29T10:00:00Z',
    ...overrides,
  }
}

async function setupAuthAndShell(page: Page, aksi = allActions) {
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/me') return ok(route, pengelolaUser)
    if (path === '/me/asramas') {
      return ok(route, {
        is_super_admin: false,
        asramas: [
          {
            id: asramaPutra.id,
            nama: asramaPutra.nama,
            jenis: asramaPutra.jenis,
            role_id: 'r1',
            role_nama: 'Pengelola',
            role_slug: 'pengelola',
          },
        ],
      })
    }
    if (path === '/me/menus') {
      return ok(route, {
        asrama_id: asramaPutra.id,
        all_asrama: false,
        menus: [
          {
            id: 'm-dashboard',
            kode: 'dashboard',
            label: 'Dashboard',
            path: '/dashboard',
            ikon: null,
            urutan: 1,
            aksi: { ...aksi, can_manage: false },
          },
          {
            id: 'g-data',
            kode: 'grup.data_asrama',
            label: 'Data Asrama',
            path: null,
            ikon: null,
            urutan: 2,
            children: [
              {
                id: 'm-inventaris',
                kode: 'inventaris',
                label: 'Inventaris & Fasilitas',
                path: '/inventory',
                ikon: null,
                urutan: 1,
                aksi,
              },
            ],
          },
          {
            id: 'm-profil',
            kode: 'profil',
            label: 'Profil',
            path: '/profile',
            ikon: null,
            urutan: 3,
            aksi: { ...aksi, can_manage: false },
          },
        ],
      })
    }
    if (path === '/asramas' && method === 'GET') return ok(route, [asramaPutra])
    return ok(route, null)
  })
}

async function mockInventarisApi(
  page: Page,
  initial: InventarisMock[],
  options: {
    onPatch?: (id: string, body: Record<string, unknown>) => void
    onDelete?: (id: string) => void
    rejectCreateNama?: string
  } = {},
) {
  let items = [...initial]
  let sequence = initial.length + 1

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/inventaris/kamars' && method === 'GET') {
      return ok(route, { items: kamarOptions })
    }
    if (path === '/inventaris' && method === 'GET') {
      const q = (url.searchParams.get('q') ?? '').toLowerCase()
      const lokasi = url.searchParams.get('lokasi') ?? ''
      const kategori = (url.searchParams.get('kategori') ?? '').toLowerCase()
      const kondisi = url.searchParams.get('kondisi') ?? ''
      const pageNumber = Number(url.searchParams.get('page') ?? '1')
      const perPage = Number(url.searchParams.get('per_page') ?? '10')
      const filtered = items
        .filter((item) => {
          if (lokasi === 'umum' && item.kamar_id) return false
          if (lokasi === 'kamar' && !item.kamar_id) return false
          if (kondisi && item.kondisi !== kondisi) return false
          if (kategori && item.kategori.toLowerCase() !== kategori) return false
          if (
            q &&
            !item.nama.toLowerCase().includes(q) &&
            !item.kategori.toLowerCase().includes(q) &&
            !item.catatan.toLowerCase().includes(q)
          ) {
            return false
          }
          return true
        })
        .sort((a, b) => a.nama.localeCompare(b.nama))
      const start = (pageNumber - 1) * perPage
      return ok(route, {
        items: filtered.slice(start, start + perPage),
        meta: { page: pageNumber, per_page: perPage, total: filtered.length },
      })
    }
    if (path === '/inventaris' && method === 'POST') {
      const body = request.postDataJSON() as Record<string, unknown>
      if (options.rejectCreateNama && body.nama === options.rejectCreateNama) {
        return route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Data yang dikirim tidak valid.',
              details: [{ field: 'nama', message: 'Nama barang sudah digunakan.' }],
            },
          }),
        })
      }
      const kamarId = (body.kamar_id as string | null) ?? null
      const created = makeInventaris({
        id: `i${sequence++}`,
        nama: String(body.nama),
        kategori: String(body.kategori),
        jumlah: Number(body.jumlah),
        kondisi: body.kondisi as InventarisMock['kondisi'],
        catatan: String(body.catatan ?? ''),
        kamar_id: kamarId,
        kamar_kode: kamarId ? 'A1' : '',
      })
      items = [...items, created]
      return ok(route, created, 201)
    }
    if (path.startsWith('/inventaris/') && method === 'PATCH') {
      const id = path.replace('/inventaris/', '')
      const body = request.postDataJSON() as Record<string, unknown>
      options.onPatch?.(id, body)
      const current = items.find((item) => item.id === id)
      if (!current) {
        return route.fulfill({
          status: 404,
          contentType: 'application/json',
          body: JSON.stringify({ error: { code: 'NOT_FOUND', message: 'Tidak ditemukan.' } }),
        })
      }
      const kamarId =
        'kamar_id' in body ? ((body.kamar_id as string | null) ?? null) : current.kamar_id
      const updated: InventarisMock = {
        ...current,
        nama: body.nama === undefined ? current.nama : String(body.nama),
        kategori: body.kategori === undefined ? current.kategori : String(body.kategori),
        jumlah: body.jumlah === undefined ? current.jumlah : Number(body.jumlah),
        kondisi:
          body.kondisi === undefined
            ? current.kondisi
            : (body.kondisi as InventarisMock['kondisi']),
        catatan: body.catatan === undefined ? current.catatan : String(body.catatan),
        kamar_id: kamarId,
        kamar_kode: kamarId ? 'A1' : '',
        updated_at: '2026-12-30T10:00:00Z',
      }
      items = items.map((item) => (item.id === id ? updated : item))
      return ok(route, updated)
    }
    if (path.startsWith('/inventaris/') && method === 'DELETE') {
      const id = path.replace('/inventaris/', '')
      options.onDelete?.(id)
      items = items.filter((item) => item.id !== id)
      return ok(route, { id, deleted: true })
    }
    return route.fallback()
  })

  return { getItems: () => items }
}

test('pengelola menambah inventaris kamar dan fasilitas umum, memfilter, mengubah kondisi, dan menghapus', async ({
  page,
}) => {
  const createBodies: Array<Record<string, unknown>> = []
  const patchBodies: Array<Record<string, unknown>> = []
  const deletedIds: string[] = []
  const existing = makeInventaris({ id: 'i-kursi', nama: 'Kursi', kategori: 'Perabot' })

  await setupAuthAndShell(page)
  const api = await mockInventarisApi(page, [existing], {
    onPatch: (_id, body) => patchBodies.push(body),
    onDelete: (id) => deletedIds.push(id),
  })

  await page.route('**/api/v1/inventaris', async (route) => {
    if (route.request().method() !== 'POST') return route.fallback()
    createBodies.push(route.request().postDataJSON() as Record<string, unknown>)
    return route.fallback()
  })

  await page.goto('/inventory')
  await expect(page.getByRole('heading', { name: 'Inventaris & Fasilitas' })).toBeVisible()
  await expect(page.getByRole('row', { name: /Kursi/ })).toContainText('Fasilitas umum')

  await page.getByRole('button', { name: 'Tambah inventaris' }).click()
  let dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Tambah inventaris' })).toBeVisible()
  await dialog.getByLabel('Lokasi', { exact: true }).selectOption('kamar')
  await dialog.getByLabel('Kamar', { exact: true }).selectOption('k1')
  await dialog.getByLabel('Nama barang').fill('AC')
  await dialog.getByLabel('Kategori').fill('Elektronik')
  await dialog.getByLabel('Jumlah').fill('2')
  await dialog.getByLabel('Kondisi', { exact: true }).selectOption('baik')
  await dialog.getByLabel('Catatan').fill('Kamar A1')
  await dialog.getByRole('button', { name: 'Tambah inventaris' }).click()
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => createBodies).toHaveLength(1)
  expect(createBodies[0]).toMatchObject({
    kamar_id: 'k1',
    nama: 'AC',
    kategori: 'Elektronik',
    jumlah: 2,
    kondisi: 'baik',
    catatan: 'Kamar A1',
  })
  await expect(page.getByRole('row', { name: /AC/ })).toContainText('Kamar A1')

  await page.getByRole('button', { name: 'Tambah inventaris' }).click()
  dialog = page.getByRole('dialog')
  await dialog.getByLabel('Lokasi', { exact: true }).selectOption('umum')
  await dialog.getByLabel('Nama barang').fill('Lemari')
  await dialog.getByLabel('Kategori').fill('Perabot')
  await dialog.getByLabel('Jumlah').fill('1')
  await dialog.getByLabel('Kondisi', { exact: true }).selectOption('rusak_ringan')
  await dialog.getByRole('button', { name: 'Tambah inventaris' }).click()
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => createBodies).toHaveLength(2)
  expect(createBodies[1]).toMatchObject({ kamar_id: null, nama: 'Lemari', jumlah: 1 })
  await expect(page.getByRole('row', { name: /Lemari/ })).toContainText('Fasilitas umum')
  await expect(page.getByRole('row', { name: /Lemari/ })).toContainText('Rusak ringan')

  await page.getByLabel('Filter lokasi').selectOption('umum')
  await expect(page).toHaveURL(/lokasi=umum/)
  await expect(page.getByRole('row', { name: /Lemari/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /AC/ })).toHaveCount(0)
  await page.getByLabel('Filter kondisi').selectOption('rusak_ringan')
  await expect(page).toHaveURL(/kondisi=rusak_ringan/)
  await expect(page.getByRole('row', { name: /Lemari/ })).toBeVisible()
  await page.getByLabel('Filter kategori').fill('Perabot')
  await expect(page).toHaveURL(/kategori=Perabot/)
  await expect(page.getByRole('row', { name: /Lemari/ })).toBeVisible()
  await page.getByLabel('Filter lokasi').selectOption('')
  await page.getByLabel('Filter kondisi').selectOption('')
  await page.getByLabel('Filter kategori').fill('')
  await page.getByLabel('Cari inventaris').fill('AC')
  await expect(page).toHaveURL(/q=AC/)
  await expect(page.getByRole('row', { name: /AC/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Lemari/ })).toHaveCount(0)
  await page.getByLabel('Cari inventaris').fill('')
  await expect(page.getByRole('row', { name: /Lemari/ })).toBeVisible()

  await page.getByRole('button', { name: 'Ubah inventaris Lemari' }).click()
  dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Ubah inventaris' })).toBeVisible()
  await dialog.getByRole('button', { name: 'Batal' }).click()
  await page.getByRole('button', { name: 'Ubah inventaris Lemari' }).click()
  dialog = page.getByRole('dialog')
  await dialog.getByLabel('Jumlah').fill('3')
  await dialog.getByLabel('Kondisi', { exact: true }).selectOption('rusak_berat')
  await dialog.getByLabel('Catatan').fill('Pintu patah')
  await dialog.getByRole('button', { name: 'Simpan perubahan' }).click()
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => patchBodies).toHaveLength(1)
  expect(patchBodies[0]).toMatchObject({
    kamar_id: null,
    jumlah: 3,
    kondisi: 'rusak_berat',
    catatan: 'Pintu patah',
  })
  await expect(page.getByRole('row', { name: /Lemari/ })).toContainText('Rusak berat')
  await expect(page.getByRole('row', { name: /Lemari/ })).toContainText('3 unit')

  await page.getByRole('button', { name: 'Hapus inventaris Kursi' }).click()
  const confirm = page.getByRole('dialog')
  await expect(confirm.getByRole('heading', { name: 'Hapus inventaris?' })).toBeVisible()
  await expect(confirm.getByText(/Kursi/)).toBeVisible()
  await confirm.getByRole('button', { name: 'Hapus inventaris' }).click()
  await expect(confirm).toHaveCount(0)
  await expect.poll(() => deletedIds).toEqual(['i-kursi'])
  await expect(page.getByRole('row', { name: /Kursi/ })).toHaveCount(0)
  expect(api.getItems().map((item) => item.nama)).toEqual(['AC', 'Lemari'])
})

test('filter kategori dan pagination menampilkan data halaman berikutnya', async ({ page }) => {
  const items = Array.from({ length: 12 }, (_, index) =>
    makeInventaris({
      id: `i${index + 1}`,
      nama: `Barang ${String(index + 1).padStart(2, '0')}`,
      kategori: index < 2 ? 'Elektronik' : 'Perabot',
      jumlah: index + 1,
    }),
  )
  await setupAuthAndShell(page)
  await mockInventarisApi(page, items)

  await page.goto('/inventory')
  await expect(page.getByText('Menampilkan 1–10 dari 12 data')).toBeVisible()
  await page.getByRole('button', { name: 'Berikutnya' }).click()
  await expect(page).toHaveURL(/page=2/)
  await expect(page.getByText('Menampilkan 11–12 dari 12 data')).toBeVisible()
  await expect(page.getByRole('row', { name: /Barang 12/ })).toBeVisible()
  await page.getByRole('button', { name: 'Sebelumnya' }).click()
  await expect(page).toHaveURL(/inventory$/)

  await page.getByLabel('Filter kondisi').selectOption('baik')
  await page.getByLabel('Filter kategori').fill('Elektronik')
  await expect(page).toHaveURL(/kondisi=baik/)
  await expect(page).toHaveURL(/kategori=Elektronik/)
  await expect(page.getByText('Menampilkan 1–2 dari 2 data')).toBeVisible()
  await expect(page.getByRole('row', { name: /Barang 01/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Barang 03/ })).toHaveCount(0)
  await page.getByLabel('Filter kategori').fill('')
  await page.getByLabel('Filter kondisi').selectOption('')
  await expect(page.getByText('Menampilkan 1–10 dari 12 data')).toBeVisible()
})

test('validasi server tampil di field tanpa menutup dialog form', async ({ page }) => {
  await setupAuthAndShell(page)
  await mockInventarisApi(page, [], { rejectCreateNama: 'Barang ditolak' })

  await page.goto('/inventory')
  await page.getByRole('button', { name: 'Tambah inventaris' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Nama barang').fill('Barang ditolak')
  await dialog.getByLabel('Kategori').fill('Perabot')
  await dialog.getByRole('button', { name: 'Tambah inventaris' }).click()
  await expect(dialog.getByText('Nama barang sudah digunakan.')).toBeVisible()
  await expect(dialog.getByRole('heading', { name: 'Tambah inventaris' })).toBeVisible()
  await expect(dialog.getByLabel('Nama barang')).toHaveAttribute('aria-invalid', 'true')
})

test('mode baca menyembunyikan aksi tambah, ubah, dan hapus', async ({ page }) => {
  const viewOnly = { can_view: true, can_manage: false, can_import: false, can_export: false }
  await setupAuthAndShell(page, viewOnly)
  await mockInventarisApi(page, [makeInventaris()])

  await page.goto('/inventory')
  await expect(page.getByRole('heading', { name: 'Inventaris & Fasilitas' })).toBeVisible()
  await expect(page.getByText('Mode baca')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Tambah inventaris' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Ubah inventaris/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Hapus inventaris/ })).toHaveCount(0)
  await expect(page.getByRole('row', { name: /Kursi plastik/ })).toBeVisible()
})
