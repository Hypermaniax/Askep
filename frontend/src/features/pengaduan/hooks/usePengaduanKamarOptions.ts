import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listPengaduanKamarOptions } from '../api'
import { pengaduanKeys } from '../query-keys'

export function usePengaduanKamarOptions(enabled = true) {
  const { activeAsramaId, allAsrama, asramas } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const query = useQuery({
    queryKey: pengaduanKeys.kamarOptions(scope),
    queryFn: async () => {
      const items = await listPengaduanKamarOptions()
      const names = new Map(asramas.map((asrama) => [asrama.id, asrama.nama]))
      return items.map((item) => ({
        ...item,
        asrama_nama: names.get(item.asrama_id) ?? undefined,
      }))
    },
    enabled: enabled && (Boolean(activeAsramaId) || allAsrama),
    staleTime: 30_000,
  })

  return {
    ...query,
    items: query.data ?? [],
  }
}
