import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listPelanggaran, listPelanggaranSaya } from '../api'
import { pelanggaranKeys } from '../query-keys'

type Options = {
  selfOnly?: boolean
  user_id?: string
  jenis?: string
  q?: string
  tanggal_dari?: string
  tanggal_sampai?: string
  page?: number
  perPage?: number
  enabled?: boolean
}

export function usePelanggaranList({
  selfOnly = false,
  user_id,
  jenis,
  q,
  tanggal_dari,
  tanggal_sampai,
  page = 1,
  perPage = 10,
  enabled = true,
}: Options = {}) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const mode = selfOnly ? 'self' : 'manager'
  const userId = selfOnly ? undefined : user_id
  const params = { user_id: userId, jenis, q, tanggal_dari, tanggal_sampai, page, perPage }
  const query = useQuery({
    queryKey: pelanggaranKeys.list(scope, mode, params),
    queryFn: () => {
      const requestParams = {
        user_id: userId,
        jenis,
        q,
        tanggal_dari,
        tanggal_sampai,
        page,
        per_page: perPage,
      }
      return selfOnly ? listPelanggaranSaya(requestParams) : listPelanggaran(requestParams)
    },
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
