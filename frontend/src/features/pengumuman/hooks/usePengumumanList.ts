import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listPengumuman } from '../api'
import { pengumumanKeys } from '../query-keys'

type Options = {
  page?: number
  perPage?: number
}

export function usePengumumanList({ page = 1, perPage = 10 }: Options = {}) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params = { page, perPage }
  const query = useQuery({
    queryKey: pengumumanKeys.list(scope, params),
    queryFn: () => listPengumuman({ page, per_page: perPage }),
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
