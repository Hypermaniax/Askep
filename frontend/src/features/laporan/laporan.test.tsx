import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api-client'

import type { KeuanganReport, TamuReport } from './api'
import { LaporanExportPanel } from './components/LaporanExportPanel'
import { LaporanFilterPanel } from './components/LaporanFilterPanel'
import { LaporanPreview } from './components/LaporanPreview'
import { emptyLaporanFilterValues } from './schemas'
import {
  buildLaporanFilename,
  buildLaporanSummary,
  getLaporanServerFieldErrors,
  parseLaporanJenis,
  readLaporanFilterValues,
  toLaporanFilterParams,
  validateLaporanFilter,
} from './utils'

afterEach(cleanup)

const keuanganReport: KeuanganReport = {
  jenis: 'keuangan',
  lingkup: 'asrama',
  asrama: { id: 'a1', nama: 'Asrama Putra' },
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
  daftar_tagihan: [],
  daftar_pembayaran: [],
}

const tamuReport: TamuReport = {
  jenis: 'tamu',
  lingkup: 'asrama',
  asrama: { id: 'a1', nama: 'Asrama Putra' },
  filter: { tanggal_dari: '2026-12-10', tanggal_sampai: '2026-12-11' },
  dibuat_pada: '2026-12-30T02:00:00Z',
  ringkasan: { total_tamu: 2, masih_di_dalam: 1, sudah_keluar: 1 },
  daftar: [
    {
      id: 't1',
      asrama_id: 'a1',
      asrama_nama: 'Asrama Putra',
      nama: 'Andi',
      no_hp: '081234567890',
      asal: 'Batam',
      tujuan: 'Mengantar barang',
      warga_dituju: 'Siti',
      waktu_masuk: '2026-12-10T02:00:00Z',
      waktu_keluar: null,
      catatan: '<b>teks</b><script>alert(1)</script>',
    },
    {
      id: 't2',
      asrama_id: 'a1',
      asrama_nama: 'Asrama Putra',
      nama: 'Rina',
      no_hp: '081298765432',
      asal: 'Tanjungpinang',
      tujuan: 'Menjenguk keluarga',
      warga_dituju: '',
      waktu_masuk: '2026-12-11T02:00:00Z',
      waktu_keluar: '2026-12-11T04:00:00Z',
      catatan: '',
    },
  ],
}

describe('schema & util laporan', () => {
  it('memvalidasi filter per jenis dan mengabaikan field yang tidak relevan', () => {
    expect(
      validateLaporanFilter({ ...emptyLaporanFilterValues('penghuni'), periode: '2026-12' }).valid,
    ).toBe(true)
    expect(
      validateLaporanFilter({ ...emptyLaporanFilterValues('penghuni'), periode: '2026-13' }).errors
        .periode,
    ).toBe('Format periode harus YYYY-MM.')
    expect(
      validateLaporanFilter({ ...emptyLaporanFilterValues('penghuni'), status: 'deleted' }).errors
        .status,
    ).toBe('Status harus active atau moved_out.')
    expect(
      validateLaporanFilter({ ...emptyLaporanFilterValues('inventaris'), kondisi: 'rusak' }).errors
        .kondisi,
    ).toBe('Kondisi harus baik, rusak_ringan, atau rusak_berat.')

    const reversed = validateLaporanFilter({
      ...emptyLaporanFilterValues('tamu'),
      tanggal_dari: '2026-12-11',
      tanggal_sampai: '2026-12-10',
      periode: 'bukan-periode',
    })
    expect(reversed.valid).toBe(false)
    expect(reversed.errors.tanggal_sampai).toBe('Tanggal akhir tidak boleh sebelum tanggal awal.')
    expect(reversed.errors.periode).toBeUndefined()

    expect(
      validateLaporanFilter({
        ...emptyLaporanFilterValues('absensi'),
        tanggal_dari: '2026-02-30',
      }).errors.tanggal_dari,
    ).toBe('Format tanggal harus YYYY-MM-DD.')

    const params = readLaporanFilterValues(
      'penghuni',
      new URLSearchParams('periode=2026-12&status=active&kondisi=baik&tanggal_dari=2026-12-01'),
    )
    expect(params).toEqual({
      jenis: 'penghuni',
      periode: '2026-12',
      status: 'active',
      tanggal_dari: '',
      tanggal_sampai: '',
      kondisi: '',
    })
    expect(toLaporanFilterParams('penghuni', params)).toEqual({
      periode: '2026-12',
      status: 'active',
    })
    expect(parseLaporanJenis('tamu')).toBe('tamu')
    expect(parseLaporanJenis('tidak-ada')).toBe('penghuni')
  })

  it('membentuk nama berkas, ringkasan, dan error field server', () => {
    expect(buildLaporanFilename('penghuni', 'semua_asrama', 'csv')).toBe(
      'laporan-penghuni-semua-asrama.csv',
    )
    expect(buildLaporanFilename('tamu', 'asrama', 'pdf')).toBe('laporan-tamu-asrama.pdf')

    const summary = buildLaporanSummary(keuanganReport)
    expect(summary.find((item) => item.key === 'total_tagihan')?.value).toBe('Rp425.000')
    expect(summary.find((item) => item.key === 'jumlah_tagihan')).toMatchObject({
      value: '4',
      hint: '1 lunas · 3 belum lunas.',
    })
    expect(summary.find((item) => item.key === 'pembayaran_pending')).toMatchObject({
      label: 'Pembayaran menunggu verifikasi',
      value: '2',
      hint: 'Rp225.000.',
    })

    const error = new ApiError(422, 'VALIDATION_ERROR', 'Data yang dikirim tidak valid.', [
      { field: 'periode', message: 'Periode laporan sedang dikunci.' },
      { field: 'format', message: 'Format harus xlsx, csv, atau pdf.' },
    ])
    expect(getLaporanServerFieldErrors(error)).toEqual({
      periode: 'Periode laporan sedang dikunci.',
    })
    expect(getLaporanServerFieldErrors(new ApiError(500, 'INTERNAL_ERROR', 'Gagal'))).toEqual({})
  })
})

describe('LaporanPreview', () => {
  it('menampilkan ringkasan, tabel, dan teks ter-escape', () => {
    const { container } = render(<LaporanPreview report={tamuReport} />)
    expect(screen.getByText('Total tamu')).toBeInTheDocument()
    expect(screen.getByText('2')).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Warga dituju' })).toBeInTheDocument()
    expect(screen.getByText('Andi')).toBeInTheDocument()
    expect(screen.getByText('Belum keluar')).toBeInTheDocument()
    expect(screen.getByText('<b>teks</b><script>alert(1)</script>')).toBeInTheDocument()
    expect(container.querySelector('b')).toBeNull()
    expect(container.querySelector('script')).toBeNull()
    cleanup()

    render(
      <LaporanPreview
        report={{
          ...tamuReport,
          ringkasan: { total_tamu: 0, masih_di_dalam: 0, sudah_keluar: 0 },
          daftar: [],
        }}
      />,
    )
    expect(screen.getByText('Belum ada data laporan')).toBeInTheDocument()
  })
})

describe('LaporanFilterPanel', () => {
  it('menampilkan field sesuai jenis dan meneruskan perubahan filter', async () => {
    const user = userEvent.setup()
    const onJenisChange = vi.fn()
    const onFieldChange = vi.fn()
    const onReset = vi.fn()

    render(
      <LaporanFilterPanel
        jenis="penghuni"
        values={emptyLaporanFilterValues('penghuni')}
        errors={{}}
        hasActiveFilters={false}
        onJenisChange={onJenisChange}
        onFieldChange={onFieldChange}
        onReset={onReset}
      />,
    )
    expect(screen.getByLabelText('Periode')).toBeInTheDocument()
    expect(screen.getByLabelText('Status penghuni')).toBeInTheDocument()
    expect(screen.queryByLabelText('Dari tanggal')).not.toBeInTheDocument()
    await user.selectOptions(screen.getByLabelText('Jenis laporan'), 'keuangan')
    expect(onJenisChange).toHaveBeenCalledWith('keuangan')
    await user.type(screen.getByLabelText('Periode'), '2026-12')
    expect(onFieldChange).toHaveBeenLastCalledWith('periode', '2026-12')
    cleanup()

    render(
      <LaporanFilterPanel
        jenis="tamu"
        values={{
          ...emptyLaporanFilterValues('tamu'),
          tanggal_dari: '2026-12-11',
          tanggal_sampai: '2026-12-10',
        }}
        errors={{ tanggal_sampai: 'Tanggal akhir tidak boleh sebelum tanggal awal.' }}
        hasActiveFilters
        onJenisChange={onJenisChange}
        onFieldChange={onFieldChange}
        onReset={onReset}
      />,
    )
    expect(screen.getByLabelText('Dari tanggal')).toBeInTheDocument()
    expect(screen.getByLabelText('Sampai tanggal')).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByText('Tanggal akhir tidak boleh sebelum tanggal awal.')).toBeInTheDocument()
    expect(screen.queryByLabelText('Periode')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Reset filter' }))
    expect(onReset).toHaveBeenCalled()
  })
})

describe('LaporanExportPanel', () => {
  it('menyembunyikan tombol tanpa can_export dan memanggil ekspor saat tersedia', async () => {
    const user = userEvent.setup()
    const onExport = vi.fn()

    render(
      <LaporanExportPanel
        canExport={false}
        scopeLabel="Asrama Putra"
        disabled={false}
        exportingFormat={null}
        exportError={null}
        exportSuccess={null}
        onExport={onExport}
      />,
    )
    expect(screen.getByText('Mode baca laporan')).toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
    cleanup()

    render(
      <LaporanExportPanel
        canExport
        scopeLabel="Asrama Putra"
        disabled={false}
        exportingFormat={null}
        exportError={null}
        exportSuccess={null}
        onExport={onExport}
      />,
    )
    expect(screen.getAllByRole('button')).toHaveLength(3)
    await user.click(screen.getByRole('button', { name: 'Unduh PDF (.pdf)' }))
    expect(onExport).toHaveBeenCalledWith('pdf')
  })
})
