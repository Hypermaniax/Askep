import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { getKamar } from '../api'
import { kamarKeys } from '../query-keys'

export function useKamarDetail(id: string | null, enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  return useQuery({
    queryKey: kamarKeys.detail(scope, id ?? ''),
    queryFn: () => getKamar(id ?? ''),
    enabled: Boolean(id) && enabled,
    staleTime: 10_000,
  })
}
