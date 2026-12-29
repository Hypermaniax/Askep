import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listTamu } from '../api'
import { tamuKeys } from '../query-keys'

type Options = {
  tanggal_dari?: string
  tanggal_sampai?: string
  page?: number
  perPage?: number
  enabled?: boolean
}

export function useTamuList({
  tanggal_dari,
  tanggal_sampai,
  page = 1,
  perPage = 10,
  enabled = true,
}: Options = {}) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params = { tanggal_dari, tanggal_sampai, page, perPage }
  const query = useQuery({
    queryKey: tamuKeys.list(scope, params),
    queryFn: () =>
      listTamu({
        tanggal_dari,
        tanggal_sampai,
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
