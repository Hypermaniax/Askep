import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { getWarga } from '../api'
import { wargaKeys } from '../query-keys'

export function useWargaDetail(id: string | null, enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  return useQuery({
    queryKey: wargaKeys.detail(scope, id ?? ''),
    queryFn: () => getWarga(id ?? ''),
    enabled: Boolean(id) && enabled,
    staleTime: 10_000,
  })
}
