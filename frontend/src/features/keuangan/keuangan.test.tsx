import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api-client'

import type { PembayaranSummary } from './api'
import { PembayaranStatusBadge } from './components/PembayaranStatusBadge'
import { TagihanPembayaranList } from './components/TagihanPembayaranList'
import { TagihanStatusBadge } from './components/TagihanStatusBadge'
import { MAX_BUKTI_BYTES } from './constants'
import { rejectPembayaranSchema, uploadBuktiSchema } from './schemas'
import { describeKeuanganError, extractKeuanganFieldErrors } from './utils'

afterEach(cleanup)

describe('schema keuangan', () => {
  it('memvalidasi file bukti dan catatan upload', () => {
    const validFile = new File(['pdf'], 'bukti.pdf', { type: 'application/pdf' })
    expect(uploadBuktiSchema.safeParse({ file: validFile, catatan: '' }).success).toBe(true)
    expect(uploadBuktiSchema.safeParse({ file: null, catatan: '' }).success).toBe(false)

    const invalidType = new File(['x'], 'bukti.txt', { type: 'text/plain' })
    expect(uploadBuktiSchema.safeParse({ file: invalidType, catatan: '' }).success).toBe(false)

    const oversized = new File([new Uint8Array(MAX_BUKTI_BYTES + 1)], 'besar.pdf', {
      type: 'application/pdf',
    })
    expect(uploadBuktiSchema.safeParse({ file: oversized, catatan: '' }).success).toBe(false)
    expect(
      uploadBuktiSchema.safeParse({ file: validFile, catatan: 'x'.repeat(1001) }).success,
    ).toBe(false)
  })

  it('mewajibkan catatan penolakan', () => {
    expect(rejectPembayaranSchema.safeParse({ catatan: '   ' }).success).toBe(false)
    expect(rejectPembayaranSchema.safeParse({ catatan: 'x'.repeat(1001) }).success).toBe(false)
    expect(rejectPembayaranSchema.safeParse({ catatan: 'Nominal tidak sesuai' }).success).toBe(true)
  })
})

describe('util keuangan', () => {
  it('memetakan detail 422 ke field', () => {
    const error = new ApiError(422, 'VALIDATION_ERROR', 'Validasi gagal', [
      { field: 'catatan', message: 'Terlalu panjang.' },
    ])
    expect(extractKeuanganFieldErrors(error)).toEqual({ catatan: 'Terlalu panjang.' })
    expect(extractKeuanganFieldErrors(new Error('lain'))).toEqual({})
  })

  it('menjelaskan error konflik dan validasi', () => {
    const pending = new ApiError(409, 'CONFLICT', 'Masih ada pembayaran yang menunggu verifikasi.')
    expect(describeKeuanganError(pending, 'fallback', 'upload')).toBe(
      'Masih ada pembayaran yang menunggu verifikasi.',
    )

    const genericConflict = new ApiError(
      409,
      'CONFLICT',
      'Status pembayaran atau tagihan tidak mengizinkan aksi ini.',
    )
    expect(describeKeuanganError(genericConflict, 'fallback', 'upload')).toContain(
      'belum dapat dibayar',
    )
    expect(describeKeuanganError(genericConflict, 'fallback', 'verify')).toContain('statusnya')

    const validation = new ApiError(422, 'VALIDATION_ERROR', 'Ukuran atau format file tidak valid.')
    expect(describeKeuanganError(validation, 'fallback', 'upload')).toBe(
      'Ukuran atau format file tidak valid.',
    )

    const forbidden = new ApiError(403, 'FORBIDDEN', 'Ditolak.')
    expect(describeKeuanganError(forbidden, 'fallback', 'verify')).toContain('tidak memiliki izin')
    expect(describeKeuanganError(new Error('jaringan'), 'Coba lagi.', 'verify')).toBe('Coba lagi.')
  })
})

describe('komponen keuangan', () => {
  it('menampilkan badge status tagihan dan pembayaran', () => {
    render(<TagihanStatusBadge status="unpaid" />)
    expect(screen.getByText('Belum lunas')).toBeInTheDocument()
    cleanup()
    render(<PembayaranStatusBadge status="verified" />)
    expect(screen.getByText('Diterima')).toBeInTheDocument()
  })

  it('menampilkan riwayat penolakan dan tombol unduh bukti', async () => {
    const user = userEvent.setup()
    const onDownload = vi.fn()
    const pembayaran: PembayaranSummary = {
      id: 'pay1',
      nominal: 250000,
      status: 'rejected',
      catatan: 'Transfer via bank',
      catatan_verifikasi: 'Nominal tidak sesuai',
      nama_asli: 'bukti.pdf',
      mime: 'application/pdf',
      ukuran_bytes: 2048,
      verified_by: 'u1',
      verified_at: '2026-12-30T10:00:00Z',
      created_at: '2026-12-29T10:00:00Z',
      updated_at: '2026-12-30T10:00:00Z',
      download_url: '/api/v1/pembayaran/pay1/bukti',
    }

    render(
      <TagihanPembayaranList pembayaran={[pembayaran]} allowDownload onDownload={onDownload} />,
    )

    expect(screen.getByText('Alasan penolakan')).toBeInTheDocument()
    expect(screen.getByText('Nominal tidak sesuai')).toBeInTheDocument()
    expect(screen.getByText(/Transfer via bank/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Unduh bukti pembayaran bukti.pdf/i }))
    expect(onDownload).toHaveBeenCalledWith(pembayaran)
  })
})
