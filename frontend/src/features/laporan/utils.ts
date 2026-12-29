import type { LaporanSummaryItem } from './types'
import type {
  LaporanFilterParams,
  LaporanFormat,
  LaporanJenis,
  LaporanLingkup,
  LaporanReport,
} from './api'
import { LAPORAN_JENIS } from './api'
import {
  DEFAULT_LAPORAN_JENIS,
  JENIS_KELAMIN_LABEL,
  KONDISI_LABEL,
  LAPORAN_FILTER_FIELDS,
  LAPORAN_FILTER_FIELD_LIST,
  STATUS_ABSENSI_LABEL,
  STATUS_PEMBAYARAN_LABEL,
  STATUS_PELAJAR_LABEL,
  STATUS_PENGHUNI_LABEL,
  STATUS_TAGIHAN_LABEL,
} from './constants'
import { laporanFilterSchema, type LaporanFilterValues } from './schemas'

import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'
import { formatRupiah } from '@/lib/format'

const angkaFormatter = new Intl.NumberFormat('id-ID')
const periodeFormatter = new Intl.DateTimeFormat('id-ID', {
  month: 'short',
  year: 'numeric',
  timeZone: 'UTC',
})

export type LaporanFilterErrors = Partial<
  Record<(typeof LAPORAN_FILTER_FIELD_LIST)[number], string>
>

export function parseLaporanJenis(raw: string | null | undefined): LaporanJenis {
  if (raw && (LAPORAN_JENIS as readonly string[]).includes(raw)) {
    return raw as LaporanJenis
  }
  return DEFAULT_LAPORAN_JENIS
}

export function isLaporanFilterField(
  value: string,
): value is (typeof LAPORAN_FILTER_FIELD_LIST)[number] {
  return (LAPORAN_FILTER_FIELD_LIST as readonly string[]).includes(value)
}

export function readLaporanFilterValues(
  jenis: LaporanJenis,
  searchParams: URLSearchParams,
): LaporanFilterValues {
  const values: LaporanFilterValues = {
    jenis,
    periode: '',
    status: '',
    tanggal_dari: '',
    tanggal_sampai: '',
    kondisi: '',
  }
  for (const field of LAPORAN_FILTER_FIELDS[jenis]) {
    values[field] = searchParams.get(field) ?? ''
  }
  return values
}

export function toLaporanFilterParams(
  jenis: LaporanJenis,
  values: LaporanFilterValues,
): LaporanFilterParams {
  const params: LaporanFilterParams = {}
  for (const field of LAPORAN_FILTER_FIELDS[jenis]) {
    const value = values[field].trim()
    if (value) params[field] = value
  }
  return params
}

export function validateLaporanFilter(values: LaporanFilterValues): {
  errors: LaporanFilterErrors
  valid: boolean
  values: LaporanFilterValues
} {
  const parsed = laporanFilterSchema.safeParse(values)
  if (parsed.success) {
    return { errors: {}, valid: true, values: parsed.data }
  }
  const errors: LaporanFilterErrors = {}
  for (const issue of parsed.error.issues) {
    const field = issue.path[0]
    if (typeof field === 'string' && isLaporanFilterField(field) && !errors[field]) {
      errors[field] = issue.message
    }
  }
  return { errors, valid: false, values }
}

export function getLaporanServerFieldErrors(error: unknown): LaporanFilterErrors {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
    return {}
  }
  const errors: LaporanFilterErrors = {}
  for (const detail of error.details) {
    if (isLaporanFilterField(detail.field) && !errors[detail.field]) {
      errors[detail.field] = detail.message
    }
  }
  return errors
}

export function describeLaporanValidationError(error: unknown): string {
  if (error instanceof ApiError && error.status === 422) {
    if (error.details?.length) {
      return error.details.map((detail) => detail.message).join(' ')
    }
    return error.message || 'Filter laporan tidak valid.'
  }
  return 'Filter laporan tidak valid.'
}

export function describeLaporanError(error: unknown, fallback: string): string {
  if (error instanceof ApiError) {
    if (error.status === 403) {
      return 'Anda tidak memiliki izin untuk mengunduh laporan di asrama aktif.'
    }
    if (error.status === 422) {
      return describeLaporanValidationError(error)
    }
  }
  return describeApiError(error, fallback)
}

export function buildLaporanFilename(
  jenis: LaporanJenis,
  lingkup: LaporanLingkup,
  format: LaporanFormat,
): string {
  return `laporan-${jenis}-${lingkup.replaceAll('_', '-')}.${format}`
}

export function formatAngka(value: number): string {
  return angkaFormatter.format(value)
}

export function formatPeriode(value: string): string {
  const match = /^(\d{4})-(\d{2})$/.exec(value)
  if (!match) return value
  const date = new Date(Date.UTC(Number(match[1]), Number(match[2]) - 1, 1))
  return periodeFormatter.format(date)
}

export function hasLaporanRows(report: LaporanReport): boolean {
  switch (report.jenis) {
    case 'penghuni':
      return report.daftar.length > 0
    case 'keuangan':
      return report.daftar_tagihan.length > 0 || report.daftar_pembayaran.length > 0
    case 'inventaris':
      return report.daftar.length > 0
    case 'absensi':
      return report.rekap.length > 0 || report.daftar_hadir.length > 0
    case 'tamu':
      return report.daftar.length > 0
  }
}

function statusLabel(map: Record<string, string>, value: string): string {
  return map[value] ?? value
}

export function labelStatusPenghuni(value: string): string {
  return statusLabel(STATUS_PENGHUNI_LABEL, value)
}

export function labelStatusTagihan(value: string): string {
  return statusLabel(STATUS_TAGIHAN_LABEL, value)
}

export function labelStatusPembayaran(value: string): string {
  return statusLabel(STATUS_PEMBAYARAN_LABEL, value)
}

export function labelKondisi(value: string): string {
  return statusLabel(KONDISI_LABEL, value)
}

export function labelStatusAbsensi(value: string): string {
  return statusLabel(STATUS_ABSENSI_LABEL, value)
}

export function labelJenisKelamin(value: string): string {
  return statusLabel(JENIS_KELAMIN_LABEL, value)
}

export function labelStatusPelajar(value: string): string {
  return statusLabel(STATUS_PELAJAR_LABEL, value)
}

export function buildLaporanSummary(report: LaporanReport): LaporanSummaryItem[] {
  switch (report.jenis) {
    case 'penghuni':
      return [
        { key: 'total', label: 'Total penghuni', value: formatAngka(report.ringkasan.total) },
        { key: 'aktif', label: 'Penghuni aktif', value: formatAngka(report.ringkasan.aktif) },
        {
          key: 'moved_out',
          label: 'Pindah keluar',
          value: formatAngka(report.ringkasan.moved_out),
        },
      ]
    case 'keuangan': {
      const items: LaporanSummaryItem[] = [
        {
          key: 'total_tagihan',
          label: 'Total tagihan',
          value: formatRupiah(report.ringkasan.total_tagihan),
        },
        {
          key: 'total_terbayar',
          label: 'Total terbayar',
          value: formatRupiah(report.ringkasan.total_terbayar),
        },
        {
          key: 'total_belum_lunas',
          label: 'Total belum lunas',
          value: formatRupiah(report.ringkasan.total_belum_lunas),
        },
        {
          key: 'jumlah_tagihan',
          label: 'Jumlah tagihan',
          value: formatAngka(report.ringkasan.jumlah_tagihan),
          hint: `${formatAngka(report.ringkasan.jumlah_tagihan_lunas)} lunas · ${formatAngka(report.ringkasan.jumlah_tagihan_belum_lunas)} belum lunas.`,
        },
      ]
      for (const item of report.ringkasan.status_verifikasi) {
        items.push({
          key: `pembayaran_${item.status}`,
          label: `Pembayaran ${labelStatusPembayaran(item.status).toLowerCase()}`,
          value: formatAngka(item.jumlah),
          hint: `${formatRupiah(item.nominal)}.`,
        })
      }
      return items
    }
    case 'inventaris':
      return [
        {
          key: 'total_item',
          label: 'Total item',
          value: formatAngka(report.ringkasan.total_item),
          hint: `${formatAngka(report.ringkasan.jumlah_baris)} baris data.`,
        },
        { key: 'baik', label: 'Kondisi baik', value: formatAngka(report.ringkasan.baik) },
        {
          key: 'rusak_ringan',
          label: 'Rusak ringan',
          value: formatAngka(report.ringkasan.rusak_ringan),
        },
        {
          key: 'rusak_berat',
          label: 'Rusak berat',
          value: formatAngka(report.ringkasan.rusak_berat),
        },
      ]
    case 'absensi':
      return [
        {
          key: 'jumlah_kegiatan',
          label: 'Jumlah kegiatan',
          value: formatAngka(report.ringkasan.jumlah_kegiatan),
        },
        {
          key: 'total_hadir',
          label: 'Total hadir',
          value: formatAngka(report.ringkasan.total_hadir),
        },
        { key: 'total_izin', label: 'Total izin', value: formatAngka(report.ringkasan.total_izin) },
        {
          key: 'total_sakit',
          label: 'Total sakit',
          value: formatAngka(report.ringkasan.total_sakit),
        },
        { key: 'total_alpa', label: 'Total alpa', value: formatAngka(report.ringkasan.total_alpa) },
        {
          key: 'total_absensi',
          label: 'Total absensi',
          value: formatAngka(report.ringkasan.total_absensi),
        },
      ]
    case 'tamu':
      return [
        { key: 'total_tamu', label: 'Total tamu', value: formatAngka(report.ringkasan.total_tamu) },
        {
          key: 'masih_di_dalam',
          label: 'Masih di dalam',
          value: formatAngka(report.ringkasan.masih_di_dalam),
        },
        {
          key: 'sudah_keluar',
          label: 'Sudah keluar',
          value: formatAngka(report.ringkasan.sudah_keluar),
        },
      ]
  }
}
