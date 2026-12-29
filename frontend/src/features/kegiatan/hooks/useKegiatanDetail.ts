import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { getKegiatan } from '../api'
import { kegiatanKeys } from '../query-keys'

export function useKegiatanDetail(id: string | null, enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  return useQuery({
    queryKey: kegiatanKeys.detail(scope, id ?? ''),
    queryFn: () => getKegiatan(id ?? ''),
    enabled: Boolean(id) && enabled,
    staleTime: 10_000,
  })
}
