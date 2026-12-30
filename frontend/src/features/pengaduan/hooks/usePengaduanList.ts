import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listPengaduan } from '../api'
import { pengaduanKeys } from '../query-keys'

type Options = {
  status?: string
  kategori?: string
  kamar_id?: string
  page?: number
  perPage?: number
  enabled?: boolean
}

export function usePengaduanList({
  status,
  kategori,
  kamar_id,
  page = 1,
  perPage = 10,
  enabled = true,
}: Options) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params = { status, kategori, kamar_id, page, perPage }
  const query = useQuery({
    queryKey: pengaduanKeys.list(scope, params),
    queryFn: () =>
      listPengaduan({
        status:
          status === 'baru' || status === 'diproses' || status === 'selesai' || status === 'ditolak'
            ? status
            : undefined,
        kategori,
        kamar_id,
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
