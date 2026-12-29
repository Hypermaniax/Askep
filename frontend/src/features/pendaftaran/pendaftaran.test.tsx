import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api-client'

import type { DokumenPendaftaran } from './api'
import { PendaftaranDokumenList } from './components/PendaftaranDokumenList'
import { MAX_DOKUMEN_BYTES } from './constants'
import { changeAsramaSchema, pendaftaranFormSchema, rejectPendaftaranSchema } from './schemas'
import { collectDokumenUploads, extractFieldErrors, formatUkuranBerkas } from './utils'

afterEach(cleanup)

describe('schema pendaftaran', () => {
  it('menerima formulir valid dan menolak field kosong atau file tidak didukung', () => {
    const validFile = new File(['ktp'], 'ktp.pdf', { type: 'application/pdf' })
    const valid = pendaftaranFormSchema.safeParse({
      asrama_id: 'a1',
      alamat: 'Jl. Merdeka',
      catatan: '',
      dokumen: { ktp: validFile },
    })
    expect(valid.success).toBe(true)

    const invalidFile = new File(['x'], 'ktp.txt', { type: 'text/plain' })
    const invalid = pendaftaranFormSchema.safeParse({
      asrama_id: '',
      alamat: 'x'.repeat(1001),
      catatan: '',
      dokumen: { ktp: invalidFile },
    })
    expect(invalid.success).toBe(false)
    if (!invalid.success) {
      const paths = invalid.error.issues.map((issue) => issue.path.join('.'))
      expect(paths).toContain('asrama_id')
      expect(paths).toContain('alamat')
      expect(paths).toContain('dokumen.ktp')
    }

    const oversized = new File([new Uint8Array(MAX_DOKUMEN_BYTES + 1)], 'besar.pdf', {
      type: 'application/pdf',
    })
    expect(
      pendaftaranFormSchema.safeParse({
        asrama_id: 'a1',
        alamat: '',
        catatan: '',
        dokumen: { ktp: oversized },
      }).success,
    ).toBe(false)
  })

  it('memvalidasi ganti asrama dan alasan penolakan', () => {
    expect(changeAsramaSchema.safeParse({ asrama_id: '' }).success).toBe(false)
    expect(changeAsramaSchema.safeParse({ asrama_id: 'a2' }).success).toBe(true)
    expect(rejectPendaftaranSchema.safeParse({ alasan_penolakan: '   ' }).success).toBe(false)
    expect(
      rejectPendaftaranSchema.safeParse({ alasan_penolakan: 'Berkas tidak lengkap' }).success,
    ).toBe(true)
  })
})

describe('util pendaftaran', () => {
  it('memetakan detail 422 dan memformat ukuran berkas', () => {
    const error = new ApiError(422, 'VALIDATION_ERROR', 'Validasi gagal', [
      { field: 'jenis_kelamin', message: 'Tidak sesuai.' },
      { field: 'asrama_id', message: 'Wajib dipilih.' },
    ])
    expect(extractFieldErrors(error)).toEqual({
      jenis_kelamin: 'Tidak sesuai.',
      asrama_id: 'Wajib dipilih.',
    })
    expect(extractFieldErrors(new Error('lain'))).toEqual({})
    expect(formatUkuranBerkas(512)).toBe('512 B')
    expect(formatUkuranBerkas(1536)).toBe('1,5 KB')
    expect(formatUkuranBerkas(2 * 1024 * 1024)).toBe('2 MB')
  })

  it('hanya mengirim dokumen yang masih diwajibkan asrama terpilih', () => {
    const file = new File(['pdf'], 'ktp.pdf', { type: 'application/pdf' })
    const stale = new File(['pdf'], 'lama.pdf', { type: 'application/pdf' })
    expect(collectDokumenUploads({ ktp: file, BANYAK: stale }, ['ktp'])).toEqual([
      { jenis: 'ktp', file },
    ])
    expect(collectDokumenUploads({ BANYAK: stale }, ['ktp'])).toEqual([])
  })
})

describe('PendaftaranDokumenList', () => {
  it('menampilkan dokumen dan memanggil unduh', async () => {
    const user = userEvent.setup()
    const onDownload = vi.fn()
    const dokumen: DokumenPendaftaran = {
      id: 'd1',
      jenis: 'ktp',
      nama_asli: 'ktp.pdf',
      mime: 'application/pdf',
      ukuran_bytes: 2048,
      uploaded_at: '2026-12-29T10:00:00Z',
      download_url: '/api/v1/pendaftaran/dokumen/d1',
    }

    render(<PendaftaranDokumenList dokumen={[dokumen]} onDownload={onDownload} />)

    expect(screen.getByText('ktp.pdf')).toBeInTheDocument()
    expect(screen.getByText('KTP')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Unduh dokumen KTP ktp.pdf/i }))
    expect(onDownload).toHaveBeenCalledWith(dokumen)
  })
})
