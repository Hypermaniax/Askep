import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listPelanggaranWargaOptions } from '../api'
import { pelanggaranKeys } from '../query-keys'

export function usePelanggaranWargaOptions(enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const query = useQuery({
    queryKey: pelanggaranKeys.wargaOptions(scope),
    queryFn: listPelanggaranWargaOptions,
    enabled,
    staleTime: 30_000,
  })

  return {
    ...query,
    items: query.data ?? [],
  }
}
