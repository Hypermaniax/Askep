import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { listRoleMembers } from '../api'
import { rbacKeys } from '../query-keys'

export function useRoleMembers(roleId: string | null, enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'none'
  return useQuery({
    queryKey: rbacKeys.roleMembers(scope, roleId ?? 'none'),
    queryFn: () => listRoleMembers(roleId as string),
    enabled: Boolean(roleId) && enabled,
    staleTime: 0,
  })
}
