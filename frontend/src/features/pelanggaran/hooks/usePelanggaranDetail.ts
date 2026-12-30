import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { getPelanggaran } from '../api'
import { pelanggaranKeys } from '../query-keys'

export function usePelanggaranDetail(id: string | null) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  return useQuery({
    queryKey: pelanggaranKeys.detail(scope, id ?? ''),
    queryFn: () => getPelanggaran(id ?? ''),
    enabled: Boolean(id),
    staleTime: 15_000,
  })
}
