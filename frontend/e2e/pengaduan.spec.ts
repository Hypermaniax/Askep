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

const kamarA1 = 'cccccccc-cccc-4ccc-8ccc-cccccccccccc'
const kamarA2 = 'dddddddd-dddd-4ddd-8ddd-dddddddddddd'
const kamarP1 = 'eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee'

type KamarMock = {
  id: string
  asrama_id: string
  kode: string
  is_active: boolean
}

const kamars: KamarMock[] = [
  { id: kamarA1, asrama_id: asramaPutra.id, kode: 'A1', is_active: true },
  { id: kamarA2, asrama_id: asramaPutra.id, kode: 'A2', is_active: true },
  { id: kamarP1, asrama_id: asramaPutri.id, kode: 'P1', is_active: true },
]

type ShellMode = 'pengelola' | 'viewonly' | 'superadmin' | 'no-menu'

type PengaduanMock = {
  id: string
  asrama_id: string
  asrama_nama: string
  kamar_id: string | null
  kamar_kode: string
  judul: string
  kategori: string
  deskripsi: string
  status: 'baru' | 'diproses' | 'selesai' | 'ditolak'
  tanggapan: string | null
  foto_url: string | null
  dilaporkan_oleh: string
  dilaporkan_oleh_nama: string
  ditangani_oleh: string | null
  ditangani_oleh_nama: string
  created_at: string
  updated_at: string
}

const pngBytes = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Zl1sAAAAASUVORK5CYII=',
  'base64',
)

function makeUser(superAdmin: boolean) {
  return {
    id: superAdmin ? 'u-super' : 'u-pengelola',
    nama: superAdmin ? 'Super Admin' : 'Pengelola Asrama',
    email: superAdmin ? 'super@contoh.com' : 'pengelola@contoh.com',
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

function makePengaduan(overrides: Partial<PengaduanMock> = {}): PengaduanMock {
  return {
    id: 'p-keran',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    kamar_id: kamarA1,
    kamar_kode: 'A1',
    judul: 'Keran kamar bocor',
    kategori: 'Fasilitas',
    deskripsi: 'Air menetes dari keran kamar mandi.',
    status: 'baru',
    tanggapan: null,
    foto_url: null,
    dilaporkan_oleh: 'u-pengelola',
    dilaporkan_oleh_nama: 'Pengelola Asrama',
    ditangani_oleh: null,
    ditangani_oleh_nama: '',
    created_at: '2026-12-30T02:00:00Z',
    updated_at: '2026-12-30T02:00:00Z',
    ...overrides,
  }
}

function makeInitialItems(): PengaduanMock[] {
  const lampu = makePengaduan({
    id: 'p-lampu',
    judul: 'Lampu koridor mati',
    kategori: 'Listrik',
    kamar_id: kamarA2,
    kamar_kode: 'A2',
    deskripsi: 'Lampu koridor lantai dua padam sejak semalam.',
    status: 'diproses',
    tanggapan: 'Sudah dilaporkan ke teknisi.',
    foto_url: '/api/v1/pengaduan/p-lampu/foto',
    dilaporkan_oleh_nama: 'Pengelola Asrama',
    ditangani_oleh: 'u-pengelola',
    ditangani_oleh_nama: 'Pengelola Asrama',
    created_at: '2026-12-30T03:00:00Z',
    updated_at: '2026-12-30T03:00:00Z',
  })
  const fillers = Array.from({ length: 9 }, (_, index) => {
    const nomor = index + 1
    return makePengaduan({
      id: `p-filler-${nomor}`,
      judul: nomor === 9 ? 'Pengaduan lama' : `Temuan rutin ${nomor}`,
      kategori: 'Kebersihan',
      kamar_id: kamarA1,
      kamar_kode: 'A1',
      status: 'selesai',
      tanggapan: 'Sudah dibersihkan.',
      ditangani_oleh: 'u-pengelola',
      ditangani_oleh_nama: 'Pengelola Asrama',
      created_at: `2026-12-${String(29 - index).padStart(2, '0')}T02:00:00Z`,
      updated_at: `2026-12-${String(29 - index).padStart(2, '0')}T03:00:00Z`,
    })
  })
  return [lampu, makePengaduan(), ...fillers]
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
  const pengaduan =
    mode === 'no-menu'
      ? []
      : [
          {
            id: 'm-pengaduan',
            kode: 'pengaduan',
            label: 'Pengaduan & Kerusakan',
            path: '/complaints',
            ikon: 'megaphone',
            urutan: 2,
            aksi: mode === 'pengelola' || mode === 'superadmin' ? full : view,
          },
        ]
  const kamar =
    mode === 'no-menu'
      ? []
      : [
          {
            id: 'm-kamar',
            kode: 'kamar',
            label: 'Kamar',
            path: '/rooms',
            ikon: 'door-open',
            urutan: 3,
            aksi: view,
          },
        ]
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
    ...pengaduan,
    ...kamar,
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

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const activeId = request.headers()['x-asrama-id'] ?? null

    if (path === '/me') return ok(route, makeUser(superAdmin))
    if (path === '/me/asramas') {
      return ok(route, {
        is_super_admin: superAdmin,
        asramas: asramas.map((asrama) => ({
          id: asrama.id,
          nama: asrama.nama,
          jenis: asrama.jenis,
          role_id: superAdmin ? 'r-super' : 'r-pengelola',
          role_nama: superAdmin ? 'Super Admin' : mode === 'viewonly' ? 'Warga' : 'Pengelola',
          role_slug: superAdmin ? 'super_admin' : mode === 'viewonly' ? 'warga' : 'pengelola',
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

type PengaduanRequest = {
  method: string
  path: string
  search: string
  contentType: string
  json?: Record<string, unknown>
  fields?: Record<string, string>
  hasFoto?: boolean
  asramaHeader?: string
}

type MockOptions = {
  items: PengaduanMock[]
  forbidden?: boolean
  rejectEditJudul?: string
}

function parseMultipart(
  raw: string,
  contentType: string,
): { fields: Record<string, string>; hasFoto: boolean } {
  const boundaryMatch = /boundary=(?:"([^"]+)"|([^;]+))/i.exec(contentType)
  const boundary = boundaryMatch?.[1] ?? boundaryMatch?.[2]
  const fields: Record<string, string> = {}
  let hasFoto = false
  if (!boundary) return { fields, hasFoto }
  for (const part of raw.split(`--${boundary}`)) {
    const separator = part.indexOf('\r\n\r\n')
    if (separator < 0) continue
    const headers = part.slice(0, separator)
    const body = part.slice(separator + 4).replace(/\r\n$/, '')
    const nameMatch = /name="([^"]+)"/.exec(headers)
    if (!nameMatch) continue
    if (/filename="/.test(headers)) {
      hasFoto = true
      continue
    }
    fields[nameMatch[1]] = body
  }
  return { fields, hasFoto }
}

async function setupPengaduanApi(page: Page, options: MockOptions) {
  const items = [...options.items]
  const requests: PengaduanRequest[] = []
  const listQueries: URLSearchParams[] = []
  const statusBodies: Array<Record<string, unknown>> = []
  const photoRequests: string[] = []
  let sequence = 1

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/kamars' && method === 'GET') {
      const activeId = request.headers()['x-asrama-id'] ?? null
      return ok(route, {
        items: activeId ? kamars.filter((item) => item.asrama_id === activeId) : kamars,
        meta: { page: 1, per_page: 100, total: kamars.length },
      })
    }

    if (!path.startsWith('/pengaduan')) return route.fallback()

    const contentType = request.headers()['content-type'] ?? ''
    const rawBody = request.postDataBuffer()?.toString('latin1') ?? ''
    const record: PengaduanRequest = {
      method,
      path,
      search: url.search,
      contentType,
      asramaHeader: request.headers()['x-asrama-id'],
    }
    if (contentType.includes('multipart/form-data')) {
      const parsed = parseMultipart(rawBody, contentType)
      record.fields = parsed.fields
      record.hasFoto = parsed.hasFoto
    } else if (request.postData()) {
      try {
        record.json = JSON.parse(request.postData() ?? '{}') as Record<string, unknown>
      } catch {
        record.json = undefined
      }
    }
    requests.push(record)

    if (options.forbidden) {
      return apiError(route, 403, 'FORBIDDEN', 'Anda tidak memiliki izin untuk pengaduan ini.')
    }

    if (path === '/pengaduan' && method === 'GET') {
      listQueries.push(url.searchParams)
      const status = url.searchParams.get('status') ?? ''
      const kategori = (url.searchParams.get('kategori') ?? '').toLowerCase()
      const kamarId = url.searchParams.get('kamar_id') ?? ''
      const pageNumber = Number(url.searchParams.get('page') ?? '1')
      const perPage = Number(url.searchParams.get('per_page') ?? '10')
      const filtered = items
        .filter((item) => {
          if (status && item.status !== status) return false
          if (kategori && item.kategori.toLowerCase() !== kategori) return false
          if (kamarId && item.kamar_id !== kamarId) return false
          return true
        })
        .sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id.localeCompare(a.id))
      const start = (pageNumber - 1) * perPage
      return ok(route, {
        items: filtered.slice(start, start + perPage),
        meta: { page: pageNumber, per_page: perPage, total: filtered.length },
      })
    }

    if (path === '/pengaduan' && method === 'POST') {
      const fields = record.fields ?? record.json ?? {}
      const judul = String(fields.judul ?? '')
      if (judul === options.rejectEditJudul) {
        return route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Data yang dikirim tidak valid.',
              details: [{ field: 'judul', message: 'Judul ditolak server.' }],
            },
          }),
        })
      }
      const kamarId = fields.kamar_id ? String(fields.kamar_id) : null
      const kamar = kamars.find((item) => item.id === kamarId)
      const activeId = request.headers()['x-asrama-id'] ?? asramaPutra.id
      const asrama = activeId === asramaPutri.id ? asramaPutri : asramaPutra
      const created = makePengaduan({
        id: `p-baru-${sequence++}`,
        asrama_id: asrama.id,
        asrama_nama: asrama.nama,
        kamar_id: kamarId,
        kamar_kode: kamar?.kode ?? '',
        judul,
        kategori: String(fields.kategori ?? ''),
        deskripsi: String(fields.deskripsi ?? ''),
        status: 'baru',
        tanggapan: null,
        foto_url: record.hasFoto ? `/api/v1/pengaduan/p-baru/foto` : null,
        dilaporkan_oleh_nama: 'Pengelola Asrama',
        created_at: '2026-12-31T02:00:00Z',
        updated_at: '2026-12-31T02:00:00Z',
      })
      items.unshift(created)
      return ok(route, created, 201)
    }

    const detailMatch = /^\/pengaduan\/([^/]+)$/.exec(path)
    const actionMatch = /^\/pengaduan\/([^/]+)\/(status|foto)$/.exec(path)

    if (detailMatch && method === 'GET') {
      const item = items.find((entry) => entry.id === detailMatch[1])
      if (!item) return apiError(route, 404, 'NOT_FOUND', 'Data pengaduan tidak ditemukan.')
      return ok(route, item)
    }

    if (detailMatch && method === 'PATCH') {
      const item = items.find((entry) => entry.id === detailMatch[1])
      if (!item) return apiError(route, 404, 'NOT_FOUND', 'Data pengaduan tidak ditemukan.')
      const body = record.json ?? {}
      if (options.rejectEditJudul && body.judul === options.rejectEditJudul) {
        return route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Data yang dikirim tidak valid.',
              details: [{ field: 'judul', message: 'Judul ditolak server.' }],
            },
          }),
        })
      }
      if (body.judul !== undefined) item.judul = String(body.judul)
      if (body.kategori !== undefined) item.kategori = String(body.kategori)
      if (body.deskripsi !== undefined) item.deskripsi = String(body.deskripsi)
      if (body.kamar_id !== undefined) {
        const kamarId = body.kamar_id === null ? null : String(body.kamar_id)
        if (kamarId) {
          const kamar = kamars.find((entry) => entry.id === kamarId)
          if (!kamar) {
            return route.fulfill({
              status: 422,
              contentType: 'application/json',
              body: JSON.stringify({
                error: {
                  code: 'VALIDATION_ERROR',
                  message: 'Data yang dikirim tidak valid.',
                  details: [{ field: 'kamar_id', message: 'ID kamar tidak valid.' }],
                },
              }),
            })
          }
          item.kamar_id = kamar.id
          item.kamar_kode = kamar.kode
        } else {
          item.kamar_id = null
          item.kamar_kode = ''
        }
      }
      item.updated_at = '2026-12-31T02:00:00Z'
      return ok(route, item)
    }

    if (actionMatch && method === 'PATCH' && actionMatch[2] === 'status') {
      const item = items.find((entry) => entry.id === actionMatch[1])
      if (!item) return apiError(route, 404, 'NOT_FOUND', 'Data pengaduan tidak ditemukan.')
      const body = record.json ?? {}
      statusBodies.push(body)
      item.status = body.status as PengaduanMock['status']
      item.tanggapan = body.tanggapan ? String(body.tanggapan) : null
      if (item.status === 'baru') {
        item.ditangani_oleh = null
        item.ditangani_oleh_nama = ''
      } else {
        item.ditangani_oleh = 'u-pengelola'
        item.ditangani_oleh_nama = 'Pengelola Asrama'
      }
      item.updated_at = '2026-12-31T02:00:00Z'
      return ok(route, item)
    }

    if (actionMatch && method === 'GET' && actionMatch[2] === 'foto') {
      const item = items.find((entry) => entry.id === actionMatch[1])
      if (!item?.foto_url) {
        return apiError(route, 404, 'NOT_FOUND', 'Foto pengaduan tidak ditemukan.')
      }
      photoRequests.push(url.pathname)
      return route.fulfill({ status: 200, contentType: 'image/png', body: pngBytes })
    }

    if (actionMatch && method === 'POST' && actionMatch[2] === 'foto') {
      const item = items.find((entry) => entry.id === actionMatch[1])
      if (!item) return apiError(route, 404, 'NOT_FOUND', 'Data pengaduan tidak ditemukan.')
      item.foto_url = `/api/v1/pengaduan/${item.id}/foto`
      item.updated_at = '2026-12-31T02:00:00Z'
      return ok(route, item)
    }

    return route.fallback()
  })

  return { requests, listQueries, statusBodies, photoRequests }
}

test('pengelola melihat daftar, memfilter, paginasi, dan detail foto privat', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const api = await setupPengaduanApi(page, { items: makeInitialItems() })

  await page.goto('/complaints')
  await expect(page.getByRole('heading', { name: 'Pengaduan & Kerusakan' })).toBeVisible()
  await expect(page.getByText('Menampilkan 1–10 dari 11 data')).toBeVisible()
  await expect(page.getByText('Lampu koridor mati')).toBeVisible()

  await page.getByRole('button', { name: 'Berikutnya' }).click()
  await expect(page).toHaveURL(/page=2/)
  await expect(page.getByText('Pengaduan lama')).toBeVisible()
  await page.getByRole('button', { name: 'Sebelumnya' }).click()
  await expect(page.getByText('Keran kamar bocor')).toBeVisible()

  await page.getByLabel('Status pengaduan', { exact: true }).selectOption('diproses')
  await expect(page).toHaveURL(/status=diproses/)
  await expect(page.getByText('Lampu koridor mati')).toBeVisible()
  await expect(page.getByText('Keran kamar bocor')).toHaveCount(0)

  await page.getByLabel('Kategori', { exact: true }).fill('Listrik')
  await expect.poll(() => api.listQueries.at(-1)?.get('kategori')).toBe('Listrik')
  await expect(page.getByLabel('Kamar', { exact: true })).toBeEnabled()
  await page.getByLabel('Kamar', { exact: true }).selectOption(kamarA2)
  await expect.poll(() => api.listQueries.at(-1)?.get('kamar_id')).toBe(kamarA2)
  await expect(page.getByText('Lampu koridor mati')).toBeVisible()

  await page.getByRole('button', { name: 'Lihat detail pengaduan Lampu koridor mati' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByText('Sudah dilaporkan ke teknisi.')).toBeVisible()
  await expect(dialog.getByRole('img', { name: 'Foto pengaduan Lampu koridor mati' })).toBeVisible()
  await expect(dialog.getByText('Asrama Putra')).toBeVisible()
  expect(api.photoRequests.length).toBeGreaterThan(0)
  await expect(dialog.locator('a[href*="/foto"]')).toHaveCount(0)
  await dialog.getByRole('button', { name: 'Tutup', exact: true }).click()
  await expect(dialog).toHaveCount(0)

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).toHaveURL(/\/complaints$/)
  await expect(page.getByRole('button', { name: 'Reset filter' })).toHaveCount(0)
  await expect(page.getByText('Keran kamar bocor')).toBeVisible()
})

test('pengelola mencatat pengaduan dengan foto lewat multipart', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const api = await setupPengaduanApi(page, { items: [] })

  await page.goto('/complaints')
  await expect(page.getByText('Belum ada pengaduan', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Catat pengaduan' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Catat pengaduan' })).toBeVisible()

  await dialog.getByLabel('Judul').fill('Plafon bocor')
  await dialog.getByLabel('Kategori', { exact: true }).fill('Fasilitas')
  await dialog.getByLabel('Kamar (opsional)', { exact: true }).selectOption(kamarA1)
  await dialog.getByLabel('Deskripsi').fill('Plafon kamar mandi bocor saat hujan.')
  await dialog.getByLabel('Foto (opsional)').setInputFiles({
    name: 'bukti.png',
    mimeType: 'image/png',
    buffer: pngBytes,
  })
  await expect(dialog.getByText(/bukti.png/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Catat pengaduan' }).click()
  await expect(dialog).toHaveCount(0)

  await expect(page.getByText(/berhasil dicatat dengan status Baru/)).toBeVisible()
  await expect(page.getByText('Plafon bocor', { exact: true })).toBeVisible()
  await expect(page.getByText('Ada foto')).toBeVisible()

  const createRequest = api.requests.find(
    (request) => request.method === 'POST' && request.path === '/pengaduan',
  )
  expect(createRequest?.contentType).toContain('multipart/form-data')
  expect(createRequest?.fields).toMatchObject({
    judul: 'Plafon bocor',
    kategori: 'Fasilitas',
    kamar_id: kamarA1,
    deskripsi: 'Plafon kamar mandi bocor saat hujan.',
  })
  expect(createRequest?.hasFoto).toBe(true)
})

test('pengelola mengubah pengaduan, memetakan 422, dan mengganti foto', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const item = makePengaduan()
  const api = await setupPengaduanApi(page, {
    items: [item],
    rejectEditJudul: 'Gagal Server',
  })

  await page.goto('/complaints')
  await page.getByRole('button', { name: 'Ubah pengaduan Keran kamar bocor' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Ubah pengaduan' })).toBeVisible()

  await dialog.getByLabel('Judul').fill('Gagal Server')
  await dialog.getByRole('button', { name: 'Simpan perubahan' }).click()
  await expect(dialog.locator('#pengaduan-form-judul-error')).toHaveText('Judul ditolak server.')
  await expect(dialog).toBeVisible()

  await dialog.getByLabel('Judul').fill('Keran kamar diperbaiki')
  await expect(dialog.getByLabel('Kamar (opsional)', { exact: true })).toBeEnabled()
  await dialog.getByLabel('Kamar (opsional)', { exact: true }).selectOption(kamarA2)
  await dialog.getByLabel('Foto (opsional)').setInputFiles({
    name: 'foto-baru.png',
    mimeType: 'image/png',
    buffer: pngBytes,
  })
  await dialog.getByRole('button', { name: 'Simpan perubahan' }).click()
  await expect(dialog).toHaveCount(0)
  await expect(page.getByText(/berhasil diperbarui/)).toBeVisible()
  await expect(page.getByText('Keran kamar diperbaiki', { exact: true })).toBeVisible()
  await expect(page.getByText('Kamar A2')).toBeVisible()
  await expect(page.getByText('Ada foto')).toBeVisible()

  const patchRequest = api.requests.find(
    (request) =>
      request.method === 'PATCH' &&
      request.path === `/pengaduan/${item.id}` &&
      request.json?.judul === 'Keran kamar diperbaiki',
  )
  expect(patchRequest?.json).toEqual({
    judul: 'Keran kamar diperbaiki',
    kategori: 'Fasilitas',
    deskripsi: item.deskripsi,
    kamar_id: kamarA2,
  })
  const uploadRequest = api.requests.find(
    (request) => request.method === 'POST' && request.path === `/pengaduan/${item.id}/foto`,
  )
  expect(uploadRequest?.contentType).toContain('multipart/form-data')
  expect(uploadRequest?.hasFoto).toBe(true)
})

test('pengelola mengubah status dan tanggapan dengan konfirmasi', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const api = await setupPengaduanApi(page, { items: [makePengaduan()] })

  await page.goto('/complaints')
  await page.getByRole('button', { name: 'Ubah status pengaduan Keran kamar bocor' }).click()
  let dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Ubah status & tanggapan' })).toBeVisible()
  await expect(dialog.getByRole('button', { name: 'Lanjutkan' })).toBeDisabled()

  await dialog.getByLabel('Status pengaduan').selectOption('diproses')
  await dialog.getByLabel('Tanggapan').fill('Sedang diperbaiki')
  await dialog.getByRole('button', { name: 'Lanjutkan' }).click()
  await expect(page.getByRole('heading', { name: 'Ubah status & tanggapan' })).toHaveCount(0)

  let confirm = page.getByRole('dialog')
  await expect(confirm.getByRole('heading', { name: 'Konfirmasi perubahan status?' })).toBeVisible()
  await expect(confirm.getByText(/dari Baru menjadi Diproses/)).toBeVisible()
  await confirm.getByRole('button', { name: 'Batal' }).click()
  await expect(confirm).toHaveCount(0)
  expect(api.statusBodies).toHaveLength(0)

  await page.getByRole('button', { name: 'Ubah status pengaduan Keran kamar bocor' }).click()
  dialog = page.getByRole('dialog')
  await dialog.getByLabel('Status pengaduan').selectOption('diproses')
  await dialog.getByLabel('Tanggapan').fill('Sedang diperbaiki')
  await dialog.getByRole('button', { name: 'Lanjutkan' }).click()
  await expect(page.getByRole('heading', { name: 'Ubah status & tanggapan' })).toHaveCount(0)

  confirm = page.getByRole('dialog')
  await expect(confirm.getByText(/Tanggapan baru akan disimpan/)).toBeVisible()
  await confirm.getByRole('button', { name: 'Ubah status' }).click()
  await expect(confirm).toHaveCount(0)

  await expect(
    page.getByText(/berhasil diubah menjadi Diproses dan tanggapan diperbarui/),
  ).toBeVisible()
  await expect(page.getByRole('table').getByText('Diproses', { exact: true })).toBeVisible()
  await expect(page.getByText('Sudah ditanggapi')).toBeVisible()
  expect(api.statusBodies).toEqual([{ status: 'diproses', tanggapan: 'Sedang diperbaiki' }])
})

test('mode baca hanya menampilkan detail tanpa aksi tulis', async ({ page }) => {
  await setupShell(page, 'viewonly')
  const api = await setupPengaduanApi(page, {
    items: [makePengaduan({ foto_url: '/api/v1/pengaduan/p-keran/foto' })],
  })

  await page.goto('/complaints')
  await expect(page.getByText('Mode baca')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Catat pengaduan' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Ubah pengaduan/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Ubah status pengaduan/ })).toHaveCount(0)

  await page.getByRole('button', { name: 'Lihat detail pengaduan Keran kamar bocor' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('img', { name: 'Foto pengaduan Keran kamar bocor' })).toBeVisible()
  await expect(dialog.getByRole('button', { name: 'Tutup', exact: true })).toBeVisible()
  await expect(dialog.getByRole('button', { name: /Ubah/ })).toHaveCount(0)
  await dialog.getByRole('button', { name: 'Tutup', exact: true }).click()
  await expect(dialog).toHaveCount(0)
  expect(api.requests.filter((request) => request.method !== 'GET')).toHaveLength(0)
})

test('warga tanpa menu ditolak tanpa memanggil API pengaduan', async ({ page }) => {
  await setupShell(page, 'no-menu')
  const api = await setupPengaduanApi(page, { items: [makePengaduan()] })

  await page.goto('/complaints')
  await expect(page.getByText('Tanpa izin')).toBeVisible()
  await expect(
    page.getByText('Anda tidak memiliki akses ke halaman ini di asrama aktif.'),
  ).toBeVisible()
  expect(api.requests).toHaveLength(0)
})

test('Super Admin mode Semua Asrama hanya membaca lintas asrama', async ({ page }) => {
  await setupShell(page, 'superadmin')
  const putri = makePengaduan({
    id: 'p-putri',
    asrama_id: asramaPutri.id,
    asrama_nama: asramaPutri.nama,
    kamar_id: kamarP1,
    kamar_kode: 'P1',
    judul: 'Jendela asrama putri rusak',
    kategori: 'Fasilitas',
    foto_url: '/api/v1/pengaduan/p-putri/foto',
  })
  const api = await setupPengaduanApi(page, {
    items: [makePengaduan(), putri],
  })

  await page.goto('/complaints')
  await expect(page.getByRole('main').getByText('Semua Asrama', { exact: true })).toBeVisible()
  await expect(page.getByText('Mode Semua Asrama', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Catat pengaduan' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Ubah pengaduan/ })).toHaveCount(0)
  await expect(page.getByText('Jendela asrama putri rusak')).toBeVisible()
  const putriRow = page.getByRole('row').filter({ hasText: 'Jendela asrama putri rusak' })
  await expect(putriRow.getByText(/Asrama Putri/)).toBeVisible()
  await expect(page.getByLabel('Kamar', { exact: true })).toBeEnabled()
  await expect(page.getByRole('option', { name: 'P1 — Asrama Putri' })).toBeAttached()

  await page
    .getByRole('button', { name: 'Lihat detail pengaduan Jendela asrama putri rusak' })
    .click()
  const dialog = page.getByRole('dialog')
  await expect(
    dialog.getByRole('img', { name: 'Foto pengaduan Jendela asrama putri rusak' }),
  ).toBeVisible()
  await expect(dialog.getByRole('button', { name: 'Tutup', exact: true })).toBeVisible()
  await expect(dialog.getByRole('button', { name: /Ubah/ })).toHaveCount(0)
  await dialog.getByRole('button', { name: 'Tutup', exact: true }).click()

  const listRequest = api.requests.find(
    (request) => request.method === 'GET' && request.path === '/pengaduan',
  )
  expect(listRequest?.asramaHeader).toBeUndefined()
  expect(api.photoRequests.length).toBeGreaterThan(0)
})

test('respons 403 API ditampilkan sebagai state tanpa izin', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const api = await setupPengaduanApi(page, { items: [makePengaduan()], forbidden: true })

  await page.goto('/complaints')
  await expect(page.getByText('Tanpa izin')).toBeVisible()
  await expect(page.getByRole('table')).toHaveCount(0)
  expect(api.requests.some((request) => request.method === 'GET')).toBe(true)
})
