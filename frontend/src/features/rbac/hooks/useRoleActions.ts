import { useMutation, useQueryClient } from '@tanstack/react-query'

import {
  assignRoleMember,
  deleteRole,
  removeRoleMember,
  replaceRoleMenus,
  type RoleMenuGrant,
} from '../api'

export function useRoleActions() {
  const queryClient = useQueryClient()

  function invalidateRbac() {
    void queryClient.invalidateQueries({ queryKey: ['rbac'] })
    void queryClient.invalidateQueries({ queryKey: ['auth'] })
  }

  const deleteRoleMutation = useMutation({
    mutationFn: (roleId: string) => deleteRole(roleId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['rbac'] })
      void queryClient.invalidateQueries({ queryKey: ['auth', 'asramas'] })
    },
  })

  const replaceMenusMutation = useMutation({
    mutationFn: ({ roleId, grants }: { roleId: string; grants: RoleMenuGrant[] }) =>
      replaceRoleMenus(roleId, grants),
    onSuccess: invalidateRbac,
  })

  const assignMemberMutation = useMutation({
    mutationFn: ({ roleId, userId }: { roleId: string; userId: string }) =>
      assignRoleMember(roleId, userId),
    onSuccess: invalidateRbac,
  })

  const removeMemberMutation = useMutation({
    mutationFn: ({ roleId, userId }: { roleId: string; userId: string }) =>
      removeRoleMember(roleId, userId),
    onSuccess: invalidateRbac,
  })

  return {
    deleteRole: deleteRoleMutation,
    replaceRoleMenus: replaceMenusMutation,
    assignMember: assignMemberMutation,
    removeMember: removeMemberMutation,
  }
}
