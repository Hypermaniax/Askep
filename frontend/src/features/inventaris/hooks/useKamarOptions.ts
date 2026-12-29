import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listKamarOptions } from '../api'
import { inventarisKeys } from '../query-keys'

export function useKamarOptions(enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  return useQuery({
    queryKey: inventarisKeys.kamarOptions(scope),
    queryFn: listKamarOptions,
    enabled: enabled && Boolean(activeAsramaId),
    staleTime: 30_000,
  })
}
