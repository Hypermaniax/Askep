import type { AuditLogListParams } from './api'

export const auditKeys = {
  all: ['audit'] as const,
  lists: () => [...auditKeys.all, 'list'] as const,
  list: (scope: string, params: AuditLogListParams) =>
    [...auditKeys.lists(), scope, params] as const,
}
