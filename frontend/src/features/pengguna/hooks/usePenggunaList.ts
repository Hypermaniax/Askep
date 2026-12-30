import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import type { PenggunaListParams } from '../api'
import { listPengguna } from '../api'
import { penggunaKeys } from '../query-keys'

type Options = {
  q?: string
  status?: 'active' | 'inactive'
  asrama_id?: string
  page?: number
  perPage?: number
  enabled?: boolean
}

export function usePenggunaList({
  q,
  status,
  asrama_id,
  page = 1,
  perPage = 20,
  enabled = true,
}: Options = {}) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const params: PenggunaListParams = {
    q,
    status,
    asrama_id,
    page,
    per_page: perPage,
  }
  const query = useQuery({
    queryKey: penggunaKeys.list(scope, params),
    queryFn: () => listPengguna(params),
    enabled,
    staleTime: 15_000,
  })

  return {
    ...query,
    items: query.data?.items ?? [],
    meta: query.data?.meta ?? { page, per_page: perPage, total: 0 },
  }
}
