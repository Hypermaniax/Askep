import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listWarga, type WargaStatus } from '../api'
import { wargaKeys } from '../query-keys'

type Options = {
  status?: WargaStatus | ''
  kamarId?: string
  q?: string
  page?: number
  perPage?: number
  enabled?: boolean
}

export function useWargaList({
  status = '',
  kamarId = '',
  q = '',
  page = 1,
  perPage = 10,
  enabled = true,
}: Options = {}) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params = { status, kamarId, q, page, perPage }
  const query = useQuery({
    queryKey: wargaKeys.list(scope, params),
    queryFn: () =>
      listWarga({
        status: status || undefined,
        kamarId: kamarId || undefined,
        q: q || undefined,
        page,
        per_page: perPage,
      }),
    enabled,
    staleTime: 15_000,
  })

  return {
    ...query,
    items: query.data?.items ?? [],
    meta: query.data?.meta ?? { page, per_page: perPage, total: 0 },
    allAsrama,
    activeAsramaId,
  }
}
