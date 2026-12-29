import { expect, test, type Page, type Route } from '@playwright/test'

type MenuActions = {
  can_view: boolean
  can_manage: boolean
  can_import: boolean
  can_export: boolean
}

const fullActions: MenuActions = {
  can_view: true,
  can_manage: true,
  can_import: true,
  can_export: true,
}

const readOnlyActions: MenuActions = {
  can_view: true,
  can_manage: false,
  can_import: false,
  can_export: false,
}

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

type WargaMock = {
  id: string
  asrama_id: string
  user_id: string
  nama: string
  email: string
  no_hp: string
  jenis_kelamin: string
  asal_daerah: string
  status_pelajar: string
  is_active: boolean
  kamar_id: string | null
  kamar_kode: string
  status: 'active' | 'moved_out'
  check_in_at: string
  check_out_at: string | null
  created_at: string
  updated_at: string
}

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

function ok(route: Route, data: unknown, status = 200) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ data }),
  })
}

function makeWarga(overrides: Partial<WargaMock> = {}): WargaMock {
  return {
    id: 'p1',
    asrama_id: asramaPutra.id,
    user_id: 'u-budi',
    nama: 'Budi',
    email: 'budi@contoh.com',
    no_hp: '0812',
    jenis_kelamin: 'L',
    asal_daerah: 'Tanjungpinang',
    status_pelajar: 'mahasiswa',
    is_active: true,
    kamar_id: null,
    kamar_kode: '',
    status: 'active',
    check_in_at: '2026-12-29T10:00:00Z',
    check_out_at: null,
    created_at: '2026-12-29T10:00:00Z',
    updated_at: '2026-12-29T10:00:00Z',
    ...overrides,
  }
}

function makeInventaris(overrides: Partial<InventarisMock> = {}): InventarisMock {
  return {
    id: 'i1',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    kamar_id: null,
    kamar_kode: '',
    nama: 'Kursi',
    kategori: 'Perabot',
    jumlah: 2,
    kondisi: 'baik',
    catatan: '',
    created_at: '2026-12-29T10:00:00Z',
    updated_at: '2026-12-29T10:00:00Z',
    ...overrides,
  }
}

async function setupAuthAndShell(
  page: Page,
  actions: { data_warga: MenuActions; inventaris: MenuActions },
) {
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/me' && method === 'GET') return ok(route, pengelolaUser)
    if (path === '/me/asramas' && method === 'GET') {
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
    if (path === '/me/menus' && method === 'GET') {
      return ok(route, {
        asrama_id: asramaPutra.id,
        all_asrama: false,
        menus: [
          {
            id: 'g-data',
            kode: 'grup.data_asrama',
            label: 'Data Asrama',
            path: null,
            ikon: null,
            urutan: 1,
            children: [
              {
                id: 'm-warga',
                kode: 'data_warga',
                label: 'Data Warga',
                path: '/residents',
                ikon: null,
                urutan: 1,
                aksi: actions.data_warga,
              },
              {
                id: 'm-inventaris',
                kode: 'inventaris',
                label: 'Inventaris & Fasilitas',
                path: '/inventory',
                ikon: null,
                urutan: 2,
                aksi: actions.inventaris,
              },
            ],
          },
          {
            id: 'm-profil',
            kode: 'profil',
            label: 'Profil',
            path: '/profile',
            ikon: null,
            urutan: 2,
            aksi: readOnlyActions,
          },
        ],
      })
    }
    if (path === '/asramas' && method === 'GET') return ok(route, [asramaPutra])
    if (path === '/kamars' && method === 'GET') {
      return ok(route, { items: [], meta: { page: 1, per_page: 100, total: 0 } })
    }
    return route.fallback()
  })
}

async function mockWargaImportExport(page: Page) {
  let items: WargaMock[] = [makeWarga()]
  let importMode: 'error' | 'success' = 'error'
  const importRequests: Array<{ contentType: string; asramaHeader: string | null }> = []
  const exportRequests: string[] = []

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/warga' && method === 'GET') {
      const status = url.searchParams.get('status') ?? ''
      const q = (url.searchParams.get('q') ?? '').toLowerCase()
      const filtered = items.filter(
        (item) =>
          (!status || item.status === status) &&
          (!q || item.nama.toLowerCase().includes(q) || item.email.toLowerCase().includes(q)),
      )
      return ok(route, {
        items: filtered,
        meta: { page: 1, per_page: 10, total: filtered.length },
      })
    }
    if (path === '/impor/template' && method === 'GET') {
      if (url.searchParams.get('jenis') !== 'warga') return route.fallback()
      return route.fulfill({
        status: 200,
        contentType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        headers: {
          'Content-Disposition': 'attachment; filename="template-impor-warga.xlsx"',
          'Cache-Control': 'no-store',
        },
        body: Buffer.from('template-warga'),
      })
    }
    if (path === '/impor/warga' && method === 'POST') {
      importRequests.push({
        contentType: request.headers()['content-type'] ?? '',
        asramaHeader: request.headers()['x-asrama-id'] ?? null,
      })
      if (importMode === 'error') {
        return route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Import gagal: 2 baris tidak valid. Tidak ada data yang disimpan.',
              details: [
                { field: 'baris_2.email', message: 'Email sudah terdaftar.' },
                { field: 'baris_3.kamar_kode', message: 'Kamar A9 penuh.' },
              ],
            },
          }),
        })
      }
      items = [
        ...items,
        makeWarga({
          id: 'p2',
          user_id: 'u-siti',
          nama: 'Siti',
          email: 'siti@contoh.com',
        }),
      ]
      return ok(route, { jenis: 'warga', jumlah_baris: 2, sukses: 2, gagal: 0, errors: [] })
    }
    if (path === '/export/warga' && method === 'GET') {
      exportRequests.push(request.url())
      return route.fulfill({
        status: 200,
        contentType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        headers: { 'Content-Disposition': 'attachment; filename="data-warga-20261230.xlsx"' },
        body: Buffer.from('export-warga'),
      })
    }
    return route.fallback()
  })

  return {
    setImportMode: (mode: 'error' | 'success') => {
      importMode = mode
    },
    importRequests,
    exportRequests,
  }
}

async function mockInventarisImportExport(page: Page) {
  let items: InventarisMock[] = [makeInventaris()]
  const importRequests: Array<{ contentType: string; asramaHeader: string | null }> = []
  const exportRequests: string[] = []

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/inventaris' && method === 'GET') {
      const q = (url.searchParams.get('q') ?? '').toLowerCase()
      const lokasi = url.searchParams.get('lokasi') ?? ''
      const kategori = (url.searchParams.get('kategori') ?? '').toLowerCase()
      const kondisi = url.searchParams.get('kondisi') ?? ''
      const filtered = items.filter((item) => {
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
      return ok(route, {
        items: filtered,
        meta: { page: 1, per_page: 10, total: filtered.length },
      })
    }
    if (path === '/impor/inventaris' && method === 'POST') {
      importRequests.push({
        contentType: request.headers()['content-type'] ?? '',
        asramaHeader: request.headers()['x-asrama-id'] ?? null,
      })
      items = [
        ...items,
        makeInventaris({
          id: 'i2',
          nama: 'Kasur',
          kategori: 'Perabot',
          jumlah: 3,
          kondisi: 'rusak_berat',
          catatan: 'Perlu perbaikan',
        }),
      ]
      return ok(route, { jenis: 'inventaris', jumlah_baris: 3, sukses: 3, gagal: 0, errors: [] })
    }
    if (path === '/export/inventaris' && method === 'GET') {
      exportRequests.push(request.url())
      return route.fulfill({
        status: 200,
        contentType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        headers: {
          'Content-Disposition': 'attachment; filename="data-inventaris-20261230.xlsx"',
        },
        body: Buffer.from('export-inventaris'),
      })
    }
    return route.fallback()
  })

  return { importRequests, exportRequests }
}

test('pengelola mengunduh template, mengimpor warga dengan error per baris, lalu export sesuai filter aktif', async ({
  page,
}) => {
  await setupAuthAndShell(page, {
    data_warga: fullActions,
    inventaris: fullActions,
  })
  const api = await mockWargaImportExport(page)

  await page.goto('/residents')
  await expect(page.getByRole('heading', { name: 'Data Warga', exact: true })).toBeVisible()
  await expect(page.getByRole('row', { name: /Budi/ })).toBeVisible()

  await page.getByRole('button', { name: 'Import Excel' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Import Data Warga' })).toBeVisible()

  const templateDownloadPromise = page.waitForEvent('download')
  await dialog.getByRole('button', { name: 'Unduh template' }).click()
  expect((await templateDownloadPromise).suggestedFilename()).toBe('template-impor-warga.xlsx')
  await expect(dialog.getByRole('status')).toContainText('Template Data Warga berhasil diunduh.')

  const fileInput = dialog.getByLabel('File data')
  await fileInput.setInputFiles({
    name: 'data.txt',
    mimeType: 'text/plain',
    buffer: Buffer.from('bukan excel'),
  })
  await expect(dialog.getByText('Format file harus .xlsx atau .csv.')).toBeVisible()
  await expect(dialog.getByRole('button', { name: 'Import data' })).toBeDisabled()
  expect(api.importRequests).toHaveLength(0)

  await fileInput.setInputFiles({
    name: 'warga-error.csv',
    mimeType: 'text/csv',
    buffer: Buffer.from('nama,email\n'),
  })
  await dialog.getByRole('button', { name: 'Import data' }).click()
  await expect(dialog.getByText('Import gagal', { exact: true })).toBeVisible()
  await expect(
    dialog.getByText('Import gagal: 2 baris tidak valid. Tidak ada data yang disimpan.'),
  ).toBeVisible()
  await expect(dialog.getByText('Tidak ada data yang disimpan dari file ini.')).toBeVisible()
  await expect(dialog.getByText('Baris 2', { exact: true })).toBeVisible()
  await expect(dialog.getByText('Baris 3', { exact: true })).toBeVisible()
  await expect(dialog.getByText('Email sudah terdaftar.')).toBeVisible()
  await expect(dialog.getByText('Kamar A9 penuh.')).toBeVisible()
  expect(api.importRequests).toHaveLength(1)
  expect(api.importRequests[0]?.contentType).toContain('multipart/form-data')

  api.setImportMode('success')
  await fileInput.setInputFiles({
    name: 'warga-valid.csv',
    mimeType: 'text/csv',
    buffer: Buffer.from('nama,email\n'),
  })
  await expect(dialog.getByText('Import gagal', { exact: true })).toHaveCount(0)
  await dialog.getByRole('button', { name: 'Import data' }).click()
  await expect(dialog.getByText('Import berhasil')).toBeVisible()
  await expect(dialog.getByText('Data warga berhasil diimpor ke Asrama Putra.')).toBeVisible()
  await dialog.getByRole('button', { name: 'Tutup', exact: true }).click()
  await expect(dialog).toHaveCount(0)
  await expect(page.getByRole('row', { name: /Siti/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Budi/ })).toBeVisible()
  expect(api.importRequests).toHaveLength(2)

  await page.getByLabel('Filter status').selectOption('active')
  await page.getByLabel('Cari warga').fill('Siti')
  await expect.poll(() => new URL(page.url()).searchParams.get('q')).toBe('Siti')

  const downloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Export Excel' }).click()
  const download = await downloadPromise
  expect(download.suggestedFilename()).toMatch(/^data-warga-\d{8}\.xlsx$/)
  await expect(page.getByText(/Berkas data-warga-\d{8}\.xlsx berhasil diunduh\./)).toBeVisible()
  await expect.poll(() => api.exportRequests.length).toBe(1)
  const exportUrl = new URL(api.exportRequests[0] ?? '')
  expect(exportUrl.pathname).toBe('/api/v1/export/warga')
  expect(exportUrl.searchParams.get('status')).toBe('active')
  expect(exportUrl.searchParams.get('q')).toBe('Siti')
  expect(exportUrl.searchParams.get('format')).toBe('xlsx')
})

test('pengelola mengimpor dan mengekspor inventaris sesuai filter aktif', async ({ page }) => {
  await setupAuthAndShell(page, {
    data_warga: fullActions,
    inventaris: fullActions,
  })
  const api = await mockInventarisImportExport(page)

  await page.goto('/inventory')
  await expect(
    page.getByRole('heading', { name: 'Inventaris & Fasilitas', exact: true }),
  ).toBeVisible()
  await expect(page.getByRole('row', { name: /Kursi/ })).toContainText('Fasilitas umum')

  await page.getByRole('button', { name: 'Import Excel' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Import Inventaris & Fasilitas' })).toBeVisible()
  await dialog.getByLabel('File data').setInputFiles({
    name: 'inventaris.csv',
    mimeType: 'text/csv',
    buffer: Buffer.from('nama,kategori,jumlah,kondisi\n'),
  })
  await dialog.getByRole('button', { name: 'Import data' }).click()
  await expect(dialog.getByText('Import berhasil')).toBeVisible()
  expect(api.importRequests).toHaveLength(1)
  expect(api.importRequests[0]?.contentType).toContain('multipart/form-data')
  await dialog.getByRole('button', { name: 'Tutup', exact: true }).click()
  await expect(dialog).toHaveCount(0)
  await expect(page.getByRole('row', { name: /Kasur/ })).toContainText('Rusak berat')

  await page.getByLabel('Filter lokasi').selectOption('umum')
  await page.getByLabel('Filter kondisi').selectOption('rusak_berat')
  await page.getByLabel('Cari inventaris').fill('Kasur')
  await expect.poll(() => new URL(page.url()).searchParams.get('q')).toBe('Kasur')

  const downloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Export Excel' }).click()
  const download = await downloadPromise
  expect(download.suggestedFilename()).toMatch(/^data-inventaris-\d{8}\.xlsx$/)
  await expect(
    page.getByText(/Berkas data-inventaris-\d{8}\.xlsx berhasil diunduh\./),
  ).toBeVisible()
  await expect.poll(() => api.exportRequests.length).toBe(1)
  const exportUrl = new URL(api.exportRequests[0] ?? '')
  expect(exportUrl.pathname).toBe('/api/v1/export/inventaris')
  expect(exportUrl.searchParams.get('lokasi')).toBe('umum')
  expect(exportUrl.searchParams.get('kondisi')).toBe('rusak_berat')
  expect(exportUrl.searchParams.get('q')).toBe('Kasur')
  expect(exportUrl.searchParams.get('format')).toBe('xlsx')
})

test('role tanpa izin import/export tidak melihat tombol di Data Warga dan Inventaris', async ({
  page,
}) => {
  await setupAuthAndShell(page, {
    data_warga: readOnlyActions,
    inventaris: readOnlyActions,
  })
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    if (request.method() === 'GET' && path === '/warga') {
      return ok(route, {
        items: [makeWarga()],
        meta: { page: 1, per_page: 10, total: 1 },
      })
    }
    if (request.method() === 'GET' && path === '/inventaris') {
      return ok(route, {
        items: [makeInventaris()],
        meta: { page: 1, per_page: 10, total: 1 },
      })
    }
    return route.fallback()
  })

  await page.goto('/residents')
  await expect(page.getByRole('heading', { name: 'Data Warga', exact: true })).toBeVisible()
  await expect(page.getByRole('row', { name: /Budi/ })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Import Excel' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Export Excel' })).toHaveCount(0)

  await page.goto('/inventory')
  await expect(
    page.getByRole('heading', { name: 'Inventaris & Fasilitas', exact: true }),
  ).toBeVisible()
  await expect(page.getByRole('row', { name: /Kursi/ })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Import Excel' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Export Excel' })).toHaveCount(0)
})

test('tombol import dan export mengikuti izin masing-masing menu', async ({ page }) => {
  await setupAuthAndShell(page, {
    data_warga: { ...readOnlyActions, can_import: true },
    inventaris: { ...readOnlyActions, can_export: true },
  })
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    if (request.method() === 'GET' && path === '/warga') {
      return ok(route, {
        items: [makeWarga()],
        meta: { page: 1, per_page: 10, total: 1 },
      })
    }
    if (request.method() === 'GET' && path === '/inventaris') {
      return ok(route, {
        items: [makeInventaris()],
        meta: { page: 1, per_page: 10, total: 1 },
      })
    }
    return route.fallback()
  })

  await page.goto('/residents')
  await expect(page.getByRole('row', { name: /Budi/ })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Import Excel' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Export Excel' })).toHaveCount(0)

  await page.goto('/inventory')
  await expect(page.getByRole('row', { name: /Kursi/ })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Import Excel' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Export Excel' })).toBeVisible()
})
