import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listKegiatan, type KegiatanListParams } from '../api'
import { kegiatanKeys } from '../query-keys'

type Options = Omit<KegiatanListParams, 'per_page'> & {
  perPage?: number
}

export function useKegiatanList({
  tanggal_dari,
  tanggal_sampai,
  q = '',
  tampil_di_publik,
  page = 1,
  perPage = 20,
}: Options = {}) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params = { tanggal_dari, tanggal_sampai, q, tampil_di_publik, page, perPage }
  const query = useQuery({
    queryKey: kegiatanKeys.list(scope, params),
    queryFn: () =>
      listKegiatan({
        tanggal_dari,
        tanggal_sampai,
        q: q || undefined,
        tampil_di_publik,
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
