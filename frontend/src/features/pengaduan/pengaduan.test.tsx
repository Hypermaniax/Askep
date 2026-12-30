import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api-client'
import { AuthContext, type AuthContextValue } from '@/lib/auth-context'

import type { Pengaduan } from './api'
import { PengaduanFilterPanel } from './components/PengaduanFilterPanel'
import { PengaduanFormDialog } from './components/PengaduanFormDialog'
import { PengaduanStatusDialog } from './components/PengaduanStatusDialog'
import { PengaduanTable } from './components/PengaduanTable'
import {
  defaultPengaduanValues,
  pengaduanFilterSchema,
  pengaduanFormSchema,
  pengaduanStatusSchema,
  pengaduanToFormValues,
  pengaduanToStatusValues,
} from './schemas'
import {
  describePengaduanActionError,
  describePengaduanError,
  formatKamarOptionLabel,
  formatPengaduanCount,
  getPengaduanFormServerErrors,
  getPengaduanServerFieldErrors,
  hasPengaduanFilter,
  parsePengaduanPage,
  readPengaduanFilterValues,
  toPengaduanFilterParams,
  validatePengaduanFilter,
} from './utils'

afterEach(cleanup)

const asramaId = 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'
const kamarId = 'cccccccc-cccc-4ccc-8ccc-cccccccccccc'
const pengaduanId = 'dddddddd-dddd-4ddd-8ddd-dddddddddddd'

const pengaduan: Pengaduan = {
  id: pengaduanId,
  asrama_id: asramaId,
  asrama_nama: 'Asrama Putra',
  kamar_id: kamarId,
  kamar_kode: 'A1',
  judul: 'Keran kamar bocor',
  kategori: 'Fasilitas',
  deskripsi: 'Air menetes dari keran kamar mandi.',
  status: 'baru',
  tanggapan: null,
  foto_url: null,
  dilaporkan_oleh: 'u-pengelola',
  dilaporkan_oleh_nama: 'Pengelola Asrama',
  ditangani_oleh: null,
  ditangani_oleh_nama: '',
  created_at: '2026-12-30T02:00:00Z',
  updated_at: '2026-12-30T02:00:00Z',
}

const pengaduanDiproses: Pengaduan = {
  ...pengaduan,
  id: 'eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee',
  judul: 'Lampu koridor mati',
  kategori: 'Listrik',
  status: 'diproses',
  tanggapan: 'Sudah dilaporkan ke teknisi.',
  foto_url: '/api/v1/pengaduan/eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee/foto',
  ditangani_oleh: 'u-pengelola',
  ditangani_oleh_nama: 'Pengelola Asrama',
}

function makeFile(name: string, type: string, size = 16): File {
  const file = new File(['x'], name, { type })
  Object.defineProperty(file, 'size', { value: size })
  return file
}

function authValue(overrides: Partial<AuthContextValue> = {}): AuthContextValue {
  return {
    user: null,
    isLoading: false,
    authError: null,
    refetchAuth: vi.fn(),
    isSuperAdmin: false,
    asramas: [],
    asramasLoading: false,
    asramasError: null,
    activeAsramaId: asramaId,
    activeAsrama: null,
    selectAsrama: vi.fn(),
    menus: [],
    menusLoading: false,
    menusError: null,
    allAsrama: false,
    can: () => false,
    ...overrides,
  }
}

describe('schema & util pengaduan', () => {
  it('memvalidasi/membaca filter pengaduan dan memetakan error server', () => {
    expect(validatePengaduanFilter({ status: '', kategori: '', kamar_id: '' }).valid).toBe(true)
    expect(
      validatePengaduanFilter({ status: 'hapus', kategori: '', kamar_id: '' }).errors.status,
    ).toBe('Status pengaduan tidak valid.')
    expect(
      validatePengaduanFilter({ status: '', kategori: '', kamar_id: 'bukan-uuid' }).errors.kamar_id,
    ).toBe('ID kamar harus berupa UUID yang valid.')
    expect(
      validatePengaduanFilter({ status: '', kategori: 'x'.repeat(61), kamar_id: '' }).errors
        .kategori,
    ).toBe('Kategori maksimal 60 karakter.')

    const values = readPengaduanFilterValues(
      new URLSearchParams(`status=diproses&kategori=%20Listrik%20&kamar_id=${kamarId}&q=abaikan`),
    )
    expect(validatePengaduanFilter(values).valid).toBe(true)
    expect(toPengaduanFilterParams(values)).toEqual({
      status: 'diproses',
      kategori: 'Listrik',
      kamar_id: kamarId,
    })
    expect(hasPengaduanFilter(values)).toBe(true)
    expect(hasPengaduanFilter({ status: '', kategori: '', kamar_id: '' })).toBe(false)
    expect(parsePengaduanPage('3')).toBe(3)
    expect(parsePengaduanPage('0')).toBe(1)
    expect(parsePengaduanPage('abc')).toBe(1)
    expect(formatPengaduanCount(1250)).toBe('1.250')
    expect(
      formatKamarOptionLabel({
        id: kamarId,
        asrama_id: asramaId,
        kode: 'A1',
        is_active: true,
        asrama_nama: 'Asrama Putra',
      }),
    ).toBe('A1 — Asrama Putra')
    expect(
      formatKamarOptionLabel({
        id: kamarId,
        asrama_id: asramaId,
        kode: 'A2',
        is_active: false,
      }),
    ).toBe('A2 (nonaktif)')

    expect(pengaduanFilterSchema.safeParse(values).success).toBe(true)

    const error = new ApiError(422, 'VALIDATION_ERROR', 'Data tidak valid.', [
      { field: 'judul', message: 'Judul ditolak server.' },
      { field: 'foto', message: 'Format foto ditolak server.' },
      { field: 'lain', message: 'Diabaikan.' },
    ])
    expect(getPengaduanFormServerErrors(error)).toEqual({
      judul: 'Judul ditolak server.',
      foto: 'Format foto ditolak server.',
    })
    expect(getPengaduanServerFieldErrors(error)).toEqual({})
    expect(
      getPengaduanServerFieldErrors(
        new ApiError(422, 'VALIDATION_ERROR', 'Filter tidak valid.', [
          { field: 'kamar_id', message: 'Kamar asrama lain.' },
        ]),
      ),
    ).toEqual({ kamar_id: 'Kamar asrama lain.' })
    expect(describePengaduanError(error, 'Gagal')).toBe(
      'Judul ditolak server. Format foto ditolak server. Diabaikan.',
    )
    expect(
      describePengaduanActionError(new ApiError(403, 'FORBIDDEN', 'Tidak boleh'), 'Gagal'),
    ).toBe('Anda tidak memiliki izin untuk mengelola pengaduan di asrama aktif.')
  })

  it('memvalidasi form pengaduan, foto, dan form status', () => {
    const valid = pengaduanFormSchema.safeParse({
      ...defaultPengaduanValues,
      judul: '  Keran bocor ',
      kategori: ' Fasilitas ',
      deskripsi: ' Air menetes ',
      kamar_id: kamarId,
      foto: makeFile('foto.jpg', 'image/jpeg'),
    })
    expect(valid.success).toBe(true)
    if (valid.success) {
      expect(pengaduanToFormValues(pengaduan)).toEqual({
        judul: pengaduan.judul,
        kategori: pengaduan.kategori,
        deskripsi: pengaduan.deskripsi,
        kamar_id: kamarId,
        foto: null,
      })
    }
    expect(pengaduanFormSchema.safeParse(defaultPengaduanValues).success).toBe(false)
    expect(
      pengaduanFormSchema.safeParse({
        ...defaultPengaduanValues,
        judul: 'A',
        kategori: 'B',
        deskripsi: 'C',
        kamar_id: 'bukan-uuid',
      }).success,
    ).toBe(false)
    expect(
      pengaduanFormSchema.safeParse({
        ...defaultPengaduanValues,
        judul: 'A',
        kategori: 'B',
        deskripsi: 'C',
        foto: makeFile('foto.pdf', 'application/pdf'),
      }).success,
    ).toBe(false)
    expect(
      pengaduanFormSchema.safeParse({
        ...defaultPengaduanValues,
        judul: 'A',
        kategori: 'B',
        deskripsi: 'C',
        foto: makeFile('foto.jpg', 'image/jpeg', 0),
      }).success,
    ).toBe(false)
    expect(
      pengaduanFormSchema.safeParse({
        ...defaultPengaduanValues,
        judul: 'A',
        kategori: 'B',
        deskripsi: 'C',
        foto: makeFile('foto.png', 'image/png', 5 * 1024 * 1024 + 1),
      }).success,
    ).toBe(false)

    expect(pengaduanStatusSchema.safeParse(pengaduanToStatusValues(pengaduan)).success).toBe(true)
    expect(pengaduanToStatusValues(pengaduanDiproses)).toEqual({
      status: 'diproses',
      tanggapan: 'Sudah dilaporkan ke teknisi.',
    })
    expect(
      pengaduanStatusSchema.safeParse({ status: 'baru', tanggapan: 'x'.repeat(5001) }).success,
    ).toBe(false)
    expect(pengaduanStatusSchema.safeParse({ status: 'dibatalkan', tanggapan: '' }).success).toBe(
      false,
    )
  })
})

describe('PengaduanFilterPanel', () => {
  it('menampilkan filter, error, opsi kamar, dan meneruskan perubahan', async () => {
    const user = userEvent.setup()
    const onFieldChange = vi.fn()
    const onReset = vi.fn()

    render(
      <PengaduanFilterPanel
        values={{ status: 'baru', kategori: 'Listrik', kamar_id: '' }}
        errors={{ kategori: 'Kategori maksimal 60 karakter.' }}
        hasActiveFilters
        kamarOptions={[
          {
            id: kamarId,
            asrama_id: asramaId,
            kode: 'A1',
            is_active: true,
            asrama_nama: 'Asrama Putra',
          },
        ]}
        kamarLoading={false}
        kamarError={null}
        kamarDisabled={false}
        onFieldChange={onFieldChange}
        onReset={onReset}
      />,
    )
    expect(screen.getByLabelText('Status pengaduan')).toHaveValue('baru')
    expect(screen.getByLabelText('Kategori')).toHaveValue('Listrik')
    expect(screen.getByLabelText('Kamar')).toBeInTheDocument()
    expect(screen.getByText('Kategori maksimal 60 karakter.')).toBeInTheDocument()
    expect(screen.getByRole('option', { name: 'A1 — Asrama Putra' })).toBeInTheDocument()

    await user.selectOptions(screen.getByLabelText('Status pengaduan'), 'selesai')
    expect(onFieldChange).toHaveBeenLastCalledWith('status', 'selesai')
    await user.selectOptions(screen.getByLabelText('Kamar'), kamarId)
    expect(onFieldChange).toHaveBeenLastCalledWith('kamar_id', kamarId)
    await user.click(screen.getByRole('button', { name: 'Reset filter' }))
    expect(onReset).toHaveBeenCalledTimes(1)
  })

  it('menonaktifkan filter kamar bila daftar kamar tidak tersedia', () => {
    render(
      <PengaduanFilterPanel
        values={{ status: '', kategori: '', kamar_id: '' }}
        errors={{}}
        hasActiveFilters={false}
        kamarOptions={[]}
        kamarLoading={false}
        kamarError={new ApiError(403, 'FORBIDDEN', 'Tidak boleh')}
        kamarDisabled={false}
        onFieldChange={vi.fn()}
        onReset={vi.fn()}
      />,
    )
    expect(screen.getByLabelText('Kamar')).toBeDisabled()
    expect(screen.getByText('Daftar kamar tidak tersedia saat ini.')).toBeInTheDocument()
  })
})

describe('PengaduanTable', () => {
  it('menampilkan pengaduan, status, pelapor, penanganan, dan aksi tulis', async () => {
    const user = userEvent.setup()
    const onViewDetail = vi.fn()
    const onEdit = vi.fn()
    const onChangeStatus = vi.fn()

    render(
      <PengaduanTable
        items={[pengaduan, pengaduanDiproses]}
        meta={{ page: 1, per_page: 10, total: 2 }}
        page={1}
        perPage={10}
        canWrite
        onPageChange={vi.fn()}
        onViewDetail={onViewDetail}
        onEdit={onEdit}
        onChangeStatus={onChangeStatus}
      />,
    )
    expect(screen.getByRole('columnheader', { name: 'Pengaduan' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Status' })).toBeInTheDocument()
    expect(screen.getByText('Keran kamar bocor')).toBeInTheDocument()
    expect(screen.getByText('Fasilitas')).toBeInTheDocument()
    expect(screen.getAllByText('Kamar A1').length).toBeGreaterThan(0)
    expect(screen.getByText('Baru')).toBeInTheDocument()
    expect(screen.getByText('Diproses')).toBeInTheDocument()
    expect(screen.getByText('Ada foto')).toBeInTheDocument()
    expect(screen.getByText('Sudah ditanggapi')).toBeInTheDocument()
    expect(screen.getByText('Menampilkan 1–2 dari 2 data')).toBeInTheDocument()

    await user.click(
      screen.getByRole('button', { name: 'Lihat detail pengaduan Keran kamar bocor' }),
    )
    expect(onViewDetail).toHaveBeenCalledWith(pengaduan)
    await user.click(screen.getByRole('button', { name: 'Ubah pengaduan Keran kamar bocor' }))
    expect(onEdit).toHaveBeenCalledWith(pengaduan)
    await user.click(
      screen.getByRole('button', { name: 'Ubah status pengaduan Keran kamar bocor' }),
    )
    expect(onChangeStatus).toHaveBeenCalledWith(pengaduan)
    expect(screen.queryByRole('button', { name: /Hapus/i })).not.toBeInTheDocument()
  })

  it('menyembunyikan aksi tulis, menangani pagination, dan state kosong', async () => {
    const user = userEvent.setup()
    const onPageChange = vi.fn()
    render(
      <PengaduanTable
        items={[pengaduan]}
        meta={{ page: 2, per_page: 10, total: 25 }}
        page={2}
        perPage={10}
        canWrite={false}
        onPageChange={onPageChange}
        onViewDetail={vi.fn()}
        onEdit={vi.fn()}
        onChangeStatus={vi.fn()}
      />,
    )
    expect(screen.getByRole('button', { name: /Lihat detail pengaduan/ })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Ubah pengaduan/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Ubah status pengaduan/ })).not.toBeInTheDocument()
    expect(screen.getByText('Menampilkan 11–20 dari 25 data')).toBeInTheDocument()
    expect(screen.getByText('2 / 3')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Berikutnya' }))
    expect(onPageChange).toHaveBeenCalledWith(3)
    cleanup()

    render(
      <PengaduanTable
        items={[]}
        meta={{ page: 1, per_page: 10, total: 0 }}
        page={1}
        perPage={10}
        canWrite
        onPageChange={vi.fn()}
        onViewDetail={vi.fn()}
        onEdit={vi.fn()}
        onChangeStatus={vi.fn()}
      />,
    )
    expect(screen.getByText('Belum ada pengaduan')).toBeInTheDocument()
  })
})

describe('PengaduanFormDialog', () => {
  it('memvalidasi field wajib dan menampilkan input foto opsional', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    })
    render(
      <AuthContext.Provider value={authValue()}>
        <QueryClientProvider client={queryClient}>
          <PengaduanFormDialog
            open
            pengaduan={null}
            onOpenChange={onOpenChange}
            onSaved={vi.fn()}
          />
        </QueryClientProvider>
      </AuthContext.Provider>,
    )
    expect(screen.getByRole('heading', { name: 'Catat pengaduan' })).toBeInTheDocument()
    expect(screen.getByLabelText('Judul')).toBeInTheDocument()
    expect(screen.getByLabelText('Kategori')).toBeInTheDocument()
    expect(screen.getByLabelText('Kamar (opsional)')).toBeInTheDocument()
    expect(screen.getByLabelText('Deskripsi')).toBeInTheDocument()
    expect(screen.getByLabelText('Foto (opsional)')).toHaveAttribute(
      'accept',
      'image/jpeg,image/png',
    )

    await user.click(screen.getByRole('button', { name: 'Catat pengaduan' }))
    expect(await screen.findByText('Judul wajib diisi.')).toBeInTheDocument()
    expect(await screen.findByText('Kategori wajib diisi.')).toBeInTheDocument()
    expect(await screen.findByText('Deskripsi wajib diisi.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Batal' }))
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('menampilkan data pengaduan saat mode ubah', () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    })
    render(
      <AuthContext.Provider value={authValue()}>
        <QueryClientProvider client={queryClient}>
          <PengaduanFormDialog
            open
            pengaduan={pengaduan}
            onOpenChange={vi.fn()}
            onSaved={vi.fn()}
          />
        </QueryClientProvider>
      </AuthContext.Provider>,
    )
    expect(screen.getByRole('heading', { name: 'Ubah pengaduan' })).toBeInTheDocument()
    expect(screen.getByLabelText('Judul')).toHaveValue('Keran kamar bocor')
    expect(screen.getByLabelText('Kategori')).toHaveValue('Fasilitas')
    expect(screen.getByLabelText('Deskripsi')).toHaveValue('Air menetes dari keran kamar mandi.')
    expect(screen.getByLabelText('Foto (opsional)')).toBeInTheDocument()
  })
})

describe('PengaduanStatusDialog', () => {
  it('menonaktifkan tombol sampai ada perubahan dan meneruskan nilai tinjauan', async () => {
    const user = userEvent.setup()
    const onReview = vi.fn()
    render(
      <PengaduanStatusDialog
        open
        pengaduan={pengaduan}
        onOpenChange={vi.fn()}
        onReview={onReview}
      />,
    )
    expect(screen.getByRole('button', { name: 'Lanjutkan' })).toBeDisabled()

    await user.selectOptions(screen.getByLabelText('Status pengaduan'), 'diproses')
    await user.type(screen.getByLabelText('Tanggapan'), '  Sedang diperbaiki  ')
    expect(screen.getByRole('button', { name: 'Lanjutkan' })).toBeEnabled()
    await user.click(screen.getByRole('button', { name: 'Lanjutkan' }))
    expect(onReview).toHaveBeenCalledWith({
      status: 'diproses',
      tanggapan: 'Sedang diperbaiki',
    })
  })
})
