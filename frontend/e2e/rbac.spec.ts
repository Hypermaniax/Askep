import { expect, test, type Route } from '@playwright/test'

const superAdmin = {
  id: 'u-super',
  nama: 'Super Admin',
  email: 'superadmin@test.local',
  no_hp: '',
  jenis_kelamin: '',
  asal_daerah: '',
  status_pelajar: 'lainnya',
  is_active: true,
  is_super_admin: true,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
}

const regularUser = {
  ...superAdmin,
  id: 'u-warga',
  nama: 'Warga Biasa',
  email: 'warga@test.local',
  is_super_admin: false,
}

type AsramaMock = {
  id: string
  nama: string
  jenis: 'putra' | 'putri'
  alamat: string
  aturan_keanggotaan: string
  iuran_nominal: number
  periode_tagihan: string
  tanggal_jatuh_tempo: number
  syarat_asal_daerah: string | null
  wajib_status_pelajar: boolean
  dokumen_wajib: string[]
  pendaftaran_dibuka: boolean
  is_active: boolean
  created_at: string
  updated_at: string
}

type RoleMock = {
  id: string
  asrama_id: string | null
  nama: string
  slug: string
  deskripsi: string
  is_locked: boolean
}

type MenuMock = {
  id: string
  parent_id: string | null
  kode: string
  label: string
  path: string | null
  ikon: string | null
  urutan: number
  is_active: boolean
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

const allActions = { can_view: true, can_manage: true, can_import: true, can_export: true }

function toMeMenu(menu: MenuMock) {
  return {
    id: menu.id,
    kode: menu.kode,
    label: menu.label,
    path: menu.path,
    ikon: menu.ikon,
    urutan: menu.urutan,
    aksi: allActions,
  }
}

test('Super Admin membuat asrama, mengatur role/akses/anggota, dan toggle menu mengikuti sidebar', async ({
  page,
}) => {
  const asramas: AsramaMock[] = [
    {
      id: 'a1',
      nama: 'Asrama Putra',
      jenis: 'putra',
      alamat: 'Tanjungpinang',
      aturan_keanggotaan: 'Taat aturan asrama.',
      iuran_nominal: 250000,
      periode_tagihan: 'bulanan',
      tanggal_jatuh_tempo: 10,
      syarat_asal_daerah: null,
      wajib_status_pelajar: true,
      dokumen_wajib: ['KTP'],
      pendaftaran_dibuka: true,
      is_active: true,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
    },
    {
      id: 'a2',
      nama: 'Asrama Putri',
      jenis: 'putri',
      alamat: 'Batam',
      aturan_keanggotaan: 'Taat aturan asrama.',
      iuran_nominal: 250000,
      periode_tagihan: 'bulanan',
      tanggal_jatuh_tempo: 10,
      syarat_asal_daerah: null,
      wajib_status_pelajar: true,
      dokumen_wajib: [],
      pendaftaran_dibuka: true,
      is_active: true,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
    },
  ]

  const roles: RoleMock[] = [
    {
      id: 'r1',
      asrama_id: 'a1',
      nama: 'Pengelola',
      slug: 'pengelola',
      deskripsi: 'Pengelola asrama',
      is_locked: false,
    },
    {
      id: 'r2',
      asrama_id: 'a1',
      nama: 'Warga',
      slug: 'warga',
      deskripsi: 'Warga asrama',
      is_locked: false,
    },
  ]

  const menus: MenuMock[] = [
    {
      id: 'm-dashboard',
      parent_id: null,
      kode: 'dashboard',
      label: 'Dashboard',
      path: '/dashboard',
      ikon: null,
      urutan: 1,
      is_active: true,
    },
    {
      id: 'g-layanan',
      parent_id: null,
      kode: 'grup.layanan_kegiatan',
      label: 'Layanan & Kegiatan',
      path: null,
      ikon: null,
      urutan: 2,
      is_active: true,
    },
    {
      id: 'm-berita',
      parent_id: 'g-layanan',
      kode: 'berita',
      label: 'Berita',
      path: '/manage/news',
      ikon: null,
      urutan: 1,
      is_active: true,
    },
    {
      id: 'g-pengaturan',
      parent_id: null,
      kode: 'grup.pengaturan',
      label: 'Pengaturan',
      path: null,
      ikon: null,
      urutan: 3,
      is_active: true,
    },
    {
      id: 'm-asrama',
      parent_id: 'g-pengaturan',
      kode: 'pengaturan.asrama',
      label: 'Asrama',
      path: '/settings/dormitories',
      ikon: null,
      urutan: 1,
      is_active: true,
    },
    {
      id: 'm-role',
      parent_id: 'g-pengaturan',
      kode: 'pengaturan.role',
      label: 'Role & Akses',
      path: '/settings/roles',
      ikon: null,
      urutan: 2,
      is_active: true,
    },
    {
      id: 'm-menu',
      parent_id: 'g-pengaturan',
      kode: 'pengaturan.menu',
      label: 'Menu',
      path: '/settings/menus',
      ikon: null,
      urutan: 3,
      is_active: true,
    },
    {
      id: 'm-profil',
      parent_id: null,
      kode: 'profil',
      label: 'Profil',
      path: '/profile',
      ikon: null,
      urutan: 4,
      is_active: true,
    },
  ]

  const roleMenuIds = new Map<string, string[]>([
    ['r1', ['m-dashboard', 'm-berita', 'm-asrama', 'm-role', 'm-menu', 'm-profil']],
    ['r2', ['m-dashboard', 'm-profil']],
  ])
  const members = new Map<
    string,
    Array<{
      id: string
      user_id: string
      nama: string
      email: string
      role_id: string
      role_nama: string
      role_slug: string
      created_at: string
    }>
  >()
  let savedRoleAccess: { menus: Array<Record<string, unknown>> } | null = null
  let lastMenuToggle: { id: string; is_active: boolean } | null = null

  function buildMeMenus(asramaHeader: string | null) {
    const active = menus.filter((menu) => menu.is_active)
    const roots = active
      .filter((menu) => menu.parent_id === null)
      .sort((a, b) => a.urutan - b.urutan || a.kode.localeCompare(b.kode))
    const result: Array<Record<string, unknown>> = []
    for (const root of roots) {
      if (root.path) {
        result.push(toMeMenu(root))
        continue
      }
      const children = active
        .filter((menu) => menu.parent_id === root.id)
        .sort((a, b) => a.urutan - b.urutan || a.kode.localeCompare(b.kode))
        .map(toMeMenu)
      if (children.length > 0) {
        result.push({
          id: root.id,
          kode: root.kode,
          label: root.label,
          path: null,
          ikon: root.ikon,
          urutan: root.urutan,
          children,
        })
      }
    }
    return { asrama_id: asramaHeader, all_asrama: !asramaHeader, menus: result }
  }

  function roleMenuResponse(roleId: string) {
    const role = roles.find((item) => item.id === roleId) ?? roles[0]
    const allowed = roleMenuIds.get(roleId) ?? []
    return {
      role,
      menus: menus
        .filter((menu) => menu.path && menu.kode !== 'pengaturan.pengguna')
        .map((menu) => ({
          menu_id: menu.id,
          kode: menu.kode,
          label: menu.label,
          path: menu.path,
          ikon: menu.ikon,
          urutan: menu.urutan,
          is_active: menu.is_active,
          can_view: allowed.includes(menu.id),
          can_manage: allowed.includes(menu.id) && menu.kode !== 'audit',
          can_import: false,
          can_export: false,
        })),
    }
  }

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()
    const body = (request.postData() ? request.postDataJSON() : null) as Record<
      string,
      unknown
    > | null

    if (path === '/me' && method === 'GET') return ok(route, superAdmin)
    if (path === '/me/asramas' && method === 'GET') {
      return ok(route, {
        is_super_admin: true,
        asramas: asramas.map((item) => ({
          id: item.id,
          nama: item.nama,
          jenis: item.jenis,
          role_id: null,
          role_nama: null,
          role_slug: null,
        })),
      })
    }
    if (path === '/me/menus' && method === 'GET') {
      return ok(route, buildMeMenus(request.headers()['x-asrama-id'] ?? null))
    }
    if (path === '/asramas' && method === 'GET') return ok(route, asramas)
    if (path === '/asramas' && method === 'POST') {
      const created: AsramaMock = {
        id: 'a-new',
        nama: String(body?.nama ?? ''),
        jenis: (body?.jenis as 'putra' | 'putri') ?? 'putra',
        alamat: String(body?.alamat ?? ''),
        aturan_keanggotaan: String(body?.aturan_keanggotaan ?? ''),
        iuran_nominal: Number(body?.iuran_nominal ?? 0),
        periode_tagihan: String(body?.periode_tagihan ?? 'bulanan'),
        tanggal_jatuh_tempo: Number(body?.tanggal_jatuh_tempo ?? 1),
        syarat_asal_daerah: (body?.syarat_asal_daerah as string | null) ?? null,
        wajib_status_pelajar: Boolean(body?.wajib_status_pelajar),
        dokumen_wajib: (body?.dokumen_wajib as string[]) ?? [],
        pendaftaran_dibuka: Boolean(body?.pendaftaran_dibuka),
        is_active: Boolean(body?.is_active),
        created_at: '2026-01-01T00:00:00Z',
        updated_at: '2026-01-01T00:00:00Z',
      }
      asramas.push(created)
      return ok(route, created, 201)
    }

    const rolesMatch = /^\/asramas\/([^/]+)\/roles$/.exec(path)
    if (rolesMatch && method === 'GET') {
      return ok(
        route,
        roles.filter((role) => role.asrama_id === rolesMatch[1]),
      )
    }
    if (rolesMatch && method === 'POST') {
      const created: RoleMock = {
        id: 'r-new',
        asrama_id: rolesMatch[1],
        nama: String(body?.nama ?? ''),
        slug: String(body?.slug ?? ''),
        deskripsi: String(body?.deskripsi ?? ''),
        is_locked: false,
      }
      roles.push(created)
      return ok(route, created, 201)
    }

    const roleMenusMatch = /^\/roles\/([^/]+)\/menus$/.exec(path)
    if (roleMenusMatch && method === 'GET') return ok(route, roleMenuResponse(roleMenusMatch[1]))
    if (roleMenusMatch && method === 'PUT') {
      savedRoleAccess = body as typeof savedRoleAccess
      const selectedIds = ((body?.menus as Array<{ menu_id: string }>) ?? []).map(
        (item) => item.menu_id,
      )
      roleMenuIds.set(roleMenusMatch[1], selectedIds)
      return ok(route, { status: 'updated' })
    }

    const roleMembersMatch = /^\/roles\/([^/]+)\/anggota$/.exec(path)
    if (roleMembersMatch && method === 'GET') {
      return ok(route, members.get(roleMembersMatch[1]) ?? [])
    }
    if (roleMembersMatch && method === 'POST') {
      const role = roles.find((item) => item.id === roleMembersMatch[1]) as RoleMock
      const list = members.get(roleMembersMatch[1]) ?? []
      list.push({
        id: 'member-1',
        user_id: String(body?.user_id ?? ''),
        nama: 'Anggota Uji',
        email: 'anggota@test.local',
        role_id: role.id,
        role_nama: role.nama,
        role_slug: role.slug,
        created_at: '2026-01-02T00:00:00Z',
      })
      members.set(roleMembersMatch[1], list)
      return ok(route, { status: 'assigned' })
    }

    if (path === '/menus' && method === 'GET') return ok(route, menus)
    const menuToggleMatch = /^\/menus\/([^/]+)$/.exec(path)
    if (menuToggleMatch && method === 'PATCH') {
      const menu = menus.find((item) => item.id === menuToggleMatch[1]) as MenuMock
      menu.is_active = Boolean(body?.is_active)
      lastMenuToggle = { id: menu.id, is_active: menu.is_active }
      return ok(route, menu)
    }

    return ok(route, null)
  })

  await page.goto('/settings/dormitories')
  await expect(page.getByRole('heading', { name: 'Manajemen Asrama' })).toBeVisible()
  await expect(page.getByText('Mode Semua Asrama')).toBeVisible()
  await expect(page.getByRole('table').getByText('Asrama Putra', { exact: true })).toBeVisible()
  await expect(page.getByRole('table').getByText('Asrama Putri', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Ubah Asrama Putra' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Hapus Asrama Putra' })).toHaveCount(0)

  await page.getByRole('button', { name: 'Tambah asrama' }).click()
  const asramaDialog = page.getByRole('dialog')
  await asramaDialog.getByLabel('Nama asrama').fill('Asrama Baru')
  await asramaDialog.getByLabel('Alamat').fill('Karimun')
  await asramaDialog.getByRole('switch', { name: 'Pendaftaran dibuka' }).click()
  await asramaDialog.getByRole('button', { name: 'Tambah asrama' }).click()
  await expect(asramaDialog).toHaveCount(0)
  const newAsramaRow = page.getByRole('row').filter({ hasText: 'Asrama Baru' })
  await expect(newAsramaRow).toBeVisible()
  await expect(newAsramaRow.getByText('Pendaftaran ditutup')).toBeVisible()

  await page.getByLabel('Asrama aktif').selectOption('a1')
  await expect(page.getByText('Asrama aktif: Asrama Putra')).toBeVisible()

  await page.getByText('Layanan & Kegiatan').click()
  await expect(page.getByRole('link', { name: 'Berita' })).toHaveAttribute('href', '/manage/news')

  await page.getByRole('link', { name: 'Role & Akses' }).click()
  await expect(page).toHaveURL(/\/settings\/roles$/)
  await expect(page.getByRole('heading', { name: 'Role & Akses' })).toBeVisible()
  await expect(page.getByText('Pengelola', { exact: true })).toBeVisible()

  await page.getByRole('button', { name: 'Tambah role' }).click()
  const roleDialog = page.getByRole('dialog')
  await roleDialog.getByLabel('Nama role').fill('Keamanan')
  await roleDialog.getByLabel('Slug').fill('keamanan')
  await roleDialog.getByLabel('Deskripsi').fill('Petugas keamanan asrama')
  await roleDialog.getByRole('button', { name: 'Tambah role' }).click()
  await expect(roleDialog).toHaveCount(0)
  await expect(page.getByText('Keamanan', { exact: true })).toBeVisible()

  await page.getByRole('button', { name: 'Atur akses Keamanan' }).click()
  const accessDialog = page.getByRole('dialog')
  await expect(accessDialog.getByRole('heading', { name: 'Akses menu — Keamanan' })).toBeVisible()
  await accessDialog.getByRole('checkbox', { name: 'Kelola Berita' }).click()
  await expect(accessDialog.getByRole('checkbox', { name: 'Lihat Berita' })).toBeChecked()
  await accessDialog.getByRole('button', { name: 'Simpan akses' }).click()
  await expect(accessDialog).toHaveCount(0)
  expect(savedRoleAccess?.menus).toEqual(
    expect.arrayContaining([
      {
        menu_id: 'm-berita',
        can_view: true,
        can_manage: true,
        can_import: false,
        can_export: false,
      },
    ]),
  )

  await page.getByRole('button', { name: 'Anggota Keamanan' }).click()
  const memberDialog = page.getByRole('dialog')
  await memberDialog.getByLabel('ID pengguna (UUID)').fill('11111111-1111-1111-1111-111111111111')
  await memberDialog.getByRole('button', { name: 'Tambah anggota' }).click()
  await expect(memberDialog.getByText('Anggota Uji')).toBeVisible()
  await memberDialog.getByRole('button', { name: 'Tutup', exact: true }).click()
  await expect(memberDialog).toHaveCount(0)

  await page.getByRole('link', { name: 'Menu' }).click()
  await expect(page).toHaveURL(/\/settings\/menus$/)
  await expect(page.getByRole('heading', { name: 'Manajemen Menu' })).toBeVisible()

  const beritaSwitch = page.getByRole('switch', { name: 'Tampilkan menu Berita' })
  await expect(beritaSwitch).toBeChecked()
  await beritaSwitch.click()
  await expect.poll(() => lastMenuToggle).toEqual({ id: 'm-berita', is_active: false })
  await expect(page.getByRole('link', { name: 'Berita' })).toHaveCount(0)
})

test('akses langsung tanpa izin menampilkan state tanpa izin', async ({ page }) => {
  let roleRequests = 0

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname.replace('/api/v1', '')
    if (path === '/me') {
      return ok(route, regularUser)
    }
    if (path === '/me/asramas') {
      return ok(route, {
        is_super_admin: false,
        asramas: [
          {
            id: 'a1',
            nama: 'Asrama Putra',
            jenis: 'putra',
            role_id: 'r1',
            role_nama: 'Warga',
            role_slug: 'warga',
          },
        ],
      })
    }
    if (path === '/me/menus') {
      return ok(route, {
        asrama_id: 'a1',
        all_asrama: false,
        menus: [
          {
            id: 'm-dashboard',
            kode: 'dashboard',
            label: 'Dashboard',
            path: '/dashboard',
            ikon: null,
            urutan: 1,
            aksi: { can_view: true, can_manage: false, can_import: false, can_export: false },
          },
          {
            id: 'm-profil',
            kode: 'profil',
            label: 'Profil',
            path: '/profile',
            ikon: null,
            urutan: 2,
            aksi: { can_view: true, can_manage: false, can_import: false, can_export: false },
          },
        ],
      })
    }
    if (path === '/asramas/a1/roles') {
      roleRequests += 1
      return errorResponse(route, 403, 'FORBIDDEN', 'Tidak boleh.')
    }
    return ok(route, null)
  })

  await page.goto('/settings/roles')
  await expect(page.getByText('Tanpa izin')).toBeVisible()
  await expect(
    page.getByText('Anda tidak memiliki akses ke halaman ini di asrama aktif.'),
  ).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Role & Akses' })).toHaveCount(0)
  expect(roleRequests).toBe(0)
})

test('menu modul yang belum dibuat membuka placeholder, bukan 404', async ({ page }) => {
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname.replace('/api/v1', '')
    if (path === '/me') return ok(route, superAdmin)
    if (path === '/me/asramas') {
      return ok(route, { is_super_admin: true, asramas: [] })
    }
    if (path === '/me/menus') {
      return ok(route, {
        asrama_id: null,
        all_asrama: true,
        menus: [
          {
            id: 'm-dashboard',
            kode: 'dashboard',
            label: 'Dashboard',
            path: '/dashboard',
            ikon: null,
            urutan: 1,
            aksi: allActions,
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
                id: 'm-berita',
                kode: 'berita',
                label: 'Berita',
                path: '/manage/news',
                ikon: null,
                urutan: 1,
                aksi: allActions,
              },
            ],
          },
        ],
      })
    }
    return ok(route, null)
  })

  await page.goto('/dashboard')
  await page.getByText('Layanan & Kegiatan').click()
  await page.getByRole('link', { name: 'Berita' }).click()
  await expect(page).toHaveURL(/\/manage\/news$/)
  await expect(page.getByRole('heading', { name: 'Kelola Berita' })).toBeVisible()
  await expect(page.getByText('Halaman belum tersedia')).toBeVisible()
  await expect(page.getByText('404')).toHaveCount(0)
})
