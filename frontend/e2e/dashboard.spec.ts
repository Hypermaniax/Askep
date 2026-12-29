import { expect, test, type Page, type Request, type Route } from '@playwright/test'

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

const asramaPutri = {
  ...asramaPutra,
  id: 'a2',
  nama: 'Asrama Putri',
  jenis: 'putri',
}

const allActions = { can_view: true, can_manage: true, can_import: false, can_export: false }
const viewOnly = { can_view: true, can_manage: false, can_import: false, can_export: false }

type DashboardResponseMock = {
  mode: 'asrama' | 'semua_asrama' | 'calon_warga'
  asrama?: { id: string; nama: string; jenis: string }
  ringkasan?: Record<string, number | string | undefined>
  per_asrama?: Array<{
    asrama: { id: string; nama: string; jenis: string }
    ringkasan: Record<string, number | string | undefined>
  }>
  pendaftaran?: {
    id: string
    asrama_id: string
    asrama_nama: string
    status: 'pending' | 'approved' | 'rejected'
    catatan: string
    alasan_penolakan: string | null
    reviewed_at: string | null
    created_at: string
    updated_at: string
  }
}

function ok(route: Route, data: unknown, status = 200) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ data }),
  })
}

function makeUser(overrides: Record<string, unknown> = {}) {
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
    ...overrides,
  }
}

function dashboardMenus(actions: typeof allActions) {
  return [
    {
      id: 'm-dashboard',
      kode: 'dashboard',
      label: 'Dashboard',
      path: '/dashboard',
      ikon: null,
      urutan: 1,
      aksi: actions,
    },
    {
      id: 'm-profil',
      kode: 'profil',
      label: 'Profil',
      path: '/profile',
      ikon: null,
      urutan: 2,
      aksi: { ...actions, can_manage: false },
    },
  ]
}

async function setupMemberShell(page: Page, superAdmin: boolean) {
  const asramas = superAdmin ? [asramaPutra, asramaPutri] : [asramaPutra]
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const activeId = request.headers()['x-asrama-id'] ?? null

    if (path === '/me') return ok(route, makeUser({ is_super_admin: superAdmin }))
    if (path === '/me/asramas') {
      return ok(route, {
        is_super_admin: superAdmin,
        asramas: asramas.map((asrama) => ({
          id: asrama.id,
          nama: asrama.nama,
          jenis: asrama.jenis,
          role_id: 'r1',
          role_nama: superAdmin ? 'Super Admin' : 'Pengelola',
          role_slug: superAdmin ? 'super_admin' : 'pengelola',
        })),
      })
    }
    if (path === '/me/menus') {
      return ok(route, {
        asrama_id: activeId,
        all_asrama: !activeId,
        menus: dashboardMenus(allActions),
      })
    }
    if (path === '/asramas') return ok(route, asramas)
    return ok(route, null)
  })
}

async function setupCalonShell(page: Page) {
  await page.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url())
    const path = url.pathname.replace('/api/v1', '')

    if (path === '/me') {
      return ok(
        route,
        makeUser({
          id: 'u-calon',
          nama: 'Calon Warga',
          email: 'calon@contoh.com',
          is_super_admin: false,
        }),
      )
    }
    if (path === '/me/asramas') return ok(route, { is_super_admin: false, asramas: [] })
    if (path === '/me/menus') {
      return ok(route, {
        asrama_id: null,
        all_asrama: false,
        menus: [
          ...dashboardMenus({ ...viewOnly, can_manage: false }),
          {
            id: 'm-pendaftaran',
            kode: 'pendaftaran',
            label: 'Pendaftaran',
            path: '/registrations',
            ikon: null,
            urutan: 3,
            aksi: { ...allActions, can_manage: false },
          },
        ],
      })
    }
    return ok(route, null)
  })
}

async function mockDashboard(page: Page, resolver: (request: Request) => DashboardResponseMock) {
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname.replace('/api/v1', '')
    if (path === '/dashboard') {
      return ok(route, resolver(request))
    }
    return route.fallback()
  })
}

test('pengelola melihat kartu ringkasan sesuai izin server', async ({ page }) => {
  await setupMemberShell(page, false)
  await mockDashboard(page, () => ({
    mode: 'asrama',
    asrama: asramaPutra,
    ringkasan: {
      pendaftaran_pending: 2,
      penghuni_aktif: 12,
      kamar_aktif: 6,
      kamar_terpakai: 4,
      kapasitas_kamar: 16,
      penghuni_berkamar: 10,
      tagihan_belum_lunas: 3,
      cakupan_tagihan: 'pribadi',
    },
  }))

  await page.goto('/dashboard')
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()
  await expect(page.getByText('Asrama aktif: Asrama Putra')).toBeVisible()
  const region = page.getByRole('region', { name: 'Ringkasan Asrama Putra' })
  await expect(region).toContainText('Pendaftaran menunggu')
  await expect(region).toContainText('2')
  await expect(region).toContainText('Penghuni aktif')
  await expect(region).toContainText('12')
  await expect(region).toContainText('Kamar terpakai')
  await expect(region).toContainText('4/16')
  await expect(region).toContainText('6 kamar aktif · 10 penghuni berkamar.')
  await expect(region).toContainText('Tagihan belum lunas')
  await expect(region).toContainText('Tagihan pribadi Anda.')
  await expect(page.getByText('Pembayaran menunggu verifikasi')).toHaveCount(0)
  await expect(page.getByText('Inventaris rusak')).toHaveCount(0)
  await expect(page.getByText('Kegiatan terdekat')).toHaveCount(0)
})

test('Super Admin melihat agregat semua asrama lalu memilih asrama aktif', async ({ page }) => {
  await setupMemberShell(page, true)
  await mockDashboard(page, (request) => {
    const activeId = request.headers()['x-asrama-id']
    if (activeId === asramaPutra.id) {
      return {
        mode: 'asrama',
        asrama: asramaPutra,
        ringkasan: { penghuni_aktif: 12 },
      }
    }
    if (activeId === asramaPutri.id) {
      return {
        mode: 'asrama',
        asrama: asramaPutri,
        ringkasan: { penghuni_aktif: 7 },
      }
    }
    return {
      mode: 'semua_asrama',
      ringkasan: { penghuni_aktif: 19, kamar_terpakai: 8, kapasitas_kamar: 20 },
      per_asrama: [
        {
          asrama: asramaPutra,
          ringkasan: { penghuni_aktif: 12, inventaris_rusak: 1 },
        },
        {
          asrama: asramaPutri,
          ringkasan: { penghuni_aktif: 7 },
        },
      ],
    }
  })

  await page.goto('/dashboard')
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()
  await expect(page.getByRole('main').getByText('Semua Asrama', { exact: true })).toBeVisible()
  const total = page.getByRole('region', { name: 'Total semua asrama' })
  await expect(total).toContainText('19')
  await expect(total).toContainText('8/20')

  const putra = page.getByRole('article', { name: 'Ringkasan Asrama Putra' })
  await expect(putra).toContainText('12')
  await expect(putra).toContainText('Inventaris rusak')
  const putri = page.getByRole('article', { name: 'Ringkasan Asrama Putri' })
  await expect(putri).toContainText('7')
  await expect(putri.getByText('Inventaris rusak')).toHaveCount(0)

  await page.getByLabel('Asrama aktif').selectOption(asramaPutra.id)
  await expect(page.getByText('Asrama aktif: Asrama Putra')).toBeVisible()
  await expect(page.getByRole('region', { name: 'Ringkasan Asrama Putra' })).toContainText('12')
  await expect(page.getByText('Total semua asrama')).toHaveCount(0)
  await expect(page.getByRole('article', { name: 'Ringkasan Asrama Putri' })).toHaveCount(0)
})

const calonScenarios: Array<{
  name: string
  pendaftaran?: DashboardResponseMock['pendaftaran']
  check: (page: Page) => Promise<void>
}> = [
  {
    name: 'pending dengan catatan',
    pendaftaran: {
      id: 'reg1',
      asrama_id: asramaPutra.id,
      asrama_nama: asramaPutra.nama,
      status: 'pending',
      catatan: 'Mohon diproses segera.',
      alasan_penolakan: null,
      reviewed_at: null,
      created_at: '2026-12-29T02:00:00Z',
      updated_at: '2026-12-29T02:00:00Z',
    },
    check: async (page) => {
      await expect(page.getByText('Menunggu', { exact: true })).toBeVisible()
      await expect(page.getByText('Menunggu persetujuan')).toBeVisible()
      await expect(page.getByText('Catatan pendaftaran: Mohon diproses segera.')).toBeVisible()
      await expect(page.getByRole('link', { name: 'Lihat pendaftaran' })).toHaveAttribute(
        'href',
        '/registrations',
      )
    },
  },
  {
    name: 'approved',
    pendaftaran: {
      id: 'reg2',
      asrama_id: asramaPutra.id,
      asrama_nama: asramaPutra.nama,
      status: 'approved',
      catatan: '',
      alasan_penolakan: null,
      reviewed_at: '2026-12-30T02:00:00Z',
      created_at: '2026-12-29T02:00:00Z',
      updated_at: '2026-12-30T02:00:00Z',
    },
    check: async (page) => {
      await expect(page.getByText('Disetujui', { exact: true })).toBeVisible()
      await expect(page.getByText('Pendaftaran disetujui')).toBeVisible()
      await expect(page.getByText(/ditinjau 30 Des 2026/)).toBeVisible()
      await expect(page.getByRole('link', { name: 'Buka pendaftaran' })).toBeVisible()
    },
  },
  {
    name: 'rejected dengan alasan',
    pendaftaran: {
      id: 'reg3',
      asrama_id: asramaPutra.id,
      asrama_nama: asramaPutra.nama,
      status: 'rejected',
      catatan: '',
      alasan_penolakan: 'Dokumen KTP tidak terbaca.',
      reviewed_at: '2026-12-30T02:00:00Z',
      created_at: '2026-12-29T02:00:00Z',
      updated_at: '2026-12-30T02:00:00Z',
    },
    check: async (page) => {
      await expect(page.getByText('Ditolak', { exact: true })).toBeVisible()
      await expect(page.getByText('Pendaftaran ditolak')).toBeVisible()
      await expect(page.getByText('Dokumen KTP tidak terbaca.')).toBeVisible()
    },
  },
  {
    name: 'belum mendaftar',
    pendaftaran: undefined,
    check: async (page) => {
      await expect(page.getByText('Belum ada pendaftaran')).toBeVisible()
      await expect(page.getByRole('link', { name: 'Mulai pendaftaran' })).toHaveAttribute(
        'href',
        '/registrations',
      )
    },
  },
]

for (const scenario of calonScenarios) {
  test(`calon warga melihat status pendaftaran: ${scenario.name}`, async ({ page }) => {
    await setupCalonShell(page)
    await mockDashboard(page, () => ({
      mode: 'calon_warga',
      pendaftaran: scenario.pendaftaran,
    }))

    await page.goto('/dashboard')
    await expect(page.getByRole('heading', { name: 'Status pendaftaran' })).toBeVisible()
    await scenario.check(page)
  })
}
