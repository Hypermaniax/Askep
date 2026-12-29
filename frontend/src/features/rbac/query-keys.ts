export const rbacKeys = {
  all: (scope: string) => ['rbac', scope] as const,
  roles: (scope: string) => [...rbacKeys.all(scope), 'roles'] as const,
  roleMenus: (scope: string, roleId: string) =>
    [...rbacKeys.all(scope), 'role-menus', roleId] as const,
  roleMembers: (scope: string, roleId: string) =>
    [...rbacKeys.all(scope), 'role-members', roleId] as const,
  menus: (scope: string) => [...rbacKeys.all(scope), 'menus'] as const,
}
