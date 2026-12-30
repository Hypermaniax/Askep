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

const actorPengelola = '11111111-1111-4111-8111-111111111111'
const actorSiti = '22222222-2222-4222-8222-222222222222'
const actorPutri = '33333333-3333-4333-8333-333333333333'

const auditActions = {
  can_view: true,
  can_manage: false,
  can_import: false,
  can_export: false,
}

function ok(route: Route, data: unknown, status = 200) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ data }),
  })
}

function apiError(
  route: Route,
  status: number,
  code: string,
  message: string,
  details?: unknown[],
) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({
      error: {
        code,
        message,
        ...(details ? { details } : {}),
      },
    }),
  })
}

type AuditMockLog = {
  id: string
  asrama_id: string | null
  asrama_nama: string
  user_id: string | null
  user_nama: string
  aksi: string
  entitas: string
  entitas_id: string | null
  detail: Record<string, unknown> | null
  created_at: string
}

function makeAuditLogs(): AuditMockLog[] {
  const base: AuditMockLog[] = [
    {
      id: 'log-1',
      asrama_id: asramaPutra.id,
      asrama_nama: asramaPutra.nama,
      user_id: actorPengelola,
      user_nama: 'Pengelola Asrama',
      aksi: 'warga.import',
      entitas: 'warga',
      entitas_id: 'entitas-1',
      detail: {
        jumlah: 2,
        format: 'xlsx',
        catatan: '<b>teks</b><script>alert(1)</script>',
      },
      created_at: '2026-12-30T02:00:00Z',
    },
    {
      id: 'log-2',
      asrama_id: asramaPutra.id,
      asrama_nama: asramaPutra.nama,
      user_id: actorSiti,
      user_nama: 'Siti',
      aksi: 'kamar.pindah',
      entitas: 'kamar',
      entitas_id: 'entitas-2',
      detail: { kamar_lama: 'A1', kamar_baru: 'A2', alasan: 'Pindah dekat kelas' },
      created_at: '2026-12-29T02:00:00Z',
    },
    {
      id: 'log-3',
      asrama_id: asramaPutri.id,
      asrama_nama: asramaPutri.nama,
      user_id: actorPutri,
      user_nama: 'Pengelola Putri',
      aksi: 'pembayaran.verify',
      entitas: 'pembayaran',
      entitas_id: 'entitas-3',
      detail: { status: 'verified', nominal: 250000 },
      created_at: '2026-12-28T02:00:00Z',
    },
    {
      id: 'log-4',
      asrama_id: null,
      asrama_nama: '',
      user_id: null,
      user_nama: '',
      aksi: 'auth.login_failed',
      entitas: 'auth',
      entitas_id: null,
      detail: { alasan: 'kredensial salah' },
      created_at: '2026-12-27T02:00:00Z',
    },
  ]
  const fillers: AuditMockLog[] = Array.from({ length: 20 }, (_, index) => ({
    id: `filler-${String(index + 1).padStart(2, '0')}`,
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    user_id: actorPengelola,
    user_nama: 'Pengelola Asrama',
    aksi: 'inventaris.update',
    entitas: 'inventaris',
    entitas_id: `inventaris-${index + 1}`,
    detail: { jumlah: index + 1 },
    created_at: '2026-11-30T02:00:00Z',
  }))
  return [...base, ...fillers]
}

const auditLogs = makeAuditLogs()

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

function menus(includeAudit: boolean) {
  return [
    {
      id: 'm-dashboard',
      kode: 'dashboard',
      label: 'Dashboard',
      path: '/dashboard',
      ikon: null,
      urutan: 1,
      aksi: { ...auditActions, can_view: true },
    },
    ...(includeAudit
      ? [
          {
            id: 'g-laporan',
            kode: 'grup.laporan_audit',
            label: 'Laporan & Audit',
            path: null,
            ikon: null,
            urutan: 2,
            children: [
              {
                id: 'm-audit',
                kode: 'audit',
                label: 'Audit',
                path: '/audit',
                ikon: 'scroll-text',
                urutan: 1,
                aksi: auditActions,
              },
            ],
          },
        ]
      : []),
    {
      id: 'm-profil',
      kode: 'profil',
      label: 'Profil',
      path: '/profile',
      ikon: null,
      urutan: 3,
      aksi: { ...auditActions, can_manage: true },
    },
  ]
}

type ShellMode = 'pengelola' | 'superadmin' | 'nomenu'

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
          role_nama: superAdmin ? 'Super Admin' : 'Pengelola',
          role_slug: superAdmin ? 'super_admin' : 'pengelola',
        })),
      })
    }
    if (path === '/me/menus') {
      return ok(route, {
        asrama_id: activeId,
        all_asrama: superAdmin && !activeId,
        menus: menus(mode !== 'nomenu'),
      })
    }
    if (path === '/asramas') return ok(route, asramas)
    return ok(route, null)
  })
}

type AuditRequest = {
  url: string
  header: string | undefined
}

type MockAuditOptions = {
  forbidden?: boolean
  validationTrigger?: string
}

async function mockAuditApi(page: Page, options: MockAuditOptions = {}) {
  const auditRequests: AuditRequest[] = []

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    if (path !== '/audit-logs' || request.method() !== 'GET') return route.fallback()

    const header = request.headers()['x-asrama-id'] ?? undefined
    auditRequests.push({ url: `${url.pathname}${url.search}`, header })

    if (options.forbidden) {
      return apiError(
        route,
        403,
        'FORBIDDEN',
        'Anda tidak memiliki izin untuk membaca audit asrama ini.',
      )
    }

    const entitasParam = url.searchParams.get('entitas') ?? ''
    if (options.validationTrigger && entitasParam === options.validationTrigger) {
      return apiError(route, 422, 'VALIDATION_ERROR', 'Filter audit tidak valid.', [
        { field: 'entitas', message: 'Entitas sedang dikunci.' },
      ])
    }

    const requestedAsrama = url.searchParams.get('asrama_id') ?? ''
    const asramaFilter = requestedAsrama || header || ''
    const from = url.searchParams.get('from') ?? ''
    const to = url.searchParams.get('to') ?? ''
    const userId = url.searchParams.get('user_id') ?? ''
    const aksi = url.searchParams.get('aksi') ?? ''
    const entitas = url.searchParams.get('entitas') ?? ''

    const filtered = auditLogs
      .filter((log) => {
        if (asramaFilter && log.asrama_id !== asramaFilter) return false
        const date = log.created_at.slice(0, 10)
        if (from && date < from) return false
        if (to && date > to) return false
        if (userId && log.user_id !== userId) return false
        if (aksi && log.aksi !== aksi) return false
        if (entitas && log.entitas !== entitas) return false
        return true
      })
      .sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id.localeCompare(a.id))

    const pageNumber = Number(url.searchParams.get('page') ?? '1')
    const pageSize = Number(url.searchParams.get('page_size') ?? '20')
    const start = (pageNumber - 1) * pageSize
    const items = filtered.slice(start, start + pageSize)

    return ok(route, {
      items,
      meta: { page: pageNumber, page_size: pageSize, total: filtered.length },
    })
  })

  return { auditRequests }
}

test('pengelola memfilter, paginasi, dan melihat detail audit yang aman', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const { auditRequests } = await mockAuditApi(page)

  await page.goto('/audit')
  await expect(page.getByRole('heading', { name: 'Audit', exact: true })).toBeVisible()
  await expect(page.getByText('Asrama aktif: Asrama Putra')).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toBeVisible()
  await expect(page.getByRole('button', { name: /Tambah|Edit|Hapus/i })).toHaveCount(0)
  expect(auditRequests.at(-1)).toEqual({
    url: '/api/v1/audit-logs?page=1&page_size=20',
    header: asramaPutra.id,
  })
  await expect(page.getByRole('button', { name: 'Berikutnya' })).toBeEnabled()

  await page.getByLabel('Dari tanggal').fill('2026-12-29')
  await expect
    .poll(() => auditRequests.at(-1)?.url)
    .toBe('/api/v1/audit-logs?from=2026-12-29&page=1&page_size=20')
  await expect(page.getByRole('row').filter({ hasText: 'pembayaran.verify' })).toHaveCount(0)
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toBeVisible()

  await page.getByLabel('Sampai tanggal').fill('2026-12-29')
  await expect
    .poll(() => auditRequests.at(-1)?.url)
    .toBe('/api/v1/audit-logs?from=2026-12-29&to=2026-12-29&page=1&page_size=20')
  await expect(page.getByRole('row').filter({ hasText: 'kamar.pindah' })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toHaveCount(0)

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).toHaveURL(/\/audit$/)
  await expect(page.getByRole('button', { name: 'Reset filter' })).toHaveCount(0)
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toBeVisible()

  await page.getByLabel('Aktor (UUID pengguna)').fill(actorSiti)
  await expect
    .poll(() => auditRequests.at(-1)?.url)
    .toBe(`/api/v1/audit-logs?user_id=${actorSiti}&page=1&page_size=20`)
  await expect(page.getByRole('row').filter({ hasText: 'kamar.pindah' })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toHaveCount(0)

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).toHaveURL(/\/audit$/)
  await expect(page.getByRole('button', { name: 'Reset filter' })).toHaveCount(0)
  await page.getByLabel('Aksi').fill('warga.import')
  await expect
    .poll(() => auditRequests.at(-1)?.url)
    .toBe('/api/v1/audit-logs?aksi=warga.import&page=1&page_size=20')
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'kamar.pindah' })).toHaveCount(0)

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).toHaveURL(/\/audit$/)
  await expect(page.getByRole('button', { name: 'Reset filter' })).toHaveCount(0)
  await page.getByLabel('Entitas').fill('kamar')
  await expect
    .poll(() => auditRequests.at(-1)?.url)
    .toBe('/api/v1/audit-logs?entitas=kamar&page=1&page_size=20')
  await expect(page.getByRole('row').filter({ hasText: 'kamar.pindah' })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toHaveCount(0)

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).toHaveURL(/\/audit$/)
  await expect(page.getByRole('button', { name: 'Reset filter' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Berikutnya' }).click()
  await expect(page).toHaveURL(/\/audit\?page=2$/)
  await expect.poll(() => auditRequests.at(-1)?.url).toBe('/api/v1/audit-logs?page=2&page_size=20')
  await expect(page.getByText('2 / 2')).toBeVisible()

  await page.getByLabel('Dari tanggal').fill('2026-12-30')
  await expect(page).toHaveURL(/\/audit\?from=2026-12-30$/)
  await expect
    .poll(() => auditRequests.at(-1)?.url)
    .toBe('/api/v1/audit-logs?from=2026-12-30&page=1&page_size=20')
  const importRow = page.getByRole('row').filter({ hasText: 'warga.import' })
  await expect(importRow).toBeVisible()

  await importRow.getByRole('button', { name: /Lihat detail audit/ }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading', { name: 'Detail audit' })).toBeVisible()
  await expect(dialog.getByText('Pengelola Asrama')).toBeVisible()
  await expect(dialog.getByText('Asrama Putra')).toBeVisible()
  await expect(dialog.getByText('warga.import')).toBeVisible()
  await expect(dialog.getByText('warga', { exact: true })).toBeVisible()
  await expect(dialog.locator('pre')).toContainText('<b>teks</b><script>alert(1)</script>')
  expect(await dialog.locator('script').count()).toBe(0)
  expect(await dialog.locator('b').count()).toBe(0)
  await dialog.getByRole('button', { name: 'Tutup', exact: true }).click()
  await expect(dialog).toHaveCount(0)
})

test('validasi klien dan error 422 server tampil di field tanpa memuat audit', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const { auditRequests } = await mockAuditApi(page, { validationTrigger: 'pemicu422' })

  await page.goto('/audit')
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toBeVisible()

  await page.getByLabel('Dari tanggal').fill('2026-12-30')
  await expect
    .poll(() => auditRequests.at(-1)?.url)
    .toBe('/api/v1/audit-logs?from=2026-12-30&page=1&page_size=20')
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toBeVisible()

  const validCount = auditRequests.length
  await page.getByLabel('Sampai tanggal').fill('2026-12-29')
  await expect(page.getByText('Filter audit tidak valid')).toBeVisible()
  await expect(page.getByText('Tanggal akhir tidak boleh sebelum tanggal awal.')).toBeVisible()
  await expect(page.getByLabel('Sampai tanggal')).toHaveAttribute('aria-invalid', 'true')
  expect(auditRequests.length).toBe(validCount)

  await page.getByLabel('Sampai tanggal').fill('2026-12-31')
  await expect
    .poll(() => auditRequests.at(-1)?.url)
    .toBe('/api/v1/audit-logs?from=2026-12-30&to=2026-12-31&page=1&page_size=20')
  await expect(page.getByText('Filter audit tidak valid')).toHaveCount(0)

  await page.getByLabel('Entitas').fill('pemicu422')
  await expect(page.getByText('Filter audit tidak valid')).toBeVisible()
  await expect(page.getByText('Entitas sedang dikunci.').first()).toBeVisible()
  await expect(page.getByLabel('Entitas')).toHaveAttribute('aria-invalid', 'true')
  await expect(page.getByRole('table')).toHaveCount(0)

  await page.getByLabel('Entitas').fill('')
  await expect(page.getByText('Filter audit tidak valid')).toHaveCount(0)
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toBeVisible()

  const countBeforeInvalidActor = auditRequests.length
  await page.getByLabel('Aktor (UUID pengguna)').fill('bukan-uuid')
  await expect(page.getByText('Filter audit tidak valid')).toBeVisible()
  await expect(page.getByText('User ID harus berupa UUID yang valid.')).toBeVisible()
  await expect(page.getByLabel('Aktor (UUID pengguna)')).toHaveAttribute('aria-invalid', 'true')
  expect(auditRequests.length).toBe(countBeforeInvalidActor)
})

test('Super Admin melihat semua asrama, memfilter asrama, dan memilih asrama aktif', async ({
  page,
}) => {
  await setupShell(page, 'superadmin')
  const { auditRequests } = await mockAuditApi(page)

  await page.goto('/audit')
  await expect(page.getByRole('heading', { name: 'Audit', exact: true })).toBeVisible()
  await expect(page.getByText('Mode Semua Asrama', { exact: true })).toBeVisible()
  await expect(
    page.locator('[data-slot="badge"]').filter({ hasText: 'Semua Asrama' }),
  ).toBeVisible()
  await expect(page.getByText('Global', { exact: true })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'pembayaran.verify' })).toBeVisible()
  await expect(page.getByLabel('Filter asrama')).toHaveValue('')
  expect(auditRequests.at(-1)).toEqual({
    url: '/api/v1/audit-logs?page=1&page_size=20',
    header: undefined,
  })

  await page.getByLabel('Filter asrama').selectOption(asramaPutri.id)
  await expect(page).toHaveURL(new RegExp(`/audit\\?asrama_id=${asramaPutri.id}$`))
  await expect
    .poll(() => auditRequests.at(-1)?.url)
    .toBe(`/api/v1/audit-logs?asrama_id=${asramaPutri.id}&page=1&page_size=20`)
  await expect(page.getByRole('row').filter({ hasText: 'pembayaran.verify' })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toHaveCount(0)
  await expect(page.locator('[data-slot="badge"]').filter({ hasText: 'Global' })).toHaveCount(0)

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).toHaveURL(/\/audit$/)
  await expect(page.getByRole('button', { name: 'Reset filter' })).toHaveCount(0)
  await expect(page.getByText('Global', { exact: true })).toBeVisible()

  await page.getByLabel('Asrama aktif').selectOption(asramaPutra.id)
  await expect(page.getByText('Asrama aktif: Asrama Putra')).toBeVisible()
  await expect(page.getByText('Mode Semua Asrama', { exact: true })).toHaveCount(0)
  await expect(page.getByRole('row').filter({ hasText: 'warga.import' })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'pembayaran.verify' })).toHaveCount(0)
  await expect
    .poll(() => auditRequests.at(-1))
    .toEqual({
      url: '/api/v1/audit-logs?page=1&page_size=20',
      header: asramaPutra.id,
    })
})

test('role tanpa izin audit melihat state tanpa izin tanpa memanggil API', async ({ page }) => {
  await setupShell(page, 'nomenu')
  const { auditRequests } = await mockAuditApi(page)

  await page.goto('/audit')
  await expect(page.getByText('Tanpa izin')).toBeVisible()
  await expect(
    page.getByText('Anda tidak memiliki akses ke halaman ini di asrama aktif.'),
  ).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Audit', exact: true })).toHaveCount(0)
  expect(auditRequests).toHaveLength(0)
})

test('respons 403 API audit menampilkan state tanpa izin', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const { auditRequests } = await mockAuditApi(page, { forbidden: true })

  await page.goto('/audit')
  await expect(page.getByRole('heading', { name: 'Audit', exact: true })).toBeVisible()
  await expect(page.getByText('Tanpa izin')).toBeVisible()
  await expect(
    page.getByText('Anda tidak memiliki izin untuk mengakses data ini di asrama aktif.'),
  ).toBeVisible()
  await expect(page.getByRole('table')).toHaveCount(0)
  expect(auditRequests.length).toBeGreaterThan(0)
})
