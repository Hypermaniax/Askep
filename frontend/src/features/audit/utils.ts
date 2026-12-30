import { ApiError } from '@/lib/api-client'

import type { AuditLog, AuditLogListParams } from './api'
import { AUDIT_FILTER_FIELDS, type AuditFilterField } from './constants'
import { auditFilterSchema, type AuditFilterValues } from './schemas'

const angkaFormatter = new Intl.NumberFormat('id-ID')

export type AuditFilterErrors = Partial<Record<AuditFilterField, string>>

export function parseAuditPage(raw: string | null | undefined): number {
  const parsed = Number(raw ?? '1')
  if (!Number.isFinite(parsed) || parsed < 1) return 1
  return Math.floor(parsed)
}

export function isAuditFilterField(value: string): value is AuditFilterField {
  return (AUDIT_FILTER_FIELDS as readonly string[]).includes(value)
}

export function readAuditFilterValues(
  searchParams: URLSearchParams,
  options: { includeAsrama?: boolean } = {},
): AuditFilterValues {
  const includeAsrama = options.includeAsrama ?? false
  return {
    from: searchParams.get('from') ?? '',
    to: searchParams.get('to') ?? '',
    user_id: searchParams.get('user_id') ?? '',
    aksi: searchParams.get('aksi') ?? '',
    entitas: searchParams.get('entitas') ?? '',
    asrama_id: includeAsrama ? (searchParams.get('asrama_id') ?? '') : '',
  }
}

export function toAuditFilterParams(
  values: AuditFilterValues,
  options: { includeAsrama?: boolean } = {},
): AuditLogListParams {
  const includeAsrama = options.includeAsrama ?? false
  const params: AuditLogListParams = {}
  for (const field of AUDIT_FILTER_FIELDS) {
    if (field === 'asrama_id' && !includeAsrama) continue
    const value = values[field].trim()
    if (value) params[field] = value
  }
  return params
}

export function validateAuditFilter(values: AuditFilterValues): {
  errors: AuditFilterErrors
  valid: boolean
  values: AuditFilterValues
} {
  const parsed = auditFilterSchema.safeParse(values)
  if (parsed.success) {
    return { errors: {}, valid: true, values: parsed.data }
  }
  const errors: AuditFilterErrors = {}
  for (const issue of parsed.error.issues) {
    const field = issue.path[0]
    if (typeof field === 'string' && isAuditFilterField(field) && !errors[field]) {
      errors[field] = issue.message
    }
  }
  return { errors, valid: false, values }
}

export function getAuditServerFieldErrors(error: unknown): AuditFilterErrors {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
    return {}
  }
  const errors: AuditFilterErrors = {}
  for (const detail of error.details) {
    if (isAuditFilterField(detail.field) && !errors[detail.field]) {
      errors[detail.field] = detail.message
    }
  }
  return errors
}

export function describeAuditValidationError(error: unknown): string {
  if (error instanceof ApiError && error.status === 422) {
    if (error.details?.length) {
      return error.details.map((detail) => detail.message).join(' ')
    }
    return error.message || 'Filter audit tidak valid.'
  }
  return 'Filter audit tidak valid.'
}

export function hasAuditFilter(values: AuditFilterValues): boolean {
  return AUDIT_FILTER_FIELDS.some((field) => values[field].trim() !== '')
}

export function formatAuditCount(value: number): string {
  return angkaFormatter.format(value)
}

export function getAuditActorLabel(log: Pick<AuditLog, 'user_nama' | 'user_id'>): string {
  const nama = log.user_nama.trim()
  if (nama) return nama
  return log.user_id ? 'Pengguna tidak ditemukan' : 'Tanpa akun'
}

export function getAuditAsramaLabel(log: Pick<AuditLog, 'asrama_nama' | 'asrama_id'>): string {
  const nama = log.asrama_nama.trim()
  if (nama) return nama
  return log.asrama_id ? 'Asrama tidak ditemukan' : 'Global'
}

function truncate(value: string, max: number): string {
  if (value.length <= max) return value
  return `${value.slice(0, Math.max(0, max - 1))}…`
}

function summarizeDetailValue(value: unknown): string {
  if (value === null || value === undefined) return 'kosong'
  if (typeof value === 'string') {
    const trimmed = value.trim()
    if (!trimmed) return '(kosong)'
    return truncate(trimmed, 48)
  }
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
  if (Array.isArray(value)) return `${value.length} item`
  if (typeof value === 'object') return 'objek'
  return String(value)
}

export function summarizeAuditDetail(detail: Record<string, unknown> | null | undefined): string {
  if (!detail || typeof detail !== 'object' || Array.isArray(detail)) return ''
  const entries = Object.entries(detail)
  if (entries.length === 0) return ''
  const summary = entries
    .map(([key, value]) => `${key}: ${summarizeDetailValue(value)}`)
    .join(' · ')
  return truncate(summary, 140)
}

export function formatAuditDetailJson(detail: Record<string, unknown> | null | undefined): string {
  if (!detail || typeof detail !== 'object' || Array.isArray(detail)) return ''
  if (Object.keys(detail).length === 0) return ''
  try {
    return JSON.stringify(detail, null, 2) ?? ''
  } catch {
    return ''
  }
}
