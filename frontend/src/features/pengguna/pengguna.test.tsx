import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api-client'

import type { Pengguna } from './api'
import { PenggunaFilterPanel } from './components/PenggunaFilterPanel'
import { PenggunaFormDialog } from './components/PenggunaFormDialog'
import { PenggunaPasswordDialog } from './components/PenggunaPasswordDialog'
import { PenggunaTable } from './components/PenggunaTable'
import {
  createPenggunaSchema,
  defaultCreatePenggunaValues,
  emptyPenggunaFilterValues,
} from './schemas'
import {
  describePenggunaActionError,
  formatPenggunaCount,
  getCreatePenggunaServerErrors,
  getPenggunaServerFieldErrors,
  hasPenggunaFilter,
  labelJenisKelamin,
  labelStatusPelajar,
  parsePenggunaPage,
  readPenggunaFilterValues,
  toCreatePenggunaPayload,
  toPenggunaFilterParams,
  validatePenggunaFilter,
} from './utils'

afterEach(cleanup)

const asramaId = 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'

const superAdminUser: Pengguna = {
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
}

const pengelolaUser: Pengguna = {
  id: 'u-pengelola',
  nama: 'Budi',
  email: 'budi@contoh.com',
  no_hp: '',
  jenis_kelamin: '',
  asal_daerah: '',
  status_pelajar: 'lainnya',
  is_active: false,
  is_super_admin: false,
  keanggotaan: [
    {
      asrama_id: asramaId,
      asrama_nama: 'Asrama Putra',
      role_id: 'r-pengelola',
      role_nama: 'Pengelola',
      role_slug: 'pengelola',
    },
  ],
  created_at: '2026-12-29T02:00:00Z',
  updated_at: '2026-12-29T02:00:00Z',
}

describe('schema & util pengguna', () => {
  it('memvalidasi form buat akun dan menormalkan payload', () => {
    expect(createPenggunaSchema.safeParse(defaultCreatePenggunaValues).success).toBe(false)
    const valid = createPenggunaSchema.safeParse({
      ...defaultCreatePenggunaValues,
      nama: '  Siti Aminah ',
      email: ' SITI@CONTOH.COM ',
      no_hp: ' 0812 ',
      jenis_kelamin: 'P',
      asal_daerah: ' Batam ',
      status_pelajar: 'mahasiswa',
    })
    expect(valid.success).toBe(true)
    if (valid.success) {
      expect(toCreatePenggunaPayload(valid.data)).toEqual({
        nama: 'Siti Aminah',
        email: 'siti@contoh.com',
        no_hp: '0812',
        jenis_kelamin: 'P',
        asal_daerah: 'Batam',
        status_pelajar: 'mahasiswa',
      })
    }
    expect(
      createPenggunaSchema.safeParse({ ...defaultCreatePenggunaValues, email: 'bukan-email' })
        .success,
    ).toBe(false)
    expect(
      createPenggunaSchema.safeParse({
        ...defaultCreatePenggunaValues,
        nama: 'x'.repeat(121),
        email: 'a@b.com',
      }).success,
    ).toBe(false)
    expect(
      createPenggunaSchema.safeParse({
        ...defaultCreatePenggunaValues,
        nama: 'A',
        email: 'a@b.com',
        no_hp: 'x'.repeat(31),
      }).success,
    ).toBe(false)
  })

  it('memvalidasi/membaca filter pengguna dan memetakan error server', () => {
    expect(validatePenggunaFilter(emptyPenggunaFilterValues()).valid).toBe(true)
    expect(
      validatePenggunaFilter({ ...emptyPenggunaFilterValues(), status: 'deleted' }).errors.status,
    ).toBe('Status harus active atau inactive.')
    expect(
      validatePenggunaFilter({ ...emptyPenggunaFilterValues(), asrama_id: 'a1' }).errors.asrama_id,
    ).toBe('Asrama ID harus berupa UUID yang valid.')
    expect(
      validatePenggunaFilter({ ...emptyPenggunaFilterValues(), q: 'x'.repeat(101) }).errors.q,
    ).toBe('Pencarian maksimal 100 karakter.')

    const values = readPenggunaFilterValues(
      new URLSearchParams(`q=%20budi%20&status=active&asrama_id=${asramaId}`),
    )
    expect(validatePenggunaFilter(values).valid).toBe(true)
    expect(toPenggunaFilterParams(values)).toEqual({
      q: 'budi',
      status: 'active',
      asrama_id: asramaId,
    })
    expect(hasPenggunaFilter(values)).toBe(true)
    expect(hasPenggunaFilter(emptyPenggunaFilterValues())).toBe(false)
    expect(parsePenggunaPage('3')).toBe(3)
    expect(parsePenggunaPage('0')).toBe(1)
    expect(parsePenggunaPage('abc')).toBe(1)

    expect(formatPenggunaCount(1250)).toBe('1.250')
    expect(labelJenisKelamin('L')).toBe('Laki-laki')
    expect(labelJenisKelamin('P')).toBe('Perempuan')
    expect(labelJenisKelamin('')).toBe('—')
    expect(labelStatusPelajar('pelajar')).toBe('Pelajar')
    expect(labelStatusPelajar('lainnya')).toBe('Lainnya')

    const error = new ApiError(422, 'VALIDATION_ERROR', 'Data tidak valid.', [
      { field: 'email', message: 'Email sudah dipakai.' },
      { field: 'lain', message: 'Diabaikan.' },
    ])
    expect(getCreatePenggunaServerErrors(error)).toEqual({ email: 'Email sudah dipakai.' })
    expect(getPenggunaServerFieldErrors(error)).toEqual({})
    expect(
      getPenggunaServerFieldErrors(
        new ApiError(422, 'VALIDATION_ERROR', 'Filter tidak valid.', [
          { field: 'q', message: 'Pencarian terlalu panjang.' },
        ]),
      ),
    ).toEqual({ q: 'Pencarian terlalu panjang.' })
    expect(
      describePenggunaActionError(
        new ApiError(409, 'CONFLICT', 'Super Admin aktif terakhir tidak dapat dinonaktifkan.'),
        'Gagal',
      ),
    ).toBe('Super Admin aktif terakhir tidak dapat dinonaktifkan.')
    expect(
      describePenggunaActionError(new ApiError(403, 'FORBIDDEN', 'Tidak boleh'), 'Gagal'),
    ).toBe('Anda tidak memiliki izin untuk mengelola pengguna.')
  })
})

describe('PenggunaFilterPanel', () => {
  it('menampilkan field filter, error, dan meneruskan perubahan', async () => {
    const user = userEvent.setup()
    const onFieldChange = vi.fn()
    const onReset = vi.fn()

    render(
      <PenggunaFilterPanel
        values={{ ...emptyPenggunaFilterValues(), q: 'budi' }}
        errors={{ asrama_id: 'Asrama ID harus berupa UUID yang valid.' }}
        hasActiveFilters
        asramas={[{ id: asramaId, nama: 'Asrama Putra' }]}
        onFieldChange={onFieldChange}
        onReset={onReset}
      />,
    )
    expect(screen.getByLabelText('Cari pengguna')).toHaveValue('budi')
    expect(screen.getByLabelText('Status akun')).toBeInTheDocument()
    expect(screen.getByLabelText('Asrama keanggotaan')).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByText('Asrama ID harus berupa UUID yang valid.')).toBeInTheDocument()
    await user.selectOptions(screen.getByLabelText('Status akun'), 'inactive')
    expect(onFieldChange).toHaveBeenLastCalledWith('status', 'inactive')
    await user.selectOptions(screen.getByLabelText('Asrama keanggotaan'), asramaId)
    expect(onFieldChange).toHaveBeenLastCalledWith('asrama_id', asramaId)
    await user.click(screen.getByRole('button', { name: 'Reset filter' }))
    expect(onReset).toHaveBeenCalledTimes(1)
  })
})

describe('PenggunaTable', () => {
  it('menampilkan pengguna, keanggotaan baca saja, dan aksi tanpa tombol hapus', async () => {
    const user = userEvent.setup()
    const onReset = vi.fn()
    const onToggle = vi.fn()
    const onRevoke = vi.fn()

    render(
      <PenggunaTable
        items={[superAdminUser, pengelolaUser]}
        meta={{ page: 1, per_page: 20, total: 2 }}
        page={1}
        onPageChange={vi.fn()}
        onResetPassword={onReset}
        onToggleActive={onToggle}
        onRevokeSessions={onRevoke}
      />,
    )
    expect(screen.getByRole('columnheader', { name: 'Pengguna' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Keanggotaan' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Profil' })).toBeInTheDocument()
    expect(screen.getAllByText('Super Admin').length).toBeGreaterThan(0)
    expect(screen.getByText('Global · Super Admin')).toBeInTheDocument()
    expect(screen.getByText('Asrama Putra · Pengelola')).toBeInTheDocument()
    expect(screen.getByText('Aktif')).toBeInTheDocument()
    expect(screen.getByText('Nonaktif')).toBeInTheDocument()
    expect(screen.getByText('Menampilkan 1–2 dari 2 data')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Hapus/i })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Reset password untuk Budi' }))
    expect(onReset).toHaveBeenCalledWith(pengelolaUser)
    await user.click(screen.getByRole('button', { name: 'Aktifkan akun Budi' }))
    expect(onToggle).toHaveBeenCalledWith(pengelolaUser)
    await user.click(screen.getByRole('button', { name: 'Cabut sesi untuk Super Admin' }))
    expect(onRevoke).toHaveBeenCalledWith(superAdminUser)
  })

  it('menangani pagination dan state kosong', async () => {
    const user = userEvent.setup()
    const onPageChange = vi.fn()
    render(
      <PenggunaTable
        items={[pengelolaUser]}
        meta={{ page: 2, per_page: 20, total: 45 }}
        page={2}
        onPageChange={onPageChange}
        onResetPassword={vi.fn()}
        onToggleActive={vi.fn()}
        onRevokeSessions={vi.fn()}
      />,
    )
    expect(screen.getByText('Menampilkan 21–40 dari 45 data')).toBeInTheDocument()
    expect(screen.getByText('2 / 3')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Berikutnya' }))
    expect(onPageChange).toHaveBeenCalledWith(3)
    cleanup()

    render(
      <PenggunaTable
        items={[]}
        meta={{ page: 1, per_page: 20, total: 0 }}
        page={1}
        onPageChange={vi.fn()}
        onResetPassword={vi.fn()}
        onToggleActive={vi.fn()}
        onRevokeSessions={vi.fn()}
      />,
    )
    expect(screen.getByText('Belum ada pengguna')).toBeInTheDocument()
  })
})

describe('PenggunaFormDialog', () => {
  it('menampilkan field buat akun tanpa field password dan memvalidasi isian kosong', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    })
    render(
      <QueryClientProvider client={queryClient}>
        <PenggunaFormDialog open onOpenChange={onOpenChange} onCreated={vi.fn()} />
      </QueryClientProvider>,
    )
    expect(screen.getByRole('heading', { name: 'Tambah pengguna' })).toBeInTheDocument()
    expect(screen.getByLabelText('Nama')).toBeInTheDocument()
    expect(screen.getByLabelText('Email')).toBeInTheDocument()
    expect(screen.getByLabelText('No HP')).toBeInTheDocument()
    expect(screen.getByLabelText('Jenis kelamin')).toBeInTheDocument()
    expect(screen.getByLabelText('Asal daerah')).toBeInTheDocument()
    expect(screen.getByLabelText('Status pelajar')).toHaveValue('lainnya')
    expect(screen.queryByLabelText(/password/i)).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Buat akun' }))
    expect(await screen.findByText('Nama wajib diisi.')).toBeInTheDocument()
    expect(await screen.findByText('Email wajib diisi.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Batal' }))
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })
})

describe('PenggunaPasswordDialog', () => {
  it('menampilkan password sementara sekali dan memanggil tutup', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    const { rerender } = render(
      <PenggunaPasswordDialog
        open
        credential={{
          kind: 'create',
          nama: 'Siti Aminah',
          email: 'siti@contoh.com',
          password: 'TempPass12345678',
        }}
        onOpenChange={onOpenChange}
      />,
    )
    expect(screen.getByRole('heading', { name: 'Akun berhasil dibuat' })).toBeInTheDocument()
    expect(screen.getByText('TempPass12345678')).toBeInTheDocument()
    expect(screen.getByText(/menggantinya di halaman Profil/)).toBeInTheDocument()
    expect(screen.getByText(/siti@contoh.com/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Tutup' }))
    expect(onOpenChange).toHaveBeenCalledWith(false)

    rerender(
      <PenggunaPasswordDialog
        open
        credential={{
          kind: 'reset',
          nama: 'Budi',
          email: 'budi@contoh.com',
          password: 'ResetPass87654321',
          revokedSessions: 2,
        }}
        onOpenChange={onOpenChange}
      />,
    )
    expect(screen.getByRole('heading', { name: 'Password berhasil direset' })).toBeInTheDocument()
    expect(screen.getByText('ResetPass87654321')).toBeInTheDocument()
    expect(screen.getByText(/Semua sesi aktif lama telah dicabut \(2 sesi\)/)).toBeInTheDocument()
  })
})
