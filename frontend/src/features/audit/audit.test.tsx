import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api-client'

import type { AuditLog } from './api'
import { AuditDetailDialog } from './components/AuditDetailDialog'
import { AuditFilterPanel } from './components/AuditFilterPanel'
import { AuditTable } from './components/AuditTable'
import { emptyAuditFilterValues } from './schemas'
import {
  formatAuditCount,
  formatAuditDetailJson,
  getAuditActorLabel,
  getAuditAsramaLabel,
  getAuditServerFieldErrors,
  parseAuditPage,
  readAuditFilterValues,
  summarizeAuditDetail,
  toAuditFilterParams,
  validateAuditFilter,
} from './utils'

afterEach(cleanup)

const actorId = '11111111-1111-4111-8111-111111111111'
const asramaId = '22222222-2222-4222-8222-222222222222'

const log: AuditLog = {
  id: 'log-1',
  asrama_id: 'a1',
  asrama_nama: 'Asrama Putra',
  user_id: actorId,
  user_nama: 'Pengelola Asrama',
  aksi: 'warga.import',
  entitas: 'warga',
  entitas_id: 'e-1',
  detail: {
    jumlah: 2,
    format: 'xlsx',
    catatan: '<b>teks</b><script>alert(1)</script>',
  },
  created_at: '2026-12-30T02:00:00Z',
}

describe('schema & util audit', () => {
  it('memvalidasi tanggal, UUID, panjang filter, dan rentang tanggal', () => {
    expect(validateAuditFilter(emptyAuditFilterValues()).valid).toBe(true)
    expect(
      validateAuditFilter({ ...emptyAuditFilterValues(), from: '2026-02-30' }).errors.from,
    ).toBe('Format tanggal harus YYYY-MM-DD.')
    expect(
      validateAuditFilter({
        ...emptyAuditFilterValues(),
        from: '2026-12-30',
        to: '2026-12-29',
      }).errors.to,
    ).toBe('Tanggal akhir tidak boleh sebelum tanggal awal.')
    expect(
      validateAuditFilter({ ...emptyAuditFilterValues(), user_id: 'bukan-uuid' }).errors.user_id,
    ).toBe('User ID harus berupa UUID yang valid.')
    expect(
      validateAuditFilter({ ...emptyAuditFilterValues(), asrama_id: 'a1' }).errors.asrama_id,
    ).toBe('Asrama ID harus berupa UUID yang valid.')
    expect(
      validateAuditFilter({ ...emptyAuditFilterValues(), aksi: 'x'.repeat(81) }).errors.aksi,
    ).toBe('Filter aksi maksimal 80 karakter.')
    expect(
      validateAuditFilter({ ...emptyAuditFilterValues(), entitas: 'x'.repeat(61) }).errors.entitas,
    ).toBe('Filter entitas maksimal 60 karakter.')
    expect(
      validateAuditFilter({
        ...emptyAuditFilterValues(),
        from: '2026-12-01',
        to: '2026-12-31',
        user_id: actorId,
        asrama_id: asramaId,
        aksi: 'warga.import',
        entitas: 'warga',
      }).valid,
    ).toBe(true)
  })

  it('membaca/menulis filter URL sesuai izin asrama dan memvalidasi halaman', () => {
    const params = new URLSearchParams(
      `from=2026-12-01&to=2026-12-31&user_id=${actorId}&aksi=warga.import&entitas=warga&asrama_id=${asramaId}`,
    )
    const pengelolaValues = readAuditFilterValues(params)
    expect(pengelolaValues.asrama_id).toBe('')
    expect(toAuditFilterParams(pengelolaValues)).toEqual({
      from: '2026-12-01',
      to: '2026-12-31',
      user_id: actorId,
      aksi: 'warga.import',
      entitas: 'warga',
    })

    const superValues = readAuditFilterValues(params, { includeAsrama: true })
    expect(superValues.asrama_id).toBe(asramaId)
    expect(toAuditFilterParams(superValues, { includeAsrama: true })).toMatchObject({
      asrama_id: asramaId,
    })

    expect(parseAuditPage('2')).toBe(2)
    expect(parseAuditPage('0')).toBe(1)
    expect(parseAuditPage('-3')).toBe(1)
    expect(parseAuditPage('abc')).toBe(1)
    expect(parseAuditPage(null)).toBe(1)
  })

  it('meringkas detail, memformat label, dan memetakan error 422 server', () => {
    expect(summarizeAuditDetail(log.detail)).toContain('jumlah: 2')
    expect(summarizeAuditDetail(log.detail)).toContain('format: xlsx')
    expect(summarizeAuditDetail(null)).toBe('')
    expect(summarizeAuditDetail({})).toBe('')
    expect(summarizeAuditDetail({ arr: [1, 2], nested: { a: 1 }, kosong: null })).toBe(
      'arr: 2 item · nested: objek · kosong: kosong',
    )
    expect(formatAuditDetailJson({ jumlah: 2 })).toContain('"jumlah": 2')
    expect(formatAuditDetailJson({})).toBe('')
    expect(formatAuditDetailJson(null)).toBe('')
    expect(getAuditActorLabel(log)).toBe('Pengelola Asrama')
    expect(getAuditActorLabel({ user_nama: '', user_id: actorId })).toBe('Pengguna tidak ditemukan')
    expect(getAuditActorLabel({ user_nama: '', user_id: null })).toBe('Tanpa akun')
    expect(getAuditAsramaLabel(log)).toBe('Asrama Putra')
    expect(getAuditAsramaLabel({ asrama_nama: '', asrama_id: null })).toBe('Global')
    expect(formatAuditCount(1250)).toBe('1.250')

    const error = new ApiError(422, 'VALIDATION_ERROR', 'Filter audit tidak valid.', [
      { field: 'entitas', message: 'Entitas sedang dikunci.' },
      { field: 'lain', message: 'Diabaikan.' },
    ])
    expect(getAuditServerFieldErrors(error)).toEqual({ entitas: 'Entitas sedang dikunci.' })
    expect(getAuditServerFieldErrors(new ApiError(403, 'FORBIDDEN', 'Tidak boleh'))).toEqual({})
  })
})

describe('AuditFilterPanel', () => {
  it('menampilkan field sesuai izin dan meneruskan perubahan filter', async () => {
    const user = userEvent.setup()
    const onFieldChange = vi.fn()
    const onReset = vi.fn()

    render(
      <AuditFilterPanel
        values={emptyAuditFilterValues()}
        errors={{}}
        hasActiveFilters={false}
        canFilterAsrama={false}
        asramas={[{ id: 'a1', nama: 'Asrama Putra' }]}
        onFieldChange={onFieldChange}
        onReset={onReset}
      />,
    )
    expect(screen.getByLabelText('Dari tanggal')).toBeInTheDocument()
    expect(screen.getByLabelText('Sampai tanggal')).toBeInTheDocument()
    expect(screen.getByLabelText('Aktor (UUID pengguna)')).toBeInTheDocument()
    expect(screen.getByLabelText('Aksi')).toBeInTheDocument()
    expect(screen.getByLabelText('Entitas')).toBeInTheDocument()
    expect(screen.queryByLabelText('Filter asrama')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Reset filter' })).not.toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('Aksi'), { target: { value: 'warga.import' } })
    expect(onFieldChange).toHaveBeenLastCalledWith('aksi', 'warga.import')
    cleanup()

    render(
      <AuditFilterPanel
        values={{ ...emptyAuditFilterValues(), aksi: 'warga.import', asrama_id: 'a2' }}
        errors={{ entitas: 'Entitas sedang dikunci.' }}
        hasActiveFilters
        canFilterAsrama
        asramas={[
          { id: 'a1', nama: 'Asrama Putra' },
          { id: 'a2', nama: 'Asrama Putri' },
        ]}
        onFieldChange={onFieldChange}
        onReset={onReset}
      />,
    )
    const asramaSelect = screen.getByLabelText('Filter asrama')
    expect(asramaSelect).toHaveValue('a2')
    await user.selectOptions(asramaSelect, 'a1')
    expect(onFieldChange).toHaveBeenLastCalledWith('asrama_id', 'a1')
    expect(screen.getByLabelText('Entitas')).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByLabelText('Entitas')).toHaveAttribute(
      'aria-describedby',
      'audit-entitas-error',
    )
    await user.click(screen.getByRole('button', { name: 'Reset filter' }))
    expect(onReset).toHaveBeenCalledTimes(1)
  })
})

describe('AuditTable', () => {
  it('menampilkan kolom audit, ringkasan, dan tombol detail tanpa tombol mutasi', async () => {
    const user = userEvent.setup()
    const onViewDetail = vi.fn()
    const globalLog: AuditLog = {
      ...log,
      id: 'log-2',
      asrama_id: null,
      asrama_nama: '',
      user_id: null,
      user_nama: '',
      aksi: 'auth.login_failed',
      entitas: 'auth',
      detail: { alasan: 'kredensial salah' },
    }

    render(
      <AuditTable
        items={[log, globalLog]}
        meta={{ page: 1, page_size: 20, total: 2 }}
        page={1}
        onPageChange={vi.fn()}
        onViewDetail={onViewDetail}
      />,
    )
    expect(screen.getByRole('columnheader', { name: 'Waktu' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Aktor' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Asrama' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Aksi' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Entitas' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Ringkasan detail' })).toBeInTheDocument()
    expect(screen.getByText('Pengelola Asrama')).toBeInTheDocument()
    expect(screen.getByText('Asrama Putra')).toBeInTheDocument()
    expect(screen.getByText('warga.import')).toBeInTheDocument()
    expect(screen.getAllByText('Global').length).toBeGreaterThan(0)
    expect(screen.getByText('Tanpa akun')).toBeInTheDocument()
    expect(screen.getByText(/jumlah: 2/)).toBeInTheDocument()
    expect(screen.getByText('Menampilkan 1–2 dari 2 data')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Tambah|Edit|Hapus/i })).not.toBeInTheDocument()

    const detailButtons = screen.getAllByRole('button', { name: /Lihat detail audit/ })
    await user.click(detailButtons[0])
    expect(onViewDetail).toHaveBeenCalledWith(log)
  })

  it('menangani pagination dan state kosong', async () => {
    const user = userEvent.setup()
    const onPageChange = vi.fn()
    render(
      <AuditTable
        items={[log]}
        meta={{ page: 2, page_size: 20, total: 45 }}
        page={2}
        onPageChange={onPageChange}
        onViewDetail={vi.fn()}
      />,
    )
    expect(screen.getByText('Menampilkan 21–40 dari 45 data')).toBeInTheDocument()
    expect(screen.getByText('2 / 3')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Berikutnya' }))
    expect(onPageChange).toHaveBeenCalledWith(3)
    await user.click(screen.getByRole('button', { name: 'Sebelumnya' }))
    expect(onPageChange).toHaveBeenCalledWith(1)
    cleanup()

    render(
      <AuditTable
        items={[]}
        meta={{ page: 1, page_size: 20, total: 0 }}
        page={1}
        onPageChange={vi.fn()}
        onViewDetail={vi.fn()}
      />,
    )
    expect(screen.getByText('Belum ada audit log')).toBeInTheDocument()
  })
})

describe('AuditDetailDialog', () => {
  it('menampilkan detail aman sebagai teks ter-escape', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    const { container } = render(<AuditDetailDialog log={log} open onOpenChange={onOpenChange} />)
    expect(screen.getByText('Detail audit')).toBeInTheDocument()
    expect(screen.getByText('Pengelola Asrama')).toBeInTheDocument()
    expect(screen.getByText('Asrama Putra')).toBeInTheDocument()
    expect(screen.getByText('warga.import')).toBeInTheDocument()
    expect(screen.getByText('warga')).toBeInTheDocument()
    expect(screen.getByText(/<b>teks<\/b><script>alert\(1\)<\/script>/)).toBeInTheDocument()
    expect(container.querySelector('script')).toBeNull()
    expect(container.querySelector('b')).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Tutup' }))
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })
})
