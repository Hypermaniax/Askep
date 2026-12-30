import { expect, test, type Page, type Route } from '@playwright/test'

const asramaPutra = {
  id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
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

const asramaPutri = {
  ...asramaPutra,
  id: 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb',
  nama: 'Asrama Putri',
  jenis: 'putri',
}

const wargaBudi = {
  user_id: '11111111-1111-4111-8111-111111111111',
  nama: 'Budi Santoso',
  email: 'budi@contoh.com',
  kamar_kode: 'A1',
  is_active: true,
  asrama_id: asramaPutra.id,
}

const wargaAgus = {
  user_id: '22222222-2222-4222-8222-222222222222',
  nama: 'Agus Pratama',
  email: 'agus@contoh.com',
  kamar_kode: 'A2',
  is_active: true,
  asrama_id: asramaPutra.id,
}

const wargaSiti = {
  user_id: '33333333-3333-4333-8333-333333333333',
  nama: 'Siti Aminah',
  email: 'siti@contoh.com',
  kamar_kode: 'P1',
  is_active: true,
  asrama_id: asramaPutri.id,
}

const wargaOptions = [wargaBudi, wargaAgus, wargaSiti]

type ShellMode = 'pengelola' | 'warga' | 'superadmin' | 'no-menu'

type PelanggaranMock = {
  id: string
  asrama_id: string
  asrama_nama: string
  user_id: string
  warga_nama: string
  jenis: string
  tanggal: string
  deskripsi: string
  sanksi: string | null
  dicatat_oleh: string
  dicatat_oleh_nama: string
  created_at: string
  updated_at: string
}

function makeUser(mode: ShellMode) {
  const superAdmin = mode === 'superadmin'
  const warga = mode === 'warga'
  return {
    id: superAdmin ? 'u-super' : warga ? 'u-warga' : 'u-pengelola',
    nama: superAdmin ? 'Super Admin' : warga ? 'Budi Santoso' : 'Pengelola Asrama',
    email: superAdmin ? 'super@contoh.com' : warga ? 'budi@contoh.com' : 'pengelola@contoh.com',
    no_hp: '0812',
    jenis_kelamin: 'L',
    asal_daerah: 'Tanjungpinang',
    status_pelajar: 'mahasiswa',
    is_active: true,
    is_super_admin: superAdmin,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  }
}

function makePelanggaran(overrides: Partial<PelanggaranMock> = {}): PelanggaranMock {
  return {
    id: 'v-keterlambatan',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    user_id: wargaBudi.user_id,
    warga_nama: wargaBudi.nama,
    jenis: 'Keterlambatan',
    tanggal: '2026-12-20',
    deskripsi: 'Kembali ke asrama setelah waktu tutup gerbang.',
    sanksi: 'Pembersihan area bersama selama 2 hari.',
    dicatat_oleh: 'u-pengelola',
    dicatat_oleh_nama: 'Pengelola Asrama',
    created_at: '2026-12-20T15:00:00Z',
    updated_at: '2026-12-20T15:00:00Z',
    ...overrides,
  }
}

function makeInitialItems(): PelanggaranMock[] {
  const merokok = makePelanggaran({
    id: 'v-merokok',
    user_id: wargaAgus.user_id,
    warga_nama: wargaAgus.nama,
    jenis: 'Merokok',
    tanggal: '2026-12-18',
    deskripsi: 'Merokok di area terlarang dekat dapur.',
    sanksi: null,
    created_at: '2026-12-18T14:00:00Z',
    updated_at: '2026-12-18T14:00:00Z',
  })
  const fillers = Array.from({ length: 9 }, (_, index) => {
    const nomor = index + 1
    return makePelanggaran({
      id: `v-filler-${nomor}`,
      user_id: `u-tambahan-${nomor}`,
      warga_nama: `Warga Tambahan ${nomor}`,
      jenis: 'Kebersihan',
      tanggal: `2026-12-${String(16 - index).padStart(2, '0')}`,
      deskripsi: `Tidak membersihkan kamar pada jadwal piket ${nomor}.`,
      sanksi: 'Teguran tertulis.',
      created_at: `2026-12-${String(16 - index).padStart(2, '0')}T10:00:00Z`,
      updated_at: `2026-12-${String(16 - index).padStart(2, '0')}T10:00:00Z`,
    })
  })
  return [makePelanggaran(), merokok, ...fillers]
}

function makePutriItem(): PelanggaranMock {
  return makePelanggaran({
    id: 'v-putri',
    asrama_id: asramaPutri.id,
    asrama_nama: asramaPutri.nama,
    user_id: wargaSiti.user_id,
    warga_nama: wargaSiti.nama,
    jenis: 'Pelanggaran Jam Malam',
    tanggal: '2026-12-17',
    deskripsi: 'Terlambat kembali ke asrama putri.',
    sanksi: 'Konseling dengan pengurus.',
    created_at: '2026-12-17T13:00:00Z',
    updated_at: '2026-12-17T13:00:00Z',
  })
}

function ok(route: Route, data: unknown, status = 200) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ data }),
  })
}

function apiError(route: Route, status: number, code: string, message: string) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ error: { code, message } }),
  })
}

function menus(mode: ShellMode) {
  const full = { can_view: true, can_manage: true, can_import: false, can_export: false }
  const view = { can_view: true, can_manage: false, can_import: false, can_export: false }
  const pelanggaran =
    mode === 'no-menu'
      ? []
      : [
          {
            id: 'm-pelanggaran',
            kode: 'pelanggaran',
            label: 'Pelanggaran',
            path: '/violations',
            ikon: 'gavel',
            urutan: 2,
            aksi: mode === 'warga' ? view : full,
          },
        ]
  const dataWarga =
    mode === 'pengelola' || mode === 'superadmin'
      ? [
          {
            id: 'm-data-warga',
            kode: 'data_warga',
            label: 'Data Warga',
            path: '/residents',
            ikon: 'users',
            urutan: 3,
            aksi: view,
          },
        ]
      : []
  return [
    {
      id: 'm-dashboard',
      kode: 'dashboard',
      label: 'Dashboard',
      path: '/dashboard',
      ikon: null,
      urutan: 1,
      aksi: { ...view, can_manage: false },
    },
    ...pelanggaran,
    ...dataWarga,
    {
      id: 'm-profil',
      kode: 'profil',
      label: 'Profil',
      path: '/profile',
      ikon: null,
      urutan: 4,
      aksi: { ...view, can_manage: false },
    },
  ]
}

async function setupShell(page: Page, mode: ShellMode) {
  const superAdmin = mode === 'superadmin'
  const asramas = superAdmin ? [asramaPutra, asramaPutri] : [asramaPutra]
  const roleNama = superAdmin ? 'Super Admin' : mode === 'warga' ? 'Warga' : 'Pengelola'
  const roleSlug = superAdmin ? 'super_admin' : mode === 'warga' ? 'warga' : 'pengelola'

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const activeId = request.headers()['x-asrama-id'] ?? null

    if (path === '/me') return ok(route, makeUser(mode))
    if (path === '/me/asramas') {
      return ok(route, {
        is_super_admin: superAdmin,
        asramas: asramas.map((asrama) => ({
          id: asrama.id,
          nama: asrama.nama,
          jenis: asrama.jenis,
          role_id: superAdmin ? 'r-super' : `r-${roleSlug}`,
          role_nama: roleNama,
          role_slug: roleSlug,
        })),
      })
    }
    if (path === '/me/menus') {
      return ok(route, {
        asrama_id: activeId,
        all_asrama: superAdmin && !activeId,
        menus: menus(mode),
      })
    }
    if (path === '/asramas') return ok(route, asramas)
    return ok(route, null)
  })
}

type RequestRecord = {
  method: string
  path: string
  search: URLSearchParams
  json?: Record<string, unknown>
  asramaHeader?: string
}

type MockOptions = {
  items: PelanggaranMock[]
  forbidden?: boolean
  selfUserId?: string
}

async function setupPelanggaranApi(page: Page, options: MockOptions) {
  const items = [...options.items]
  const requests: RequestRecord[] = []
  const listQueries: URLSearchParams[] = []
  let sequence = 1

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()
    const activeId = request.headers()['x-asrama-id'] ?? null

    if (path === '/warga' && method === 'GET') {
      const filtered = activeId
        ? wargaOptions.filter((item) => item.asrama_id === activeId)
        : wargaOptions
      return ok(route, {
        items: filtered,
        meta: { page: 1, per_page: 100, total: filtered.length },
      })
    }

    if (path !== '/pelanggaran' && !path.startsWith('/pelanggaran/')) {
      return route.fallback()
    }

    const contentType = request.headers()['content-type'] ?? ''
    const record: RequestRecord = {
      method,
      path,
      search: url.searchParams,
      asramaHeader: activeId ?? undefined,
    }
    if (contentType.includes('application/json') && request.postData()) {
      try {
        record.json = JSON.parse(request.postData() ?? '{}') as Record<string, unknown>
      } catch {
        record.json = undefined
      }
    }
    requests.push(record)

    if (options.forbidden) {
      return apiError(route, 403, 'FORBIDDEN', 'Anda tidak memiliki izin untuk pelanggaran ini.')
    }

    if ((path === '/pelanggaran' || path === '/pelanggaran/saya') && method === 'GET') {
      listQueries.push(url.searchParams)
      const selfOnly = path === '/pelanggaran/saya'
      const selfId = options.selfUserId ?? '11111111-1111-4111-8111-111111111111'
      const userId = selfOnly ? selfId : (url.searchParams.get('user_id') ?? '')
      const jenis = (url.searchParams.get('jenis') ?? '').toLowerCase()
      const q = (url.searchParams.get('q') ?? '').toLowerCase()
      const dari = url.searchParams.get('tanggal_dari') ?? ''
      const sampai = url.searchParams.get('tanggal_sampai') ?? ''
      const pageNumber = Number(url.searchParams.get('page') ?? '1')
      const perPage = Number(url.searchParams.get('per_page') ?? '10')

      const filtered = items
        .filter((item) => {
          if (userId && item.user_id !== userId) return false
          if (jenis && item.jenis.toLowerCase() !== jenis) return false
          if (
            q &&
            !`${item.jenis} ${item.deskripsi} ${item.sanksi ?? ''}`.toLowerCase().includes(q)
          ) {
            return false
          }
          if (dari && item.tanggal < dari) return false
          if (sampai && item.tanggal > sampai) return false
          return true
        })
        .sort(
          (a, b) =>
            b.tanggal.localeCompare(a.tanggal) ||
            b.created_at.localeCompare(a.created_at) ||
            b.id.localeCompare(a.id),
        )
      const start = (pageNumber - 1) * perPage
      return ok(route, {
        items: filtered.slice(start, start + perPage),
        meta: { page: pageNumber, per_page: perPage, total: filtered.length },
      })
    }

    if (path === '/pelanggaran' && method === 'POST') {
      const body = record.json ?? {}
      if (body.jenis === 'Gagal Server') {
        return route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Data yang dikirim tidak valid.',
              details: [{ field: 'jenis', message: 'Jenis ditolak server.' }],
            },
          }),
        })
      }
      const warga = wargaOptions.find((item) => item.user_id === body.user_id)
      const asrama = activeId === asramaPutri.id ? asramaPutri : asramaPutra
      const created = makePelanggaran({
        id: `v-baru-${sequence++}`,
        asrama_id: asrama.id,
        asrama_nama: asrama.nama,
        user_id: String(body.user_id ?? ''),
        warga_nama: warga?.nama ?? 'Warga',
        jenis: String(body.jenis ?? ''),
        tanggal: String(body.tanggal ?? ''),
        deskripsi: String(body.deskripsi ?? ''),
        sanksi: body.sanksi ? String(body.sanksi) : null,
        created_at: '2026-12-31T02:00:00Z',
        updated_at: '2026-12-31T02:00:00Z',
      })
      items.unshift(created)
      return ok(route, created, 201)
    }

    const detailMatch = /^\/pelanggaran\/([^/]+)$/.exec(path)
    if (detailMatch && method === 'GET') {
      const item = items.find((entry) => entry.id === detailMatch[1])
      if (!item) return apiError(route, 404, 'NOT_FOUND', 'Data pelanggaran tidak ditemukan.')
      return ok(route, item)
    }

    if (detailMatch && method === 'PATCH') {
      const item = items.find((entry) => entry.id === detailMatch[1])
      if (!item) return apiError(route, 404, 'NOT_FOUND', 'Data pelanggaran tidak ditemukan.')
      const body = record.json ?? {}
      if (body.user_id !== undefined) {
        item.user_id = String(body.user_id)
        const warga = wargaOptions.find((entry) => entry.user_id === item.user_id)
        if (warga) item.warga_nama = warga.nama
      }
      if (body.jenis !== undefined) item.jenis = String(body.jenis)
      if (body.tanggal !== undefined) item.tanggal = String(body.tanggal)
      if (body.deskripsi !== undefined) item.deskripsi = String(body.deskripsi)
      if (body.sanksi !== undefined) {
        item.sanksi = body.sanksi ? String(body.sanksi) : null
      }
      item.updated_at = '2026-12-31T02:00:00Z'
      return ok(route, item)
    }

    if (detailMatch && method === 'DELETE') {
      const index = items.findIndex((entry) => entry.id === detailMatch[1])
      if (index < 0) {
        return apiError(route, 404, 'NOT_FOUND', 'Data pelanggaran tidak ditemukan.')
      }
      const [removed] = items.splice(index, 1)
      return ok(route, { id: removed.id, deleted: true })
    }

    return route.fallback()
  })

  return { requests, listQueries }
}

test('pengelola melihat daftar, memfilter warga/jenis/tanggal, paginasi, dan detail', async ({
  page,
}) => {
  await setupShell(page, 'pengelola')
  const api = await setupPelanggaranApi(page, {
    items: makeInitialItems(),
    selfUserId: wargaBudi.user_id,
  })

  await page.goto('/violations')
  await expect(page.getByRole('heading', { name: 'Pelanggaran', exact: true })).toBeVisible()
  await expect(page.getByText('Menampilkan 1–10 dari 11 data')).toBeVisible()
  await expect(page.getByText('Keterlambatan', { exact: true })).toBeVisible()

  await page.getByRole('button', { name: 'Berikutnya' }).click()
  await expect(page).toHaveURL(/page=2/)
  await expect(page.getByText('Menampilkan 11–11 dari 11 data')).toBeVisible()
  expect(api.listQueries.some((query) => query.get('page') === '2')).toBe(true)

  await page.getByLabel('Warga', { exact: true }).selectOption(wargaAgus.user_id)
  await expect(page).toHaveURL(new RegExp(`user_id=${wargaAgus.user_id}`))
  await expect(page.getByText('Menampilkan 1–1 dari 1 data')).toBeVisible()
  await expect(page.getByRole('table').getByText('Merokok', { exact: true })).toBeVisible()
  await expect(page.getByRole('table').getByText('Keterlambatan', { exact: true })).toHaveCount(0)
  expect(
    api.listQueries.some(
      (query) => query.get('user_id') === wargaAgus.user_id && query.get('page') === '1',
    ),
  ).toBe(true)

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).not.toHaveURL(/user_id=/)
  await expect(page.getByText('Menampilkan 1–10 dari 11 data')).toBeVisible()

  await page.getByLabel('Jenis pelanggaran', { exact: true }).fill('Keterlambatan')
  await expect
    .poll(() => api.listQueries.some((query) => query.get('jenis') === 'Keterlambatan'))
    .toBe(true)
  await expect(page.getByText('Menampilkan 1–1 dari 1 data')).toBeVisible()
  await expect(page.getByRole('table').getByText('Keterlambatan', { exact: true })).toBeVisible()

  await page.getByLabel('Dari tanggal', { exact: true }).fill('2026-12-19')
  await page.getByLabel('Sampai tanggal', { exact: true }).fill('2026-12-21')
  await expect(page).toHaveURL(/tanggal_dari=2026-12-19/)
  await expect
    .poll(() =>
      api.listQueries.some(
        (query) =>
          query.get('jenis') === 'Keterlambatan' &&
          query.get('tanggal_dari') === '2026-12-19' &&
          query.get('tanggal_sampai') === '2026-12-21',
      ),
    )
    .toBe(true)
  await expect(page.getByText('Menampilkan 1–1 dari 1 data')).toBeVisible()

  await page
    .getByRole('button', { name: 'Lihat detail pelanggaran Keterlambatan', exact: true })
    .click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Detail pelanggaran' })).toBeVisible()
  await expect(dialog.getByRole('heading', { name: 'Keterlambatan' })).toBeVisible()
  await expect(dialog.getByText('Budi Santoso')).toBeVisible()
  await expect(dialog.getByText('Kembali ke asrama setelah waktu tutup gerbang.')).toBeVisible()
  await expect(dialog.getByText('Pembersihan area bersama selama 2 hari.')).toBeVisible()
  await expect(dialog.getByRole('button', { name: 'Ubah pelanggaran', exact: true })).toBeVisible()
  await dialog.getByRole('button', { name: 'Tutup', exact: true }).click()
  await expect(dialog).toHaveCount(0)
})

test('pengelola mencatat pelanggaran dan memetakan 422 server ke field', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const api = await setupPelanggaranApi(page, { items: [] })

  await page.goto('/violations')
  await expect(page.getByText('Belum ada pelanggaran', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Catat pelanggaran', exact: true }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Catat pelanggaran' })).toBeVisible()
  const wargaSelect = dialog.getByLabel('Warga', { exact: true })
  await expect(wargaSelect).toBeEnabled()
  await wargaSelect.selectOption(wargaBudi.user_id)
  await dialog.getByLabel('Jenis pelanggaran', { exact: true }).fill('Gagal Server')
  await dialog.getByLabel('Tanggal', { exact: true }).fill('2026-12-22')
  await dialog.getByLabel('Deskripsi', { exact: true }).fill('Kembali setelah jam tutup.')
  await dialog.getByLabel('Sanksi', { exact: true }).fill('Teguran lisan.')
  await dialog.getByRole('button', { name: 'Catat pelanggaran', exact: true }).click()

  await expect(dialog.locator('#pelanggaran-form-jenis-error')).toHaveText('Jenis ditolak server.')
  await expect(dialog).toBeVisible()
  expect(
    api.requests.some(
      (request) => request.method === 'POST' && request.json?.jenis === 'Gagal Server',
    ),
  ).toBe(true)

  await dialog.getByLabel('Jenis pelanggaran', { exact: true }).fill('Keterlambatan')
  await dialog.getByRole('button', { name: 'Catat pelanggaran', exact: true }).click()
  await expect(dialog).toHaveCount(0)
  await expect(
    page.getByText('Pelanggaran “Keterlambatan” untuk Budi Santoso berhasil dicatat.'),
  ).toBeVisible()
  const table = page.getByRole('table')
  await expect(table.getByText('Keterlambatan', { exact: true })).toBeVisible()
  await expect(table.getByText('Budi Santoso', { exact: true })).toBeVisible()
  await expect(table.getByText('Teguran lisan.', { exact: true })).toBeVisible()

  const created = api.requests.find(
    (request) => request.method === 'POST' && request.json?.jenis === 'Keterlambatan',
  )
  expect(created?.json).toEqual({
    user_id: wargaBudi.user_id,
    jenis: 'Keterlambatan',
    tanggal: '2026-12-22',
    deskripsi: 'Kembali setelah jam tutup.',
    sanksi: 'Teguran lisan.',
  })
})

test('pengelola mengubah dan menghapus pelanggaran dengan konfirmasi', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const api = await setupPelanggaranApi(page, { items: [makePelanggaran()] })

  await page.goto('/violations')
  await page.getByRole('button', { name: 'Ubah pelanggaran Keterlambatan', exact: true }).click()
  const formDialog = page.getByRole('dialog')
  await expect(formDialog.getByRole('heading', { name: 'Ubah pelanggaran' })).toBeVisible()
  await expect(formDialog.getByLabel('Jenis pelanggaran', { exact: true })).toHaveValue(
    'Keterlambatan',
  )
  await expect(formDialog.getByLabel('Sanksi', { exact: true })).toHaveValue(
    'Pembersihan area bersama selama 2 hari.',
  )
  await formDialog.getByLabel('Jenis pelanggaran', { exact: true }).fill('Keterlambatan Berat')
  await formDialog.getByLabel('Sanksi', { exact: true }).fill('Pembersihan 3 hari.')
  await formDialog.getByRole('button', { name: 'Simpan perubahan', exact: true }).click()
  await expect(formDialog).toHaveCount(0)
  await expect(
    page.getByText('Pelanggaran “Keterlambatan Berat” berhasil diperbarui.'),
  ).toBeVisible()
  await expect(
    page.getByRole('table').getByText('Keterlambatan Berat', { exact: true }),
  ).toBeVisible()
  await expect(
    page.getByRole('table').getByText('Pembersihan 3 hari.', { exact: true }),
  ).toBeVisible()

  const patched = api.requests.find(
    (request) => request.method === 'PATCH' && request.path === '/pelanggaran/v-keterlambatan',
  )
  expect(patched?.json).toEqual({
    user_id: wargaBudi.user_id,
    jenis: 'Keterlambatan Berat',
    tanggal: '2026-12-20',
    deskripsi: 'Kembali ke asrama setelah waktu tutup gerbang.',
    sanksi: 'Pembersihan 3 hari.',
  })

  await page
    .getByRole('button', { name: 'Hapus pelanggaran Keterlambatan Berat', exact: true })
    .click()
  let confirmDialog = page.getByRole('dialog')
  await expect(confirmDialog.getByRole('heading', { name: 'Hapus pelanggaran?' })).toBeVisible()
  await confirmDialog.getByRole('button', { name: 'Batal', exact: true }).click()
  await expect(confirmDialog).toHaveCount(0)
  expect(api.requests.some((request) => request.method === 'DELETE')).toBe(false)

  await page
    .getByRole('button', { name: 'Hapus pelanggaran Keterlambatan Berat', exact: true })
    .click()
  confirmDialog = page.getByRole('dialog')
  await confirmDialog.getByRole('button', { name: 'Hapus pelanggaran', exact: true }).click()
  await expect(confirmDialog).toHaveCount(0)
  await expect(page.getByText('Pelanggaran “Keterlambatan Berat” berhasil dihapus.')).toBeVisible()
  await expect(page.getByText('Belum ada pelanggaran', { exact: true })).toBeVisible()
  expect(
    api.requests.some(
      (request) => request.method === 'DELETE' && request.path === '/pelanggaran/v-keterlambatan',
    ),
  ).toBe(true)
})

test('warga hanya melihat pelanggaran miliknya tanpa aksi mutasi', async ({ page }) => {
  await setupShell(page, 'warga')
  const api = await setupPelanggaranApi(page, {
    items: makeInitialItems(),
    selfUserId: wargaBudi.user_id,
  })

  await page.goto(`/violations?user_id=${wargaAgus.user_id}&page=1`)
  await expect(page.getByRole('heading', { name: 'Pelanggaran', exact: true })).toBeVisible()
  await expect(page.getByText('Tampilan hanya baca')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Keterlambatan', exact: true })).toBeVisible()
  await expect(
    page.getByText('Kembali ke asrama setelah waktu tutup gerbang.', { exact: true }),
  ).toBeVisible()
  await expect(
    page.getByText('Pembersihan area bersama selama 2 hari.', { exact: true }),
  ).toBeVisible()
  await expect(page.getByText('Merokok', { exact: true })).toHaveCount(0)
  await expect(page.getByText('Agus Pratama', { exact: true })).toHaveCount(0)
  await expect(page.getByLabel('Warga', { exact: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Catat pelanggaran/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Ubah/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Hapus/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Lihat detail/ })).toHaveCount(0)

  expect(api.requests.every((request) => request.path === '/pelanggaran/saya')).toBe(true)
  expect(api.requests.length).toBeGreaterThan(0)
  expect(api.requests.every((request) => !request.search.has('user_id'))).toBe(true)

  await page.getByLabel('Jenis pelanggaran', { exact: true }).fill('Keterlambatan')
  await expect
    .poll(() =>
      api.requests.some(
        (request) =>
          request.path === '/pelanggaran/saya' && request.search.get('jenis') === 'Keterlambatan',
      ),
    )
    .toBe(true)
})

test('Super Admin mode Semua Asrama hanya membaca lintas asrama', async ({ page }) => {
  await setupShell(page, 'superadmin')
  const api = await setupPelanggaranApi(page, {
    items: [...makeInitialItems(), makePutriItem()],
  })

  await page.goto('/violations')
  await expect(page.getByText('Mode Semua Asrama')).toBeVisible()
  const table = page.getByRole('table')
  await expect(table.getByText('Keterlambatan', { exact: true })).toBeVisible()
  await expect(table.getByText('Pelanggaran Jam Malam', { exact: true })).toBeVisible()
  await expect(table.getByText('Asrama Putri', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Catat pelanggaran', exact: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Ubah pelanggaran/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Hapus pelanggaran/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Lihat detail pelanggaran/ }).first()).toBeVisible()

  const listRequest = api.requests.find(
    (request) => request.method === 'GET' && request.path === '/pelanggaran',
  )
  expect(listRequest?.asramaHeader).toBeUndefined()

  await page
    .getByRole('button', { name: 'Lihat detail pelanggaran Pelanggaran Jam Malam', exact: true })
    .click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Detail pelanggaran' })).toBeVisible()
  await expect(dialog.getByRole('heading', { name: 'Pelanggaran Jam Malam' })).toBeVisible()
  await expect(dialog.getByText('Konseling dengan pengurus.')).toBeVisible()
  await expect(dialog.getByRole('button', { name: 'Ubah pelanggaran', exact: true })).toHaveCount(0)
})

test('warga tanpa menu ditolak tanpa memanggil API pelanggaran', async ({ page }) => {
  await setupShell(page, 'no-menu')
  const api = await setupPelanggaranApi(page, { items: makeInitialItems() })

  await page.goto('/violations')
  await expect(page.getByText('Tanpa izin', { exact: true })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Pelanggaran', exact: true })).toHaveCount(0)
  expect(api.requests.length).toBe(0)
})

test('respons 403 API ditampilkan sebagai state tanpa izin', async ({ page }) => {
  await setupShell(page, 'pengelola')
  await setupPelanggaranApi(page, { items: [makePelanggaran()], forbidden: true })

  await page.goto('/violations')
  await expect(page.getByText('Tanpa izin', { exact: true })).toBeVisible()
  await expect(page.getByRole('table')).toHaveCount(0)
})
