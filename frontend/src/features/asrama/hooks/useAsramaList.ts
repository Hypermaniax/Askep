import { useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'

import { useAuth } from '@/lib/auth-context'

import { listAsramas } from '../api'
import { asramaKeys } from '../query-keys'

export function useAsramaList() {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const query = useQuery({
    queryKey: asramaKeys.list(scope),
    queryFn: listAsramas,
    staleTime: 30_000,
  })

  const items = useMemo(() => {
    const list = query.data ?? []
    if (activeAsramaId) {
      return list.filter((item) => item.id === activeAsramaId)
    }
    return list
  }, [activeAsramaId, query.data])

  return {
    ...query,
    items,
    allAsrama,
    activeAsramaId,
  }
}
