import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { getPengaduan } from '../api'
import { pengaduanKeys } from '../query-keys'

export function usePengaduanDetail(id: string | null, enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  return useQuery({
    queryKey: pengaduanKeys.detail(scope, id ?? ''),
    queryFn: () => getPengaduan(id ?? ''),
    enabled: Boolean(id) && enabled,
    staleTime: 10_000,
  })
}
