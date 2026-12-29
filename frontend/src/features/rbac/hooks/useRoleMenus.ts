import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { getRoleMenus } from '../api'
import { rbacKeys } from '../query-keys'

export function useRoleMenus(roleId: string | null, enabled = true) {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'none'
  return useQuery({
    queryKey: rbacKeys.roleMenus(scope, roleId ?? 'none'),
    queryFn: () => getRoleMenus(roleId as string),
    enabled: Boolean(roleId) && enabled,
    staleTime: 0,
  })
}
