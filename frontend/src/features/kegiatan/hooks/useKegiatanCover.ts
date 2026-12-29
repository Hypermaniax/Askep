import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { downloadKegiatanCover } from '../api'
import { kegiatanKeys } from '../query-keys'

export function useKegiatanCover(id: string | null, enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  return useQuery({
    queryKey: kegiatanKeys.cover(scope, id ?? ''),
    queryFn: () => downloadKegiatanCover(id ?? ''),
    enabled: Boolean(id) && enabled,
    staleTime: 60_000,
  })
}
