import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { downloadPengaduanFoto } from '../api'
import { pengaduanKeys } from '../query-keys'

export function usePengaduanFoto(id: string | null, enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  return useQuery({
    queryKey: pengaduanKeys.foto(scope, id ?? ''),
    queryFn: () => downloadPengaduanFoto(id ?? ''),
    enabled: Boolean(id) && enabled,
    staleTime: 60_000,
  })
}
