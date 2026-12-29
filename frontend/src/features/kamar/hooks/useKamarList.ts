import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listKamars } from '../api'
import { kamarKeys } from '../query-keys'

type Options = {
  aktif?: boolean
  q?: string
  page?: number
  perPage?: number
  enabled?: boolean
}

export function useKamarList({
  aktif,
  q = '',
  page = 1,
  perPage = 20,
  enabled = true,
}: Options = {}) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params = { aktif, q, page, perPage }
  const query = useQuery({
    queryKey: kamarKeys.list(scope, params),
    queryFn: () =>
      listKamars({
        aktif,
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
