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

type UserMock = {
  id: string
  nama: string
  email: string
  no_hp: string
  jenis_kelamin: string
  asal_daerah: string
  status_pelajar: string
  is_active: boolean
  is_super_admin: boolean
  created_at: string
  updated_at: string
}

function makeUser(overrides: Partial<UserMock> = {}): UserMock {
  return {
    id: 'u1',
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
    ...overrides,
  }
}

type PaymentMock = {
  id: string
  tagihan_id: string
  asrama_id: string
  asrama_nama: string
  penghuni_id: string
  user_id: string
  user_nama: string
  user_email: string
  kamar_kode: string
  periode: string
  nominal: number
  jatuh_tempo: string
  tagihan_status: 'unpaid' | 'pending_verification' | 'paid'
  status: 'pending' | 'verified' | 'rejected'
  catatan: string
  catatan_verifikasi: string | null
  nama_asli: string
  mime: string
  ukuran_bytes: number
  verified_by: string | null
  verified_at: string | null
  created_at: string
  updated_at: string
  download_url: string
}

type BillMock = {
  id: string
  asrama_id: string
  asrama_nama: string
  penghuni_id: string
  user_id: string
  user_nama: string
  user_email: string
  kamar_kode: string
  periode: string
  nominal: number
  jatuh_tempo: string
  status: 'unpaid' | 'pending_verification' | 'paid'
  created_at: string
  updated_at: string
  pembayaran: Array<
    Omit<
      PaymentMock,
      | 'tagihan_id'
      | 'asrama_id'
      | 'asrama_nama'
      | 'penghuni_id'
      | 'user_id'
      | 'user_nama'
      | 'user_email'
      | 'kamar_kode'
      | 'periode'
      | 'jatuh_tempo'
      | 'tagihan_status'
    >
  >
}

function ok(route: Route, data: unknown, status = 200) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify({ data }),
  })
}

function makePayment(overrides: Partial<PaymentMock> = {}): PaymentMock {
  return {
    id: 'pay1',
    tagihan_id: 'p1',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    penghuni_id: 'h1',
    user_id: 'u1',
    user_nama: 'Budi',
    user_email: 'budi@contoh.com',
    kamar_kode: 'A1',
    periode: '2026-12',
    nominal: 250000,
    jatuh_tempo: '2026-12-10',
    tagihan_status: 'pending_verification',
    status: 'pending',
    catatan: 'Transfer BCA',
    catatan_verifikasi: null,
    nama_asli: 'bukti.pdf',
    mime: 'application/pdf',
    ukuran_bytes: 1024,
    verified_by: null,
    verified_at: null,
    created_at: '2026-12-29T10:00:00Z',
    updated_at: '2026-12-29T10:00:00Z',
    download_url: '/api/v1/pembayaran/pay1/bukti',
    ...overrides,
  }
}

function toSummary(payment: PaymentMock) {
  return {
    id: payment.id,
    nominal: payment.nominal,
    status: payment.status,
    catatan: payment.catatan,
    catatan_verifikasi: payment.catatan_verifikasi,
    nama_asli: payment.nama_asli,
    mime: payment.mime,
    ukuran_bytes: payment.ukuran_bytes,
    verified_by: payment.verified_by,
    verified_at: payment.verified_at,
    created_at: payment.created_at,
    updated_at: payment.updated_at,
    download_url: payment.download_url,
  }
}

function makeBill(overrides: Partial<BillMock> = {}): BillMock {
  return {
    id: 'p1',
    asrama_id: asramaPutra.id,
    asrama_nama: asramaPutra.nama,
    penghuni_id: 'h1',
    user_id: 'u1',
    user_nama: 'Budi',
    user_email: 'budi@contoh.com',
    kamar_kode: 'A1',
    periode: '2026-12',
    nominal: 250000,
    jatuh_tempo: '2026-12-10',
    status: 'unpaid',
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
    pembayaran: [],
    ...overrides,
  }
}

async function setupShell(
  page: Page,
  options: {
    role: 'warga' | 'pengelola'
    tagihanActions?: typeof allActions
    pembayaranActions?: typeof allActions | null
  },
) {
  const { role, tagihanActions = viewOnly, pembayaranActions = null } = options
  const user =
    role === 'warga' ? makeUser() : makeUser({ id: 'u-pengelola', nama: 'Pengelola Asrama' })

  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    if (path === '/me') return ok(route, user)
    if (path === '/me/asramas') {
      return ok(route, {
        is_super_admin: false,
        asramas: [
          {
            id: asramaPutra.id,
            nama: asramaPutra.nama,
            jenis: asramaPutra.jenis,
            role_id: 'r1',
            role_nama: role === 'warga' ? 'Warga' : 'Pengelola',
            role_slug: role,
          },
        ],
      })
    }
    if (path === '/me/menus') {
      const children = [
        {
          id: 'm-tagihan',
          kode: 'keuangan.tagihan',
          label: 'Tagihan',
          path: '/finance/bills',
          ikon: null,
          urutan: 1,
          aksi: tagihanActions,
        },
      ]
      if (pembayaranActions) {
        children.push({
          id: 'm-pembayaran',
          kode: 'keuangan.pembayaran',
          label: 'Pembayaran',
          path: '/finance/payments',
          ikon: null,
          urutan: 2,
          aksi: pembayaranActions,
        })
      }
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
            id: 'g-keuangan',
            kode: 'grup.keuangan',
            label: 'Keuangan',
            path: null,
            ikon: null,
            urutan: 2,
            children,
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
    return route.fallback()
  })
}

test('warga melihat tagihan, riwayat penolakan, upload bukti, dan memfilter periode', async ({
  page,
}) => {
  const rejectedPayment = makePayment({
    id: 'pay0',
    status: 'rejected',
    tagihan_status: 'unpaid',
    catatan: 'Transfer bank',
    catatan_verifikasi: 'Nominal tidak sesuai',
    nama_asli: 'lama.pdf',
    created_at: '2026-12-05T10:00:00Z',
  })
  const paidBill = makeBill({
    id: 'p2',
    periode: '2026-11',
    status: 'paid',
    pembayaran: [],
  })
  let bills: BillMock[] = [makeBill({ pembayaran: [toSummary(rejectedPayment)] }), paidBill]
  let uploadBody = ''
  let uploaded = false

  await setupShell(page, { role: 'warga' })
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()
    if (path === '/tagihan' && method === 'GET') {
      const periode = url.searchParams.get('periode') ?? ''
      const filtered = bills.filter((bill) => (periode ? bill.periode === periode : true))
      return ok(route, {
        items: filtered,
        meta: { page: 1, per_page: 10, total: filtered.length },
      })
    }
    if (path === '/tagihan/p1/pembayaran' && method === 'POST') {
      uploadBody = request.postData() ?? ''
      uploaded = true
      const payment = makePayment({ id: 'pay1', catatan: 'Transfer BCA' })
      bills = bills.map((bill) =>
        bill.id === 'p1'
          ? {
              ...bill,
              status: 'pending_verification' as const,
              pembayaran: [toSummary(payment), ...bill.pembayaran],
            }
          : bill,
      )
      return ok(route, payment, 201)
    }
    return route.fallback()
  })

  await page.goto('/finance/bills')
  await expect(page.getByRole('heading', { name: 'Tagihan' })).toBeVisible()
  await expect(page.getByText('Periode 2026-12')).toBeVisible()
  await expect(page.getByText('Alasan penolakan')).toBeVisible()
  await expect(page.getByText('Nominal tidak sesuai')).toBeVisible()

  await page.getByRole('button', { name: 'Upload bukti pembayaran' }).click()
  await expect(page.getByRole('heading', { name: 'Upload bukti pembayaran' })).toBeVisible()
  await page.getByRole('button', { name: 'Kirim bukti pembayaran' }).click()
  await expect(page.getByText('Bukti pembayaran wajib diunggah.')).toBeVisible()
  const uploadDialog = page.getByRole('dialog')
  await uploadDialog.locator('#upload-bukti-file').setInputFiles({
    name: 'bukti.pdf',
    mimeType: 'application/pdf',
    buffer: Buffer.from('%PDF-1.4 test'),
  })
  await uploadDialog.getByLabel('Catatan (opsional)').fill('Transfer BCA')
  await page.getByRole('button', { name: 'Kirim bukti pembayaran' }).click()
  await expect.poll(() => uploaded).toBe(true)
  expect(uploadBody).toContain('bukti.pdf')
  expect(uploadBody).toContain('Transfer BCA')
  await expect(page.getByRole('heading', { name: 'Upload bukti pembayaran' })).toHaveCount(0)
  await expect(page.getByText('Bukti pembayaran terkirim')).toBeVisible()
  await expect(page.getByText('Menunggu verifikasi').first()).toBeVisible()
  await expect(page.getByRole('button', { name: 'Upload bukti pembayaran' })).toHaveCount(0)

  await page.getByLabel('Filter periode').fill('2026-11')
  await expect(page).toHaveURL(/periode=2026-11/)
  await expect(page.getByText('Periode 2026-11')).toBeVisible()
  await expect(page.getByText('Periode 2026-12')).toHaveCount(0)

  await page.goto('/finance/payments')
  await expect(page.getByText('Tanpa izin').first()).toBeVisible()
})

test('pengelola memfilter tagihan, memverifikasi, dan menolak pembayaran dengan catatan', async ({
  page,
}) => {
  let bills = [
    makeBill(),
    makeBill({
      id: 'p2',
      user_id: 'u2',
      user_nama: 'Sari',
      user_email: 'sari@contoh.com',
      periode: '2026-11',
      status: 'pending_verification',
    }),
  ]
  let payments = [
    makePayment({ id: 'pay1', tagihan_id: 'p1', user_id: 'u1', user_nama: 'Budi' }),
    makePayment({
      id: 'pay2',
      tagihan_id: 'p2',
      user_id: 'u2',
      user_nama: 'Sari',
      user_email: 'sari@contoh.com',
      periode: '2026-11',
      created_at: '2026-11-29T10:00:00Z',
    }),
  ]
  let verifyCalls: string[] = []
  let rejectBody: Record<string, string> | null = null
  let downloadRequested = false

  await setupShell(page, {
    role: 'pengelola',
    tagihanActions: allActions,
    pembayaranActions: allActions,
  })
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    const method = request.method()
    if (path === '/tagihan' && method === 'GET') {
      const status = url.searchParams.get('status') ?? ''
      const periode = url.searchParams.get('periode') ?? ''
      const warga = (url.searchParams.get('warga') ?? '').toLowerCase()
      const filtered = bills.filter(
        (bill) =>
          (!status || bill.status === status) &&
          (!periode || bill.periode === periode) &&
          (!warga ||
            bill.user_nama.toLowerCase().includes(warga) ||
            bill.user_email.toLowerCase().includes(warga)),
      )
      return ok(route, {
        items: filtered,
        meta: { page: 1, per_page: 10, total: filtered.length },
      })
    }
    if (path === '/pembayaran' && method === 'GET') {
      const status = url.searchParams.get('status') ?? 'pending'
      const filtered = payments.filter((payment) => payment.status === status)
      return ok(route, {
        items: filtered,
        meta: { page: 1, per_page: 10, total: filtered.length },
      })
    }
    if (path === '/pembayaran/pay1/bukti' && method === 'GET') {
      downloadRequested = true
      return route.fulfill({
        status: 200,
        contentType: 'application/pdf',
        body: '%PDF-1.4 test',
      })
    }
    if (path === '/pembayaran/pay1/verify' && method === 'POST') {
      verifyCalls = [...verifyCalls, 'pay1']
      payments = payments.map((payment) =>
        payment.id === 'pay1' ? { ...payment, status: 'verified' as const } : payment,
      )
      bills = bills.map((bill) => (bill.id === 'p1' ? { ...bill, status: 'paid' as const } : bill))
      return ok(
        route,
        payments.find((payment) => payment.id === 'pay1'),
      )
    }
    if (path === '/pembayaran/pay2/reject' && method === 'POST') {
      rejectBody = request.postDataJSON() as Record<string, string>
      payments = payments.map((payment) =>
        payment.id === 'pay2'
          ? {
              ...payment,
              status: 'rejected' as const,
              catatan_verifikasi: rejectBody?.catatan ?? '',
            }
          : payment,
      )
      bills = bills.map((bill) =>
        bill.id === 'p2' ? { ...bill, status: 'unpaid' as const } : bill,
      )
      return ok(
        route,
        payments.find((payment) => payment.id === 'pay2'),
      )
    }
    return route.fallback()
  })

  await page.goto('/finance/bills')
  await expect(page.getByRole('heading', { name: 'Tagihan' })).toBeVisible()
  await expect(page.getByRole('row', { name: /Budi/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Sari/ })).toBeVisible()

  await page.getByLabel('Filter status').selectOption('unpaid')
  await expect(page).toHaveURL(/status=unpaid/)
  await expect(page.getByRole('row', { name: /Budi/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Sari/ })).toHaveCount(0)
  await page.getByRole('button', { name: /Lihat detail tagihan Budi periode 2026-12/ }).click()
  await expect(page.getByRole('heading', { name: 'Detail tagihan' })).toBeVisible()
  await expect(page.getByRole('dialog').getByText('Rp250.000')).toBeVisible()
  await page.getByRole('button', { name: 'Tutup', exact: true }).click()

  await page.goto('/finance/payments')
  await expect(page.getByRole('heading', { name: 'Pembayaran' })).toBeVisible()
  await expect(page.getByRole('row', { name: /Budi/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Sari/ })).toBeVisible()

  await page.getByRole('button', { name: /Lihat detail pembayaran Budi periode 2026-12/ }).click()
  await expect(page.getByRole('heading', { name: 'Detail pembayaran' })).toBeVisible()
  await page.getByRole('button', { name: 'Unduh bukti' }).click()
  await expect.poll(() => downloadRequested).toBe(true)
  await page.getByRole('button', { name: 'Verifikasi', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Verifikasi pembayaran?' })).toBeVisible()
  await page.getByRole('button', { name: 'Verifikasi pembayaran' }).click()
  await expect.poll(() => verifyCalls).toEqual(['pay1'])
  await expect(page.getByText('Pembayaran diproses')).toBeVisible()
  await expect(page.getByRole('row', { name: /Budi/ })).toHaveCount(0)
  await expect(page.getByRole('row', { name: /Sari/ })).toBeVisible()

  await page.getByRole('button', { name: /Lihat detail pembayaran Sari periode 2026-11/ }).click()
  await page.getByRole('button', { name: 'Tolak', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Tolak pembayaran?' })).toBeVisible()
  await page.getByRole('button', { name: 'Tolak pembayaran' }).click()
  await expect(page.getByText('Catatan penolakan wajib diisi.')).toBeVisible()
  await page.getByLabel('Catatan penolakan').fill('Nominal tidak sesuai')
  await page.getByRole('button', { name: 'Tolak pembayaran' }).click()
  await expect.poll(() => rejectBody).toEqual({ catatan: 'Nominal tidak sesuai' })
  await expect(page.getByText('Belum ada pembayaran', { exact: true })).toBeVisible()

  await page.getByLabel('Filter status').selectOption('rejected')
  await expect(page).toHaveURL(/status=rejected/)
  await expect(page.getByRole('row', { name: /Sari/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Sari/ })).toContainText('Ditolak')
})

test('mode baca menyembunyikan aksi verifikasi dan tolak pembayaran', async ({ page }) => {
  await setupShell(page, {
    role: 'pengelola',
    tagihanActions: allActions,
    pembayaranActions: viewOnly,
  })
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname.replace('/api/v1', '')
    if (path === '/pembayaran' && request.method() === 'GET') {
      return ok(route, {
        items: [makePayment()],
        meta: { page: 1, per_page: 10, total: 1 },
      })
    }
    return route.fallback()
  })

  await page.goto('/finance/payments')
  await expect(page.getByText('Mode baca')).toBeVisible()
  await page.getByRole('button', { name: /Lihat detail pembayaran Budi periode 2026-12/ }).click()
  await expect(page.getByRole('heading', { name: 'Detail pembayaran' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Verifikasi', exact: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Tolak', exact: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Unduh bukti' })).toBeVisible()
})
