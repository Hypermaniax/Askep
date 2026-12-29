import { expect, test, type Route } from '@playwright/test'

const baseUser = {
  id: 'u1',
  nama: 'Ahmad',
  email: 'ahmad@contoh.com',
  no_hp: '0812',
  jenis_kelamin: 'L',
  asal_daerah: 'Tanjungpinang',
  status_pelajar: 'mahasiswa',
  is_active: true,
  is_super_admin: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
}

const menus = [
  {
    id: 'm1',
    kode: 'dashboard',
    label: 'Dashboard',
    path: '/dashboard',
    ikon: null,
    urutan: 1,
    aksi: { can_view: true, can_manage: false, can_import: false, can_export: false },
  },
  {
    id: 'm2',
    kode: 'profil',
    label: 'Profil',
    path: '/profile',
    ikon: null,
    urutan: 2,
    aksi: { can_view: true, can_manage: false, can_import: false, can_export: false },
  },
]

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

test('alur daftar, masuk, profil, ganti password, dan logout', async ({ page }) => {
  let loggedIn = false
  let registeredEmail = ''
  let currentUser = { ...baseUser }
  let password = ''

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname.replace('/api/v1', '')
    const method = request.method()
    const body = request.postDataJSON() as Record<string, string> | null

    if (path === '/healthz') {
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ status: 'ok' }),
      })
    }
    if (path === '/auth/register' && method === 'POST') {
      registeredEmail = body?.email ?? ''
      currentUser = {
        ...baseUser,
        nama: body?.nama ?? '',
        email: registeredEmail,
      }
      password = body?.password ?? ''
      return ok(route, currentUser, 201)
    }
    if (path === '/auth/login' && method === 'POST') {
      if (body?.email !== registeredEmail || body?.password !== password) {
        return errorResponse(route, 401, 'UNAUTHORIZED', 'Email atau password salah.')
      }
      loggedIn = true
      return ok(route, currentUser)
    }
    if (path === '/auth/logout' && method === 'POST') {
      loggedIn = false
      return ok(route, { status: 'logged_out' })
    }
    if (path === '/me' && method === 'GET') {
      if (!loggedIn) return errorResponse(route, 401, 'UNAUTHORIZED', 'Sesi tidak valid.')
      return ok(route, currentUser)
    }
    if (path === '/me' && method === 'PATCH') {
      currentUser = { ...currentUser, ...(body ?? {}) }
      return ok(route, currentUser)
    }
    if (path === '/me/password' && method === 'POST') {
      if (body?.current_password !== password) {
        return route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Data tidak valid.',
              details: [{ field: 'current_password', message: 'Password saat ini salah.' }],
            },
          }),
        })
      }
      password = body?.new_password ?? ''
      loggedIn = false
      return ok(route, { status: 'password_changed' })
    }
    if (path === '/me/asramas') {
      if (!loggedIn) return errorResponse(route, 401, 'UNAUTHORIZED', 'Sesi tidak valid.')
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
      if (!loggedIn) return errorResponse(route, 401, 'UNAUTHORIZED', 'Sesi tidak valid.')
      return ok(route, { asrama_id: 'a1', all_asrama: false, menus })
    }
    return ok(route, null)
  })

  await page.goto('/register')
  await page.getByLabel('Nama lengkap').fill('Ahmad')
  await page.getByLabel('Email').fill('ahmad@contoh.com')
  await page.getByLabel('Password', { exact: true }).fill('rahasia123')
  await page.getByRole('button', { name: 'Buat akun' }).click()

  await expect(page).toHaveURL(/\/login$/)
  await expect(page.getByText('Akun berhasil dibuat')).toBeVisible()

  await page.getByLabel('Password', { exact: true }).fill('rahasia123')
  await page.getByRole('button', { name: 'Masuk' }).click()
  await expect(page).toHaveURL(/\/dashboard$/)
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()

  await page.getByRole('link', { name: 'Profil' }).click()
  await expect(page).toHaveURL(/\/profile$/)
  await page.getByLabel('Nama lengkap').fill('Ahmad Updated')
  await page.getByRole('button', { name: 'Simpan perubahan' }).click()
  await expect(page.getByText('Profil tersimpan')).toBeVisible()

  await page.getByRole('link', { name: 'Ubah password' }).click()
  await expect(page).toHaveURL(/\/profile\/password$/)
  await page.getByLabel('Password saat ini').fill('rahasia123')
  await page.getByLabel('Password baru', { exact: true }).fill('baru12345')
  await page.getByLabel('Konfirmasi password baru').fill('baru12345')
  await page.getByRole('button', { name: 'Ubah password' }).click()

  await expect(page).toHaveURL(/\/login$/)
  await expect(page.getByText('Password berhasil diubah')).toBeVisible()

  await page.getByLabel('Email').fill('ahmad@contoh.com')
  await page.getByLabel('Password', { exact: true }).fill('baru12345')
  await page.getByRole('button', { name: 'Masuk' }).click()
  await expect(page).toHaveURL(/\/dashboard$/)

  await page.getByRole('button', { name: 'Keluar' }).click()
  await expect(page).toHaveURL(/\/login$/)
})

test('sesi kedaluwarsa diarahkan ke login dan multi-asrama mengirim header aktif', async ({
  page,
}) => {
  let loggedIn = true
  const menuHeaders: Array<string | null> = []

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname.replace('/api/v1', '')
    if (path === '/healthz') {
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ status: 'ok' }),
      })
    }
    if (path === '/me' && request.method() === 'GET') {
      if (!loggedIn) return errorResponse(route, 401, 'UNAUTHORIZED', 'Sesi tidak valid.')
      return ok(route, baseUser)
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
            role_nama: 'Pengelola',
            role_slug: 'pengelola',
          },
          {
            id: 'a2',
            nama: 'Asrama Putri',
            jenis: 'putri',
            role_id: 'r2',
            role_nama: 'Warga',
            role_slug: 'warga',
          },
        ],
      })
    }
    if (path === '/me/menus') {
      menuHeaders.push(request.headers()['x-asrama-id'] ?? null)
      return ok(route, { asrama_id: 'a1', all_asrama: false, menus })
    }
    return ok(route, null)
  })

  await page.goto('/dashboard')
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()
  const picker = page.getByLabel('Asrama aktif')
  await expect(picker).toHaveValue('a1')
  await picker.selectOption('a2')
  await expect(page.getByRole('option', { name: 'Asrama Putri — Warga' })).toBeAttached()
  await expect.poll(() => menuHeaders.includes('a2')).toBe(true)

  loggedIn = false
  await page.goto('/profile')
  await expect(page).toHaveURL(/\/login$/)
})

test('dialog auth terbuka dari halaman publik, bisa berpindah, dan ditutup', async ({ page }) => {
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname.replace('/api/v1', '')
    if (path === '/me') {
      return errorResponse(route, 401, 'UNAUTHORIZED', 'Sesi tidak valid.')
    }
    if (path === '/public/kegiatan') {
      return ok(route, { items: [], meta: { page: 1, per_page: 6, total: 0 } })
    }
    return ok(route, null)
  })

  await page.goto('/activities')
  await page.getByRole('link', { name: 'Masuk', exact: true }).first().click()
  await expect(page).toHaveURL(/\/login$/)
  await expect(page.getByRole('dialog')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Masuk ke Askep' })).toBeVisible()

  await page.getByRole('link', { name: /Daftar sekarang/ }).click()
  await expect(page).toHaveURL(/\/register$/)
  await expect(page.getByRole('heading', { name: 'Daftar akun' })).toBeVisible()

  await page.getByRole('button', { name: 'Tutup dialog' }).click()
  await expect(page).toHaveURL(/\/activities$/)
  await expect(page.getByRole('dialog')).toHaveCount(0)
})
