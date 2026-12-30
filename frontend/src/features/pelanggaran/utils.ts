import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

import type { PelanggaranListParams, PelanggaranWargaOption } from './api'
import {
  PELANGGARAN_FILTER_FIELDS,
  PELANGGARAN_FORM_FIELDS,
  type PelanggaranFilterField,
  type PelanggaranFormField,
} from './constants'
import { pelanggaranFilterSchema, type PelanggaranFilterValues } from './schemas'

const angkaFormatter = new Intl.NumberFormat('id-ID')

export type PelanggaranFilterErrors = Partial<Record<PelanggaranFilterField, string>>
export type PelanggaranFormErrors = Partial<Record<PelanggaranFormField, string>>

export function parsePelanggaranPage(raw: string | null | undefined): number {
  const parsed = Number(raw ?? '1')
  if (!Number.isFinite(parsed) || parsed < 1) return 1
  return Math.floor(parsed)
}

export function isPelanggaranFilterField(value: string): value is PelanggaranFilterField {
  return (PELANGGARAN_FILTER_FIELDS as readonly string[]).includes(value)
}

export function isPelanggaranFormField(value: string): value is PelanggaranFormField {
  return (PELANGGARAN_FORM_FIELDS as readonly string[]).includes(value)
}

export function readPelanggaranFilterValues(
  searchParams: URLSearchParams,
  includeWarga = true,
): PelanggaranFilterValues {
  return {
    q: searchParams.get('q') ?? '',
    jenis: searchParams.get('jenis') ?? '',
    user_id: includeWarga ? (searchParams.get('user_id') ?? '') : '',
    tanggal_dari: searchParams.get('tanggal_dari') ?? '',
    tanggal_sampai: searchParams.get('tanggal_sampai') ?? '',
  }
}

export function toPelanggaranFilterParams(
  values: PelanggaranFilterValues,
  includeWarga = true,
): Pick<PelanggaranListParams, 'q' | 'jenis' | 'user_id' | 'tanggal_dari' | 'tanggal_sampai'> {
  const params: Pick<
    PelanggaranListParams,
    'q' | 'jenis' | 'user_id' | 'tanggal_dari' | 'tanggal_sampai'
  > = {}
  const q = values.q.trim()
  const jenis = values.jenis.trim()
  const userId = values.user_id.trim()
  const tanggalDari = values.tanggal_dari.trim()
  const tanggalSampai = values.tanggal_sampai.trim()
  if (q) params.q = q
  if (jenis) params.jenis = jenis
  if (includeWarga && userId) params.user_id = userId
  if (tanggalDari) params.tanggal_dari = tanggalDari
  if (tanggalSampai) params.tanggal_sampai = tanggalSampai
  return params
}

export function validatePelanggaranFilter(values: PelanggaranFilterValues): {
  errors: PelanggaranFilterErrors
  valid: boolean
  values: PelanggaranFilterValues
} {
  const parsed = pelanggaranFilterSchema.safeParse(values)
  if (parsed.success) {
    return { errors: {}, valid: true, values: parsed.data }
  }
  const errors: PelanggaranFilterErrors = {}
  for (const issue of parsed.error.issues) {
    const field = issue.path[0]
    if (typeof field === 'string' && isPelanggaranFilterField(field) && !errors[field]) {
      errors[field] = issue.message
    }
  }
  return { errors, valid: false, values }
}

export function getPelanggaranServerFieldErrors(error: unknown): PelanggaranFilterErrors {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
    return {}
  }
  const errors: PelanggaranFilterErrors = {}
  for (const detail of error.details) {
    if (isPelanggaranFilterField(detail.field) && !errors[detail.field]) {
      errors[detail.field] = detail.message
    }
  }
  return errors
}

export function getPelanggaranFormServerErrors(error: unknown): PelanggaranFormErrors {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
    return {}
  }
  const errors: PelanggaranFormErrors = {}
  for (const detail of error.details) {
    if (isPelanggaranFormField(detail.field) && !errors[detail.field]) {
      errors[detail.field] = detail.message
    }
  }
  return errors
}

export function describePelanggaranValidationError(error: unknown): string {
  if (error instanceof ApiError && error.status === 422) {
    if (error.details?.length) {
      return error.details.map((detail) => detail.message).join(' ')
    }
    return error.message || 'Filter pelanggaran tidak valid.'
  }
  return 'Filter pelanggaran tidak valid.'
}

export function describePelanggaranError(error: unknown, fallback: string): string {
  if (error instanceof ApiError && error.status === 422) {
    if (error.details?.length) {
      return error.details.map((detail) => detail.message).join(' ')
    }
    return error.message || 'Data yang dikirim tidak valid.'
  }
  return describeApiError(error, fallback)
}

export function describePelanggaranActionError(error: unknown, fallback: string): string {
  if (error instanceof ApiError && error.status === 403) {
    return 'Anda tidak memiliki izin untuk mengelola pelanggaran di asrama aktif.'
  }
  return describeApiError(error, fallback)
}

export function hasPelanggaranFilter(values: PelanggaranFilterValues): boolean {
  return PELANGGARAN_FILTER_FIELDS.some((field) => values[field].trim() !== '')
}

export function formatPelanggaranCount(value: number): string {
  return angkaFormatter.format(value)
}

export function formatWargaOptionLabel(option: PelanggaranWargaOption): string {
  if (option.kamar_kode) {
    return `${option.nama} — Kamar ${option.kamar_kode}`
  }
  return `${option.nama} — ${option.email}`
}
