import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

import type { KamarOption, PengaduanListParams } from './api'
import {
  PENGADUAN_FILTER_FIELDS,
  PENGADUAN_FORM_FIELDS,
  type PengaduanFilterField,
  type PengaduanFormField,
} from './constants'
import { pengaduanFilterSchema, type PengaduanFilterValues } from './schemas'

const angkaFormatter = new Intl.NumberFormat('id-ID')

export type PengaduanFilterErrors = Partial<Record<PengaduanFilterField, string>>
export type PengaduanFormErrors = Partial<Record<PengaduanFormField, string>>

export function parsePengaduanPage(raw: string | null | undefined): number {
  const parsed = Number(raw ?? '1')
  if (!Number.isFinite(parsed) || parsed < 1) return 1
  return Math.floor(parsed)
}

export function isPengaduanFilterField(value: string): value is PengaduanFilterField {
  return (PENGADUAN_FILTER_FIELDS as readonly string[]).includes(value)
}

export function isPengaduanFormField(value: string): value is PengaduanFormField {
  return (PENGADUAN_FORM_FIELDS as readonly string[]).includes(value)
}

export function readPengaduanFilterValues(searchParams: URLSearchParams): PengaduanFilterValues {
  return {
    status: searchParams.get('status') ?? '',
    kategori: searchParams.get('kategori') ?? '',
    kamar_id: searchParams.get('kamar_id') ?? '',
  }
}

export function toPengaduanFilterParams(
  values: PengaduanFilterValues,
): Pick<PengaduanListParams, 'status' | 'kategori' | 'kamar_id'> {
  const params: Pick<PengaduanListParams, 'status' | 'kategori' | 'kamar_id'> = {}
  const kategori = values.kategori.trim()
  if (kategori) params.kategori = kategori
  if (
    values.status === 'baru' ||
    values.status === 'diproses' ||
    values.status === 'selesai' ||
    values.status === 'ditolak'
  ) {
    params.status = values.status
  }
  const kamarId = values.kamar_id.trim()
  if (kamarId) params.kamar_id = kamarId
  return params
}

export function validatePengaduanFilter(values: PengaduanFilterValues): {
  errors: PengaduanFilterErrors
  valid: boolean
  values: PengaduanFilterValues
} {
  const parsed = pengaduanFilterSchema.safeParse(values)
  if (parsed.success) {
    return { errors: {}, valid: true, values: parsed.data }
  }
  const errors: PengaduanFilterErrors = {}
  for (const issue of parsed.error.issues) {
    const field = issue.path[0]
    if (typeof field === 'string' && isPengaduanFilterField(field) && !errors[field]) {
      errors[field] = issue.message
    }
  }
  return { errors, valid: false, values }
}

export function getPengaduanServerFieldErrors(error: unknown): PengaduanFilterErrors {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
    return {}
  }
  const errors: PengaduanFilterErrors = {}
  for (const detail of error.details) {
    if (isPengaduanFilterField(detail.field) && !errors[detail.field]) {
      errors[detail.field] = detail.message
    }
  }
  return errors
}

export function getPengaduanFormServerErrors(error: unknown): PengaduanFormErrors {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
    return {}
  }
  const errors: PengaduanFormErrors = {}
  for (const detail of error.details) {
    if (isPengaduanFormField(detail.field) && !errors[detail.field]) {
      errors[detail.field] = detail.message
    }
  }
  return errors
}

export function describePengaduanValidationError(error: unknown): string {
  if (error instanceof ApiError && error.status === 422) {
    if (error.details?.length) {
      return error.details.map((detail) => detail.message).join(' ')
    }
    return error.message || 'Filter pengaduan tidak valid.'
  }
  return 'Filter pengaduan tidak valid.'
}

export function describePengaduanError(error: unknown, fallback: string): string {
  if (error instanceof ApiError && error.status === 422) {
    if (error.details?.length) {
      return error.details.map((detail) => detail.message).join(' ')
    }
    return error.message || 'Data yang dikirim tidak valid.'
  }
  return describeApiError(error, fallback)
}

export function describePengaduanActionError(error: unknown, fallback: string): string {
  if (error instanceof ApiError && error.status === 403) {
    return 'Anda tidak memiliki izin untuk mengelola pengaduan di asrama aktif.'
  }
  return describeApiError(error, fallback)
}

export function hasPengaduanFilter(values: PengaduanFilterValues): boolean {
  return PENGADUAN_FILTER_FIELDS.some((field) => values[field].trim() !== '')
}

export function formatPengaduanCount(value: number): string {
  return angkaFormatter.format(value)
}

export function formatKamarOptionLabel(option: KamarOption): string {
  const base = option.is_active ? option.kode : `${option.kode} (nonaktif)`
  return option.asrama_nama ? `${base} — ${option.asrama_nama}` : base
}
