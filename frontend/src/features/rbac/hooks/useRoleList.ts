import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listRoles } from '../api'
import { rbacKeys } from '../query-keys'

export function useRoleList() {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'none'
  const query = useQuery({
    queryKey: rbacKeys.roles(scope),
    queryFn: () => listRoles(activeAsramaId as string),
    enabled: Boolean(activeAsramaId),
    staleTime: 30_000,
  })

  return {
    ...query,
    items: query.data ?? [],
    activeAsramaId,
  }
}
