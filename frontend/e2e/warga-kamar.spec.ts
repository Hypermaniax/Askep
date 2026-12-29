import { expect, test, type Page, type Route } from '@playwright/test'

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

type KamarMock = {
  id: string
  asrama_id: string
  kode: string
  kapasitas: number
  keterangan: string
  is_active: boolean
  jumlah_penghuni: number
  created_at: string
  updated_at: string
}

type WargaMock = {
  id: string
  asrama_id: string
  user_id: string
  nama: string
  email: string
  no_hp: string
  jenis_kelamin: string
  asal_daerah: string
  status_pelajar: string
  is_active: boolean
  kamar_id: string | null
  kamar_kode: string
  status: 'active' | 'moved_out'
  check_in_at: string
  check_out_at: string | null
  created_at: string
  updated_at: string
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

function makeWarga(overrides: Partial<WargaMock> = {}): WargaMock {
  return {
    id: 'p1',
    asrama_id: asramaPutra.id,
    user_id: 'u-budi',
    nama: 'Budi',
    email: 'budi@contoh.com',
    no_hp: '0812',
    jenis_kelamin: 'L',
    asal_daerah: 'Tanjungpinang',
    status_pelajar: 'mahasiswa',
    is_active: true,
    kamar_id: null,
    kamar_kode: '',
    status: 'active',
    check_in_at: '2026-12-29T10:00:00Z',
    check_out_at: null,
    created_at: '2026-12-29T10:00:00Z',
    updated_at: '2026-12-29T10:00:00Z',
    ...overrides,
  }
}

async function setupAuthAndShell(page: Page, aksi = allActions) {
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
            aksi: { ...aksi, can_manage: false },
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
                id: 'm-kamar',
                kode: 'kamar',
                label: 'Kamar',
                path: '/rooms',
                ikon: null,
                urutan: 1,
                aksi,
              },
              {
                id: 'm-warga',
                kode: 'data_warga',
                label: 'Data Warga',
                path: '/residents',
                ikon: null,
                urutan: 2,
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
    if (path === '/asramas' && method === 'GET') return ok(route, [asramaPutra])
    return ok(route, null)
  })
}

test('pengelola membuat kamar, menempatkan warga, pindah kamar beralasan, melihat riwayat, dan check-out', async ({
  page,
}) => {
  let kamars: KamarMock[] = []
  let warga: WargaMock[] = [makeWarga()]
  const mutasi: Array<Record<string, string>> = []
  const checkInBodies: Array<Record<string, string>> = []
  const pindahBodies: Array<Record<string, string>> = []
  let checkOutCalls = 0

  const withKamarKode = (item: WargaMock): WargaMock => ({
    ...item,
    kamar_kode: kamars.find((kamar) => kamar.id === item.kamar_id)?.kode ?? '',
  })

  const summarize = (kamar: KamarMock): KamarMock => ({
    ...kamar,
    jumlah_penghuni: warga.filter((item) => item.status === 'active' && item.kamar_id === kamar.id)
      .length,
  })

  await setupAuthAndShell(page)
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/kamars' && method === 'GET') {
      const q = (url.searchParams.get('q') ?? '').toLowerCase()
      const aktif = url.searchParams.get('is_active')
      const filtered = kamars
        .map(summarize)
        .filter((kamar) => (aktif === null ? true : String(kamar.is_active) === aktif))
        .filter(
          (kamar) =>
            !q ||
            kamar.kode.toLowerCase().includes(q) ||
            kamar.keterangan.toLowerCase().includes(q),
        )
      return ok(route, {
        items: filtered,
        meta: { page: 1, per_page: 20, total: filtered.length },
      })
    }
    if (path === '/kamars' && method === 'POST') {
      const body = request.postDataJSON() as Record<string, unknown>
      const created: KamarMock = {
        id: `k${kamars.length + 1}`,
        asrama_id: asramaPutra.id,
        kode: String(body.kode),
        kapasitas: Number(body.kapasitas),
        keterangan: String(body.keterangan ?? ''),
        is_active: Boolean(body.is_active),
        jumlah_penghuni: 0,
        created_at: '2026-12-29T10:00:00Z',
        updated_at: '2026-12-29T10:00:00Z',
      }
      kamars = [...kamars, created]
      return ok(route, created, 201)
    }
    const kamarMatch = /^\/kamars\/([^/]+)$/.exec(path)
    if (kamarMatch && method === 'GET') {
      const found = kamars.find((kamar) => kamar.id === kamarMatch[1])
      return found
        ? ok(route, summarize(found))
        : errorResponse(route, 404, 'NOT_FOUND', 'Tidak ditemukan.')
    }
    if (kamarMatch && method === 'PATCH') {
      const body = request.postDataJSON() as Record<string, unknown>
      kamars = kamars.map((kamar) => (kamar.id === kamarMatch[1] ? { ...kamar, ...body } : kamar))
      const found = kamars.find((kamar) => kamar.id === kamarMatch[1])
      return found
        ? ok(route, summarize(found))
        : errorResponse(route, 404, 'NOT_FOUND', 'Tidak ditemukan.')
    }
    if (path === '/warga' && method === 'GET') {
      const kamarId = url.searchParams.get('kamar_id') ?? ''
      const status = url.searchParams.get('status') ?? ''
      const q = (url.searchParams.get('q') ?? '').toLowerCase()
      const filtered = warga
        .map(withKamarKode)
        .filter((item) => (kamarId ? item.kamar_id === kamarId : true))
        .filter((item) => (status ? item.status === status : true))
        .filter(
          (item) =>
            !q || item.nama.toLowerCase().includes(q) || item.email.toLowerCase().includes(q),
        )
      return ok(route, {
        items: filtered,
        meta: { page: 1, per_page: 100, total: filtered.length },
      })
    }
    const wargaActionMatch = /^\/warga\/([^/]+)\/(check-in|check-out|pindah-kamar)$/.exec(path)
    if (wargaActionMatch && method === 'POST') {
      const id = wargaActionMatch[1]
      const action = wargaActionMatch[2]
      const body = (request.postData() ? request.postDataJSON() : {}) as Record<string, string>
      if (action === 'check-in') {
        checkInBodies.push(body)
        warga = warga.map((item) => (item.id === id ? { ...item, kamar_id: body.kamar_id } : item))
      } else if (action === 'pindah-kamar') {
        pindahBodies.push(body)
        const current = warga.find((item) => item.id === id)
        const asal = kamars.find((kamar) => kamar.id === current?.kamar_id)
        const tujuan = kamars.find((kamar) => kamar.id === body.kamar_tujuan_id)
        mutasi.push({
          id: `m${mutasi.length + 1}`,
          penghuni_id: id,
          kamar_asal_id: asal?.id ?? '',
          kamar_asal_kode: asal?.kode ?? '',
          kamar_tujuan_id: tujuan?.id ?? '',
          kamar_tujuan_kode: tujuan?.kode ?? '',
          alasan: body.alasan,
          dipindahkan_oleh: pengelolaUser.id,
          nama_pelaku: pengelolaUser.nama,
          created_at: '2026-12-30T09:00:00Z',
        })
        warga = warga.map((item) =>
          item.id === id ? { ...item, kamar_id: body.kamar_tujuan_id } : item,
        )
      } else {
        checkOutCalls += 1
        warga = warga.map((item) =>
          item.id === id
            ? { ...item, status: 'moved_out' as const, check_out_at: '2026-12-30T10:00:00Z' }
            : item,
        )
      }
      const updated = warga.find((item) => item.id === id)
      return updated
        ? ok(route, { ...withKamarKode(updated), riwayat_mutasi: mutasi })
        : errorResponse(route, 404, 'NOT_FOUND', 'Tidak ditemukan.')
    }
    const wargaDetailMatch = /^\/warga\/([^/]+)$/.exec(path)
    if (wargaDetailMatch && method === 'GET') {
      const found = warga.find((item) => item.id === wargaDetailMatch[1])
      return found
        ? ok(route, { ...withKamarKode(found), riwayat_mutasi: mutasi })
        : errorResponse(route, 404, 'NOT_FOUND', 'Tidak ditemukan.')
    }
    return route.fallback()
  })

  await page.goto('/rooms')
  await expect(page.getByRole('heading', { name: 'Kamar' })).toBeVisible()

  await page.getByRole('button', { name: 'Tambah kamar' }).click()
  const kamarDialog = page.getByRole('dialog')
  await kamarDialog.getByLabel('Kode kamar').fill('A1')
  await kamarDialog.getByLabel('Kapasitas').fill('2')
  await kamarDialog.getByLabel('Keterangan').fill('Dekat pintu')
  await kamarDialog.getByRole('button', { name: 'Tambah kamar' }).click()
  await expect(page.getByRole('row', { name: /A1/ })).toContainText('0 / 2 terisi')
  await expect(page.getByRole('row', { name: /A1/ })).toContainText('Sisa 2 tempat')

  await page.getByRole('button', { name: 'Tambah kamar' }).click()
  await page.getByRole('dialog').getByLabel('Kode kamar').fill('A2')
  await page.getByRole('dialog').getByLabel('Kapasitas').fill('1')
  await page.getByRole('dialog').getByRole('button', { name: 'Tambah kamar' }).click()
  await expect(page.getByRole('row', { name: /A2/ })).toContainText('0 / 1 terisi')

  await page.goto('/residents')
  await expect(page.getByRole('heading', { name: 'Data Warga' })).toBeVisible()
  await expect(page.getByRole('row', { name: /Budi/ })).toContainText('Belum ditempatkan')

  await page.getByRole('button', { name: 'Lihat detail warga Budi' }).click()
  await expect(page.getByRole('heading', { name: 'Detail warga' })).toBeVisible()
  await page.getByRole('button', { name: 'Tempatkan kamar' }).click()
  await expect(page.getByRole('heading', { name: 'Tempatkan warga di kamar' })).toBeVisible()
  await page.getByLabel('Kamar tujuan').selectOption({ label: 'A1 — 0 / 2 terisi (sisa 2)' })
  await page.getByRole('button', { name: 'Tempatkan warga' }).click()
  await expect.poll(() => checkInBodies).toEqual([{ kamar_id: 'k1' }])
  await expect(page.getByRole('row', { name: /Budi/ })).toContainText('A1')

  await page.getByRole('button', { name: 'Lihat detail warga Budi' }).click()
  await expect(page.getByRole('dialog').getByText('A1', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Pindah kamar' }).click()
  await expect(page.getByRole('heading', { name: 'Pindah kamar' })).toBeVisible()
  await page.getByLabel('Kamar tujuan').selectOption({ label: 'A2 — 0 / 1 terisi (sisa 1)' })
  await page.getByRole('button', { name: 'Pindah kamar' }).click()
  await expect(page.getByText('Alasan perpindahan wajib diisi.')).toBeVisible()
  await page.getByLabel('Alasan perpindahan').fill('Dekat jendela')
  await page.getByRole('button', { name: 'Pindah kamar' }).click()
  await expect
    .poll(() => pindahBodies)
    .toEqual([{ kamar_tujuan_id: 'k2', alasan: 'Dekat jendela' }])
  await expect(page.getByRole('row', { name: /Budi/ })).toContainText('A2')

  await page.goto('/rooms')
  await expect(page.getByRole('row', { name: /A2/ })).toContainText('1 / 1 terisi')
  await expect(page.getByRole('row', { name: /A2/ })).toContainText('Penuh')
  await page.getByRole('button', { name: 'Lihat detail kamar A2' }).click()
  await expect(page.getByRole('heading', { name: 'Detail kamar' })).toBeVisible()
  await expect(page.getByText('Budi', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Pindah kamar untuk Budi' }).click()
  await expect(page.getByRole('heading', { name: 'Pindah kamar' })).toBeVisible()
  await expect(page.getByLabel('Kamar tujuan')).not.toContainText('A2')
  await page.getByRole('button', { name: 'Batal' }).click()

  await page.goto('/residents')
  await page.getByRole('button', { name: 'Lihat detail warga Budi' }).click()
  await expect(page.getByText('A1 → A2')).toBeVisible()
  await expect(page.getByText('Dekat jendela')).toBeVisible()
  await expect(page.getByText(/oleh Pengelola Asrama/)).toBeVisible()
  await page.getByRole('button', { name: 'Check-out', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Check-out warga?' })).toBeVisible()
  await page.getByRole('button', { name: 'Check-out warga' }).click()
  await expect.poll(() => checkOutCalls).toBe(1)
  await expect(page.getByRole('row', { name: /Budi/ })).toContainText('Keluar')

  await page.goto('/rooms')
  await expect(page.getByRole('row', { name: /A2/ })).toContainText('0 / 1 terisi')
})

test('error kamar penuh dari server ditampilkan tanpa menutup dialog', async ({ page }) => {
  let checkInBodies = 0
  await setupAuthAndShell(page)
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()

    if (path === '/kamars' && method === 'GET') {
      return ok(route, {
        items: [
          {
            id: 'k1',
            asrama_id: asramaPutra.id,
            kode: 'A1',
            kapasitas: 1,
            keterangan: '',
            is_active: true,
            jumlah_penghuni: 1,
            created_at: '2026-12-29T10:00:00Z',
            updated_at: '2026-12-29T10:00:00Z',
          },
        ],
        meta: { page: 1, per_page: 100, total: 1 },
      })
    }
    if (path === '/warga' && method === 'GET') {
      return ok(route, { items: [makeWarga()], meta: { page: 1, per_page: 10, total: 1 } })
    }
    if (path === '/warga/p1' && method === 'GET') {
      return ok(route, { ...makeWarga(), riwayat_mutasi: [] })
    }
    if (path === '/warga/p1/check-in' && method === 'POST') {
      checkInBodies += 1
      return errorResponse(route, 409, 'CONFLICT', 'Kamar tujuan sudah penuh.')
    }
    return route.fallback()
  })

  await page.goto('/residents')
  await page.getByRole('button', { name: 'Lihat detail warga Budi' }).click()
  await page.getByRole('button', { name: 'Tempatkan kamar' }).click()
  await page.getByLabel('Kamar tujuan').selectOption({ label: 'A1 — 1 / 1 terisi (penuh)' })
  await page.getByRole('button', { name: 'Tempatkan warga' }).click()
  await expect.poll(() => checkInBodies).toBe(1)
  await expect(page.getByText('Kamar tujuan sudah penuh.')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Tempatkan warga di kamar' })).toBeVisible()
})

test('mode baca menyembunyikan aksi tulis kamar dan warga', async ({ page }) => {
  const viewOnly = { can_view: true, can_manage: false, can_import: false, can_export: false }
  await setupAuthAndShell(page, viewOnly)
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()
    if (path === '/kamars' && method === 'GET') {
      return ok(route, {
        items: [
          {
            id: 'k1',
            asrama_id: asramaPutra.id,
            kode: 'A1',
            kapasitas: 2,
            keterangan: '',
            is_active: true,
            jumlah_penghuni: 1,
            created_at: '2026-12-29T10:00:00Z',
            updated_at: '2026-12-29T10:00:00Z',
          },
        ],
        meta: { page: 1, per_page: 100, total: 1 },
      })
    }
    if (path === '/warga' && method === 'GET') {
      return ok(route, {
        items: [makeWarga({ kamar_id: 'k1', kamar_kode: 'A1' })],
        meta: { page: 1, per_page: 10, total: 1 },
      })
    }
    if (path === '/warga/p1' && method === 'GET') {
      return ok(route, {
        ...makeWarga({ kamar_id: 'k1', kamar_kode: 'A1' }),
        riwayat_mutasi: [],
      })
    }
    return route.fallback()
  })

  await page.goto('/rooms')
  await expect(page.getByRole('heading', { name: 'Kamar' })).toBeVisible()
  await expect(page.getByText('Mode baca')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Tambah kamar' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Ubah kamar A1/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Nonaktifkan kamar A1/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Lihat detail kamar A1/ })).toBeVisible()

  await page.goto('/residents')
  await expect(page.getByText('Mode baca')).toBeVisible()
  await page.getByRole('button', { name: 'Lihat detail warga Budi' }).click()
  await expect(page.getByRole('heading', { name: 'Detail warga' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Pindah kamar' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Check-out', exact: true })).toHaveCount(0)
})
