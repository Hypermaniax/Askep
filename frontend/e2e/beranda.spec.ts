import { expect, test, type Page, type Route } from '@playwright/test'

const beritaItems = [
  {
    id: 'b1',
    judul: 'Kegiatan Bakti Sosial',
    slug: 'kegiatan-bakti-sosial',
    ringkasan: 'Ringkasan kegiatan bakti sosial.',
    isi: '<script>alert(1)</script> Isi berita yang aman ditampilkan sebagai teks.',
    kategori: 'Kegiatan',
    asrama_nama: 'Asrama Putra',
    asrama_jenis: 'putra',
    published_at: '2026-12-29T01:00:00Z',
    cover_url: null,
  },
  {
    id: 'b2',
    judul: 'Prestasi Penghuni',
    slug: 'prestasi-penghuni',
    ringkasan: 'Ringkasan prestasi penghuni.',
    isi: 'Isi berita prestasi.',
    kategori: 'Prestasi',
    asrama_nama: 'Asrama Putri',
    asrama_jenis: 'putri',
    published_at: '2026-12-28T03:00:00Z',
    cover_url: null,
  },
]

const kegiatanItems = [
  {
    id: 'k1',
    asrama_nama: 'Asrama Putra',
    nama: 'Yasinan Rutin',
    deskripsi: 'Kegiatan rutin.',
    tanggal: '2026-12-30',
    waktu_mulai: '19:30',
    waktu_selesai: '21:00',
    lokasi: 'Musala Asrama',
    cover_url: null,
  },
]

const filterOptions = {
  kategori: ['Kegiatan', 'Prestasi'],
  asrama: [{ id: 'a1', nama: 'Asrama Putra', jenis: 'putra' }],
}

function ok(route: Route, data: unknown) {
  return route.fulfill({
    status: 200,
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

async function mockPublicApi(page: Page, options: { empty?: boolean; fail?: boolean } = {}) {
  await page.route('**/api/v1/public/**', async (route) => {
    const requestUrl = new URL(route.request().url())
    if (options.fail) {
      return errorResponse(route, 500, 'INTERNAL_ERROR', 'Terjadi kesalahan pada server.')
    }
    if (requestUrl.pathname.endsWith('/public/berita/opsi-filter')) {
      return ok(route, filterOptions)
    }
    if (requestUrl.pathname.endsWith('/public/berita')) {
      const pageNumber = Number(requestUrl.searchParams.get('page') ?? '1')
      const perPage = Number(requestUrl.searchParams.get('per_page') ?? '9')
      const kategori = requestUrl.searchParams.get('kategori')
      const asramaId = requestUrl.searchParams.get('asrama_id')
      let items = options.empty ? [] : beritaItems
      if (kategori) {
        items = items.filter((item) => item.kategori.toLowerCase() === kategori.toLowerCase())
      }
      if (asramaId) {
        items = items.filter(() => asramaId === 'a1')
      }
      if (perPage === 3) {
        items = items.slice(0, 3)
      } else if (pageNumber > 1) {
        items = []
      }
      const total = options.empty ? 0 : kategori ? items.length : 10
      return ok(route, {
        items,
        meta: { page: pageNumber, per_page: perPage, total },
      })
    }
    const detailMatch = /\/public\/berita\/([^/]+)$/.exec(requestUrl.pathname)
    if (detailMatch) {
      const slug = decodeURIComponent(detailMatch[1]!)
      if (slug === 'draft-rahasia') {
        return errorResponse(route, 404, 'NOT_FOUND', 'Berita tidak ditemukan.')
      }
      const item = beritaItems.find((entry) => entry.slug === slug)
      if (!item) {
        return errorResponse(route, 404, 'NOT_FOUND', 'Berita tidak ditemukan.')
      }
      return ok(route, item)
    }
    if (requestUrl.pathname.endsWith('/public/kegiatan')) {
      const items = options.empty ? [] : kegiatanItems
      return ok(route, {
        items,
        meta: { page: 1, per_page: 6, total: items.length },
      })
    }
    return errorResponse(route, 404, 'NOT_FOUND', 'Tidak ditemukan.')
  })
}

test('alur publik beranda → berita → detail → kegiatan', async ({ page }) => {
  await mockPublicApi(page)
  let dialogOpened = false
  page.on('dialog', async (dialog) => {
    dialogOpened = true
    await dialog.dismiss()
  })

  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1, name: 'ASKEP' })).toBeVisible()
  await expect(page.getByRole('banner').getByRole('link', { name: 'Masuk' })).toHaveAttribute(
    'href',
    '/masuk',
  )
  await expect(page.getByRole('banner').getByRole('link', { name: 'Daftar' })).toHaveAttribute(
    'href',
    '/daftar',
  )
  await expect(page.getByRole('link', { name: 'Kegiatan Bakti Sosial' })).toBeVisible()
  await expect(page.getByText('19:30–21:00 WIB')).toBeVisible()
  await expect(page.getByText('Musala Asrama')).toBeVisible()
  await expect(page).toHaveTitle('Askep — Manajemen Asrama Kepulauan Riau')

  await page.getByRole('link', { name: 'Lihat semua berita' }).click()
  await expect(page).toHaveURL(/\/berita$/)
  await expect(page.getByRole('heading', { level: 1, name: 'Berita' })).toBeVisible()
  await expect(page.getByText('Menampilkan 2 dari 10 berita')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Halaman berikutnya' })).toBeVisible()

  await page.getByLabel('Kategori').selectOption('Kegiatan')
  await expect(page).toHaveURL(/kategori=Kegiatan/)
  await expect(page.getByText('Menampilkan 1 dari 1 berita')).toBeVisible()

  await page.getByRole('link', { name: /Kegiatan Bakti Sosial/ }).click()
  await expect(page).toHaveURL(/\/berita\/kegiatan-bakti-sosial$/)
  await expect(page.getByRole('heading', { level: 1, name: 'Kegiatan Bakti Sosial' })).toBeVisible()
  await expect(
    page.getByText('<script>alert(1)</script> Isi berita yang aman ditampilkan sebagai teks.'),
  ).toBeVisible()
  expect(dialogOpened).toBe(false)

  await page.getByRole('link', { name: 'Kembali ke daftar berita' }).click()
  await expect(page).toHaveURL(/\/berita$/)
  await page.goto('/kegiatan')
  await expect(page.getByRole('heading', { level: 1, name: 'Agenda Kegiatan' })).toBeVisible()
  await expect(page.getByText('Yasinan Rutin')).toBeVisible()
})

test('marquee berjalan penuh dan menghormati reduced motion', async ({ page }) => {
  await mockPublicApi(page)
  await page.goto('/')
  const track = page.getByTestId('marquee-track')
  await expect(track).toHaveCSS('animation-name', 'marquee')
  await expect(page.getByRole('button', { name: /teks berjalan/ })).toHaveCount(0)

  await page.emulateMedia({ reducedMotion: 'reduce' })
  await expect
    .poll(() => track.evaluate((element) => getComputedStyle(element).animationName))
    .toBe('none')
  await expect(page.getByTestId('marquee-track-second')).toBeHidden()
  await expect(track).toContainText('BERITA')
})

test('state 404 draft dan empty/error state publik', async ({ page }) => {
  await mockPublicApi(page, { empty: true })
  await page.goto('/berita')
  await expect(page.getByText('Belum ada berita terbit')).toBeVisible()
  await page.goto('/kegiatan')
  await expect(page.getByText('Belum ada kegiatan mendatang')).toBeVisible()
  await page.goto('/berita/draft-rahasia')
  await expect(page.getByText('Berita tidak ditemukan')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Kembali ke daftar berita' })).toHaveAttribute(
    'href',
    '/berita',
  )
})

test('error jaringan menampilkan alert dan tombol coba lagi', async ({ page }) => {
  await mockPublicApi(page, { fail: true })
  await page.goto('/')
  await expect(page.locator('[data-slot="alert-title"]').first()).toHaveText('Gagal memuat data')
  await expect(page.getByRole('button', { name: 'Coba lagi' }).first()).toBeVisible()
})

test('tampilan mobile tidak menimbulkan scroll horizontal', async ({ page }) => {
  await mockPublicApi(page)
  await page.setViewportSize({ width: 375, height: 812 })
  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1, name: 'ASKEP' })).toBeVisible()
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth > window.innerWidth + 1,
  )
  expect(overflow).toBe(false)
})
