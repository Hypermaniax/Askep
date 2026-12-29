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

type PengumumanMock = {
  id: string
  asrama_id: string
  asrama_nama: string
  judul: string
  isi: string
  is_published: boolean
  published_at: string | null
  created_by: string
  pembuat_nama: string
  created_at: string
  updated_at: string
}

function makePengumuman(overrides: Partial<PengumumanMock> = {}): PengumumanMock {
  return {
    id: 'p-lama',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    judul: 'Kerja Bakti',
    isi: 'Kerja bakti dimulai pukul 08.00.',
    is_published: true,
    published_at: '2026-12-29T03:00:00Z',
    created_by: 'u-pengelola',
    pembuat_nama: 'Pengelola Asrama',
    created_at: '2026-12-28T02:00:00Z',
    updated_at: '2026-12-29T03:00:00Z',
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

function makeUser(role: 'pengelola' | 'warga') {
  return {
    id: role === 'pengelola' ? 'u-pengelola' : 'u-warga',
    nama: role === 'pengelola' ? 'Pengelola Asrama' : 'Warga Asrama',
    email: `${role}@contoh.com`,
    no_hp: '0812',
    jenis_kelamin: 'L',
    asal_daerah: 'Tanjungpinang',
    status_pelajar: 'mahasiswa',
    is_active: true,
    is_super_admin: false,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  }
}

async function setupShell(page: Page, role: 'pengelola' | 'warga') {
  const aksi = role === 'pengelola' ? allActions : viewOnly
  await page.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url())
    const path = url.pathname.replace('/api/v1', '')

    if (path === '/me') return ok(route, makeUser(role))
    if (path === '/me/asramas') {
      return ok(route, {
        is_super_admin: false,
        asramas: [
          {
            id: asramaPutra.id,
            nama: asramaPutra.nama,
            jenis: asramaPutra.jenis,
            role_id: 'r1',
            role_nama: role === 'pengelola' ? 'Pengelola' : 'Warga',
            role_slug: role,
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
            id: 'g-layanan',
            kode: 'grup.layanan_kegiatan',
            label: 'Layanan & Kegiatan',
            path: null,
            ikon: null,
            urutan: 2,
            children: [
              {
                id: 'm-pengumuman',
                kode: 'pengumuman',
                label: 'Pengumuman',
                path: '/announcements',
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
    if (path === '/asramas') return ok(route, [asramaPutra])
    return ok(route, null)
  })
}

type MockOptions = {
  items: PengumumanMock[]
  includeDrafts: boolean
  rejectJudul?: string
}

async function setupPengumumanApi(page: Page, options: MockOptions) {
  let items = [...options.items]
  const createBodies: Array<Record<string, unknown>> = []
  const patchBodies: Array<{ id: string; body: Record<string, unknown> }> = []
  const publishIds: string[] = []
  const unpublishIds: string[] = []
  const deletedIds: string[] = []
  let sequence = 100

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/pengumuman' && method === 'GET') {
      const pageNumber = Number(url.searchParams.get('page') ?? '1')
      const perPage = Number(url.searchParams.get('per_page') ?? '10')
      const filtered = items
        .filter((item) => options.includeDrafts || item.is_published)
        .sort(
          (a, b) =>
            new Date(b.created_at).getTime() - new Date(a.created_at).getTime() ||
            b.id.localeCompare(a.id),
        )
      const offset = (pageNumber - 1) * perPage
      return ok(route, {
        items: filtered.slice(offset, offset + perPage),
        meta: { page: pageNumber, per_page: perPage, total: filtered.length },
      })
    }

    if (path === '/pengumuman' && method === 'POST') {
      const body = request.postDataJSON() as Record<string, unknown>
      createBodies.push(body)
      if (options.rejectJudul && body.judul === options.rejectJudul) {
        return route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Data yang dikirim tidak valid.',
              details: [{ field: 'judul', message: 'Judul pengumuman sudah dipakai.' }],
            },
          }),
        })
      }
      const created = makePengumuman({
        id: `p${sequence++}`,
        judul: String(body.judul),
        isi: String(body.isi),
        is_published: false,
        published_at: null,
        created_at: '2026-12-30T02:00:00Z',
        updated_at: '2026-12-30T02:00:00Z',
      })
      items = [...items, created]
      return ok(route, created, 201)
    }

    const publishMatch = /^\/pengumuman\/([^/]+)\/(publish|unpublish)$/.exec(path)
    if (publishMatch && method === 'POST') {
      const [, id, action] = publishMatch
      const existing = items.find((item) => item.id === id)
      if (!existing) {
        return route.fulfill({
          status: 404,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'NOT_FOUND',
              message: 'Data pengumuman tidak ditemukan.',
              details: null,
            },
          }),
        })
      }
      if (action === 'publish') {
        if (existing.is_published) {
          return route.fulfill({
            status: 409,
            contentType: 'application/json',
            body: JSON.stringify({
              error: { code: 'CONFLICT', message: 'Pengumuman sudah terbit.', details: null },
            }),
          })
        }
        publishIds.push(id)
      } else {
        if (!existing.is_published) {
          return route.fulfill({
            status: 409,
            contentType: 'application/json',
            body: JSON.stringify({
              error: { code: 'CONFLICT', message: 'Pengumuman belum terbit.', details: null },
            }),
          })
        }
        unpublishIds.push(id)
      }
      const updated: PengumumanMock = {
        ...existing,
        is_published: action === 'publish',
        published_at: action === 'publish' ? '2026-12-30T03:00:00Z' : null,
        updated_at: '2026-12-30T03:00:00Z',
      }
      items = items.map((item) => (item.id === id ? updated : item))
      return ok(route, updated)
    }

    const detailMatch = /^\/pengumuman\/([^/]+)$/.exec(path)
    if (detailMatch) {
      const id = detailMatch[1]
      const existing = items.find((item) => item.id === id)
      if (!existing) {
        return route.fulfill({
          status: 404,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'NOT_FOUND',
              message: 'Data pengumuman tidak ditemukan.',
              details: null,
            },
          }),
        })
      }
      if (method === 'PATCH') {
        const body = request.postDataJSON() as Record<string, unknown>
        patchBodies.push({ id, body })
        const updated: PengumumanMock = {
          ...existing,
          judul: body.judul === undefined ? existing.judul : String(body.judul),
          isi: body.isi === undefined ? existing.isi : String(body.isi),
          updated_at: '2026-12-30T02:30:00Z',
        }
        items = items.map((item) => (item.id === id ? updated : item))
        return ok(route, updated)
      }
      if (method === 'DELETE') {
        deletedIds.push(id)
        items = items.filter((item) => item.id !== id)
        return ok(route, { id, deleted: true })
      }
    }

    return route.fallback()
  })

  return {
    createBodies,
    patchBodies,
    publishIds,
    unpublishIds,
    deletedIds,
    getItems: () => items,
  }
}

test('pengelola membuat draf, mengubah, menerbitkan, menjadikan draf, dan menghapus pengumuman', async ({
  page,
}) => {
  await setupShell(page, 'pengelola')
  const mock = await setupPengumumanApi(page, {
    includeDrafts: true,
    items: [
      makePengumuman(),
      makePengumuman({
        id: 'p-draf',
        judul: 'Rapat Internal',
        isi: 'Rapat pengurus malam ini.',
        is_published: false,
        published_at: null,
        created_at: '2026-12-30T01:00:00Z',
      }),
    ],
  })

  await page.goto('/announcements')
  await expect(page.getByRole('heading', { name: 'Pengumuman' })).toBeVisible()
  const kerjaBakti = page.getByRole('article', { name: 'Pengumuman Kerja Bakti' })
  await expect(kerjaBakti).toContainText('Terbit')
  const rapat = page.getByRole('article', { name: 'Pengumuman Rapat Internal' })
  await expect(rapat).toContainText('Draf')

  await page.getByRole('button', { name: 'Buat pengumuman' }).click()
  let dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Buat pengumuman' })).toBeVisible()
  await dialog.getByLabel('Judul').fill('Yasinan Rutin')
  await dialog.getByLabel('Isi pengumuman').fill('Yasinan malam Jumat di masjid asrama.')
  await dialog.getByRole('button', { name: 'Buat pengumuman' }).click()
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => mock.createBodies).toHaveLength(1)
  expect(mock.createBodies[0]).toEqual({
    judul: 'Yasinan Rutin',
    isi: 'Yasinan malam Jumat di masjid asrama.',
  })

  let yasinan = page.getByRole('article', { name: 'Pengumuman Yasinan Rutin' })
  await expect(yasinan).toContainText('Draf')

  await page.getByRole('button', { name: 'Ubah pengumuman Yasinan Rutin' }).click()
  dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Ubah pengumuman' })).toBeVisible()
  await expect(dialog.getByLabel('Judul')).toHaveValue('Yasinan Rutin')
  await expect(dialog.getByLabel('Isi pengumuman')).toHaveValue(
    'Yasinan malam Jumat di masjid asrama.',
  )
  await dialog.getByLabel('Judul').fill('Yasinan Rutin Mingguan')
  await dialog.getByRole('button', { name: 'Simpan perubahan' }).click()
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => mock.patchBodies).toHaveLength(1)
  expect(mock.patchBodies[0].body).toEqual({
    judul: 'Yasinan Rutin Mingguan',
    isi: 'Yasinan malam Jumat di masjid asrama.',
  })

  yasinan = page.getByRole('article', { name: 'Pengumuman Yasinan Rutin Mingguan' })
  await expect(yasinan).toContainText('Draf')
  await page.getByRole('button', { name: 'Terbitkan pengumuman Yasinan Rutin Mingguan' }).click()
  await expect.poll(() => mock.publishIds).toHaveLength(1)
  yasinan = page.getByRole('article', { name: 'Pengumuman Yasinan Rutin Mingguan' })
  await expect(yasinan).toContainText('Terbit')
  await expect(yasinan).toContainText('terbit 30 Des 2026')
  await expect(
    page.getByRole('button', { name: 'Jadikan draf pengumuman Yasinan Rutin Mingguan' }),
  ).toBeVisible()

  await page.getByRole('button', { name: 'Jadikan draf pengumuman Yasinan Rutin Mingguan' }).click()
  await expect.poll(() => mock.unpublishIds).toHaveLength(1)
  yasinan = page.getByRole('article', { name: 'Pengumuman Yasinan Rutin Mingguan' })
  await expect(yasinan).toContainText('Draf')
  await expect(yasinan).not.toContainText('terbit 30 Des 2026')

  await page.getByRole('button', { name: 'Hapus pengumuman Rapat Internal' }).click()
  const confirm = page.getByRole('dialog')
  await expect(confirm.getByRole('heading', { name: 'Hapus pengumuman?' })).toBeVisible()
  await confirm.getByRole('button', { name: 'Hapus pengumuman' }).click()
  await expect(confirm).toHaveCount(0)
  await expect(page.getByRole('article', { name: 'Pengumuman Rapat Internal' })).toHaveCount(0)
  await expect.poll(() => mock.deletedIds).toEqual(['p-draf'])
  await expect(page.getByRole('article', { name: 'Pengumuman Kerja Bakti' })).toContainText(
    'Terbit',
  )
})

test('warga hanya melihat pengumuman terbit tanpa aksi kelola', async ({ page }) => {
  await setupShell(page, 'warga')
  await setupPengumumanApi(page, {
    includeDrafts: false,
    items: [
      makePengumuman(),
      makePengumuman({
        id: 'p-draf',
        judul: 'Rapat Internal',
        isi: 'Belum untuk warga.',
        is_published: false,
        published_at: null,
      }),
    ],
  })

  await page.goto('/announcements')
  await expect(page.getByRole('heading', { name: 'Pengumuman' })).toBeVisible()
  await expect(page.getByText('Mode baca', { exact: true })).toBeVisible()
  await expect(page.getByRole('article', { name: 'Pengumuman Kerja Bakti' })).toContainText(
    'Terbit',
  )
  await expect(page.getByRole('article', { name: 'Pengumuman Rapat Internal' })).toHaveCount(0)
  await expect(page.getByRole('article').getByText('Draf')).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Buat pengumuman' })).toHaveCount(0)
  await expect(page.getByRole('article').getByRole('button')).toHaveCount(0)
})

test('validasi klien dan error 422 server tampil di field tanpa menutup dialog', async ({
  page,
}) => {
  await setupShell(page, 'pengelola')
  const mock = await setupPengumumanApi(page, {
    includeDrafts: true,
    items: [],
    rejectJudul: 'Pengumuman Ditolak',
  })

  await page.goto('/announcements')
  await expect(page.getByText('Belum ada pengumuman', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Buat pengumuman' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('button', { name: 'Buat pengumuman' }).click()
  await expect(dialog.getByText('Judul wajib diisi.')).toBeVisible()
  await expect(dialog.getByText('Isi pengumuman wajib diisi.')).toBeVisible()
  expect(mock.createBodies).toHaveLength(0)

  await dialog.getByLabel('Judul').fill('Pengumuman Ditolak')
  await dialog.getByLabel('Isi pengumuman').fill('Isi pengumuman.')
  await dialog.getByRole('button', { name: 'Buat pengumuman' }).click()
  await expect.poll(() => mock.createBodies).toHaveLength(1)
  await expect(dialog.getByText('Judul pengumuman sudah dipakai.')).toBeVisible()
  await expect(dialog.getByLabel('Judul')).toHaveAttribute('aria-invalid', 'true')
  await expect(dialog.getByRole('heading', { name: 'Buat pengumuman' })).toBeVisible()

  await dialog.getByLabel('Judul').fill('Pengumuman Baru')
  await dialog.getByRole('button', { name: 'Buat pengumuman' }).click()
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => mock.createBodies).toHaveLength(2)
  await expect(page.getByRole('article', { name: 'Pengumuman Pengumuman Baru' })).toContainText(
    'Draf',
  )
})
