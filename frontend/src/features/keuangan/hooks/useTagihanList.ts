import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listTagihan, type TagihanStatus } from '../api'
import { keuanganKeys } from '../query-keys'

type Options = {
  status?: TagihanStatus | ''
  periode?: string
  warga?: string
  page?: number
  perPage?: number
  enabled?: boolean
}

export function useTagihanList({
  status = '',
  periode = '',
  warga = '',
  page = 1,
  perPage = 10,
  enabled = true,
}: Options = {}) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params = { status, periode, warga, page, perPage }
  const query = useQuery({
    queryKey: keuanganKeys.tagihanList(scope, params),
    queryFn: () =>
      listTagihan({
        status: status || undefined,
        periode: periode || undefined,
        warga: warga || undefined,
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
