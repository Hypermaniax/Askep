import { expect, test, type Route } from '@playwright/test'

const calonUser = {
  id: 'u-calon',
  nama: 'Ahmad Calon',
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

const pengelolaUser = {
  ...calonUser,
  id: 'u-pengelola',
  nama: 'Pengelola Asrama',
  email: 'pengelola@contoh.com',
}

const asramaPutra = {
  id: 'a1',
  nama: 'Asrama Putra',
  jenis: 'putra',
  alamat: 'Jl. Merdeka',
  aturan_keanggotaan: 'Patuh aturan asrama.',
  iuran_nominal: 250000,
  periode_tagihan: 'bulanan',
  syarat_asal_daerah: null,
  wajib_status_pelajar: true,
  dokumen_wajib: ['ktp'],
  pendaftaran_dibuka: true,
}

const asramaMelati = {
  ...asramaPutra,
  id: 'a2',
  nama: 'Asrama Melati',
  jenis: 'putri',
}

const asramaPutriTutup = {
  ...asramaPutra,
  id: 'a3',
  nama: 'Asrama Putri',
  jenis: 'putri',
  pendaftaran_dibuka: false,
}

const allActions = {
  can_view: true,
  can_manage: true,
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

function errorResponse(route: Route, status: number, code: string, message: string) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ error: { code, message, details: null } }),
  })
}

function makePendaftaran(overrides: Record<string, unknown> = {}) {
  return {
    id: 'p1',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    asrama_jenis: asramaPutra.jenis,
    user_id: calonUser.id,
    user_nama: calonUser.nama,
    user_email: calonUser.email,
    user_no_hp: calonUser.no_hp,
    user_jenis_kelamin: calonUser.jenis_kelamin,
    user_asal_daerah: calonUser.asal_daerah,
    user_status_pelajar: calonUser.status_pelajar,
    alamat: 'Jl. Merdeka',
    catatan: '',
    status: 'pending',
    alasan_penolakan: null,
    reviewed_by: null,
    reviewed_at: null,
    created_at: '2026-12-29T10:00:00Z',
    updated_at: '2026-12-29T10:00:00Z',
    dokumen: [
      {
        id: 'd1',
        jenis: 'ktp',
        nama_asli: 'ktp.pdf',
        mime: 'application/pdf',
        ukuran_bytes: 1024,
        uploaded_at: '2026-12-29T10:00:00Z',
        download_url: '/api/v1/pendaftaran/dokumen/d1',
      },
    ],
    ...overrides,
  }
}

test('calon warga mengisi pendaftaran, memilih asrama terbuka, ganti asrama saat pending, dan dibatasi menunya', async ({
  page,
}) => {
  let pendaftaran: ReturnType<typeof makePendaftaran> | null = null
  let submittedMultipart = ''
  let changeAsramaBody: Record<string, string> | null = null

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/me') return ok(route, calonUser)
    if (path === '/me/asramas') return ok(route, { is_super_admin: false, asramas: [] })
    if (path === '/me/menus') {
      return ok(route, {
        asrama_id: null,
        all_asrama: false,
        menus: [
          {
            id: 'm-dashboard',
            kode: 'dashboard',
            label: 'Dashboard',
            path: '/dashboard',
            ikon: null,
            urutan: 1,
            aksi: { ...allActions, can_manage: false },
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
                id: 'm-pendaftaran',
                kode: 'pendaftaran',
                label: 'Pendaftaran',
                path: '/registrations',
                ikon: null,
                urutan: 1,
                aksi: { ...allActions, can_manage: false },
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
            aksi: { ...allActions, can_manage: false },
          },
        ],
      })
    }
    if (path === '/dashboard' && method === 'GET') {
      return ok(route, {
        mode: 'calon_warga',
        pendaftaran: pendaftaran
          ? {
              id: pendaftaran.id,
              asrama_id: pendaftaran.asrama_id,
              asrama_nama: pendaftaran.asrama_nama,
              status: pendaftaran.status,
              catatan: pendaftaran.catatan,
              alasan_penolakan: pendaftaran.alasan_penolakan,
              reviewed_at: pendaftaran.reviewed_at,
              created_at: pendaftaran.created_at,
              updated_at: pendaftaran.updated_at,
            }
          : undefined,
      })
    }
    if (path === '/pendaftaran/saya' && method === 'GET') {
      return ok(route, {
        pendaftaran,
        riwayat: pendaftaran ? [pendaftaran] : [],
        asramas: [asramaPutra, asramaMelati, asramaPutriTutup],
      })
    }
    if (path === '/pendaftaran' && method === 'POST') {
      submittedMultipart = request.postDataBuffer()?.toString('latin1') ?? ''
      pendaftaran = makePendaftaran({
        id: 'p-calon',
        asrama_id: asramaPutra.id,
        asrama_nama: asramaPutra.nama,
      })
      return ok(route, pendaftaran, 201)
    }
    if (path === '/pendaftaran/saya/asrama' && method === 'PATCH') {
      changeAsramaBody = request.postDataJSON() as Record<string, string>
      const target = [asramaPutra, asramaMelati].find(
        (item) => item.id === changeAsramaBody?.asrama_id,
      )
      if (!target) return errorResponse(route, 422, 'VALIDATION_ERROR', 'Asrama tidak valid.')
      pendaftaran = makePendaftaran({
        id: 'p-calon',
        asrama_id: target.id,
        asrama_nama: target.nama,
        asrama_jenis: target.jenis,
      })
      return ok(route, pendaftaran)
    }
    return ok(route, null)
  })

  await page.goto('/registrations')
  await expect(page.getByRole('heading', { name: 'Pendaftaran warga' })).toBeVisible()
  await expect(page.getByRole('option', { name: /Asrama Putri/ })).toHaveCount(0)

  await page.getByLabel('Asrama tujuan').selectOption(asramaPutra.id)
  await expect(page.getByLabel('Dokumen KTP')).toBeVisible()
  await page.getByRole('button', { name: 'Kirim pendaftaran' }).click()
  await expect(page.getByText('Dokumen KTP wajib diunggah.')).toBeVisible()

  await page.getByLabel('Dokumen KTP').setInputFiles({
    name: 'ktp.pdf',
    mimeType: 'application/pdf',
    buffer: Buffer.from('%PDF-1.4'),
  })
  await page.getByRole('button', { name: 'Kirim pendaftaran' }).click()

  await expect(page.getByText('Menunggu persetujuan').first()).toBeVisible()
  expect(submittedMultipart).toContain('name="asrama_id"')
  expect(submittedMultipart).toContain(asramaPutra.id)
  expect(submittedMultipart).toContain('name="ktp"')
  expect(submittedMultipart).toContain('filename="ktp.pdf"')

  await page.getByLabel('Asrama tujuan baru').selectOption(asramaMelati.id)
  await page.getByRole('button', { name: 'Simpan asrama tujuan' }).click()
  await expect(page.getByText('Asrama Melati').first()).toBeVisible()
  expect(changeAsramaBody).toEqual({ asrama_id: asramaMelati.id })

  await page.goto('/dashboard')
  await expect(page.getByRole('heading', { name: 'Status pendaftaran' })).toBeVisible()
  await expect(page.getByText('Asrama Melati').first()).toBeVisible()

  await page.goto('/settings/roles')
  await expect(page.getByText('Tanpa izin').first()).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Role & Akses' })).toHaveCount(0)
})

test('pengelola memfilter, membuka detail dokumen, menyetujui, dan menolak pendaftaran', async ({
  page,
}) => {
  const basePending = [
    makePendaftaran({ id: 'p1', user_nama: 'Budi', user_email: 'budi@contoh.com' }),
    makePendaftaran({ id: 'p2', user_nama: 'Sari', user_email: 'sari@contoh.com' }),
    makePendaftaran({ id: 'p3', user_nama: 'Rina', user_email: 'rina@contoh.com' }),
  ]
  let items = basePending.map((item) => ({ ...item }))
  const listQueries: string[] = []
  const approvedIds: string[] = []
  let rejectedBody: Record<string, string> | null = null
  let rejectId = ''

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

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
            role_nama: 'Pengelola',
            role_slug: 'pengelola',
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
            aksi: { ...allActions, can_manage: false },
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
                id: 'm-pendaftaran',
                kode: 'pendaftaran',
                label: 'Pendaftaran',
                path: '/registrations',
                ikon: null,
                urutan: 1,
                aksi: allActions,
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
            aksi: { ...allActions, can_manage: false },
          },
        ],
      })
    }
    if (path === '/pendaftaran' && method === 'GET') {
      listQueries.push(url.search)
      const status = url.searchParams.get('status') ?? ''
      const pageNumber = Number(url.searchParams.get('page') ?? '1')
      let filtered = items
      if (status) filtered = filtered.filter((item) => item.status === status)
      const pageItems = pageNumber === 1 ? filtered.slice(0, 2) : filtered.slice(2, 3)
      return ok(route, {
        items: pageItems,
        meta: {
          page: pageNumber,
          per_page: 10,
          total: status ? filtered.length : 12,
        },
      })
    }
    if (path === '/pendaftaran/p1/approve' && method === 'POST') {
      approvedIds.push('p1')
      items = items.map((item) =>
        item.id === 'p1'
          ? {
              ...item,
              status: 'approved' as const,
              reviewed_at: '2026-12-29T11:00:00Z',
            }
          : item,
      )
      return ok(
        route,
        items.find((item) => item.id === 'p1'),
      )
    }
    if (path === '/pendaftaran/p2/reject' && method === 'POST') {
      rejectId = 'p2'
      rejectedBody = request.postDataJSON() as Record<string, string>
      items = items.map((item) =>
        item.id === 'p2'
          ? {
              ...item,
              status: 'rejected' as const,
              alasan_penolakan: rejectedBody?.alasan_penolakan ?? '',
              reviewed_at: '2026-12-29T11:05:00Z',
            }
          : item,
      )
      return ok(
        route,
        items.find((item) => item.id === 'p2'),
      )
    }
    return ok(route, null)
  })

  await page.goto('/registrations')
  await expect(page.getByRole('heading', { name: 'Pendaftaran warga' })).toBeVisible()
  await expect(page.getByText('Menampilkan 1–10 dari 12 data')).toBeVisible()

  await page.getByRole('button', { name: 'Berikutnya' }).click()
  await expect(page.getByText('Rina', { exact: true })).toBeVisible()
  expect(listQueries.some((query) => query.includes('page=2'))).toBe(true)
  await page.getByRole('button', { name: 'Sebelumnya' }).click()
  await expect(page.getByText('Budi', { exact: true })).toBeVisible()

  await page.getByLabel('Filter status').selectOption('pending')
  await expect(page).toHaveURL(/status=pending/)
  await expect(page.getByText('Budi', { exact: true })).toBeVisible()

  await page.getByRole('button', { name: 'Lihat detail pendaftaran Budi' }).click()
  await expect(page.getByRole('heading', { name: 'Detail pendaftaran' })).toBeVisible()
  await expect(page.getByText('ktp.pdf')).toBeVisible()
  await page.getByRole('button', { name: 'Setujui', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Setujui pendaftaran?' })).toBeVisible()
  await page.getByRole('button', { name: 'Setujui pendaftaran' }).click()
  await expect.poll(() => approvedIds).toEqual(['p1'])

  await expect(page.getByText('Budi', { exact: true })).toHaveCount(0)
  await page.getByRole('button', { name: 'Lihat detail pendaftaran Sari' }).click()
  await page.getByRole('button', { name: 'Tolak', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Tolak pendaftaran?' })).toBeVisible()
  await page.getByRole('button', { name: 'Tolak pendaftaran' }).click()
  await expect(page.getByText('Alasan penolakan wajib diisi.')).toBeVisible()

  await page.getByLabel('Alasan penolakan').fill('Berkas tidak lengkap')
  await page.getByRole('button', { name: 'Tolak pendaftaran' }).click()
  await expect.poll(() => rejectId).toBe('p2')
  expect(rejectedBody).toEqual({ alasan_penolakan: 'Berkas tidak lengkap' })
  await expect(page.getByText('Sari', { exact: true })).toHaveCount(0)
  await expect(page.getByText('Rina', { exact: true })).toBeVisible()
})
