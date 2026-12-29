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

const PNG_BYTES = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Z1GQAAAAASUVORK5CYII=',
  'base64',
)

type StatusKehadiran = 'hadir' | 'izin' | 'sakit' | 'alpa'

type KegiatanMock = {
  id: string
  asrama_id: string
  asrama_nama: string
  nama: string
  deskripsi: string
  tanggal: string
  waktu_mulai: string
  waktu_selesai: string | null
  lokasi: string | null
  tampil_di_publik: boolean
  cover_url: string | null
  created_at: string
  updated_at: string
}

type WargaMock = {
  user_id: string
  nama: string
  email: string
  kamar_kode: string
}

const wargaAktif: WargaMock[] = [
  { user_id: 'u-budi', nama: 'Budi', email: 'budi@contoh.com', kamar_kode: 'A1' },
  { user_id: 'u-siti', nama: 'Siti', email: 'siti@contoh.com', kamar_kode: 'A2' },
]

function makeUser(role: 'pengelola' | 'warga') {
  if (role === 'warga') {
    return {
      id: 'u-budi',
      nama: 'Budi',
      email: 'budi@contoh.com',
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
  return {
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
}

function makeKegiatan(overrides: Partial<KegiatanMock> = {}): KegiatanMock {
  return {
    id: 'k-lama',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    nama: 'Kerja Bakti',
    deskripsi: 'Bersih-bersih asrama',
    tanggal: '2026-12-20',
    waktu_mulai: '08:00',
    waktu_selesai: '10:00',
    lokasi: 'Halaman asrama',
    tampil_di_publik: false,
    cover_url: null,
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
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

function errorResponse(route: Route, status: number, code: string, message: string) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ error: { code, message, details: null } }),
  })
}

async function setupShell(page: Page, role: 'pengelola' | 'warga') {
  const aksi = role === 'pengelola' ? allActions : viewOnly
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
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
                id: 'm-kegiatan',
                kode: 'absensi_kegiatan',
                label: 'Kegiatan',
                path: '/activity-attendance',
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
  items: KegiatanMock[]
  absensi?: Record<string, Record<string, StatusKehadiran>>
  role: 'pengelola' | 'warga'
  rejectCreateNama?: string
}

async function setupKegiatanApi(page: Page, options: MockOptions) {
  let items = [...options.items]
  const absensi: Record<string, Record<string, StatusKehadiran>> = options.absensi ?? {}
  const createBodies: Array<Record<string, unknown>> = []
  const absensiCalls: Array<{ kegiatanId: string; userId: string; status: StatusKehadiran }> = []
  const deletedIds: string[] = []
  let coverUploads = 0
  let coverDeletes = 0
  let sequence = 100

  const computeRekap = (id: string) => {
    const statuses = Object.values(absensi[id] ?? {})
    return {
      total_warga: wargaAktif.length,
      hadir: statuses.filter((status) => status === 'hadir').length,
      izin: statuses.filter((status) => status === 'izin').length,
      sakit: statuses.filter((status) => status === 'sakit').length,
      alpa: statuses.filter((status) => status === 'alpa').length,
      jumlah_belum_ditandai: wargaAktif.filter((warga) => !absensi[id]?.[warga.user_id]).length,
      belum_ditandai: wargaAktif.filter((warga) => !absensi[id]?.[warga.user_id]),
    }
  }

  const withSummary = (item: KegiatanMock) => {
    if (options.role === 'warga') {
      const status = absensi[item.id]?.['u-budi']
      return status ? { ...item, kehadiran_saya: status } : { ...item }
    }
    return { ...item }
  }

  const withDetail = (item: KegiatanMock) => {
    if (options.role === 'warga') {
      const status = absensi[item.id]?.['u-budi']
      return status ? { ...item, kehadiran_saya: status } : { ...item }
    }
    return {
      ...item,
      warga: wargaAktif.map((warga) => {
        const status = absensi[item.id]?.[warga.user_id] ?? null
        return {
          ...warga,
          status,
          dicatat_at: status ? '2026-12-31T12:00:00Z' : null,
        }
      }),
      rekap: computeRekap(item.id),
      absensi: [],
    }
  }

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/kegiatan' && method === 'GET') {
      const q = (url.searchParams.get('q') ?? '').toLowerCase()
      const publik = url.searchParams.get('tampil_di_publik')
      const pageNumber = Number(url.searchParams.get('page') ?? '1')
      const perPage = Number(url.searchParams.get('per_page') ?? '10')
      const filtered = items
        .filter((item) => {
          if (publik === 'true' && !item.tampil_di_publik) return false
          if (publik === 'false' && item.tampil_di_publik) return false
          if (
            q &&
            !item.nama.toLowerCase().includes(q) &&
            !item.deskripsi.toLowerCase().includes(q) &&
            !(item.lokasi ?? '').toLowerCase().includes(q)
          ) {
            return false
          }
          return true
        })
        .sort(
          (a, b) =>
            b.tanggal.localeCompare(a.tanggal) || b.waktu_mulai.localeCompare(a.waktu_mulai),
        )
      const start = (pageNumber - 1) * perPage
      return ok(route, {
        items: filtered.slice(start, start + perPage).map(withSummary),
        meta: { page: pageNumber, per_page: perPage, total: filtered.length },
      })
    }
    if (path === '/kegiatan' && method === 'POST') {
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
              details: [{ field: 'nama', message: 'Nama kegiatan sudah dipakai.' }],
            },
          }),
        })
      }
      const created = makeKegiatan({
        id: `k${sequence++}`,
        nama: String(body.nama),
        deskripsi: String(body.deskripsi ?? ''),
        tanggal: String(body.tanggal),
        waktu_mulai: String(body.waktu_mulai),
        waktu_selesai: body.waktu_selesai ? String(body.waktu_selesai) : null,
        lokasi: body.lokasi ? String(body.lokasi) : null,
        tampil_di_publik: Boolean(body.tampil_di_publik),
        cover_url: null,
        created_at: '2026-12-30T10:00:00Z',
        updated_at: '2026-12-30T10:00:00Z',
      })
      items = [...items, created]
      return ok(route, created, 201)
    }

    const coverMatch = /^\/kegiatan\/([^/]+)\/cover$/.exec(path)
    if (coverMatch) {
      const id = coverMatch[1]
      const item = items.find((entry) => entry.id === id)
      if (!item) return errorResponse(route, 404, 'NOT_FOUND', 'Kegiatan tidak ditemukan.')
      if (method === 'GET') {
        if (!item.cover_url) {
          return errorResponse(route, 404, 'NOT_FOUND', 'Cover kegiatan tidak ditemukan.')
        }
        return route.fulfill({ status: 200, contentType: 'image/png', body: PNG_BYTES })
      }
      if (method === 'POST') {
        coverUploads += 1
        const updated = { ...item, cover_url: `/api/v1/kegiatan/${id}/cover` }
        items = items.map((entry) => (entry.id === id ? updated : entry))
        return ok(route, updated)
      }
      if (method === 'DELETE') {
        if (!item.cover_url) {
          return errorResponse(route, 404, 'NOT_FOUND', 'Cover kegiatan tidak ditemukan.')
        }
        coverDeletes += 1
        const updated = { ...item, cover_url: null }
        items = items.map((entry) => (entry.id === id ? updated : entry))
        return ok(route, updated)
      }
    }

    const absensiMatch = /^\/kegiatan\/([^/]+)\/absensi\/([^/]+)$/.exec(path)
    if (absensiMatch && method === 'PUT') {
      const [, kegiatanId, userId] = absensiMatch
      const body = request.postDataJSON() as { status: StatusKehadiran }
      absensi[kegiatanId] = { ...(absensi[kegiatanId] ?? {}), [userId]: body.status }
      absensiCalls.push({ kegiatanId, userId, status: body.status })
      const warga = wargaAktif.find((entry) => entry.user_id === userId)
      return ok(route, {
        id: `abs-${kegiatanId}-${userId}`,
        kegiatan_id: kegiatanId,
        user_id: userId,
        user_nama: warga?.nama ?? '',
        user_email: warga?.email ?? '',
        status: body.status,
        dicatat_oleh: 'u-pengelola',
        pencatat_nama: 'Pengelola Asrama',
        dicatat_at: '2026-12-31T12:00:00Z',
        updated_at: '2026-12-31T12:00:00Z',
      })
    }

    const detailMatch = /^\/kegiatan\/([^/]+)$/.exec(path)
    if (detailMatch) {
      const id = detailMatch[1]
      const item = items.find((entry) => entry.id === id)
      if (!item) return errorResponse(route, 404, 'NOT_FOUND', 'Kegiatan tidak ditemukan.')
      if (method === 'GET') {
        return ok(route, withDetail(item))
      }
      if (method === 'PATCH') {
        const body = request.postDataJSON() as Record<string, unknown>
        const updated: KegiatanMock = {
          ...item,
          nama: body.nama === undefined ? item.nama : String(body.nama),
          deskripsi: body.deskripsi === undefined ? item.deskripsi : String(body.deskripsi),
          tanggal: body.tanggal === undefined ? item.tanggal : String(body.tanggal),
          waktu_mulai: body.waktu_mulai === undefined ? item.waktu_mulai : String(body.waktu_mulai),
          waktu_selesai:
            body.waktu_selesai === undefined
              ? item.waktu_selesai
              : body.waktu_selesai
                ? String(body.waktu_selesai)
                : null,
          lokasi:
            body.lokasi === undefined ? item.lokasi : body.lokasi ? String(body.lokasi) : null,
          tampil_di_publik:
            body.tampil_di_publik === undefined
              ? item.tampil_di_publik
              : Boolean(body.tampil_di_publik),
          updated_at: '2026-12-30T10:00:00Z',
        }
        items = items.map((entry) => (entry.id === id ? updated : entry))
        return ok(route, updated)
      }
      if (method === 'DELETE') {
        if (Object.keys(absensi[id] ?? {}).length > 0) {
          return errorResponse(route, 409, 'CONFLICT', 'Kegiatan masih memiliki data absensi.')
        }
        deletedIds.push(id)
        items = items.filter((entry) => entry.id !== id)
        return ok(route, { id, deleted: true })
      }
    }

    return route.fallback()
  })

  return {
    getItems: () => items,
    createBodies,
    absensiCalls,
    deletedIds,
    getCoverUploads: () => coverUploads,
    getCoverDeletes: () => coverDeletes,
  }
}

function rekapStat(page: Page, label: string) {
  const rekap = page.getByRole('region', { name: 'Rekap kehadiran' })
  return rekap.getByText(label, { exact: true }).locator('..').locator('dd')
}

test('pengelola membuat kegiatan dengan cover dan publikasi, menandai kehadiran, melihat rekap, serta menghapus', async ({
  page,
}) => {
  await setupShell(page, 'pengelola')
  const mock = await setupKegiatanApi(page, {
    role: 'pengelola',
    items: [makeKegiatan()],
  })

  await page.goto('/activity-attendance')
  await expect(page.getByRole('heading', { name: 'Kegiatan' })).toBeVisible()
  await expect(page.getByRole('row', { name: /Kerja Bakti/ })).toContainText('Internal')

  await page.getByRole('button', { name: 'Tambah kegiatan' }).click()
  let dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Tambah kegiatan' })).toBeVisible()
  await dialog.getByLabel('Nama kegiatan').fill('Yasinan')
  await dialog.getByLabel('Tanggal').fill('2026-12-31')
  await dialog.getByLabel('Waktu mulai').fill('19:00')
  await dialog.getByLabel('Waktu selesai').fill('20:30')
  await dialog.getByLabel('Lokasi').fill('Masjid asrama')
  await dialog.getByLabel('Deskripsi').fill('Yasinan rutin')
  await dialog.getByLabel('Cover (opsional)').setInputFiles({
    name: 'cover.png',
    mimeType: 'image/png',
    buffer: PNG_BYTES,
  })
  await expect(dialog.getByAltText('Pratinjau cover')).toBeVisible()
  await dialog.getByRole('switch', { name: 'Tampil di publik' }).click()
  await dialog.getByRole('button', { name: 'Tambah kegiatan' }).click()
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => mock.createBodies).toHaveLength(1)
  expect(mock.createBodies[0]).toMatchObject({
    nama: 'Yasinan',
    tanggal: '2026-12-31',
    waktu_mulai: '19:00',
    waktu_selesai: '20:30',
    lokasi: 'Masjid asrama',
    tampil_di_publik: true,
  })
  await expect.poll(() => mock.getCoverUploads()).toBe(1)
  await expect(page.getByRole('row', { name: /Yasinan/ })).toContainText('Tampil di publik')
  await expect(page.getByRole('row', { name: /Yasinan/ })).toContainText('31 Des 2026')

  await page.getByLabel('Filter publikasi').selectOption('true')
  await expect(page).toHaveURL(/publikasi=true/)
  await expect(page.getByRole('row', { name: /Yasinan/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Kerja Bakti/ })).toHaveCount(0)
  await page.getByLabel('Filter publikasi').selectOption('false')
  await expect(page.getByRole('row', { name: /Kerja Bakti/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Yasinan/ })).toHaveCount(0)
  await page.getByLabel('Filter publikasi').selectOption('')

  const yasinan = mock.getItems().find((item) => item.nama === 'Yasinan')
  expect(yasinan).toBeTruthy()
  await page.getByRole('link', { name: 'Lihat detail kegiatan Yasinan' }).click()
  await expect(page).toHaveURL(new RegExp(`/activity-attendance/${yasinan?.id}$`))
  await expect(page.getByRole('heading', { name: 'Yasinan' })).toBeVisible()
  await expect(page.getByText('Tampil di publik')).toBeVisible()
  await expect(page.getByAltText('Cover kegiatan Yasinan')).toBeVisible()
  await expect(rekapStat(page, 'Total warga')).toHaveText('2')
  await expect(rekapStat(page, 'Hadir')).toHaveText('0')
  await expect(rekapStat(page, 'Belum ditandai')).toHaveText('2')

  await page.getByRole('button', { name: 'Tandai Budi sebagai Hadir' }).click()
  await expect(page.getByRole('status')).toContainText('Kehadiran Budi diperbarui')
  await expect(rekapStat(page, 'Hadir')).toHaveText('1')
  await expect(rekapStat(page, 'Belum ditandai')).toHaveText('1')

  await page.getByRole('button', { name: 'Tandai Siti sebagai Izin' }).click()
  await expect(rekapStat(page, 'Izin')).toHaveText('1')
  await expect(rekapStat(page, 'Belum ditandai')).toHaveText('0')

  await page.getByRole('button', { name: 'Tandai Budi sebagai Sakit' }).click()
  await expect(rekapStat(page, 'Hadir')).toHaveText('0')
  await expect(rekapStat(page, 'Sakit')).toHaveText('1')
  await expect(rekapStat(page, 'Izin')).toHaveText('1')
  await expect
    .poll(() => mock.absensiCalls.map((call) => call.status))
    .toEqual(['hadir', 'izin', 'sakit'])

  await page.getByRole('link', { name: 'Kembali ke kegiatan' }).click()
  await expect(page).toHaveURL(/activity-attendance$/)
  await page.getByRole('button', { name: 'Ubah kegiatan Yasinan' }).click()
  dialog = page.getByRole('dialog')
  await expect(dialog.getByAltText('Cover kegiatan Yasinan')).toBeVisible()
  await dialog.getByRole('button', { name: 'Hapus cover' }).click()
  await expect.poll(() => mock.getCoverDeletes()).toBe(1)
  await expect(dialog.getByAltText('Cover kegiatan Yasinan')).toHaveCount(0)
  await dialog.getByRole('button', { name: 'Batal' }).click()

  await page.getByRole('button', { name: 'Hapus kegiatan Yasinan' }).click()
  const confirm = page.getByRole('dialog')
  await expect(confirm.getByRole('heading', { name: 'Hapus kegiatan?' })).toBeVisible()
  await confirm.getByRole('button', { name: 'Hapus kegiatan' }).click()
  await expect(confirm.getByText('Kegiatan masih memiliki data absensi.')).toBeVisible()
  await expect(confirm.getByRole('heading', { name: 'Hapus kegiatan?' })).toBeVisible()
  await confirm.getByRole('button', { name: 'Batal' }).click()

  await page.getByRole('button', { name: 'Hapus kegiatan Kerja Bakti' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Hapus kegiatan' }).click()
  await expect(page.getByRole('row', { name: /Kerja Bakti/ })).toHaveCount(0)
  await expect.poll(() => mock.deletedIds).toEqual(['k-lama'])
})

test('warga melihat kegiatan asrama dan status kehadiran sendiri tanpa aksi kelola', async ({
  page,
}) => {
  await setupShell(page, 'warga')
  await setupKegiatanApi(page, {
    role: 'warga',
    items: [
      makeKegiatan({
        id: 'k-yasinan',
        nama: 'Yasinan',
        tanggal: '2026-12-31',
        tampil_di_publik: true,
      }),
      makeKegiatan({
        id: 'k-rapat',
        nama: 'Rapat Internal',
        tanggal: '2026-12-28',
        tampil_di_publik: false,
      }),
    ],
    absensi: { 'k-yasinan': { 'u-budi': 'hadir' } },
  })

  await page.goto('/activity-attendance')
  await expect(page.getByRole('heading', { name: 'Kegiatan' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Tambah kegiatan' })).toHaveCount(0)
  const yasinanCard = page.getByRole('listitem').filter({ hasText: 'Yasinan' })
  await expect(yasinanCard).toContainText('Hadir')
  await expect(yasinanCard).toContainText('31 Des 2026')
  const rapatCard = page.getByRole('listitem').filter({ hasText: 'Rapat Internal' })
  await expect(rapatCard).toContainText('Belum ditandai')
  await expect(page.getByRole('button', { name: /Ubah kegiatan/ })).toHaveCount(0)

  await page.getByRole('link', { name: 'Lihat detail kegiatan Yasinan' }).click()
  await expect(page).toHaveURL(/activity-attendance\/k-yasinan$/)
  await expect(page.getByRole('heading', { name: 'Yasinan' })).toBeVisible()
  await expect(page.getByText('Status kehadiran Anda')).toBeVisible()
  await expect(page.getByText('Hadir', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: /Tandai / })).toHaveCount(0)
  await expect(page.getByRole('switch')).toHaveCount(0)
  await expect(page.getByText('Rekap kehadiran')).toHaveCount(0)
  await expect(page.getByText('Daftar hadir warga aktif')).toHaveCount(0)

  await page.getByRole('link', { name: 'Kembali ke kegiatan' }).click()
  await page.getByRole('link', { name: 'Lihat detail kegiatan Rapat Internal' }).click()
  await expect(page.getByRole('heading', { name: 'Rapat Internal' })).toBeVisible()
  await expect(page.getByText('Belum ditandai', { exact: true })).toBeVisible()
  await expect(page.getByText(/belum ditandai oleh pengelola asrama/)).toBeVisible()
})

test('validasi klien dan error 422 server tampil tanpa menutup dialog', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const mock = await setupKegiatanApi(page, {
    role: 'pengelola',
    items: [],
    rejectCreateNama: 'Kegiatan ditolak',
  })

  await page.goto('/activity-attendance')
  await page.getByRole('button', { name: 'Tambah kegiatan' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Nama kegiatan').fill('Kegiatan ditolak')
  await dialog.getByLabel('Tanggal').fill('2026-12-31')
  await dialog.getByLabel('Waktu mulai').fill('20:00')
  await dialog.getByLabel('Waktu selesai').fill('19:00')
  await dialog.getByRole('button', { name: 'Tambah kegiatan' }).click()
  await expect(dialog.getByText('Waktu selesai harus sama atau setelah waktu mulai.')).toBeVisible()
  expect(mock.createBodies).toHaveLength(0)

  await dialog.getByLabel('Waktu selesai').fill('21:00')
  await dialog.getByRole('button', { name: 'Tambah kegiatan' }).click()
  await expect.poll(() => mock.createBodies).toHaveLength(1)
  await expect(dialog.getByText('Nama kegiatan sudah dipakai.')).toBeVisible()
  await expect(dialog.getByLabel('Nama kegiatan')).toHaveAttribute('aria-invalid', 'true')
  await expect(dialog.getByRole('heading', { name: 'Tambah kegiatan' })).toBeVisible()
})
