import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listInventaris, type InventarisListParams } from '../api'
import { inventarisKeys } from '../query-keys'

type Options = Omit<InventarisListParams, 'per_page'> & {
  perPage?: number
}

export function useInventarisList({
  kamarId,
  lokasi,
  kategori = '',
  kondisi,
  q = '',
  sort,
  page = 1,
  perPage = 20,
}: Options = {}) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params = { kamarId, lokasi, kategori, kondisi, q, sort, page, perPage }
  const query = useQuery({
    queryKey: inventarisKeys.list(scope, params),
    queryFn: () =>
      listInventaris({
        kamarId,
        lokasi,
        kategori: kategori || undefined,
        kondisi,
        q: q || undefined,
        sort,
        page,
        per_page: perPage,
      }),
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
