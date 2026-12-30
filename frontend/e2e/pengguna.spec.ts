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

type ShellMode = 'superadmin' | 'pengelola' | 'pengelola-misgrant'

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

type PenggunaMock = {
  id: string
  nama: string
  email: string
  no_hp: string
  jenis_kelamin: 'L' | 'P' | ''
  asal_daerah: string
  status_pelajar: 'pelajar' | 'mahasiswa' | 'lainnya'
  is_active: boolean
  is_super_admin: boolean
  keanggotaan: Array<{
    asrama_id: string | null
    asrama_nama: string
    role_id: string
    role_nama: string
    role_slug: string
  }>
  created_at: string
  updated_at: string
}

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

function makeInitialUsers(): PenggunaMock[] {
  const base: PenggunaMock[] = [
    {
      id: 'u-super',
      nama: 'Super Admin',
      email: 'super@contoh.com',
      no_hp: '081200000001',
      jenis_kelamin: 'L',
      asal_daerah: 'Tanjungpinang',
      status_pelajar: 'mahasiswa',
      is_active: true,
      is_super_admin: true,
      keanggotaan: [
        {
          asrama_id: null,
          asrama_nama: '',
          role_id: 'r-super',
          role_nama: 'Super Admin',
          role_slug: 'super_admin',
        },
      ],
      created_at: '2026-12-30T02:00:00Z',
      updated_at: '2026-12-30T02:00:00Z',
    },
    {
      id: 'u-budi',
      nama: 'Budi',
      email: 'budi@contoh.com',
      no_hp: '081234567890',
      jenis_kelamin: 'L',
      asal_daerah: 'Batam',
      status_pelajar: 'mahasiswa',
      is_active: false,
      is_super_admin: false,
      keanggotaan: [
        {
          asrama_id: asramaPutra.id,
          asrama_nama: asramaPutra.nama,
          role_id: 'r-pengelola',
          role_nama: 'Pengelola',
          role_slug: 'pengelola',
        },
      ],
      created_at: '2026-12-29T02:00:00Z',
      updated_at: '2026-12-29T02:00:00Z',
    },
    {
      id: 'u-siti',
      nama: 'Siti',
      email: 'siti.lama@contoh.com',
      no_hp: '',
      jenis_kelamin: 'P',
      asal_daerah: '',
      status_pelajar: 'lainnya',
      is_active: true,
      is_super_admin: false,
      keanggotaan: [
        {
          asrama_id: asramaPutri.id,
          asrama_nama: asramaPutri.nama,
          role_id: 'r-warga',
          role_nama: 'Warga',
          role_slug: 'warga',
        },
      ],
      created_at: '2026-12-28T02:00:00Z',
      updated_at: '2026-12-28T02:00:00Z',
    },
  ]
  const fillers: PenggunaMock[] = Array.from({ length: 20 }, (_, index) => ({
    id: `filler-${String(index + 1).padStart(2, '0')}`,
    nama: `Pengguna ${index + 1}`,
    email: `pengguna${index + 1}@contoh.com`,
    no_hp: '',
    jenis_kelamin: '',
    asal_daerah: '',
    status_pelajar: 'lainnya',
    is_active: true,
    is_super_admin: false,
    keanggotaan: [],
    created_at: '2026-11-30T02:00:00Z',
    updated_at: '2026-11-30T02:00:00Z',
  }))
  return [...base, ...fillers]
}

function menus(mode: ShellMode) {
  const includeUsers = mode !== 'pengelola'
  const full = { can_view: true, can_manage: true, can_import: true, can_export: true }
  return [
    {
      id: 'm-dashboard',
      kode: 'dashboard',
      label: 'Dashboard',
      path: '/dashboard',
      ikon: null,
      urutan: 1,
      aksi: { ...full, can_manage: false },
    },
    ...(includeUsers
      ? [
          {
            id: 'g-pengaturan',
            kode: 'grup.pengaturan',
            label: 'Pengaturan',
            path: null,
            ikon: null,
            urutan: 2,
            children: [
              {
                id: 'm-pengguna',
                kode: 'pengaturan.pengguna',
                label: 'Manajemen Pengguna',
                path: '/settings/users',
                ikon: 'users',
                urutan: 1,
                aksi: full,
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
      aksi: { ...full, can_manage: false },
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
          role_nama: superAdmin ? 'Super Admin' : 'Pengelola',
          role_slug: superAdmin ? 'super_admin' : 'pengelola',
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

type PenggunaRequest = {
  method: string
  url: string
  body?: Record<string, unknown>
}

type MockPenggunaOptions = {
  forbidden?: boolean
}

async function mockPenggunaApi(page: Page, options: MockPenggunaOptions = {}) {
  const requests: PenggunaRequest[] = []
  const users = makeInitialUsers()
  let createdCount = 0

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (!path.startsWith('/pengguna')) return route.fallback()

    let body: Record<string, unknown> | undefined
    const postData = request.postData()
    if (postData) {
      try {
        body = JSON.parse(postData) as Record<string, unknown>
      } catch {
        body = undefined
      }
    }
    requests.push({ method, url: url.pathname + url.search, body })

    if (options.forbidden) {
      return apiError(route, 403, 'FORBIDDEN', 'Anda tidak memiliki izin untuk mengelola pengguna.')
    }

    if (path === '/pengguna' && method === 'GET') {
      const q = (url.searchParams.get('q') ?? '').toLowerCase()
      const status = url.searchParams.get('status') ?? ''
      const asramaId = url.searchParams.get('asrama_id') ?? ''
      const pageNumber = Number(url.searchParams.get('page') ?? '1')
      const perPage = Number(url.searchParams.get('per_page') ?? '20')
      const filtered = users
        .filter((user) => {
          if (q && !`${user.nama} ${user.email}`.toLowerCase().includes(q)) return false
          if (status === 'active' && !user.is_active) return false
          if (status === 'inactive' && user.is_active) return false
          if (asramaId && !user.keanggotaan.some((item) => item.asrama_id === asramaId)) {
            return false
          }
          return true
        })
        .sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id.localeCompare(a.id))
      const start = (pageNumber - 1) * perPage
      return ok(route, {
        items: filtered.slice(start, start + perPage),
        meta: { page: pageNumber, per_page: perPage, total: filtered.length },
      })
    }

    if (path === '/pengguna' && method === 'POST') {
      const email = String(body?.email ?? '').toLowerCase()
      if (email === 'server422@contoh.com') {
        return route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Data yang dikirim tidak valid.',
              details: [{ field: 'nama', message: 'Nama ditolak server.' }],
            },
          }),
        })
      }
      if (users.some((user) => user.email.toLowerCase() === email)) {
        return apiError(route, 409, 'CONFLICT', 'Email sudah terdaftar.')
      }
      createdCount += 1
      const created: PenggunaMock = {
        id: `u-created-${createdCount}`,
        nama: String(body?.nama ?? ''),
        email,
        no_hp: String(body?.no_hp ?? ''),
        jenis_kelamin: (body?.jenis_kelamin as PenggunaMock['jenis_kelamin']) ?? '',
        asal_daerah: String(body?.asal_daerah ?? ''),
        status_pelajar: (body?.status_pelajar as PenggunaMock['status_pelajar']) ?? 'lainnya',
        is_active: true,
        is_super_admin: false,
        keanggotaan: [],
        created_at: '2026-12-31T02:00:00Z',
        updated_at: '2026-12-31T02:00:00Z',
      }
      users.unshift(created)
      return ok(route, { ...created, password_sementara: 'TempPass12345678' }, 201)
    }

    const actionMatch =
      /^\/pengguna\/([^/]+)\/(reset-password|nonaktif|aktif|revoke-sessions)$/.exec(path)
    if (actionMatch && method === 'POST') {
      const id = actionMatch[1]
      const action = actionMatch[2]
      const target = users.find((user) => user.id === id)
      if (!target) return apiError(route, 404, 'NOT_FOUND', 'Pengguna tidak ditemukan.')
      if (action === 'reset-password') {
        return ok(route, {
          id,
          password_sementara: 'ResetPass87654321',
          revoked_sessions: 2,
        })
      }
      if (action === 'nonaktif') {
        if (target.is_super_admin && target.is_active) {
          return apiError(
            route,
            409,
            'CONFLICT',
            'Super Admin aktif terakhir tidak dapat dinonaktifkan.',
          )
        }
        target.is_active = false
        target.updated_at = '2026-12-31T02:00:00Z'
        return ok(route, target)
      }
      if (action === 'aktif') {
        target.is_active = true
        target.updated_at = '2026-12-31T02:00:00Z'
        return ok(route, target)
      }
      return ok(route, { id, revoked_sessions: 2 })
    }

    return route.fallback()
  })

  return { requests, users }
}

test('Super Admin melihat daftar pengguna, memfilter, dan berpindah halaman', async ({ page }) => {
  await setupShell(page, 'superadmin')
  const { requests } = await mockPenggunaApi(page)

  await page.goto('/settings/users')
  await expect(page.getByRole('heading', { name: 'Manajemen Pengguna', exact: true })).toBeVisible()
  await expect(page.getByText('Global · Super Admin')).toBeVisible()
  await expect(page.getByText('Asrama Putra · Pengelola')).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'Budi' })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'Siti' })).toBeVisible()
  await expect(page.getByText('Menampilkan 1–20 dari 23 data')).toBeVisible()
  await expect(page.getByRole('button', { name: /Hapus/i })).toHaveCount(0)
  expect(requests.at(-1)?.url).toBe('/api/v1/pengguna?page=1&per_page=20')

  await page.getByLabel('Cari pengguna').fill('budi')
  await expect.poll(() => requests.at(-1)?.url).toBe('/api/v1/pengguna?q=budi&page=1&per_page=20')
  await expect(page.getByRole('row').filter({ hasText: 'Budi' })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'Siti' })).toHaveCount(0)

  await page.getByLabel('Status akun').selectOption('inactive')
  await expect
    .poll(() => requests.at(-1)?.url)
    .toBe('/api/v1/pengguna?q=budi&status=inactive&page=1&per_page=20')
  await expect(page.getByRole('row').filter({ hasText: 'Budi' })).toBeVisible()

  await page.getByLabel('Status akun').selectOption('active')
  await expect
    .poll(() => requests.at(-1)?.url)
    .toBe('/api/v1/pengguna?q=budi&status=active&page=1&per_page=20')
  await expect(page.getByText('Belum ada pengguna', { exact: true })).toBeVisible()

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).toHaveURL(/\/settings\/users$/)
  await expect(page.getByRole('button', { name: 'Reset filter' })).toHaveCount(0)
  await page.getByLabel('Asrama keanggotaan').selectOption(asramaPutri.id)
  await expect
    .poll(() => requests.at(-1)?.url)
    .toBe(`/api/v1/pengguna?asrama_id=${asramaPutri.id}&page=1&per_page=20`)
  await expect(page.getByRole('row').filter({ hasText: 'Siti' })).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'Budi' })).toHaveCount(0)

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).toHaveURL(/\/settings\/users$/)
  await expect(page.getByRole('button', { name: 'Reset filter' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Berikutnya' }).click()
  await expect(page).toHaveURL(/\/settings\/users\?page=2$/)
  await expect.poll(() => requests.at(-1)?.url).toBe('/api/v1/pengguna?page=2&per_page=20')
  await expect(page.getByText('2 / 2')).toBeVisible()
})

test('Super Admin membuat akun, password tampil sekali, dan error 409/422 dipetakan', async ({
  page,
}) => {
  await setupShell(page, 'superadmin')
  await mockPenggunaApi(page)

  await page.goto('/settings/users')
  await page.getByRole('button', { name: 'Tambah pengguna' }).click()
  const formDialog = page.getByRole('dialog')
  await expect(formDialog.getByRole('heading', { name: 'Tambah pengguna' })).toBeVisible()
  await formDialog.getByLabel('Nama').fill('Siti Aminah')
  await formDialog.getByLabel('Email').fill('siti@contoh.com')
  await formDialog.getByLabel('No HP').fill('0812')
  await formDialog.getByLabel('Jenis kelamin').selectOption('P')
  await formDialog.getByLabel('Asal daerah').fill('Batam')
  await formDialog.getByLabel('Status pelajar').selectOption('mahasiswa')
  await formDialog.getByRole('button', { name: 'Buat akun' }).click()

  const passwordDialog = page.getByRole('dialog')
  await expect(passwordDialog.getByRole('heading', { name: 'Akun berhasil dibuat' })).toBeVisible()
  await expect(passwordDialog.getByText('TempPass12345678')).toBeVisible()
  await expect(passwordDialog.getByText(/menggantinya di halaman Profil/)).toBeVisible()
  await expect(passwordDialog.getByText(/siti@contoh.com/)).toBeVisible()
  await passwordDialog.getByRole('button', { name: 'Tutup', exact: true }).click()
  await expect(passwordDialog).toHaveCount(0)
  await expect(page.getByText('TempPass12345678')).toHaveCount(0)
  await expect(page.getByRole('row').filter({ hasText: 'Siti Aminah' })).toBeVisible()

  await page.getByRole('button', { name: 'Tambah pengguna' }).click()
  let nextDialog = page.getByRole('dialog')
  await nextDialog.getByLabel('Nama').fill('Duplikat')
  await nextDialog.getByLabel('Email').fill('siti@contoh.com')
  await nextDialog.getByRole('button', { name: 'Buat akun' }).click()
  await expect(nextDialog.getByText('Email sudah terdaftar.')).toBeVisible()
  await expect(nextDialog.getByLabel('Email')).toHaveAttribute('aria-invalid', 'true')
  await nextDialog.getByRole('button', { name: 'Batal' }).click()
  await expect(nextDialog).toHaveCount(0)

  await page.getByRole('button', { name: 'Tambah pengguna' }).click()
  nextDialog = page.getByRole('dialog')
  await nextDialog.getByLabel('Nama').fill('Nama Awal')
  await nextDialog.getByLabel('Email').fill('server422@contoh.com')
  await nextDialog.getByRole('button', { name: 'Buat akun' }).click()
  await expect(nextDialog.getByText('Nama ditolak server.')).toBeVisible()
  await expect(nextDialog.getByLabel('Nama')).toHaveAttribute('aria-invalid', 'true')
  await expect(page.getByRole('heading', { name: 'Akun berhasil dibuat' })).toHaveCount(0)
})

test('reset password, nonaktif/aktif, cabut sesi, dan proteksi Super Admin terakhir', async ({
  page,
}) => {
  await setupShell(page, 'superadmin')
  await mockPenggunaApi(page)

  await page.goto('/settings/users')
  const budiRow = page.getByRole('row').filter({ hasText: 'Budi' })
  await expect(budiRow).toBeVisible()

  await budiRow.getByRole('button', { name: 'Reset password untuk Budi' }).click()
  const resetDialog = page.getByRole('dialog')
  await expect(resetDialog.getByRole('heading', { name: 'Reset password Budi?' })).toBeVisible()
  await resetDialog.getByRole('button', { name: 'Reset password' }).click()
  const passwordDialog = page.getByRole('dialog')
  await expect(
    passwordDialog.getByRole('heading', { name: 'Password berhasil direset' }),
  ).toBeVisible()
  await expect(passwordDialog.getByText('ResetPass87654321')).toBeVisible()
  await expect(passwordDialog.getByText(/2 sesi/)).toBeVisible()
  await passwordDialog.getByRole('button', { name: 'Tutup', exact: true }).click()
  await expect(page.getByText('ResetPass87654321')).toHaveCount(0)

  await budiRow.getByRole('button', { name: 'Aktifkan akun Budi' }).click()
  const activateDialog = page.getByRole('dialog')
  await expect(activateDialog.getByRole('heading', { name: 'Aktifkan Budi?' })).toBeVisible()
  await activateDialog.getByRole('button', { name: 'Aktifkan' }).click()
  await expect(page.getByText('Akun Budi berhasil diaktifkan.')).toBeVisible()
  await expect(budiRow.getByText('Aktif', { exact: true })).toBeVisible()

  await budiRow.getByRole('button', { name: 'Nonaktifkan akun Budi' }).click()
  const deactivateDialog = page.getByRole('dialog')
  await expect(deactivateDialog.getByRole('heading', { name: 'Nonaktifkan Budi?' })).toBeVisible()
  await deactivateDialog.getByRole('button', { name: 'Nonaktifkan' }).click()
  await expect(
    page.getByText('Akun Budi berhasil dinonaktifkan. Semua sesi aktifnya telah dicabut.'),
  ).toBeVisible()
  await expect(budiRow.getByText('Nonaktif', { exact: true })).toBeVisible()

  await budiRow.getByRole('button', { name: 'Cabut sesi untuk Budi' }).click()
  const revokeDialog = page.getByRole('dialog')
  await expect(revokeDialog.getByRole('heading', { name: 'Cabut semua sesi Budi?' })).toBeVisible()
  await revokeDialog.getByRole('button', { name: 'Cabut sesi' }).click()
  await expect(page.getByText('Sesi untuk Budi berhasil dicabut (2 sesi).')).toBeVisible()

  const superRow = page.getByRole('row').filter({ hasText: 'super@contoh.com' })
  await superRow.getByRole('button', { name: 'Nonaktifkan akun Super Admin' }).click()
  const blockedDialog = page.getByRole('dialog')
  await blockedDialog.getByRole('button', { name: 'Nonaktifkan' }).click()
  await expect(
    blockedDialog.getByText('Super Admin aktif terakhir tidak dapat dinonaktifkan.'),
  ).toBeVisible()
  await blockedDialog.getByRole('button', { name: 'Batal' }).click()
  await expect(blockedDialog).toHaveCount(0)
  await expect(superRow.getByText('Aktif', { exact: true })).toBeVisible()
})

test('role non-Super Admin tanpa menu tidak dapat mengakses halaman pengguna', async ({ page }) => {
  await setupShell(page, 'pengelola')
  const { requests } = await mockPenggunaApi(page)

  await page.goto('/settings/users')
  await expect(page.getByText('Tanpa izin')).toBeVisible()
  await expect(
    page.getByText('Anda tidak memiliki akses ke halaman ini di asrama aktif.'),
  ).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Manajemen Pengguna', exact: true })).toHaveCount(
    0,
  )
  expect(requests).toHaveLength(0)
})

test('role non-Super Admin yang memiliki menu tetap ditolak tanpa memanggil API', async ({
  page,
}) => {
  await setupShell(page, 'pengelola-misgrant')
  const { requests } = await mockPenggunaApi(page)

  await page.goto('/settings/users')
  await expect(page.getByText('Tanpa izin')).toBeVisible()
  await expect(
    page.getByText('Manajemen Pengguna hanya dapat diakses oleh Super Admin.'),
  ).toBeVisible()
  expect(requests).toHaveLength(0)
})

test('filter URL tidak valid dan respons 403 API ditangani tanpa data bocor', async ({ page }) => {
  await setupShell(page, 'superadmin')
  const { requests } = await mockPenggunaApi(page)

  await page.goto('/settings/users?asrama_id=bukan-uuid')
  await expect(page.getByText('Filter pengguna tidak valid')).toBeVisible()
  await expect(page.getByText('Asrama ID harus berupa UUID yang valid.')).toBeVisible()
  await expect(page.getByLabel('Asrama keanggotaan')).toHaveAttribute('aria-invalid', 'true')
  await expect(page.getByText('Global · Super Admin')).toHaveCount(0)
  expect(requests).toHaveLength(0)

  await page.route('**/api/v1/pengguna**', (route) =>
    apiError(route, 403, 'FORBIDDEN', 'Anda tidak memiliki izin untuk mengelola pengguna.'),
  )
  await page.goto('/settings/users')
  await expect(page.getByRole('heading', { name: 'Manajemen Pengguna', exact: true })).toBeVisible()
  await expect(page.getByText('Tanpa izin')).toBeVisible()
  await expect(page.getByRole('table')).toHaveCount(0)
})
