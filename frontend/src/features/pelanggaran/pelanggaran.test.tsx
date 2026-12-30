import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api-client'
import { AuthContext, type AuthContextValue } from '@/lib/auth-context'

import type { Pelanggaran, PelanggaranWargaOption } from './api'
import { PelanggaranFilterPanel } from './components/PelanggaranFilterPanel'
import { PelanggaranFormDialog } from './components/PelanggaranFormDialog'
import { PelanggaranTable } from './components/PelanggaranTable'
import { PelanggaranWargaView } from './components/PelanggaranWargaView'
import { pelanggaranKeys } from './query-keys'
import {
  defaultPelanggaranValues,
  isValidTanggal,
  pelanggaranFilterSchema,
  pelanggaranFormSchema,
  pelanggaranToFormValues,
} from './schemas'
import {
  describePelanggaranActionError,
  describePelanggaranError,
  formatPelanggaranCount,
  formatWargaOptionLabel,
  getPelanggaranFormServerErrors,
  getPelanggaranServerFieldErrors,
  hasPelanggaranFilter,
  parsePelanggaranPage,
  readPelanggaranFilterValues,
  toPelanggaranFilterParams,
  validatePelanggaranFilter,
} from './utils'

afterEach(cleanup)

const asramaId = 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'
const wargaId = 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb'
const wargaLainId = 'cccccccc-cccc-4ccc-8ccc-cccccccccccc'
const pelanggaranId = 'dddddddd-dddd-4ddd-8ddd-dddddddddddd'

const wargaOption: PelanggaranWargaOption = {
  user_id: wargaId,
  nama: 'Budi Santoso',
  email: 'budi@contoh.com',
  kamar_kode: 'A1',
  is_active: true,
}

const wargaOptionLain: PelanggaranWargaOption = {
  user_id: wargaLainId,
  nama: 'Siti Aminah',
  email: 'siti@contoh.com',
  kamar_kode: '',
  is_active: true,
}

const pelanggaran: Pelanggaran = {
  id: pelanggaranId,
  asrama_id: asramaId,
  asrama_nama: 'Asrama Putra',
  user_id: wargaId,
  warga_nama: 'Budi Santoso',
  jenis: 'Keterlambatan',
  tanggal: '2026-12-20',
  deskripsi: 'Kembali ke asrama setelah waktu tutup gerbang.',
  sanksi: 'Pembersihan area bersama selama 2 hari.',
  dicatat_oleh: 'u-pengelola',
  dicatat_oleh_nama: 'Pengelola Asrama',
  created_at: '2026-12-20T15:00:00Z',
  updated_at: '2026-12-20T15:00:00Z',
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

function seededQueryClient(
  options: PelanggaranWargaOption[] = [wargaOption, wargaOptionLain],
): QueryClient {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  queryClient.setQueryData(pelanggaranKeys.wargaOptions(asramaId), options)
  return queryClient
}

describe('schema & util pelanggaran', () => {
  it('memvalidasi/membaca filter pelanggaran dan memetakan error server', () => {
    expect(isValidTanggal('2026-12-20')).toBe(true)
    expect(isValidTanggal('2026-02-30')).toBe(false)
    expect(isValidTanggal('20-12-2026')).toBe(false)

    expect(
      validatePelanggaranFilter({
        q: '',
        jenis: '',
        user_id: '',
        tanggal_dari: '',
        tanggal_sampai: '',
      }).valid,
    ).toBe(true)
    expect(
      validatePelanggaranFilter({
        q: '',
        jenis: '',
        user_id: 'bukan-uuid',
        tanggal_dari: '',
        tanggal_sampai: '',
      }).errors.user_id,
    ).toBe('ID warga tidak valid.')
    expect(
      validatePelanggaranFilter({
        q: '',
        jenis: '',
        user_id: '',
        tanggal_dari: '2026-12-21',
        tanggal_sampai: '2026-12-20',
      }).errors.tanggal_sampai,
    ).toBe('Tanggal akhir harus >= tanggal awal.')
    expect(
      validatePelanggaranFilter({
        q: '',
        jenis: 'x'.repeat(121),
        user_id: '',
        tanggal_dari: '2026-13-01',
        tanggal_sampai: '',
      }).errors,
    ).toMatchObject({
      jenis: 'Jenis maksimal 120 karakter.',
      tanggal_dari: 'Tanggal awal tidak valid (format YYYY-MM-DD).',
    })

    const values = readPelanggaranFilterValues(
      new URLSearchParams(
        `q=%20Lari%20&jenis=Keterlambatan&user_id=${wargaId}&tanggal_dari=2026-12-01&tanggal_sampai=2026-12-31`,
      ),
    )
    expect(validatePelanggaranFilter(values).valid).toBe(true)
    expect(toPelanggaranFilterParams(values)).toEqual({
      q: 'Lari',
      jenis: 'Keterlambatan',
      user_id: wargaId,
      tanggal_dari: '2026-12-01',
      tanggal_sampai: '2026-12-31',
    })
    expect(toPelanggaranFilterParams(values, false)).toEqual({
      q: 'Lari',
      jenis: 'Keterlambatan',
      tanggal_dari: '2026-12-01',
      tanggal_sampai: '2026-12-31',
    })
    expect(hasPelanggaranFilter(values)).toBe(true)
    expect(
      hasPelanggaranFilter({
        q: '',
        jenis: '',
        user_id: '',
        tanggal_dari: '',
        tanggal_sampai: '',
      }),
    ).toBe(false)
    expect(parsePelanggaranPage('3')).toBe(3)
    expect(parsePelanggaranPage('0')).toBe(1)
    expect(parsePelanggaranPage('abc')).toBe(1)
    expect(formatPelanggaranCount(1250)).toBe('1.250')
    expect(formatWargaOptionLabel(wargaOption)).toBe('Budi Santoso — Kamar A1')
    expect(formatWargaOptionLabel(wargaOptionLain)).toBe('Siti Aminah — siti@contoh.com')
    expect(pelanggaranFilterSchema.safeParse(values).success).toBe(true)

    const error = new ApiError(422, 'VALIDATION_ERROR', 'Data tidak valid.', [
      { field: 'jenis', message: 'Jenis ditolak server.' },
      { field: 'sanksi', message: 'Sanksi ditolak server.' },
      { field: 'lain', message: 'Diabaikan.' },
    ])
    expect(getPelanggaranFormServerErrors(error)).toEqual({
      jenis: 'Jenis ditolak server.',
      sanksi: 'Sanksi ditolak server.',
    })
    expect(getPelanggaranServerFieldErrors(error)).toEqual({
      jenis: 'Jenis ditolak server.',
    })
    expect(
      getPelanggaranServerFieldErrors(
        new ApiError(422, 'VALIDATION_ERROR', 'Filter tidak valid.', [
          { field: 'tanggal_sampai', message: 'Rentang tidak valid.' },
        ]),
      ),
    ).toEqual({ tanggal_sampai: 'Rentang tidak valid.' })
    expect(describePelanggaranError(error, 'Gagal')).toBe(
      'Jenis ditolak server. Sanksi ditolak server. Diabaikan.',
    )
    expect(
      describePelanggaranActionError(new ApiError(403, 'FORBIDDEN', 'Tidak boleh'), 'Gagal'),
    ).toBe('Anda tidak memiliki izin untuk mengelola pelanggaran di asrama aktif.')
  })

  it('memvalidasi form pelanggaran dan konversi nilai awal', () => {
    const valid = pelanggaranFormSchema.safeParse({
      user_id: ` ${wargaId} `,
      jenis: ' Keterlambatan ',
      tanggal: '2026-12-20',
      deskripsi: ' Terlambat masuk asrama. ',
      sanksi: ' Teguran tertulis. ',
    })
    expect(valid.success).toBe(true)
    expect(pelanggaranFormSchema.safeParse(defaultPelanggaranValues).success).toBe(false)
    expect(
      pelanggaranFormSchema.safeParse({
        ...defaultPelanggaranValues,
        user_id: wargaId,
        jenis: 'A',
        tanggal: '2026-02-30',
        deskripsi: 'B',
      }).success,
    ).toBe(false)
    expect(
      pelanggaranFormSchema.safeParse({
        ...defaultPelanggaranValues,
        user_id: 'bukan-uuid',
        jenis: 'A',
        tanggal: '2026-12-20',
        deskripsi: 'B',
      }).success,
    ).toBe(false)
    expect(
      pelanggaranFormSchema.safeParse({
        ...defaultPelanggaranValues,
        user_id: wargaId,
        jenis: 'A',
        tanggal: '2026-12-20',
        deskripsi: 'B',
        sanksi: 'x'.repeat(5001),
      }).success,
    ).toBe(false)
    expect(pelanggaranToFormValues(pelanggaran)).toEqual({
      user_id: wargaId,
      jenis: 'Keterlambatan',
      tanggal: '2026-12-20',
      deskripsi: 'Kembali ke asrama setelah waktu tutup gerbang.',
      sanksi: 'Pembersihan area bersama selama 2 hari.',
    })
    expect(pelanggaranToFormValues({ ...pelanggaran, sanksi: null }).sanksi).toBe('')
  })
})

describe('PelanggaranFilterPanel', () => {
  it('menampilkan filter pengelola, error, opsi warga, dan meneruskan perubahan', async () => {
    const user = userEvent.setup()
    const onFieldChange = vi.fn()
    const onReset = vi.fn()

    render(
      <PelanggaranFilterPanel
        values={{
          q: 'Lari',
          jenis: 'Keterlambatan',
          user_id: '',
          tanggal_dari: '2026-12-01',
          tanggal_sampai: '',
        }}
        errors={{ tanggal_sampai: 'Tanggal akhir harus >= tanggal awal.' }}
        hasActiveFilters
        wargaOptions={[wargaOption]}
        onFieldChange={onFieldChange}
        onReset={onReset}
      />,
    )
    expect(screen.getByLabelText('Cari')).toHaveValue('Lari')
    expect(screen.getByLabelText('Jenis pelanggaran')).toHaveValue('Keterlambatan')
    expect(screen.getByLabelText('Dari tanggal')).toHaveValue('2026-12-01')
    expect(screen.getByText('Tanggal akhir harus >= tanggal awal.')).toBeInTheDocument()
    expect(screen.getByRole('option', { name: 'Budi Santoso — Kamar A1' })).toBeInTheDocument()

    await user.selectOptions(screen.getByLabelText('Warga'), wargaId)
    expect(onFieldChange).toHaveBeenLastCalledWith('user_id', wargaId)
    await user.type(screen.getByLabelText('Cari'), 'x')
    expect(onFieldChange).toHaveBeenLastCalledWith('q', 'Larix')
    await user.click(screen.getByRole('button', { name: 'Reset filter' }))
    expect(onReset).toHaveBeenCalledTimes(1)
  })

  it('menyembunyikan filter warga pada tampilan warga dan menonaktifkan bila error', () => {
    render(
      <PelanggaranFilterPanel
        values={{
          q: '',
          jenis: '',
          user_id: '',
          tanggal_dari: '',
          tanggal_sampai: '',
        }}
        errors={{}}
        hasActiveFilters={false}
        showWarga={false}
        onFieldChange={vi.fn()}
        onReset={vi.fn()}
      />,
    )
    expect(screen.queryByLabelText('Warga')).not.toBeInTheDocument()
    cleanup()

    render(
      <PelanggaranFilterPanel
        values={{
          q: '',
          jenis: '',
          user_id: '',
          tanggal_dari: '',
          tanggal_sampai: '',
        }}
        errors={{}}
        hasActiveFilters={false}
        wargaOptions={[]}
        wargaError={new ApiError(403, 'FORBIDDEN', 'Tidak boleh')}
        onFieldChange={vi.fn()}
        onReset={vi.fn()}
      />,
    )
    expect(screen.getByLabelText('Warga')).toBeDisabled()
    expect(screen.getByText('Daftar warga tidak tersedia saat ini.')).toBeInTheDocument()
  })
})

describe('PelanggaranTable', () => {
  it('menampilkan pelanggaran, warga, tanggal, sanksi, pencatat, dan aksi tulis', async () => {
    const user = userEvent.setup()
    const onViewDetail = vi.fn()
    const onEdit = vi.fn()
    const onDelete = vi.fn()

    render(
      <PelanggaranTable
        items={[
          pelanggaran,
          {
            ...pelanggaran,
            id: 'e-lain',
            user_id: wargaLainId,
            warga_nama: 'Siti Aminah',
            jenis: 'Kerusakan',
            tanggal: '2026-12-21',
            sanksi: null,
          },
        ]}
        meta={{ page: 1, per_page: 10, total: 2 }}
        page={1}
        perPage={10}
        canWrite
        showAsrama
        onPageChange={vi.fn()}
        onViewDetail={onViewDetail}
        onEdit={onEdit}
        onDelete={onDelete}
      />,
    )
    expect(screen.getByRole('columnheader', { name: 'Pelanggaran' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Warga' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Sanksi' })).toBeInTheDocument()
    expect(screen.getByText('Keterlambatan')).toBeInTheDocument()
    expect(screen.getByText('Budi Santoso')).toBeInTheDocument()
    expect(screen.getByText('20 Des 2026')).toBeInTheDocument()
    expect(screen.getByText('Pembersihan area bersama selama 2 hari.')).toBeInTheDocument()
    expect(screen.getByText('Tidak ada sanksi')).toBeInTheDocument()
    expect(screen.getAllByText('Asrama Putra').length).toBeGreaterThan(0)
    expect(screen.getByText('Menampilkan 1–2 dari 2 data')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Lihat detail pelanggaran Keterlambatan' }))
    expect(onViewDetail).toHaveBeenCalledWith(pelanggaran)
    await user.click(screen.getByRole('button', { name: 'Ubah pelanggaran Keterlambatan' }))
    expect(onEdit).toHaveBeenCalledWith(pelanggaran)
    await user.click(screen.getByRole('button', { name: 'Hapus pelanggaran Keterlambatan' }))
    expect(onDelete).toHaveBeenCalledWith(pelanggaran)
  })

  it('menyembunyikan aksi tulis, menangani pagination, dan state kosong', async () => {
    const user = userEvent.setup()
    const onPageChange = vi.fn()
    render(
      <PelanggaranTable
        items={[pelanggaran]}
        meta={{ page: 2, per_page: 10, total: 25 }}
        page={2}
        perPage={10}
        canWrite={false}
        onPageChange={onPageChange}
        onViewDetail={vi.fn()}
        onEdit={vi.fn()}
        onDelete={vi.fn()}
      />,
    )
    expect(screen.getByRole('button', { name: /Lihat detail pelanggaran/ })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Ubah pelanggaran/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Hapus pelanggaran/ })).not.toBeInTheDocument()
    expect(screen.getByText('Menampilkan 11–20 dari 25 data')).toBeInTheDocument()
    expect(screen.getByText('2 / 3')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Berikutnya' }))
    expect(onPageChange).toHaveBeenCalledWith(3)
    cleanup()

    render(
      <PelanggaranTable
        items={[]}
        meta={{ page: 1, per_page: 10, total: 0 }}
        page={1}
        perPage={10}
        canWrite
        onPageChange={vi.fn()}
        onViewDetail={vi.fn()}
        onEdit={vi.fn()}
        onDelete={vi.fn()}
      />,
    )
    expect(screen.getByText('Belum ada pelanggaran')).toBeInTheDocument()
  })
})

describe('PelanggaranFormDialog', () => {
  it('memvalidasi field wajib dan menampilkan opsi warga', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    render(
      <AuthContext.Provider
        value={authValue({
          can: (kode, action) => kode === 'data_warga' && action === 'can_view',
        })}
      >
        <QueryClientProvider client={seededQueryClient()}>
          <PelanggaranFormDialog
            open
            pelanggaran={null}
            onOpenChange={onOpenChange}
            onSaved={vi.fn()}
          />
        </QueryClientProvider>
      </AuthContext.Provider>,
    )
    expect(screen.getByRole('heading', { name: 'Catat pelanggaran' })).toBeInTheDocument()
    expect(screen.getByLabelText('Warga')).toBeInTheDocument()
    expect(screen.getByLabelText('Jenis pelanggaran')).toBeInTheDocument()
    expect(screen.getByLabelText('Tanggal')).toBeInTheDocument()
    expect(screen.getByLabelText('Deskripsi')).toBeInTheDocument()
    expect(screen.getByLabelText('Sanksi')).toBeInTheDocument()
    expect(screen.getByRole('option', { name: 'Budi Santoso — Kamar A1' })).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Catat pelanggaran' }))
    expect(await screen.findByText('Warga wajib dipilih.')).toBeInTheDocument()
    expect(await screen.findByText('Jenis pelanggaran wajib diisi.')).toBeInTheDocument()
    expect(await screen.findByText('Tanggal wajib diisi.')).toBeInTheDocument()
    expect(await screen.findByText('Deskripsi wajib diisi.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Batal' }))
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('menampilkan data pelanggaran saat mode ubah dan fallback warga saat ini', () => {
    render(
      <AuthContext.Provider
        value={authValue({
          can: (kode, action) => kode === 'data_warga' && action === 'can_view',
        })}
      >
        <QueryClientProvider client={seededQueryClient([wargaOptionLain])}>
          <PelanggaranFormDialog
            open
            pelanggaran={pelanggaran}
            onOpenChange={vi.fn()}
            onSaved={vi.fn()}
          />
        </QueryClientProvider>
      </AuthContext.Provider>,
    )
    expect(screen.getByRole('heading', { name: 'Ubah pelanggaran' })).toBeInTheDocument()
    expect(screen.getByLabelText('Jenis pelanggaran')).toHaveValue('Keterlambatan')
    expect(screen.getByLabelText('Tanggal')).toHaveValue('2026-12-20')
    expect(screen.getByLabelText('Deskripsi')).toHaveValue(
      'Kembali ke asrama setelah waktu tutup gerbang.',
    )
    expect(screen.getByLabelText('Sanksi')).toHaveValue('Pembersihan area bersama selama 2 hari.')
    expect(screen.getByRole('option', { name: 'Budi Santoso (saat ini)' })).toBeInTheDocument()
  })

  it('menonaktifkan submit buat pelanggaran bila daftar warga tidak dapat diakses', () => {
    render(
      <AuthContext.Provider value={authValue()}>
        <QueryClientProvider client={seededQueryClient()}>
          <PelanggaranFormDialog open pelanggaran={null} onOpenChange={vi.fn()} onSaved={vi.fn()} />
        </QueryClientProvider>
      </AuthContext.Provider>,
    )
    expect(
      screen.getByText('Daftar warga tidak dapat dimuat tanpa akses menu Data Warga.'),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Catat pelanggaran' })).toBeDisabled()
  })
})

describe('PelanggaranWargaView', () => {
  it('menampilkan pelanggaran milik sendiri tanpa aksi mutasi', () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    })
    queryClient.setQueryData(
      pelanggaranKeys.list(asramaId, 'self', {
        user_id: undefined,
        jenis: undefined,
        q: undefined,
        tanggal_dari: undefined,
        tanggal_sampai: undefined,
        page: 1,
        perPage: 10,
      }),
      {
        items: [pelanggaran],
        meta: { page: 1, per_page: 10, total: 1 },
      },
    )
    render(
      <AuthContext.Provider value={authValue()}>
        <QueryClientProvider client={queryClient}>
          <MemoryRouter initialEntries={['/violations?user_id=warga-lain']}>
            <Routes>
              <Route path="/violations" element={<PelanggaranWargaView />} />
            </Routes>
          </MemoryRouter>
        </QueryClientProvider>
      </AuthContext.Provider>,
    )
    expect(screen.getByRole('heading', { name: 'Pelanggaran' })).toBeInTheDocument()
    expect(screen.getByText('Tampilan hanya baca')).toBeInTheDocument()
    expect(screen.getByText('Keterlambatan')).toBeInTheDocument()
    expect(screen.getByText('Kembali ke asrama setelah waktu tutup gerbang.')).toBeInTheDocument()
    expect(screen.getByText('Pembersihan area bersama selama 2 hari.')).toBeInTheDocument()
    expect(screen.queryByLabelText('Warga')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Catat pelanggaran/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Ubah/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Hapus/ })).not.toBeInTheDocument()
  })
})
