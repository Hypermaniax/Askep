import { expect, test, type Page, type Route } from '@playwright/test'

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
const viewOnly = { can_view: true, can_manage: false, can_import: false, can_export: false }

type TamuMock = {
  id: string
  asrama_id: string
  asrama_nama: string
  nama: string
  no_hp: string
  asal: string
  tujuan: string
  warga_id: string | null
  warga_nama: string
  waktu_masuk: string
  waktu_keluar: string | null
  catatan: string
  dicatat_oleh: string
  pencatat_nama: string
  created_at: string
  updated_at: string
}

type WargaOptionMock = {
  user_id: string
  nama: string
  email: string
  kamar_kode: string
  asrama_id: string
  asrama_nama: string
}

const wargaOptions: WargaOptionMock[] = [
  {
    user_id: 'u-siti',
    nama: 'Siti',
    email: 'siti@contoh.com',
    kamar_kode: 'A2',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
  },
]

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

function makeTamu(overrides: Partial<TamuMock> = {}): TamuMock {
  return {
    id: 't-andi',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    nama: 'Andi',
    no_hp: '081111111111',
    asal: 'Batam',
    tujuan: 'Mengantar barang',
    warga_id: 'u-siti',
    warga_nama: 'Siti',
    waktu_masuk: '2026-12-20T02:00:00Z',
    waktu_keluar: null,
    catatan: 'Titipan',
    dicatat_oleh: 'u-pengelola',
    pencatat_nama: 'Pengelola Asrama',
    created_at: '2026-12-20T02:00:00Z',
    updated_at: '2026-12-20T02:00:00Z',
    ...overrides,
  }
}

function ok(route: Route, data: unknown, status = 200) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ data }),
  })
}

function pad(value: number): string {
  return String(value).padStart(2, '0')
}

function localInputValue(iso: string): string {
  const date = new Date(iso)
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function jakartaTimeLabel(iso: string): string {
  const parts = new Intl.DateTimeFormat('id-ID', {
    timeZone: 'Asia/Jakarta',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).formatToParts(new Date(iso))
  const hour = parts.find((part) => part.type === 'hour')?.value ?? ''
  const minute = parts.find((part) => part.type === 'minute')?.value ?? ''
  return `${hour}.${minute} WIB`
}

async function setupShell(page: Page, actions: typeof allActions) {
  await page.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url())
    const path = url.pathname.replace('/api/v1', '')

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
            role_nama: actions.can_manage ? 'Pengelola' : 'Warga',
            role_slug: actions.can_manage ? 'pengelola' : 'warga',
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
            aksi: { ...actions, can_manage: false },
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
                id: 'm-tamu',
                kode: 'buku_tamu',
                label: 'Buku Tamu',
                path: '/guest-book',
                ikon: null,
                urutan: 1,
                aksi: actions,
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
            aksi: { ...actions, can_manage: false },
          },
        ],
      })
    }
    if (path === '/asramas') return ok(route, [asramaPutra])
    return ok(route, null)
  })
}

type MockOptions = {
  items: TamuMock[]
  rejectCreateNama?: string
}

async function setupTamuApi(page: Page, options: MockOptions) {
  let items = [...options.items]
  const createBodies: Array<Record<string, unknown>> = []
  const patchBodies: Array<{ id: string; body: Record<string, unknown> }> = []
  const listQueries: URLSearchParams[] = []
  let sequence = 100

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/tamu/warga' && method === 'GET') {
      return ok(route, { items: wargaOptions })
    }

    if (path === '/tamu' && method === 'GET') {
      listQueries.push(url.searchParams)
      const dari = url.searchParams.get('tanggal_dari')
      const sampai = url.searchParams.get('tanggal_sampai')
      const page = Number(url.searchParams.get('page') ?? '1')
      const perPage = Number(url.searchParams.get('per_page') ?? '10')
      const startMs = dari ? new Date(`${dari}T00:00:00+07:00`).getTime() : null
      const endMs = sampai
        ? new Date(`${sampai}T00:00:00+07:00`).getTime() + 24 * 60 * 60 * 1000
        : null
      const filtered = items
        .filter((item) => {
          const masuk = new Date(item.waktu_masuk).getTime()
          if (startMs !== null && masuk < startMs) return false
          if (endMs !== null && masuk >= endMs) return false
          return true
        })
        .sort(
          (a, b) =>
            new Date(b.waktu_masuk).getTime() - new Date(a.waktu_masuk).getTime() ||
            b.id.localeCompare(a.id),
        )
      const offset = (page - 1) * perPage
      return ok(route, {
        items: filtered.slice(offset, offset + perPage),
        meta: { page, per_page: perPage, total: filtered.length },
      })
    }

    if (path === '/tamu' && method === 'POST') {
      const body = request.postDataJSON() as Record<string, unknown>
      createBodies.push(body)
      if (options.rejectCreateNama && body.nama === options.rejectCreateNama) {
        return route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Data yang dikirim tidak valid.',
              details: [{ field: 'nama', message: 'Nama tamu sudah terdaftar.' }],
            },
          }),
        })
      }
      const wargaId = body.warga_id ? String(body.warga_id) : null
      const warga = wargaOptions.find((option) => option.user_id === wargaId)
      const created = makeTamu({
        id: `t${sequence++}`,
        nama: String(body.nama),
        no_hp: String(body.no_hp),
        asal: String(body.asal),
        tujuan: String(body.tujuan),
        warga_id: wargaId,
        warga_nama: warga?.nama ?? '',
        waktu_masuk: '2026-12-30T02:00:00Z',
        waktu_keluar: null,
        catatan: String(body.catatan ?? ''),
        created_at: '2026-12-30T02:00:00Z',
        updated_at: '2026-12-30T02:00:00Z',
      })
      items = [...items, created]
      return ok(route, created, 201)
    }

    const detailMatch = /^\/tamu\/([^/]+)$/.exec(path)
    if (detailMatch && method === 'PATCH') {
      const id = detailMatch[1]
      const body = request.postDataJSON() as Record<string, unknown>
      patchBodies.push({ id, body })
      const existing = items.find((item) => item.id === id)
      if (!existing) {
        return route.fulfill({
          status: 404,
          contentType: 'application/json',
          body: JSON.stringify({
            error: { code: 'NOT_FOUND', message: 'Data tamu tidak ditemukan.', details: null },
          }),
        })
      }
      const updated: TamuMock = {
        ...existing,
        waktu_keluar:
          body.waktu_keluar === undefined
            ? existing.waktu_keluar
            : body.waktu_keluar
              ? String(body.waktu_keluar)
              : null,
        catatan: body.catatan === undefined ? existing.catatan : String(body.catatan),
        updated_at: '2026-12-30T06:00:00Z',
      }
      items = items.map((item) => (item.id === id ? updated : item))
      return ok(route, updated)
    }

    return route.fallback()
  })

  return {
    createBodies,
    patchBodies,
    listQueries,
    getItems: () => items,
  }
}

test('pengelola mencatat tamu, mengisi jam keluar, dan memfilter tanggal', async ({ page }) => {
  await setupShell(page, allActions)
  const mock = await setupTamuApi(page, { items: [makeTamu()] })

  await page.goto('/guest-book')
  await expect(page.getByRole('heading', { name: 'Buku Tamu' })).toBeVisible()
  const andiRow = page.getByRole('row', { name: /Andi/ })
  await expect(andiRow).toContainText('081111111111')
  await expect(andiRow).toContainText('Batam')
  await expect(andiRow).toContainText('Mengantar barang')
  await expect(andiRow).toContainText('Siti')
  await expect(andiRow).toContainText('20 Des 2026, 09.00 WIB')
  await expect(andiRow).toContainText('Belum keluar')

  await page.getByRole('button', { name: 'Catat tamu' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Catat tamu' })).toBeVisible()
  await dialog.getByLabel('Nama tamu').fill('Rina')
  await dialog.getByLabel('Nomor HP').fill('081234567890')
  await dialog.getByLabel('Asal').fill('Batam')
  await dialog.getByLabel('Tujuan').fill('Mengantar barang')
  await dialog.getByLabel('Warga dituju (opsional)').selectOption('u-siti')
  await dialog.getByLabel('Catatan').fill('Titipan makanan')
  await dialog.getByRole('button', { name: 'Catat tamu' }).click()
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => mock.createBodies).toHaveLength(1)
  expect(mock.createBodies[0]).toMatchObject({
    nama: 'Rina',
    no_hp: '081234567890',
    asal: 'Batam',
    tujuan: 'Mengantar barang',
    warga_id: 'u-siti',
    catatan: 'Titipan makanan',
  })
  expect(mock.createBodies[0]).not.toHaveProperty('waktu_masuk')

  const rinaRow = page.getByRole('row', { name: /Rina/ })
  await expect(rinaRow).toContainText('30 Des 2026, 09.00 WIB')
  await expect(rinaRow).toContainText('Siti')
  await expect(rinaRow).toContainText('Belum keluar')

  await page.getByRole('button', { name: 'Isi jam keluar untuk Rina' }).click()
  let keluarDialog = page.getByRole('dialog')
  await expect(keluarDialog.getByRole('heading', { name: 'Isi jam keluar' })).toBeVisible()
  await expect(keluarDialog).toContainText('Waktu masuk: 30 Des 2026, 09.00 WIB')
  const beforeMasuk = localInputValue('2026-12-30T01:00:00Z')
  await keluarDialog.getByLabel('Jam keluar').fill(beforeMasuk)
  await keluarDialog.getByRole('button', { name: 'Simpan jam keluar' }).click()
  await expect(
    keluarDialog.getByText('Waktu keluar tidak boleh sebelum waktu masuk.'),
  ).toBeVisible()
  expect(mock.patchBodies).toHaveLength(0)

  const validKeluar = '2026-12-30T05:30:00Z'
  await keluarDialog.getByLabel('Jam keluar').fill(localInputValue(validKeluar))
  await keluarDialog.getByLabel('Catatan').fill('Sudah pulang')
  await keluarDialog.getByRole('button', { name: 'Simpan jam keluar' }).click()
  await expect(keluarDialog).toHaveCount(0)
  await expect.poll(() => mock.patchBodies).toHaveLength(1)
  expect(mock.patchBodies[0].id).toBe(
    mock.getItems().find((item) => item.nama === 'Rina')?.id ?? '',
  )
  expect(mock.patchBodies[0].body).toMatchObject({ catatan: 'Sudah pulang' })
  expect(new Date(String(mock.patchBodies[0].body.waktu_keluar)).getTime()).toBe(
    new Date(validKeluar).getTime(),
  )
  const updatedRinaRow = page.getByRole('row', { name: /Rina/ })
  await expect(updatedRinaRow).toContainText(jakartaTimeLabel(validKeluar))
  await expect(page.getByRole('button', { name: 'Ubah jam keluar untuk Rina' })).toBeVisible()

  await page.getByRole('button', { name: 'Ubah jam keluar untuk Rina' }).click()
  keluarDialog = page.getByRole('dialog')
  await expect(keluarDialog.getByRole('heading', { name: 'Ubah jam keluar' })).toBeVisible()
  await expect(keluarDialog.getByLabel('Jam keluar')).toHaveValue(localInputValue(validKeluar))
  await expect(keluarDialog.getByLabel('Catatan')).toHaveValue('Sudah pulang')
  await keluarDialog.getByRole('button', { name: 'Batal' }).click()
  await expect(keluarDialog).toHaveCount(0)

  await page.getByLabel('Dari tanggal').fill('2026-12-29')
  await page.getByLabel('Sampai tanggal').fill('2026-12-31')
  await expect(page).toHaveURL(/tanggal_dari=2026-12-29/)
  await expect(page).toHaveURL(/tanggal_sampai=2026-12-31/)
  await expect(page.getByRole('row', { name: /Rina/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Andi/ })).toHaveCount(0)
  await expect
    .poll(() =>
      mock.listQueries.some(
        (query) =>
          query.get('tanggal_dari') === '2026-12-29' &&
          query.get('tanggal_sampai') === '2026-12-31' &&
          query.get('page') === '1',
      ),
    )
    .toBe(true)

  await page.getByLabel('Dari tanggal').fill('2027-01-01')
  await page.getByLabel('Sampai tanggal').fill('2027-01-02')
  await expect(page.getByText('Belum ada tamu')).toBeVisible()

  await page.getByLabel('Dari tanggal').fill('2027-01-03')
  await expect(page.getByRole('alert')).toContainText('Filter tanggal tidak valid')
  await expect(page.getByText('Belum ada tamu')).toHaveCount(0)
  await expect(page.getByRole('row', { name: /Rina/ })).toHaveCount(0)

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).not.toHaveURL(/tanggal_dari/)
  await expect(page.getByRole('row', { name: /Andi/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Rina/ })).toBeVisible()
})

test('pengelola mencatat tamu tanpa warga dan error 422 tampil di field', async ({ page }) => {
  await setupShell(page, allActions)
  const mock = await setupTamuApi(page, {
    items: [makeTamu()],
    rejectCreateNama: 'Tamu Ditolak',
  })

  await page.goto('/guest-book')
  await page.getByRole('button', { name: 'Catat tamu' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Nama tamu').fill('Tamu Ditolak')
  await dialog.getByLabel('Nomor HP').fill('123')
  await dialog.getByLabel('Asal').fill('Batam')
  await dialog.getByLabel('Tujuan').fill('Silaturahmi')
  await dialog.getByRole('button', { name: 'Catat tamu' }).click()
  await expect(dialog.getByText('Format nomor HP tidak valid.')).toBeVisible()
  expect(mock.createBodies).toHaveLength(0)

  await dialog.getByLabel('Nomor HP').fill('081234567890')
  await dialog.getByRole('button', { name: 'Catat tamu' }).click()
  await expect.poll(() => mock.createBodies).toHaveLength(1)
  await expect(dialog.getByText('Nama tamu sudah terdaftar.')).toBeVisible()
  await expect(dialog.getByLabel('Nama tamu')).toHaveAttribute('aria-invalid', 'true')
  await expect(dialog.getByRole('heading', { name: 'Catat tamu' })).toBeVisible()

  await dialog.getByLabel('Nama tamu').fill('Budi Tamu')
  await dialog.getByRole('button', { name: 'Catat tamu' }).click()
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => mock.createBodies).toHaveLength(2)
  expect(mock.createBodies[1]).toMatchObject({
    nama: 'Budi Tamu',
    no_hp: '081234567890',
    warga_id: null,
    catatan: '',
  })
  const budiRow = page.getByRole('row', { name: /Budi Tamu/ })
  await expect(budiRow).toContainText('Tidak ada')
  await expect(budiRow).toContainText('Belum keluar')
})

test('mode baca menyembunyikan aksi catat tamu dan jam keluar', async ({ page }) => {
  await setupShell(page, viewOnly)
  await setupTamuApi(page, { items: [makeTamu()] })

  await page.goto('/guest-book')
  await expect(page.getByRole('heading', { name: 'Buku Tamu' })).toBeVisible()
  await expect(page.getByText('Mode baca')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Catat tamu' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Isi jam keluar/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Ubah jam keluar/ })).toHaveCount(0)
  await expect(page.getByRole('row', { name: /Andi/ })).toContainText('Hanya lihat')
  await expect(page.getByRole('row', { name: /Andi/ })).toContainText('Belum keluar')
})
