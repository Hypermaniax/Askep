import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listPembayaran, type PembayaranStatus } from '../api'
import { keuanganKeys } from '../query-keys'

type Options = {
  status?: PembayaranStatus | ''
  periode?: string
  warga?: string
  page?: number
  perPage?: number
  enabled?: boolean
}

export function usePembayaranList({
  status = 'pending',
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
    queryKey: keuanganKeys.pembayaranList(scope, params),
    queryFn: () =>
      listPembayaran({
        status: status || undefined,
        periode: periode || undefined,
        warga: warga || undefined,
        page,
        per_page: perPage,
      }),
    enabled,
    staleTime: 10_000,
  })

  return {
    ...query,
    items: query.data?.items ?? [],
    meta: query.data?.meta ?? { page, per_page: perPage, total: 0 },
    allAsrama,
    activeAsramaId,
  }
}
