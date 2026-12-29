import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listMenus } from '../api'
import { rbacKeys } from '../query-keys'

export function useMenuList() {
  const { activeAsramaId, allAsrama } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const query = useQuery({
    queryKey: rbacKeys.menus(scope),
    queryFn: listMenus,
    staleTime: 30_000,
  })

  return {
    ...query,
    items: query.data ?? [],
    allAsrama,
    activeAsramaId,
  }
}
