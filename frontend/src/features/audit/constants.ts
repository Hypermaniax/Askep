export const AUDIT_PER_PAGE = 20
export const AUDIT_AKSI_MAX_LENGTH = 80
export const AUDIT_ENTITAS_MAX_LENGTH = 60
export const AUDIT_UUID_MAX_LENGTH = 36

export const AUDIT_FILTER_FIELDS = [
  'from',
  'to',
  'user_id',
  'aksi',
  'entitas',
  'asrama_id',
] as const

export type AuditFilterField = (typeof AUDIT_FILTER_FIELDS)[number]
