import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api-client'

import type { Warga } from './api'
import { WargaStatusBadge } from './components/WargaStatusBadge'
import { WargaTable } from './components/WargaTable'
import { pindahKamarSchema, tempatKamarSchema } from './schemas'
import { describeWargaError, extractWargaFieldErrors } from './utils'

afterEach(cleanup)

describe('schema warga', () => {
  it('mewajibkan kamar tujuan dan alasan perpindahan', () => {
    expect(tempatKamarSchema.safeParse({ kamar_id: '' }).success).toBe(false)
    expect(tempatKamarSchema.safeParse({ kamar_id: 'k1' }).success).toBe(true)

    expect(pindahKamarSchema.safeParse({ kamar_tujuan_id: 'k2', alasan: '   ' }).success).toBe(
      false,
    )
    expect(
      pindahKamarSchema.safeParse({ kamar_tujuan_id: '', alasan: 'Dekat pintu' }).success,
    ).toBe(false)
    expect(
      pindahKamarSchema.safeParse({
        kamar_tujuan_id: 'k2',
        alasan: 'x'.repeat(1001),
      }).success,
    ).toBe(false)
    expect(
      pindahKamarSchema.safeParse({ kamar_tujuan_id: 'k2', alasan: 'Pindah dekat jendela' })
        .success,
    ).toBe(true)
  })
})

describe('util warga', () => {
  it('memetakan detail 422 ke field', () => {
    const error = new ApiError(422, 'VALIDATION_ERROR', 'Validasi gagal', [
      { field: 'alasan', message: 'Wajib diisi.' },
      { field: 'kamar_tujuan_id', message: 'Tidak valid.' },
    ])
    expect(extractWargaFieldErrors(error)).toEqual({
      alasan: 'Wajib diisi.',
      kamar_tujuan_id: 'Tidak valid.',
    })
    expect(extractWargaFieldErrors(new Error('lain'))).toEqual({})
  })

  it('menjelaskan error konflik dan validasi dari server', () => {
    const genericConflict = new ApiError(
      409,
      'CONFLICT',
      'Status kamar atau penghuni tidak mengizinkan aksi ini.',
    )
    expect(describeWargaError(genericConflict, 'fallback', 'check-in')).toContain(
      'kamar sudah penuh',
    )
    expect(describeWargaError(genericConflict, 'fallback', 'pindah')).toContain('kamar sudah penuh')

    const customConflict = new ApiError(409, 'CONFLICT', 'Kamar tujuan sudah penuh.')
    expect(describeWargaError(customConflict, 'fallback', 'pindah')).toBe(
      'Kamar tujuan sudah penuh.',
    )

    const genericValidation = new ApiError(
      422,
      'VALIDATION_ERROR',
      'Data kamar atau penghuni tidak valid.',
    )
    expect(describeWargaError(genericValidation, 'fallback', 'pindah')).toContain('tidak valid')

    const forbidden = new ApiError(403, 'FORBIDDEN', 'Ditolak.')
    expect(describeWargaError(forbidden, 'fallback', 'check-out')).toContain('tidak memiliki izin')
    expect(describeWargaError(new Error('jaringan'), 'Coba lagi.', 'check-out')).toBe('Coba lagi.')
  })
})

describe('WargaStatusBadge & WargaTable', () => {
  it('menampilkan status dan aksi detail warga', async () => {
    const user = userEvent.setup()
    const onOpenDetail = vi.fn()
    const warga: Warga = {
      id: 'p1',
      asrama_id: 'a1',
      user_id: 'u1',
      nama: 'Budi Santoso',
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
    }

    render(<WargaStatusBadge status="moved_out" />)
    expect(screen.getByText('Keluar')).toBeInTheDocument()
    cleanup()

    render(
      <WargaTable
        items={[warga]}
        meta={{ page: 1, per_page: 10, total: 1 }}
        page={1}
        perPage={10}
        onPageChange={vi.fn()}
        onOpenDetail={onOpenDetail}
      />,
    )
    expect(screen.getByText('Budi Santoso')).toBeInTheDocument()
    expect(screen.getByText('Belum ditempatkan')).toBeInTheDocument()
    expect(screen.getByText('Menampilkan 1–1 dari 1 data')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Lihat detail warga Budi Santoso/i }))
    expect(onOpenDetail).toHaveBeenCalledWith(warga)
  })
})
