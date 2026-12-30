import { z } from 'zod'

import { AUDIT_AKSI_MAX_LENGTH, AUDIT_ENTITAS_MAX_LENGTH } from './constants'

const tanggalPattern = /^\d{4}-\d{2}-\d{2}$/
const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export function isValidAuditTanggal(value: string): boolean {
  if (!tanggalPattern.test(value)) return false
  const [year, month, day] = value.split('-').map(Number)
  const parsed = new Date(Date.UTC(year, month - 1, day))
  return (
    parsed.getUTCFullYear() === year &&
    parsed.getUTCMonth() === month - 1 &&
    parsed.getUTCDate() === day
  )
}

export function isValidAuditUuid(value: string): boolean {
  return uuidPattern.test(value)
}

export const auditFilterSchema = z
  .object({
    from: z.string().trim(),
    to: z.string().trim(),
    user_id: z.string().trim(),
    aksi: z.string().trim().max(AUDIT_AKSI_MAX_LENGTH, 'Filter aksi maksimal 80 karakter.'),
    entitas: z
      .string()
      .trim()
      .max(AUDIT_ENTITAS_MAX_LENGTH, 'Filter entitas maksimal 60 karakter.'),
    asrama_id: z.string().trim(),
  })
  .superRefine((values, ctx) => {
    if (values.from && !isValidAuditTanggal(values.from)) {
      ctx.addIssue({
        code: 'custom',
        path: ['from'],
        message: 'Format tanggal harus YYYY-MM-DD.',
      })
    }
    if (values.to && !isValidAuditTanggal(values.to)) {
      ctx.addIssue({
        code: 'custom',
        path: ['to'],
        message: 'Format tanggal harus YYYY-MM-DD.',
      })
    }
    if (
      isValidAuditTanggal(values.from) &&
      isValidAuditTanggal(values.to) &&
      values.from > values.to
    ) {
      ctx.addIssue({
        code: 'custom',
        path: ['to'],
        message: 'Tanggal akhir tidak boleh sebelum tanggal awal.',
      })
    }
    if (values.user_id && !isValidAuditUuid(values.user_id)) {
      ctx.addIssue({
        code: 'custom',
        path: ['user_id'],
        message: 'User ID harus berupa UUID yang valid.',
      })
    }
    if (values.asrama_id && !isValidAuditUuid(values.asrama_id)) {
      ctx.addIssue({
        code: 'custom',
        path: ['asrama_id'],
        message: 'Asrama ID harus berupa UUID yang valid.',
      })
    }
  })

export type AuditFilterValues = z.infer<typeof auditFilterSchema>

export function emptyAuditFilterValues(): AuditFilterValues {
  return {
    from: '',
    to: '',
    user_id: '',
    aksi: '',
    entitas: '',
    asrama_id: '',
  }
}
