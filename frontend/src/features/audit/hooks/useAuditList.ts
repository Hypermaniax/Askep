import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import type { AuditLogListParams } from '../api'
import { listAuditLogs } from '../api'
import { auditKeys } from '../query-keys'

type Options = {
  from?: string
  to?: string
  user_id?: string
  aksi?: string
  entitas?: string
  asrama_id?: string
  page?: number
  perPage?: number
  enabled?: boolean
}

export function useAuditList({
  from,
  to,
  user_id,
  aksi,
  entitas,
  asrama_id,
  page = 1,
  perPage = 20,
  enabled = true,
}: Options = {}) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params: AuditLogListParams = {
    from,
    to,
    user_id,
    aksi,
    entitas,
    asrama_id,
    page,
    page_size: perPage,
  }
  const query = useQuery({
    queryKey: auditKeys.list(scope, params),
    queryFn: () => listAuditLogs(params),
    enabled,
    staleTime: 15_000,
  })

  return {
    ...query,
    items: query.data?.items ?? [],
    meta: query.data?.meta ?? { page, page_size: perPage, total: 0 },
    allAsrama,
    activeAsramaId,
  }
}
