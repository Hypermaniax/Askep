import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

import type { ImporJenis } from './api'
import { IMPOR_FIELD_LABEL } from './constants'

const ROW_ERROR_PATTERN = /^baris_(\d+)\.(.+)$/
const countFormatter = new Intl.NumberFormat('id-ID')

export type ImporRowIssue = {
  baris: number
  field: string
  fieldLabel: string
  message: string
}

export type ImporRowIssueGroup = {
  baris: number
  issues: ImporRowIssue[]
}

export type ParsedImporError = {
  summary: string
  fileError: string | null
  rows: ImporRowIssue[]
  generalMessages: string[]
}

export function getImporFieldLabel(field: string): string {
  return IMPOR_FIELD_LABEL[field] ?? field
}

export function formatImporCount(value: number): string {
  return countFormatter.format(value)
}

export function groupImporRowIssues(rows: ImporRowIssue[]): ImporRowIssueGroup[] {
  const groups = new Map<number, ImporRowIssue[]>()
  for (const row of rows) {
    const existing = groups.get(row.baris)
    if (existing) existing.push(row)
    else groups.set(row.baris, [row])
  }
  return [...groups.entries()]
    .sort(([left], [right]) => left - right)
    .map(([baris, issues]) => ({
      baris,
      issues: [...issues].sort((left, right) => left.field.localeCompare(right.field)),
    }))
}

export function parseImporError(error: unknown, fallback: string): ParsedImporError {
  if (error instanceof ApiError && error.status === 403) {
    return {
      summary: 'Anda tidak memiliki izin untuk melakukan aksi ini di asrama aktif.',
      fileError: null,
      rows: [],
      generalMessages: [],
    }
  }
  if (error instanceof ApiError && error.status === 422) {
    const rows: ImporRowIssue[] = []
    const generalMessages: string[] = []
    let fileError: string | null = null
    for (const detail of error.details ?? []) {
      const match = ROW_ERROR_PATTERN.exec(detail.field)
      if (match) {
        const field = match[2]
        rows.push({
          baris: Number(match[1]),
          field,
          fieldLabel: getImporFieldLabel(field),
          message: detail.message,
        })
      } else if (detail.field === 'file') {
        fileError = fileError ?? detail.message
      } else {
        generalMessages.push(detail.message)
      }
    }
    rows.sort((left, right) => left.baris - right.baris || left.field.localeCompare(right.field))
    return {
      summary:
        error.message ||
        (rows.length > 0
          ? 'Import gagal. Tidak ada data yang disimpan.'
          : 'Data impor tidak valid.'),
      fileError,
      rows,
      generalMessages,
    }
  }
  return {
    summary: describeApiError(error, fallback),
    fileError: null,
    rows: [],
    generalMessages: [],
  }
}

export function buildImporExportFilterKey(filters: Record<string, string | undefined>): string {
  return Object.entries(filters)
    .map(([key, value]) => [key, value?.trim() ?? ''] as const)
    .filter(([, value]) => value !== '')
    .sort(([left], [right]) => left.localeCompare(right))
    .map(([key, value]) => `${key}=${value}`)
    .join('&')
}

export function buildImporTemplateFilename(jenis: ImporJenis): string {
  return `template-impor-${jenis}.xlsx`
}

export function buildImporExportFilename(jenis: ImporJenis, now = new Date()): string {
  const stamp = `${now.getUTCFullYear()}${String(now.getUTCMonth() + 1).padStart(2, '0')}${String(now.getUTCDate()).padStart(2, '0')}`
  return `data-${jenis}-${stamp}.xlsx`
}
