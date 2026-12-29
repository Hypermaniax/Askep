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

type ShellMode = 'export' | 'view' | 'superadmin'

const actions = {
  can_view: true,
  can_manage: true,
  can_import: false,
  can_export: true,
}

const viewOnlyActions = {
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

function validationError(route: Route, field: string, message: string) {
  return route.fulfill({
    status: 422,
    contentType: 'application/json',
    body: JSON.stringify({
      error: {
        code: 'VALIDATION_ERROR',
        message: 'Data yang dikirim tidak valid.',
        details: [{ field, message }],
      },
    }),
  })
}

function makeUser(superAdmin: boolean) {
  return {
    id: 'u-pengelola',
    nama: superAdmin ? 'Super Admin' : 'Pengelola Asrama',
    email: 'pengelola@contoh.com',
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

function menus(aksi: typeof actions | typeof viewOnlyActions) {
  return [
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
      id: 'g-laporan',
      kode: 'grup.laporan_audit',
      label: 'Laporan & Audit',
      path: null,
      ikon: null,
      urutan: 2,
      children: [
        {
          id: 'm-laporan',
          kode: 'laporan',
          label: 'Laporan',
          path: '/reports',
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
  ]
}

async function setupShell(page: Page, mode: ShellMode) {
  const superAdmin = mode === 'superadmin'
  const asramas = superAdmin ? [asramaPutra, asramaPutri] : [asramaPutra]
  const aksi = mode === 'view' ? viewOnlyActions : actions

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
          role_id: 'r1',
          role_nama: superAdmin ? 'Super Admin' : 'Pengelola',
          role_slug: superAdmin ? 'super_admin' : 'pengelola',
        })),
      })
    }
    if (path === '/me/menus') {
      return ok(route, {
        asrama_id: activeId,
        all_asrama: superAdmin && !activeId,
        menus: menus(aksi),
      })
    }
    if (path === '/asramas') return ok(route, asramas)
    return ok(route, null)
  })
}

const penghuniRows = [
  {
    user_id: 'u1',
    nama: 'Ahmad',
    email: 'ahmad@contoh.com',
    no_hp: '081234567890',
    asal_daerah: 'Batam',
    jenis_kelamin: 'L',
    status_pelajar: 'mahasiswa',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    kamar_id: 'k1',
    kamar_kode: 'A1',
    status: 'active',
    check_in_at: '2026-12-01T02:00:00Z',
    check_out_at: null,
  },
  {
    user_id: 'u2',
    nama: 'Budi',
    email: 'budi@contoh.com',
    no_hp: '081298765432',
    asal_daerah: 'Tanjungpinang',
    jenis_kelamin: 'L',
    status_pelajar: 'pelajar',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    kamar_id: 'k2',
    kamar_kode: 'A2',
    status: 'moved_out',
    check_in_at: '2026-01-01T02:00:00Z',
    check_out_at: '2026-11-30T02:00:00Z',
  },
  {
    user_id: 'u3',
    nama: 'Citra',
    email: 'citra@contoh.com',
    no_hp: '081277788899',
    asal_daerah: 'Bintan',
    jenis_kelamin: 'P',
    status_pelajar: 'mahasiswa',
    asrama_id: asramaPutri.id,
    asrama_nama: asramaPutri.nama,
    kamar_id: 'k3',
    kamar_kode: 'B1',
    status: 'active',
    check_in_at: '2026-12-02T02:00:00Z',
    check_out_at: null,
  },
]

function buildPenghuniReport(request: Request) {
  const url = new URL(request.url())
  const activeId = request.headers()['x-asrama-id'] ?? null
  const status = url.searchParams.get('status') ?? ''
  const periode = url.searchParams.get('periode') ?? ''
  const scoped = activeId
    ? penghuniRows.filter((row) => row.asrama_id === activeId)
    : [...penghuniRows]
  const filtered = scoped
    .filter((row) => !status || row.status === status)
    .filter(() => periode !== '2020-01')
  const asrama = activeId ? (activeId === asramaPutra.id ? asramaPutra : asramaPutri) : null
  return {
    jenis: 'penghuni',
    lingkup: activeId ? 'asrama' : 'semua_asrama',
    ...(asrama ? { asrama: { id: asrama.id, nama: asrama.nama } } : {}),
    filter: {
      ...(periode ? { periode } : {}),
      ...(status ? { status } : {}),
    },
    dibuat_pada: '2026-12-30T02:00:00Z',
    ringkasan: {
      total: filtered.length,
      aktif: filtered.filter((row) => row.status === 'active').length,
      moved_out: filtered.filter((row) => row.status === 'moved_out').length,
    },
    daftar: filtered,
  }
}

function buildKeuanganReport(request: Request) {
  const activeId = request.headers()['x-asrama-id'] ?? null
  const asrama =
    activeId === asramaPutri.id
      ? asramaPutri
      : activeId === asramaPutra.id || !activeId
        ? asramaPutra
        : null
  return {
    jenis: 'keuangan',
    lingkup: activeId ? 'asrama' : 'semua_asrama',
    ...(activeId && asrama ? { asrama: { id: asrama.id, nama: asrama.nama } } : {}),
    filter: {},
    dibuat_pada: '2026-12-30T02:00:00Z',
    ringkasan: {
      total_tagihan: 425000,
      total_terbayar: 150000,
      total_belum_lunas: 275000,
      jumlah_tagihan: 4,
      jumlah_tagihan_lunas: 1,
      jumlah_tagihan_belum_lunas: 3,
      status_verifikasi: [
        { status: 'pending', jumlah: 2, nominal: 225000 },
        { status: 'verified', jumlah: 1, nominal: 150000 },
        { status: 'rejected', jumlah: 1, nominal: 50000 },
      ],
    },
    daftar_tagihan: [
      {
        tagihan_id: 'tg1',
        asrama_id: asramaPutra.id,
        asrama_nama: asramaPutra.nama,
        penghuni_id: 'u1',
        nama_penghuni: 'Ahmad',
        kamar_kode: 'A1',
        periode: '2026-12',
        nominal: 250000,
        jatuh_tempo: '2026-12-10',
        status: 'unpaid',
      },
    ],
    daftar_pembayaran: [],
  }
}

function buildTamuReport(request: Request) {
  const url = new URL(request.url())
  const activeId = request.headers()['x-asrama-id'] ?? null
  const tanggalDari = url.searchParams.get('tanggal_dari') ?? ''
  const tanggalSampai = url.searchParams.get('tanggal_sampai') ?? ''
  return {
    jenis: 'tamu',
    lingkup: activeId ? 'asrama' : 'semua_asrama',
    ...(activeId ? { asrama: { id: asramaPutra.id, nama: asramaPutra.nama } } : {}),
    filter: {
      ...(tanggalDari ? { tanggal_dari: tanggalDari } : {}),
      ...(tanggalSampai ? { tanggal_sampai: tanggalSampai } : {}),
    },
    dibuat_pada: '2026-12-30T02:00:00Z',
    ringkasan: { total_tamu: 1, masih_di_dalam: 1, sudah_keluar: 0 },
    daftar: [
      {
        id: 't1',
        asrama_id: asramaPutra.id,
        asrama_nama: asramaPutra.nama,
        nama: 'Andi',
        no_hp: '081234567890',
        asal: 'Batam',
        tujuan: 'Mengantar barang',
        warga_dituju: 'Ahmad',
        waktu_masuk: '2026-12-10T02:00:00Z',
        waktu_keluar: null,
        catatan: '',
      },
    ],
  }
}

function buildEmptyReport(jenis: string) {
  if (jenis === 'inventaris') {
    return {
      jenis,
      lingkup: 'asrama',
      filter: {},
      dibuat_pada: '2026-12-30T02:00:00Z',
      ringkasan: { total_item: 0, baik: 0, rusak_ringan: 0, rusak_berat: 0, jumlah_baris: 0 },
      daftar: [],
    }
  }
  if (jenis === 'absensi') {
    return {
      jenis,
      lingkup: 'asrama',
      filter: {},
      dibuat_pada: '2026-12-30T02:00:00Z',
      ringkasan: {
        jumlah_kegiatan: 0,
        total_hadir: 0,
        total_izin: 0,
        total_sakit: 0,
        total_alpa: 0,
        total_absensi: 0,
      },
      rekap: [],
      daftar_hadir: [],
    }
  }
  return {
    jenis,
    lingkup: 'asrama',
    filter: {},
    dibuat_pada: '2026-12-30T02:00:00Z',
    ringkasan: { total: 0, aktif: 0, moved_out: 0 },
    daftar: [],
  }
}

type MockLaporan = {
  reportRequests: string[]
  exportRequests: Array<{ url: string; header: string | undefined }>
}

async function mockLaporanApi(page: Page): Promise<MockLaporan> {
  const reportRequests: string[] = []
  const exportRequests: Array<{ url: string; header: string | undefined }> = []

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')

    if (path === '/laporan/penghuni') {
      reportRequests.push(`${url.pathname}${url.search}`)
      if (url.searchParams.get('periode') === '2026-12') {
        return validationError(route, 'periode', 'Periode laporan sedang dikunci.')
      }
      return ok(route, buildPenghuniReport(request))
    }
    if (path === '/laporan/keuangan') {
      reportRequests.push(`${url.pathname}${url.search}`)
      return ok(route, buildKeuanganReport(request))
    }
    if (path === '/laporan/tamu') {
      reportRequests.push(`${url.pathname}${url.search}`)
      return ok(route, buildTamuReport(request))
    }

    const exportMatch = /^\/laporan\/(penghuni|keuangan|inventaris|absensi|tamu)\/export$/.exec(
      path,
    )
    if (exportMatch) {
      const jenis = exportMatch[1]
      const format = url.searchParams.get('format') ?? 'csv'
      const activeId = request.headers()['x-asrama-id']
      exportRequests.push({
        url: `${url.pathname}${url.search}`,
        header: activeId,
      })
      const contentType =
        format === 'xlsx'
          ? 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
          : format === 'pdf'
            ? 'application/pdf'
            : 'text/csv; charset=utf-8'
      const body =
        format === 'pdf'
          ? Buffer.from('%PDF-1.4\n%%EOF')
          : format === 'xlsx'
            ? Buffer.from('xlsx')
            : 'judul\nlaporan\n'
      const filename = `laporan-${jenis}-${activeId ? 'asrama' : 'semua-asrama'}.${format}`
      return route.fulfill({
        status: 200,
        contentType,
        headers: {
          'Content-Disposition': `attachment; filename="${filename}"`,
          'Cache-Control': 'no-store',
        },
        body,
      })
    }

    const reportMatch = /^\/laporan\/(inventaris|absensi)$/.exec(path)
    if (reportMatch) {
      return ok(route, buildEmptyReport(reportMatch[1]))
    }

    return route.fallback()
  })

  return { reportRequests, exportRequests }
}

test('pengelola memfilter, melihat state kosong, dan mengunduh laporan', async ({ page }) => {
  await setupShell(page, 'export')
  const { reportRequests, exportRequests } = await mockLaporanApi(page)

  await page.goto('/reports')
  await expect(page.getByRole('heading', { name: 'Laporan', exact: true })).toBeVisible()
  await expect(page.getByText('Asrama aktif: Asrama Putra')).toBeVisible()
  await expect(page.getByText('Total penghuni')).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Ahmad', exact: true })).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Budi', exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Unduh Excel (.xlsx)' })).toBeEnabled()
  expect(reportRequests.at(-1)).toBe('/api/v1/laporan/penghuni')

  await page.getByLabel('Status penghuni').selectOption('active')
  await expect.poll(() => reportRequests.at(-1)).toBe('/api/v1/laporan/penghuni?status=active')
  await expect(page.getByRole('cell', { name: 'Ahmad', exact: true })).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Budi', exact: true })).toHaveCount(0)

  await page.getByLabel('Periode').fill('2020-01')
  await expect
    .poll(() => reportRequests.at(-1))
    .toBe('/api/v1/laporan/penghuni?periode=2020-01&status=active')
  await expect(page.getByText('Belum ada data laporan')).toBeVisible()

  await page.getByRole('button', { name: 'Reset filter' }).click()
  await expect(page).toHaveURL(/\/reports$/)
  await expect(page.getByRole('cell', { name: 'Budi', exact: true })).toBeVisible()

  const downloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Unduh PDF (.pdf)' }).click()
  const download = await downloadPromise
  expect(download.suggestedFilename()).toBe('laporan-penghuni-asrama.pdf')
  expect(exportRequests.at(-1)).toEqual({
    url: '/api/v1/laporan/penghuni/export?format=pdf',
    header: asramaPutra.id,
  })
  await expect(page.getByText('Berkas laporan-penghuni-asrama.pdf berhasil diunduh.')).toBeVisible()

  await page.getByLabel('Jenis laporan').selectOption('keuangan')
  await expect(page.getByText('Total tagihan')).toBeVisible()
  await expect(page.getByText('Rp425.000').first()).toBeVisible()
  expect(reportRequests.at(-1)).toBe('/api/v1/laporan/keuangan')
  await expect(page.getByLabel('Periode')).toHaveValue('')
  await expect(page).toHaveURL(/\/reports\?jenis=keuangan$/)
})

test('mode baca menyembunyikan tombol unduh laporan', async ({ page }) => {
  await setupShell(page, 'view')
  await mockLaporanApi(page)

  await page.goto('/reports')
  await expect(page.getByRole('heading', { name: 'Laporan', exact: true })).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Ahmad', exact: true })).toBeVisible()
  await expect(page.getByText('Mode baca laporan')).toBeVisible()
  await expect(page.getByRole('button', { name: /Unduh/ })).toHaveCount(0)
})

test('Super Admin memilih Semua Asrama atau asrama sebelum mengunduh', async ({ page }) => {
  await setupShell(page, 'superadmin')
  const { exportRequests } = await mockLaporanApi(page)

  await page.goto('/reports')
  await expect(page.getByRole('heading', { name: 'Laporan', exact: true })).toBeVisible()
  await expect(page.getByText('Mode Semua Asrama')).toBeVisible()
  await expect(
    page.locator('[data-slot="badge"]').filter({ hasText: 'Semua Asrama' }),
  ).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Ahmad', exact: true })).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Citra', exact: true })).toBeVisible()

  const allDownloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Unduh CSV (.csv)' }).click()
  const allDownload = await allDownloadPromise
  expect(allDownload.suggestedFilename()).toBe('laporan-penghuni-semua-asrama.csv')
  expect(exportRequests.at(-1)).toEqual({
    url: '/api/v1/laporan/penghuni/export?format=csv',
    header: undefined,
  })

  await page.getByLabel('Asrama aktif').selectOption(asramaPutra.id)
  await expect(page.getByText('Asrama aktif: Asrama Putra')).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Ahmad', exact: true })).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Citra', exact: true })).toHaveCount(0)

  const asramaDownloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Unduh PDF (.pdf)' }).click()
  const asramaDownload = await asramaDownloadPromise
  expect(asramaDownload.suggestedFilename()).toBe('laporan-penghuni-asrama.pdf')
  expect(exportRequests.at(-1)).toEqual({
    url: '/api/v1/laporan/penghuni/export?format=pdf',
    header: asramaPutra.id,
  })
})

test('validasi klien dan error 422 server tampil di field tanpa memuat laporan', async ({
  page,
}) => {
  await setupShell(page, 'export')
  const { reportRequests } = await mockLaporanApi(page)

  await page.goto('/reports')
  await expect(page.getByText('Total penghuni')).toBeVisible()

  await page.getByLabel('Periode').fill('2026-12')
  await expect(page.getByText('Filter laporan tidak valid')).toBeVisible()
  await expect(page.getByText('Periode laporan sedang dikunci.').first()).toBeVisible()
  await expect(page.getByLabel('Periode')).toHaveAttribute('aria-invalid', 'true')
  await expect(page.getByRole('button', { name: 'Unduh Excel (.xlsx)' })).toBeDisabled()

  await page.getByLabel('Periode').fill('')
  await expect(page.getByText('Periode laporan sedang dikunci.')).toHaveCount(0)
  await expect(page.getByText('Total penghuni')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Unduh Excel (.xlsx)' })).toBeEnabled()

  await page.getByLabel('Jenis laporan').selectOption('tamu')
  await expect(page.getByText('Total tamu')).toBeVisible()
  await page.getByLabel('Dari tanggal').fill('2026-12-10')
  await expect
    .poll(() => reportRequests.at(-1))
    .toBe('/api/v1/laporan/tamu?tanggal_dari=2026-12-10')

  const requestCount = reportRequests.length
  await page.getByLabel('Sampai tanggal').fill('2026-12-09')
  await expect(page.getByText('Filter laporan tidak valid')).toBeVisible()
  await expect(page.getByText('Tanggal akhir tidak boleh sebelum tanggal awal.')).toBeVisible()
  await expect(page.getByLabel('Sampai tanggal')).toHaveAttribute('aria-invalid', 'true')
  expect(reportRequests.length).toBe(requestCount)

  await page.getByLabel('Sampai tanggal').fill('2026-12-11')
  await expect
    .poll(() => reportRequests.at(-1))
    .toBe('/api/v1/laporan/tamu?tanggal_dari=2026-12-10&tanggal_sampai=2026-12-11')
  await expect(page.getByText('Filter laporan tidak valid')).toHaveCount(0)
  await expect(page.getByText('Total tamu')).toBeVisible()
})
