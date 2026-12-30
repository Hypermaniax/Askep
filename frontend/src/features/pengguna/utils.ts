import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

import type { CreatePenggunaPayload, PenggunaListParams } from './api'
import {
  CREATE_PENGGUNA_FIELDS,
  JENIS_KELAMIN_LABEL,
  PENGGUNA_FILTER_FIELDS,
  STATUS_PELAJAR_LABEL,
  type CreatePenggunaField,
  type PenggunaFilterField,
} from './constants'
import {
  penggunaFilterSchema,
  type CreatePenggunaValues,
  type PenggunaFilterValues,
} from './schemas'

const angkaFormatter = new Intl.NumberFormat('id-ID')

export type PenggunaFilterErrors = Partial<Record<PenggunaFilterField, string>>
export type CreatePenggunaFieldErrors = Partial<Record<CreatePenggunaField, string>>

export function parsePenggunaPage(raw: string | null | undefined): number {
  const parsed = Number(raw ?? '1')
  if (!Number.isFinite(parsed) || parsed < 1) return 1
  return Math.floor(parsed)
}

export function isPenggunaFilterField(value: string): value is PenggunaFilterField {
  return (PENGGUNA_FILTER_FIELDS as readonly string[]).includes(value)
}

export function isCreatePenggunaField(value: string): value is CreatePenggunaField {
  return (CREATE_PENGGUNA_FIELDS as readonly string[]).includes(value)
}

export function readPenggunaFilterValues(searchParams: URLSearchParams): PenggunaFilterValues {
  return {
    q: searchParams.get('q') ?? '',
    status: searchParams.get('status') ?? '',
    asrama_id: searchParams.get('asrama_id') ?? '',
  }
}

export function toPenggunaFilterParams(
  values: PenggunaFilterValues,
): Pick<PenggunaListParams, 'q' | 'status' | 'asrama_id'> {
  const params: Pick<PenggunaListParams, 'q' | 'status' | 'asrama_id'> = {}
  const q = values.q.trim()
  if (q) params.q = q
  if (values.status === 'active' || values.status === 'inactive') {
    params.status = values.status
  }
  const asramaId = values.asrama_id.trim()
  if (asramaId) params.asrama_id = asramaId
  return params
}

export function validatePenggunaFilter(values: PenggunaFilterValues): {
  errors: PenggunaFilterErrors
  valid: boolean
  values: PenggunaFilterValues
} {
  const parsed = penggunaFilterSchema.safeParse(values)
  if (parsed.success) {
    return { errors: {}, valid: true, values: parsed.data }
  }
  const errors: PenggunaFilterErrors = {}
  for (const issue of parsed.error.issues) {
    const field = issue.path[0]
    if (typeof field === 'string' && isPenggunaFilterField(field) && !errors[field]) {
      errors[field] = issue.message
    }
  }
  return { errors, valid: false, values }
}

export function getPenggunaServerFieldErrors(error: unknown): PenggunaFilterErrors {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
    return {}
  }
  const errors: PenggunaFilterErrors = {}
  for (const detail of error.details) {
    if (isPenggunaFilterField(detail.field) && !errors[detail.field]) {
      errors[detail.field] = detail.message
    }
  }
  return errors
}

export function getCreatePenggunaServerErrors(error: unknown): CreatePenggunaFieldErrors {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
    return {}
  }
  const errors: CreatePenggunaFieldErrors = {}
  for (const detail of error.details) {
    if (isCreatePenggunaField(detail.field) && !errors[detail.field]) {
      errors[detail.field] = detail.message
    }
  }
  return errors
}

export function describePenggunaValidationError(error: unknown): string {
  if (error instanceof ApiError && error.status === 422) {
    if (error.details?.length) {
      return error.details.map((detail) => detail.message).join(' ')
    }
    return error.message || 'Filter pengguna tidak valid.'
  }
  return 'Filter pengguna tidak valid.'
}

export function describePenggunaActionError(error: unknown, fallback: string): string {
  if (error instanceof ApiError && error.status === 403) {
    return 'Anda tidak memiliki izin untuk mengelola pengguna.'
  }
  return describeApiError(error, fallback)
}

export function hasPenggunaFilter(values: PenggunaFilterValues): boolean {
  return PENGGUNA_FILTER_FIELDS.some((field) => values[field].trim() !== '')
}

export function formatPenggunaCount(value: number): string {
  return angkaFormatter.format(value)
}

export function labelJenisKelamin(value: string): string {
  return JENIS_KELAMIN_LABEL[value] ?? (value || '—')
}

export function labelStatusPelajar(value: string): string {
  return STATUS_PELAJAR_LABEL[value] ?? (value || '—')
}

export function toCreatePenggunaPayload(values: CreatePenggunaValues): CreatePenggunaPayload {
  return {
    nama: values.nama.trim(),
    email: values.email.trim().toLowerCase(),
    no_hp: values.no_hp.trim(),
    jenis_kelamin: values.jenis_kelamin,
    asal_daerah: values.asal_daerah.trim(),
    status_pelajar: values.status_pelajar,
  }
}
