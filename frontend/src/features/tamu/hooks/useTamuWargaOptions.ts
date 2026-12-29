import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listTamuWargaOptions } from '../api'
import { tamuKeys } from '../query-keys'

export function useTamuWargaOptions() {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const query = useQuery({
    queryKey: tamuKeys.wargaOptions(scope),
    queryFn: listTamuWargaOptions,
    staleTime: 30_000,
  })

  return {
    ...query,
    items: query.data ?? [],
    allAsrama,
  }
}
