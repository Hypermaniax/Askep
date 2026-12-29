import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import type { LaporanFilterParams, LaporanJenis } from '../api'
import { getLaporan } from '../api'
import { laporanKeys } from '../query-keys'

type Options = {
  jenis: LaporanJenis
  filter: LaporanFilterParams
  enabled?: boolean
}

export function useLaporanReport({ jenis, filter, enabled = true }: Options) {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const query = useQuery({
    queryKey: laporanKeys.report(scope, jenis, filter),
    queryFn: () => getLaporan(jenis, filter),
    enabled,
    staleTime: 15_000,
  })

  return {
    ...query,
    allAsrama,
    activeAsramaId,
  }
}
